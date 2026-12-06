package services

import (
	"context"

	"github.com/sshgo/sshgo-desktop/internal/store"
	"github.com/sshgo/sshgo-desktop/internal/terminal"
)

// TerminalService 提供交互式终端会话控制。
type TerminalService struct {
	store *store.Store
	mgr   *terminal.Manager
}

// NewTerminalService 创建终端服务。
func NewTerminalService(s *store.Store, mgr *terminal.Manager) *TerminalService {
	return &TerminalService{store: s, mgr: mgr}
}

// Connect 依据已保存的连接配置开启一个终端会话，返回会话 ID。
func (s *TerminalService) Connect(connectionID int64, cols int, rows int) (string, error) {
	c, err := s.store.GetWithSecrets(context.Background(), connectionID)
	if err != nil {
		return "", err
	}
	return s.mgr.Start(c, cols, rows)
}

// Write 向终端写入输入数据。
func (s *TerminalService) Write(sessionID string, data string) error {
	return s.mgr.Write(sessionID, data)
}

// Resize 调整终端尺寸。
func (s *TerminalService) Resize(sessionID string, cols int, rows int) error {
	return s.mgr.Resize(sessionID, cols, rows)
}

// Disconnect 关闭终端会话。
func (s *TerminalService) Disconnect(sessionID string) error {
	return s.mgr.Close(sessionID)
}
