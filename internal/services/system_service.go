package services

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"
)

// SystemService 提供服务器设置中心的系统日志、DNS 与时区管理能力。
type SystemService struct {
	pool  *remote.Pool
	files *FileService
}

// NewSystemService 创建系统设置服务。
func NewSystemService(pool *remote.Pool, files *FileService) *SystemService {
	return &SystemService{pool: pool, files: files}
}

func (s *SystemService) runPrivileged(connectionID int64, priv model.PrivilegeInfo, command string) (string, int, error) {
	if priv.IsRoot {
		return s.pool.Run(connectionID, command)
	}
	if priv.CanSudo {
		return s.pool.Run(connectionID, "sudo -n sh -c "+shellQuote(command))
	}
	return "", -1, fmt.Errorf("当前账号没有 Root 权限")
}

// GetLogs 读取最近系统日志。
func (s *SystemService) GetLogs(connectionID int64, lines int) ([]string, error) {
	if lines <= 0 || lines > 500 {
		lines = 200
	}
	script := fmt.Sprintf(
		`journalctl -n %d --no-pager 2>/dev/null || tail -n %d /var/log/syslog 2>/dev/null || tail -n %d /var/log/messages 2>/dev/null`,
		lines, lines, lines,
	)
	out, _, err := s.pool.Run(connectionID, script)
	if err != nil {
		return nil, err
	}
	list := make([]string, 0)
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) != "" {
			list = append(list, line)
		}
	}
	return list, nil
}

// GetDNS 读取 /etc/resolv.conf 中的 DNS 服务器。
func (s *SystemService) GetDNS(connectionID int64) ([]string, error) {
	out, _, err := s.pool.Run(connectionID, `cat /etc/resolv.conf 2>/dev/null`)
	if err != nil {
		return nil, err
	}
	servers := make([]string, 0)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "nameserver" {
			servers = append(servers, fields[1])
		}
	}
	return servers, nil
}

var dnsPattern = regexp.MustCompile(`^[0-9a-fA-F:.]+$`)

// SetDNS 覆盖写入 /etc/resolv.conf，并保留一份备份。
func (s *SystemService) SetDNS(connectionID int64, servers []string) (string, error) {
	clean := make([]string, 0, len(servers))
	for _, server := range servers {
		server = strings.TrimSpace(server)
		if server == "" {
			continue
		}
		if net.ParseIP(server) == nil || !dnsPattern.MatchString(server) {
			return "", fmt.Errorf("无效的 DNS 地址：%s", server)
		}
		clean = append(clean, server)
	}
	if len(clean) == 0 {
		return "", fmt.Errorf("请至少填写一个有效的 DNS 地址")
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return "", fmt.Errorf("当前账号 %s 没有 Root 权限，无法修改 DNS", priv.User)
	}

	var content strings.Builder
	content.WriteString("# Managed by SSHPad\n")
	for _, server := range clean {
		content.WriteString("nameserver " + server + "\n")
	}

	tmp := fmt.Sprintf("/tmp/sshgo-resolv-%d.conf", time.Now().UnixNano())
	if err := s.files.WriteFileText(connectionID, tmp, content.String()); err != nil {
		return "", fmt.Errorf("写入临时文件失败：%w", err)
	}
	cmd := fmt.Sprintf("cp -a /etc/resolv.conf /etc/resolv.conf.sshgo.bak 2>/dev/null; install -m 644 %s /etc/resolv.conf && rm -f %s",
		shellQuote(tmp), shellQuote(tmp))
	out, code, err := s.runPrivileged(connectionID, priv, cmd)
	if err != nil || code != 0 {
		return out, fmt.Errorf("写入 DNS 失败：%s", strings.TrimSpace(out))
	}
	return strings.Join(clean, "、"), nil
}

// GetTimezone 读取远端系统时区。
func (s *SystemService) GetTimezone(connectionID int64) (string, error) {
	out, _, err := s.pool.Run(connectionID,
		`timedatectl show -p Timezone --value 2>/dev/null || cat /etc/timezone 2>/dev/null || date +%Z`)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

var timezonePattern = regexp.MustCompile(`^[A-Za-z0-9_+\-/]+$`)

// SetTimezone 设置远端系统时区。
func (s *SystemService) SetTimezone(connectionID int64, timezone string) (string, error) {
	timezone = strings.TrimSpace(timezone)
	if !timezonePattern.MatchString(timezone) {
		return "", fmt.Errorf("时区格式不正确，例如 Asia/Shanghai")
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return "", fmt.Errorf("当前账号 %s 没有 Root 权限，无法修改时区", priv.User)
	}
	cmd := fmt.Sprintf(
		`timedatectl set-timezone %s 2>&1 || (ln -sf /usr/share/zoneinfo/%s /etc/localtime && echo %s > /etc/timezone)`,
		shellQuote(timezone), shellQuote(timezone), shellQuote(timezone),
	)
	out, code, err := s.runPrivileged(connectionID, priv, cmd)
	if err != nil || code != 0 {
		return out, fmt.Errorf("设置时区失败：%s", strings.TrimSpace(out))
	}
	return "时区已设置为 " + timezone, nil
}
