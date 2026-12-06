// Package terminal 管理多个 SSH 终端会话，并通过事件把输出推送到前端。
package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"sync"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/sshx"

	"golang.org/x/crypto/ssh"
)

type session struct {
	id      string
	client  *ssh.Client
	shell   *ssh.Session
	stdin   io.WriteCloser
	onClose func()
}

// Manager 维护所有活动终端会话。
type Manager struct {
	mu       sync.RWMutex
	sessions map[string]*session
	emit     func(name string, data ...any) bool
}

// NewManager 创建终端管理器，emit 用于向窗口推送事件。
func NewManager(emit func(name string, data ...any) bool) *Manager {
	return &Manager{
		sessions: make(map[string]*session),
		emit:     emit,
	}
}

type emitWriter struct {
	sessionID string
	emit      func(name string, data ...any) bool
}

func (w *emitWriter) Write(p []byte) (int, error) {
	if len(p) > 0 {
		w.emit("terminal:data", model.TerminalData{SessionID: w.sessionID, Data: string(p)})
	}
	return len(p), nil
}

func newID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", len(buf))
	}
	return hex.EncodeToString(buf)
}

// Start 建立 SSH 连接并打开交互式 Shell，返回会话 ID。
func (m *Manager) Start(c model.Connection, cols, rows int) (string, error) {
	conn, err := sshx.Dial(c)
	if err != nil {
		return "", err
	}

	shell, err := conn.NewSession()
	if err != nil {
		_ = conn.Close()
		return "", fmt.Errorf("创建 SSH 会话失败：%w", err)
	}

	stdin, err := shell.StdinPipe()
	if err != nil {
		_ = shell.Close()
		_ = conn.Close()
		return "", err
	}

	id := newID()
	writer := &emitWriter{sessionID: id, emit: m.emit}
	shell.Stdout = writer
	shell.Stderr = writer

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if cols <= 0 {
		cols = 120
	}
	if rows <= 0 {
		rows = 32
	}
	if err := shell.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = shell.Close()
		_ = conn.Close()
		return "", fmt.Errorf("申请伪终端失败：%w", err)
	}
	if err := shell.Shell(); err != nil {
		_ = shell.Close()
		_ = conn.Close()
		return "", fmt.Errorf("启动 Shell 失败：%w", err)
	}

	s := &session{id: id, client: conn, shell: shell, stdin: stdin}
	m.mu.Lock()
	m.sessions[id] = s
	m.mu.Unlock()

	go func() {
		waitErr := shell.Wait()
		msg := ""
		if waitErr != nil {
			msg = waitErr.Error()
		}
		m.mu.Lock()
		delete(m.sessions, id)
		m.mu.Unlock()
		_ = conn.Close()
		m.emit("terminal:exit", model.TerminalExit{SessionID: id, Message: msg})
	}()

	return id, nil
}

// Write 向指定会话写入用户输入。
func (m *Manager) Write(id, data string) error {
	s := m.get(id)
	if s == nil {
		return fmt.Errorf("会话不存在")
	}
	_, err := s.stdin.Write([]byte(data))
	return err
}

// Resize 调整伪终端尺寸。
func (m *Manager) Resize(id string, cols, rows int) error {
	s := m.get(id)
	if s == nil {
		return fmt.Errorf("会话不存在")
	}
	return s.shell.WindowChange(rows, cols)
}

// Close 主动关闭会话。
func (m *Manager) Close(id string) error {
	s := m.get(id)
	if s == nil {
		return nil
	}
	_ = s.shell.Close()
	_ = s.client.Close()
	m.mu.Lock()
	delete(m.sessions, id)
	m.mu.Unlock()
	return nil
}

// CloseAll 关闭所有会话。
func (m *Manager) CloseAll() {
	m.mu.Lock()
	sessions := make([]*session, 0, len(m.sessions))
	for _, s := range m.sessions {
		sessions = append(sessions, s)
	}
	m.sessions = make(map[string]*session)
	m.mu.Unlock()

	for _, s := range sessions {
		_ = s.shell.Close()
		_ = s.client.Close()
	}
}

func (m *Manager) get(id string) *session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sessions[id]
}
