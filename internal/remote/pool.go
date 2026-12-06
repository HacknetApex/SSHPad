// Package remote 维护可复用的 SSH 客户端池，供文件管理与快捷命令使用。
package remote

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/sshgo/sshgo-desktop/internal/sshx"
	"github.com/sshgo/sshgo-desktop/internal/store"

	"golang.org/x/crypto/ssh"
)

// Pool 按连接 ID 复用 SSH 客户端。
type Pool struct {
	store   *store.Store
	mu      sync.Mutex
	clients map[int64]*ssh.Client
}

// New 创建连接池。
func New(s *store.Store) *Pool {
	return &Pool{store: s, clients: make(map[int64]*ssh.Client)}
}

func (p *Pool) get(connectionID int64) (*ssh.Client, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cl, ok := p.clients[connectionID]; ok {
		return cl, nil
	}
	conn, err := p.store.GetWithSecrets(context.Background(), connectionID)
	if err != nil {
		return nil, fmt.Errorf("读取连接配置失败：%w", err)
	}
	cl, err := sshx.Dial(conn)
	if err != nil {
		return nil, err
	}
	p.clients[connectionID] = cl
	return cl, nil
}

// Client 返回可用的 SSH 客户端。
func (p *Pool) Client(connectionID int64) (*ssh.Client, error) {
	return p.get(connectionID)
}

// Drop 关闭并移除指定连接的客户端。
func (p *Pool) Drop(connectionID int64) {
	p.mu.Lock()
	if cl, ok := p.clients[connectionID]; ok {
		_ = cl.Close()
		delete(p.clients, connectionID)
	}
	p.mu.Unlock()
}

// Run 执行远程命令，返回输出与退出码（非 0 退出码不视为错误）。
func (p *Pool) Run(connectionID int64, command string) (string, int, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		cl, err := p.get(connectionID)
		if err != nil {
			return "", -1, err
		}
		sess, err := cl.NewSession()
		if err != nil {
			lastErr = err
			p.Drop(connectionID)
			continue
		}
		out, runErr := sess.CombinedOutput(command)
		_ = sess.Close()
		if runErr == nil {
			return string(out), 0, nil
		}
		if exitErr, ok := runErr.(*ssh.ExitError); ok {
			return string(out), exitErr.ExitStatus(), nil
		}
		lastErr = runErr
		p.Drop(connectionID)
	}
	return "", -1, lastErr
}

// Stream 打开持续输出会话（日志、拉取进度），返回读取器与停止函数。
func (p *Pool) Stream(connectionID int64, command string) (io.ReadCloser, func(), error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		cl, err := p.get(connectionID)
		if err != nil {
			return nil, nil, err
		}
		sess, err := cl.NewSession()
		if err != nil {
			lastErr = err
			p.Drop(connectionID)
			continue
		}
		pr, pw := io.Pipe()
		sess.Stdout = pw
		sess.Stderr = pw
		if err := sess.Start(command); err != nil {
			_ = sess.Close()
			_ = pw.Close()
			_ = pr.Close()
			lastErr = err
			p.Drop(connectionID)
			continue
		}
		var once sync.Once
		stop := func() {
			once.Do(func() {
				_ = sess.Signal(ssh.SIGTERM)
				_ = sess.Close()
				_ = pw.Close()
			})
		}
		go func() {
			_ = sess.Wait()
			_ = pw.Close()
		}()
		return pr, stop, nil
	}
	return nil, nil, lastErr
}

// CloseAll 关闭所有客户端。
func (p *Pool) CloseAll() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for id, cl := range p.clients {
		_ = cl.Close()
		delete(p.clients, id)
	}
}
