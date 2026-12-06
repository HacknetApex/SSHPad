package services

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"
)

// SessionService 负责打开服务器桌面之前的真实连接与初始化探测。
// 所有结果均来自远端真实命令输出，供前端逐步展示加载日志。
type SessionService struct {
	pool *remote.Pool
}

// NewSessionService 创建会话服务。
func NewSessionService(pool *remote.Pool) *SessionService {
	return &SessionService{pool: pool}
}

// Connect 建立真实 SSH 会话并返回握手耗时与远端账号信息。
func (s *SessionService) Connect(connectionID int64) (model.SessionConnectResult, error) {
	start := time.Now()
	out, code, err := s.pool.Run(connectionID, `printf 'U:'; whoami 2>/dev/null; printf '\nH:'; hostname 2>/dev/null`)
	if err != nil {
		return model.SessionConnectResult{}, err
	}
	if code != 0 {
		return model.SessionConnectResult{}, fmt.Errorf("SSH 命令执行失败，退出码 %d", code)
	}
	result := model.SessionConnectResult{LatencyMS: time.Since(start).Milliseconds()}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "U:"):
			result.User = strings.TrimPrefix(line, "U:")
		case strings.HasPrefix(line, "H:"):
			result.Host = strings.TrimPrefix(line, "H:")
		}
	}
	return result, nil
}

// ListeningPorts 读取远端监听端口（优先 ss，回退 netstat）。
func (s *SessionService) ListeningPorts(connectionID int64) ([]model.PortInfo, error) {
	script := `if command -v ss >/dev/null 2>&1; then ss -tulnH 2>/dev/null; elif command -v netstat >/dev/null 2>&1; then netstat -tulnp 2>/dev/null; fi`
	out, _, err := s.pool.Run(connectionID, script)
	if err != nil {
		return nil, err
	}
	return parsePorts(out), nil
}

var portProcessPattern = regexp.MustCompile(`\(\("([^"]+)"`)

func parsePorts(out string) []model.PortInfo {
	list := make([]model.PortInfo, 0)
	seen := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 4 {
			continue
		}
		proto := strings.ToLower(fields[0])
		if !strings.HasPrefix(proto, "tcp") && !strings.HasPrefix(proto, "udp") {
			continue
		}
		if len(proto) > 3 {
			proto = proto[:3]
		}
		// ss 输出本地地址在第 5 列，netstat 在第 4 列。
		local := fields[3]
		if !isNumeric(fields[1]) && len(fields) >= 5 {
			local = fields[4]
		}
		idx := strings.LastIndex(local, ":")
		if idx < 0 {
			continue
		}
		addr := strings.Trim(local[:idx], "[]")
		port, err := strconv.Atoi(local[idx+1:])
		if err != nil || port <= 0 {
			continue
		}
		key := proto + ":" + strconv.Itoa(port)
		if seen[key] {
			continue
		}
		seen[key] = true
		process := ""
		if m := portProcessPattern.FindStringSubmatch(line); len(m) == 2 {
			process = m[1]
		} else if len(fields) >= 7 && strings.Contains(fields[6], "/") {
			process = fields[6][strings.Index(fields[6], "/")+1:]
		} else if len(fields) >= 7 && fields[6] != "-" {
			process = fields[6]
		}
		list = append(list, model.PortInfo{
			Protocol: proto,
			Address:  addr,
			Port:     port,
			Process:  process,
		})
		if len(list) >= 30 {
			break
		}
	}
	return list
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ProxyStatus 检查远端 shell 环境中的代理变量。
func (s *SessionService) ProxyStatus(connectionID int64) (model.ProxyStatus, error) {
	out, _, err := s.pool.Run(connectionID, `env | grep -iE '^(http_proxy|https_proxy|all_proxy|no_proxy)=' | tr '\n' ' '`)
	if err != nil {
		return model.ProxyStatus{}, err
	}
	detail := strings.TrimSpace(out)
	if detail == "" {
		return model.ProxyStatus{Enabled: false, Detail: "未配置代理"}, nil
	}
	return model.ProxyStatus{Enabled: true, Detail: detail}, nil
}
