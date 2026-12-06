package services

import (
	"fmt"
	"strings"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/quickcmds"
	"github.com/sshgo/sshgo-desktop/internal/remote"
)

// CommandService 提供预置运维快捷命令的查询与执行。
type CommandService struct {
	pool *remote.Pool
}

// NewCommandService 创建快捷命令服务。
func NewCommandService(pool *remote.Pool) *CommandService {
	return &CommandService{pool: pool}
}

// ListQuickCommands 返回预置快捷命令列表。
func (s *CommandService) ListQuickCommands() []model.QuickCommand {
	return quickcmds.List()
}

// Execute 在远端执行任意命令，供批量执行与命令中心使用。
func (s *CommandService) Execute(connectionID int64, command string) (model.CommandResult, error) {
	if strings.TrimSpace(command) == "" {
		return model.CommandResult{}, fmt.Errorf("命令不能为空")
	}
	out, code, err := s.pool.Run(connectionID, command)
	if err != nil {
		return model.CommandResult{}, err
	}
	return model.CommandResult{Output: strings.TrimSpace(out), ExitCode: code}, nil
}

// RunQuickCommand 执行指定快捷命令并返回输出与退出码。
func (s *CommandService) RunQuickCommand(connectionID int64, commandID string) (model.CommandResult, error) {
	cmd, ok := quickcmds.Get(commandID)
	if !ok {
		return model.CommandResult{}, fmt.Errorf("未知的快捷命令")
	}
	out, code, err := s.pool.Run(connectionID, cmd.Command)
	if err != nil {
		return model.CommandResult{}, err
	}
	return model.CommandResult{Output: strings.TrimSpace(out), ExitCode: code}, nil
}
