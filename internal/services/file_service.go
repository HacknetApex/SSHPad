package services

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"

	"github.com/pkg/sftp"
)

// FileService 提供基于 SFTP 的远程文件管理。
type FileService struct {
	pool  *remote.Pool
	mu    sync.Mutex
	conns map[int64]*sftp.Client
}

// NewFileService 创建文件服务。
func NewFileService(pool *remote.Pool) *FileService {
	return &FileService{pool: pool, conns: make(map[int64]*sftp.Client)}
}

func (s *FileService) client(connectionID int64) (*sftp.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.conns[connectionID]; ok {
		return c, nil
	}
	sshClient, err := s.pool.Client(connectionID)
	if err != nil {
		return nil, err
	}
	client, err := sftp.NewClient(sshClient)
	if err != nil {
		return nil, fmt.Errorf("建立 SFTP 连接失败：%w", err)
	}
	s.conns[connectionID] = client
	return client, nil
}

func (s *FileService) drop(connectionID int64) {
	s.mu.Lock()
	if c, ok := s.conns[connectionID]; ok {
		_ = c.Close()
		delete(s.conns, connectionID)
	}
	s.mu.Unlock()
}

func withSFTP[T any](s *FileService, connectionID int64, fn func(*sftp.Client) (T, error)) (T, error) {
	var zero T
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		client, err := s.client(connectionID)
		if err != nil {
			return zero, err
		}
		result, err := fn(client)
		if err == nil {
			return result, nil
		}
		lastErr = err
		s.drop(connectionID)
	}
	return zero, lastErr
}

// HomeDir 获取远程用户的主目录。
func (s *FileService) HomeDir(connectionID int64) (string, error) {
	out, _, err := s.pool.Run(connectionID, `echo $HOME`)
	if err != nil {
		return "/", err
	}
	home := strings.TrimSpace(out)
	if home == "" {
		return "/", nil
	}
	return home, nil
}

// ListDir 列出远程目录内容。
func (s *FileService) ListDir(connectionID int64, dir string) ([]model.FileEntry, error) {
	if strings.TrimSpace(dir) == "" {
		dir = "/"
	}
	entries, err := withSFTP(s, connectionID, func(c *sftp.Client) ([]os.FileInfo, error) {
		return c.ReadDir(dir)
	})
	if err != nil {
		return nil, fmt.Errorf("读取目录失败：%w", err)
	}

	list := make([]model.FileEntry, 0, len(entries))
	for _, entry := range entries {
		list = append(list, model.FileEntry{
			Name:    entry.Name(),
			Path:    path.Join(dir, entry.Name()),
			IsDir:   entry.IsDir(),
			Size:    entry.Size(),
			Mode:    entry.Mode().String(),
			ModTime: entry.ModTime().Format("2006-01-02 15:04"),
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].IsDir != list[j].IsDir {
			return list[i].IsDir
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	return list, nil
}

// UploadFile 将本地文件上传到远程目录，返回远程完整路径。
func (s *FileService) UploadFile(connectionID int64, localPath string, remoteDir string) (string, error) {
	f, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("打开本地文件失败：%w", err)
	}
	defer f.Close()

	remotePath := path.Join(remoteDir, filepath.Base(localPath))
	_, err = withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		dst, err := c.Create(remotePath)
		if err != nil {
			return false, err
		}
		if _, err := io.Copy(dst, f); err != nil {
			_ = dst.Close()
			_ = c.Remove(remotePath)
			return false, err
		}
		return true, dst.Close()
	})
	if err != nil {
		return "", fmt.Errorf("上传失败：%w", err)
	}
	return remotePath, nil
}

// DownloadFile 将远程文件下载到本地路径。
func (s *FileService) DownloadFile(connectionID int64, remotePath string, localPath string) error {
	_, err := withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		src, err := c.Open(remotePath)
		if err != nil {
			return false, err
		}
		defer src.Close()

		dst, err := os.Create(localPath)
		if err != nil {
			return false, err
		}
		if _, err := io.Copy(dst, src); err != nil {
			_ = dst.Close()
			return false, err
		}
		return true, dst.Close()
	})
	if err != nil {
		return fmt.Errorf("下载失败：%w", err)
	}
	return nil
}

// Rename 重命名远程文件或目录，返回新路径。
func (s *FileService) Rename(connectionID int64, oldPath string, newName string) (string, error) {
	if strings.TrimSpace(newName) == "" {
		return "", fmt.Errorf("名称不能为空")
	}
	newPath := path.Join(path.Dir(oldPath), newName)
	_, err := withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		return true, c.Rename(oldPath, newPath)
	})
	if err != nil {
		return "", fmt.Errorf("重命名失败：%w", err)
	}
	return newPath, nil
}

// Delete 递归删除远程文件或目录。
func (s *FileService) Delete(connectionID int64, target string) error {
	_, err := withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		return true, c.RemoveAll(target)
	})
	if err != nil {
		return fmt.Errorf("删除失败：%w", err)
	}
	return nil
}

// Mkdir 在指定目录下新建文件夹，返回新路径。
func (s *FileService) Mkdir(connectionID int64, parent string, name string) (string, error) {
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("文件夹名称不合法")
	}
	newPath := path.Join(parent, name)
	_, err := withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		return true, c.Mkdir(newPath)
	})
	if err != nil {
		return "", fmt.Errorf("创建文件夹失败：%w", err)
	}
	return newPath, nil
}
