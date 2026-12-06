package services

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"

	"github.com/pkg/sftp"
)

// FileService 提供基于 SFTP 的远程文件管理。
type FileService struct {
	pool    *remote.Pool
	mu      sync.Mutex
	conns   map[int64]*sftp.Client
	trashMu sync.Mutex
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

// ReadFileText 读取远程文本文件，限制 1MB，供配置查看与 Compose 复用。
func (s *FileService) ReadFileText(connectionID int64, remotePath string) (string, error) {
	const limit = int64(1 << 20)
	content, err := withSFTP(s, connectionID, func(c *sftp.Client) (string, error) {
		f, err := c.Open(remotePath)
		if err != nil {
			return "", err
		}
		defer f.Close()
		if info, err := f.Stat(); err == nil && info.Size() > limit {
			return "", fmt.Errorf("文件超过 1MB，无法在界面中查看")
		}
		data, err := io.ReadAll(io.LimitReader(f, limit))
		if err != nil {
			return "", err
		}
		return string(data), nil
	})
	if err != nil {
		return "", fmt.Errorf("读取文件失败：%w", err)
	}
	return content, nil
}

// WriteFileText 写入远程文本文件，自动创建父目录。
func (s *FileService) WriteFileText(connectionID int64, remotePath, content string) error {
	_, err := withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		if err := c.MkdirAll(path.Dir(remotePath)); err != nil {
			return false, err
		}
		f, err := c.Create(remotePath)
		if err != nil {
			return false, err
		}
		if _, err := f.Write([]byte(content)); err != nil {
			_ = f.Close()
			return false, err
		}
		return true, f.Close()
	})
	if err != nil {
		return fmt.Errorf("写入文件失败：%w", err)
	}
	return nil
}

// DiskPartitions 查询远程磁盘分区使用情况。
func (s *FileService) DiskPartitions(connectionID int64) ([]model.DiskPartition, error) {
	out, _, err := s.pool.Run(connectionID, `df -PTk 2>/dev/null || df -Pk 2>/dev/null`)
	if err != nil {
		return nil, err
	}
	list := make([]model.DiskPartition, 0)
	seen := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 || fields[0] == "Filesystem" {
			continue
		}
		var device, fsType, total, used, percent string
		var mountIdx int
		if len(fields) >= 7 {
			device, fsType, total, used, percent, mountIdx = fields[0], fields[1], fields[2], fields[3], fields[4], 6
		} else {
			device, total, used, percent, mountIdx = fields[0], fields[1], fields[2], fields[4], 5
		}
		mount := strings.Join(fields[mountIdx:], " ")
		if !strings.HasPrefix(mount, "/") || ignoredFS(fsType) || ignoredMount(mount) || seen[mount] {
			continue
		}
		totalKB, _ := strconv.ParseUint(total, 10, 64)
		usedKB, _ := strconv.ParseUint(used, 10, 64)
		if totalKB == 0 {
			continue
		}
		pct, _ := strconv.ParseFloat(strings.TrimSuffix(percent, "%"), 64)
		seen[mount] = true
		list = append(list, model.DiskPartition{
			Device:  device,
			FSType:  fsType,
			Mount:   mount,
			TotalKB: totalKB,
			UsedKB:  usedKB,
			Percent: round2(pct),
		})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Mount < list[j].Mount })
	return list, nil
}

func ignoredFS(fsType string) bool {
	switch fsType {
	case "tmpfs", "devtmpfs", "overlay", "squashfs", "proc", "sysfs", "cgroup", "cgroup2",
		"ramfs", "devpts", "securityfs", "nsfs", "binfmt_misc", "autofs", "mqueue",
		"hugetlbfs", "debugfs", "tracefs", "pstore", "configfs", "fusectl", "efivarfs":
		return true
	}
	return false
}

func ignoredMount(mount string) bool {
	for _, prefix := range []string{"/proc", "/sys", "/dev", "/run"} {
		if mount == prefix || strings.HasPrefix(mount, prefix+"/") {
			return true
		}
	}
	return false
}

const (
	trashDirName = ".sshgo-trash"
	manifestName = "manifest.jsonl"
)

type trashManifestEntry struct {
	Name         string `json:"name"`
	OriginalPath string `json:"originalPath"`
	BaseName     string `json:"baseName"`
	IsDir        bool   `json:"isDir"`
	SizeKB       uint64 `json:"sizeKb"`
	DeletedAt    string `json:"deletedAt"`
}

func (s *FileService) trashRoot(connectionID int64) (string, error) {
	home, err := s.HomeDir(connectionID)
	if err != nil {
		return "", err
	}
	return path.Join(home, trashDirName), nil
}

func readTrashManifest(c *sftp.Client, root string) ([]trashManifestEntry, error) {
	f, err := c.Open(path.Join(root, manifestName))
	if err != nil {
		if isNotExist(err) {
			return []trashManifestEntry{}, nil
		}
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	entries := make([]trashManifestEntry, 0)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var entry trashManifestEntry
		if err := json.Unmarshal([]byte(line), &entry); err == nil {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

func writeTrashManifest(c *sftp.Client, root string, entries []trashManifestEntry) error {
	if err := c.MkdirAll(root); err != nil {
		return err
	}
	f, err := c.Create(path.Join(root, manifestName))
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, entry := range entries {
		data, err := json.Marshal(entry)
		if err != nil {
			continue
		}
		b.Write(data)
		b.WriteString("\n")
	}
	if _, err := f.Write([]byte(b.String())); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func isNotExist(err error) bool {
	return os.IsNotExist(err) || strings.Contains(strings.ToLower(err.Error()), "no such file")
}

// MoveToTrash 将远程文件或目录移动到回收站。
func (s *FileService) MoveToTrash(connectionID int64, target string) (string, error) {
	s.trashMu.Lock()
	defer s.trashMu.Unlock()
	target = strings.TrimSpace(target)
	if target == "" || target == "/" {
		return "", fmt.Errorf("不能删除根目录")
	}
	root, err := s.trashRoot(connectionID)
	if err != nil {
		return "", err
	}
	var trashPath string
	_, err = withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		info, err := c.Stat(target)
		if err != nil {
			return false, err
		}
		entries, err := readTrashManifest(c, root)
		if err != nil {
			return false, err
		}
		now := time.Now()
		name := fmt.Sprintf("%d-%d", now.UnixNano(), len(entries)+1)
		entryDir := path.Join(root, name)
		if err := c.MkdirAll(entryDir); err != nil {
			return false, err
		}
		base := path.Base(target)
		dest := path.Join(entryDir, base)
		if err := c.Rename(target, dest); err != nil {
			out, code, runErr := s.pool.Run(connectionID,
				fmt.Sprintf("mv -- %s %s 2>&1", shellQuote(target), shellQuote(dest)))
			if runErr != nil || code != 0 {
				_ = c.Remove(entryDir)
				return false, fmt.Errorf("移入回收站失败：%s", strings.TrimSpace(out))
			}
		}
		entries = append(entries, trashManifestEntry{
			Name:         name,
			OriginalPath: target,
			BaseName:     base,
			IsDir:        info.IsDir(),
			SizeKB:       uint64(info.Size() / 1024),
			DeletedAt:    now.Format("2006-01-02 15:04"),
		})
		if err := writeTrashManifest(c, root, entries); err != nil {
			return false, err
		}
		trashPath = entryDir
		return true, nil
	})
	if err != nil {
		return "", fmt.Errorf("移入回收站失败：%w", err)
	}
	return trashPath, nil
}

// ListTrash 列出回收站内容。
func (s *FileService) ListTrash(connectionID int64) ([]model.TrashItem, error) {
	root, err := s.trashRoot(connectionID)
	if err != nil {
		return nil, err
	}
	entries, err := withSFTP(s, connectionID, func(c *sftp.Client) ([]trashManifestEntry, error) {
		return readTrashManifest(c, root)
	})
	if err != nil {
		return nil, fmt.Errorf("读取回收站失败：%w", err)
	}
	list := make([]model.TrashItem, 0, len(entries))
	for _, entry := range entries {
		list = append(list, model.TrashItem{
			Name:         entry.Name,
			OriginalPath: entry.OriginalPath,
			BaseName:     entry.BaseName,
			IsDir:        entry.IsDir,
			SizeKB:       entry.SizeKB,
			DeletedAt:    entry.DeletedAt,
			TrashPath:    path.Join(root, entry.Name),
		})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].DeletedAt > list[j].DeletedAt })
	return list, nil
}

// RestoreTrash 将回收站条目恢复到原位置。
func (s *FileService) RestoreTrash(connectionID int64, name string) (string, error) {
	s.trashMu.Lock()
	defer s.trashMu.Unlock()
	root, err := s.trashRoot(connectionID)
	if err != nil {
		return "", err
	}
	var restored string
	_, err = withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		entries, err := readTrashManifest(c, root)
		if err != nil {
			return false, err
		}
		index := -1
		for i, entry := range entries {
			if entry.Name == name {
				index = i
				break
			}
		}
		if index < 0 {
			return false, fmt.Errorf("回收站中未找到该条目")
		}
		entry := entries[index]
		if _, err := c.Stat(entry.OriginalPath); err == nil {
			return false, fmt.Errorf("原位置已存在同名文件，请先处理后再恢复")
		}
		if err := c.MkdirAll(path.Dir(entry.OriginalPath)); err != nil {
			return false, err
		}
		if err := c.Rename(path.Join(root, entry.Name, entry.BaseName), entry.OriginalPath); err != nil {
			return false, err
		}
		_ = c.Remove(path.Join(root, entry.Name))
		entries = append(entries[:index], entries[index+1:]...)
		if err := writeTrashManifest(c, root, entries); err != nil {
			return false, err
		}
		restored = entry.OriginalPath
		return true, nil
	})
	if err != nil {
		return "", err
	}
	return restored, nil
}

// PurgeTrash 彻底删除回收站中的指定条目。
func (s *FileService) PurgeTrash(connectionID int64, name string) error {
	s.trashMu.Lock()
	defer s.trashMu.Unlock()
	root, err := s.trashRoot(connectionID)
	if err != nil {
		return err
	}
	_, err = withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		entries, err := readTrashManifest(c, root)
		if err != nil {
			return false, err
		}
		next := entries[:0]
		found := false
		for _, entry := range entries {
			if entry.Name == name {
				found = true
				continue
			}
			next = append(next, entry)
		}
		if !found {
			return false, fmt.Errorf("回收站中未找到该条目")
		}
		if err := c.RemoveAll(path.Join(root, name)); err != nil {
			return false, err
		}
		return true, writeTrashManifest(c, root, next)
	})
	return err
}

// EmptyTrash 清空回收站。
func (s *FileService) EmptyTrash(connectionID int64) error {
	s.trashMu.Lock()
	defer s.trashMu.Unlock()
	root, err := s.trashRoot(connectionID)
	if err != nil {
		return err
	}
	_, err = withSFTP(s, connectionID, func(c *sftp.Client) (bool, error) {
		return true, c.RemoveAll(root)
	})
	return err
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}
