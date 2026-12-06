package services

import (
	"fmt"
	"strings"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"
)

// UtilsService 提供实用工具中的只读检查与缓存清理能力。
type UtilsService struct {
	pool *remote.Pool
}

// NewUtilsService 创建实用工具服务。
func NewUtilsService(pool *remote.Pool) *UtilsService {
	return &UtilsService{pool: pool}
}

var toolCommands = map[string]string{
	"disk":     `df -h 2>/dev/null`,
	"memory":   `free -h 2>/dev/null || cat /proc/meminfo 2>/dev/null | head -n 12`,
	"topdirs":  `du -sh /var/* /opt/* /home/* 2>/dev/null | sort -rh | head -n 15`,
	"date":     `date; timedatectl 2>/dev/null | head -n 8`,
	"updates":  `(apt list --upgradable 2>/dev/null | head -n 40) || (yum check-update 2>/dev/null | head -n 40)`,
	"network":  `ip -brief addr 2>/dev/null || ifconfig 2>/dev/null | head -n 40`,
	"processes": `ps -eo pid,user,pcpu,pmem,comm --sort=-pcpu 2>/dev/null | head -n 15`,
}

// RunTool 执行白名单中的实用工具命令。
func (s *UtilsService) RunTool(connectionID int64, tool string) (model.CommandResult, error) {
	if tool == "cleancache" {
		priv := detectPrivilege(s.pool, connectionID)
		if !priv.CanManage {
			return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 或免密 sudo 权限，无法清理缓存", priv.User)
		}
		out, code, err := runPrivilegedCmd(s.pool, connectionID, priv,
			`apt-get clean 2>/dev/null || yum clean all 2>/dev/null || apk cache clean 2>/dev/null; echo done`)
		if err != nil {
			return model.CommandResult{Output: out, ExitCode: code}, err
		}
		return model.CommandResult{Output: strings.TrimSpace(out), ExitCode: code}, nil
	}

	command, ok := toolCommands[tool]
	if !ok {
		return model.CommandResult{}, fmt.Errorf("未知工具：%s", tool)
	}
	out, code, err := s.pool.Run(connectionID, command)
	if err != nil {
		return model.CommandResult{}, err
	}
	return model.CommandResult{Output: strings.TrimSpace(out), ExitCode: code}, nil
}
