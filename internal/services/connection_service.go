// Package services 暴露给前端调用的 Wails 服务。
package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/sshx"
	"github.com/sshgo/sshgo-desktop/internal/store"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ConnectionService 提供连接配置的增删改查与连通性检测。
type ConnectionService struct {
	store *store.Store
	ctx   context.Context
}

// NewConnectionService 创建连接服务。
func NewConnectionService(s *store.Store) *ConnectionService {
	return &ConnectionService{store: s}
}

// ServiceStartup 保存应用上下文。
func (s *ConnectionService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	s.ctx = ctx
	return nil
}

func (s *ConnectionService) context() context.Context {
	if s.ctx != nil {
		return s.ctx
	}
	return context.Background()
}

// TestConnectivity 对 host:port 做 TCP 连通性检测。
func (s *ConnectionService) TestConnectivity(host string, port int) model.ConnectivityResult {
	if strings.TrimSpace(host) == "" {
		return model.ConnectivityResult{OK: false, Message: "主机地址不能为空"}
	}
	if port <= 0 || port > 65535 {
		return model.ConnectivityResult{OK: false, Message: "端口必须在 1-65535 之间"}
	}
	return sshx.TestConnectivity(strings.TrimSpace(host), port)
}

// ListConnections 返回已保存的连接列表。
func (s *ConnectionService) ListConnections() ([]model.Connection, error) {
	return s.store.List(s.context())
}

// SaveConnection 新增连接。保存前强制做连通性检测，不通则拒绝创建。
func (s *ConnectionService) SaveConnection(c model.Connection) (int64, error) {
	if err := validate(c); err != nil {
		return 0, err
	}
	result := sshx.TestConnectivity(strings.TrimSpace(c.Host), c.Port)
	if !result.OK {
		return 0, fmt.Errorf("连通性检测未通过，已拒绝创建：%s", result.Message)
	}
	return s.store.Save(s.context(), c)
}

// UpdateConnection 更新连接配置。
func (s *ConnectionService) UpdateConnection(c model.Connection) error {
	if c.ID <= 0 {
		return fmt.Errorf("无效的连接 ID")
	}
	if err := validate(c); err != nil {
		return err
	}
	return s.store.Update(s.context(), c)
}

// DeleteConnection 删除连接。
func (s *ConnectionService) DeleteConnection(id int64) error {
	return s.store.Delete(s.context(), id)
}

func validate(c model.Connection) error {
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("连接名称不能为空")
	}
	if strings.TrimSpace(c.Host) == "" {
		return fmt.Errorf("主机地址不能为空")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("端口必须在 1-65535 之间")
	}
	if strings.TrimSpace(c.Username) == "" {
		return fmt.Errorf("用户名不能为空")
	}
	if c.AuthType != "password" && c.AuthType != "key" {
		return fmt.Errorf("认证方式必须是 password 或 key")
	}
	if c.AuthType == "key" && strings.TrimSpace(c.PrivateKey) == "" && c.ID == 0 {
		return fmt.Errorf("私钥认证需要提供私钥内容")
	}
	return nil
}
