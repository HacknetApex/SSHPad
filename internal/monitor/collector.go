// Package monitor 通过 SSH 采集服务器指标、进程与服务信息。
package monitor

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/sshx"
	"github.com/sshgo/sshgo-desktop/internal/store"

	"golang.org/x/crypto/ssh"
)

type cpuSample struct {
	total uint64
	idle  uint64
}

type netSample struct {
	rx uint64
	tx uint64
	at time.Time
}

// Collector 维护每个连接复用的 SSH 客户端并解析采集结果。
type Collector struct {
	store   *store.Store
	mu      sync.Mutex
	clients map[int64]*ssh.Client
	prevCPU map[int64]cpuSample
	prevNet map[int64]netSample
}

// New 创建采集器。
func New(s *store.Store) *Collector {
	return &Collector{
		store:   s,
		clients: make(map[int64]*ssh.Client),
		prevCPU: make(map[int64]cpuSample),
		prevNet: make(map[int64]netSample),
	}
}

func (c *Collector) client(connectionID int64) (*ssh.Client, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cl, ok := c.clients[connectionID]; ok {
		return cl, nil
	}
	conn, err := c.store.GetWithSecrets(context.Background(), connectionID)
	if err != nil {
		return nil, fmt.Errorf("读取连接配置失败：%w", err)
	}
	cl, err := sshx.Dial(conn)
	if err != nil {
		return nil, err
	}
	c.clients[connectionID] = cl
	return cl, nil
}

func (c *Collector) dropClient(connectionID int64) {
	c.mu.Lock()
	if cl, ok := c.clients[connectionID]; ok {
		_ = cl.Close()
		delete(c.clients, connectionID)
	}
	c.mu.Unlock()
}

// run 在复用的 SSH 客户端上执行命令，连接失效时自动重连一次。
func (c *Collector) run(connectionID int64, cmd string) (string, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		cl, err := c.client(connectionID)
		if err != nil {
			return "", err
		}
		sess, err := cl.NewSession()
		if err != nil {
			lastErr = err
			c.dropClient(connectionID)
			continue
		}
		out, runErr := sess.CombinedOutput(cmd)
		_ = sess.Close()
		if runErr == nil {
			return string(out), nil
		}
		lastErr = runErr
		c.dropClient(connectionID)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("执行远程命令失败")
	}
	return "", lastErr
}

// CloseAll 关闭所有复用的 SSH 连接。
func (c *Collector) CloseAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, cl := range c.clients {
		_ = cl.Close()
		delete(c.clients, id)
	}
}

const metricsCmd = `printf '###STAT\n'; head -n1 /proc/stat 2>/dev/null; printf '###MEM\n'; cat /proc/meminfo 2>/dev/null; printf '###DISK\n'; df -Pk / 2>/dev/null | tail -n1; printf '###LOAD\n'; cat /proc/loadavg 2>/dev/null; printf '###NET\n'; cat /proc/net/dev 2>/dev/null; printf '###UPTIME\n'; cat /proc/uptime 2>/dev/null`

// GetMetrics 采集一次实时指标。
func (c *Collector) GetMetrics(connectionID int64) (model.ServerMetrics, error) {
	out, err := c.run(connectionID, metricsCmd)
	if err != nil {
		return model.ServerMetrics{}, err
	}
	m := parseMetrics(out)
	m.Timestamp = time.Now().UnixMilli()
	c.applyCPU(connectionID, &m)
	c.applyNet(connectionID, &m)
	return m, nil
}

func (c *Collector) applyNet(connectionID int64, m *model.ServerMetrics) {
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if prev, ok := c.prevNet[connectionID]; ok {
		elapsed := now.Sub(prev.at).Seconds()
		if elapsed > 0 {
			if m.NetRxTotal >= prev.rx {
				m.NetRxBps = uint64(float64(m.NetRxTotal-prev.rx) / elapsed)
			}
			if m.NetTxTotal >= prev.tx {
				m.NetTxBps = uint64(float64(m.NetTxTotal-prev.tx) / elapsed)
			}
		}
	}
	c.prevNet[connectionID] = netSample{rx: m.NetRxTotal, tx: m.NetTxTotal, at: now}
}

func (c *Collector) applyCPU(connectionID int64, m *model.ServerMetrics) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur := cpuSample{total: m.CPUTotal, idle: m.CPUIdle}
	if prev, ok := c.prevCPU[connectionID]; ok && cur.total > prev.total {
		totalDelta := cur.total - prev.total
		idleDelta := cur.idle - prev.idle
		if totalDelta > 0 {
			usage := (1 - float64(idleDelta)/float64(totalDelta)) * 100
			if usage < 0 {
				usage = 0
			}
			if usage > 100 {
				usage = 100
			}
			m.CPUPercent = round2(usage)
		}
	} else if cur.total > 0 {
		// 首次采样使用开机以来的平均值
		m.CPUPercent = round2((1 - float64(cur.idle)/float64(cur.total)) * 100)
	}
	c.prevCPU[connectionID] = cur
}

func parseMetrics(out string) model.ServerMetrics {
	var m model.ServerMetrics
	sections := strings.Split(out, "###")
	for _, raw := range sections {
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if len(lines) < 2 {
			continue
		}
		switch strings.TrimSpace(lines[0]) {
		case "STAT":
			fields := strings.Fields(lines[1])
			if len(fields) >= 5 && fields[0] == "cpu" {
				var total, idle uint64
				for i, f := range fields[1:] {
					v, _ := strconv.ParseUint(f, 10, 64)
					total += v
					if i == 3 || i == 4 { // idle + iowait
						idle += v
					}
				}
				m.CPUTotal = total
				m.CPUIdle = idle
			}
		case "MEM":
			var total, available uint64
			for _, line := range lines[1:] {
				parts := strings.Fields(line)
				if len(parts) < 2 {
					continue
				}
				val, _ := strconv.ParseUint(parts[1], 10, 64)
				switch parts[0] {
				case "MemTotal:":
					total = val
				case "MemAvailable:":
					available = val
				}
			}
			if total > 0 {
				used := uint64(0)
				if available < total {
					used = total - available
				}
				m.MemTotalKB = total
				m.MemUsedKB = used
				m.MemPercent = round2(float64(used) / float64(total) * 100)
			}
		case "DISK":
			fields := strings.Fields(lines[1])
			if len(fields) >= 4 {
				total, _ := strconv.ParseUint(fields[1], 10, 64)
				used, _ := strconv.ParseUint(fields[2], 10, 64)
				if total > 0 {
					m.DiskTotalKB = total
					m.DiskUsedKB = used
					m.DiskPercent = round2(float64(used) / float64(total) * 100)
				}
			}
		case "NET":
			// /proc/net/dev 每行：iface: rx_bytes ... tx_bytes ...
			for _, line := range lines[1:] {
				fields := strings.Fields(line)
				if len(fields) < 10 || !strings.Contains(fields[0], ":") {
					continue
				}
				iface := strings.TrimSuffix(fields[0], ":")
				if iface == "lo" {
					continue
				}
				rx, _ := strconv.ParseUint(fields[1], 10, 64)
				tx, _ := strconv.ParseUint(fields[9], 10, 64)
				m.NetRxTotal += rx
				m.NetTxTotal += tx
			}
		case "LOAD":
			fields := strings.Fields(lines[1])
			if len(fields) >= 3 {
				m.Load1, _ = strconv.ParseFloat(fields[0], 64)
				m.Load5, _ = strconv.ParseFloat(fields[1], 64)
				m.Load15, _ = strconv.ParseFloat(fields[2], 64)
			}
		case "UPTIME":
			fields := strings.Fields(lines[1])
			if len(fields) >= 1 {
				sec, _ := strconv.ParseFloat(fields[0], 64)
				m.UptimeSeconds = uint64(sec)
			}
		}
	}
	return m
}

const systemInfoCmd = `printf '###HOST\n'; hostname 2>/dev/null; printf '###OS\n'; grep -m1 '^PRETTY_NAME=' /etc/os-release 2>/dev/null; printf '###KERNEL\n'; uname -r 2>/dev/null; printf '###ARCH\n'; uname -m 2>/dev/null; printf '###UPTIME\n'; cut -d. -f1 /proc/uptime 2>/dev/null; printf '###LOAD\n'; cat /proc/loadavg 2>/dev/null`

// GetSystemInfo 采集静态系统信息。
func (c *Collector) GetSystemInfo(connectionID int64) (model.SystemInfo, error) {
	out, err := c.run(connectionID, systemInfoCmd)
	if err != nil {
		return model.SystemInfo{}, err
	}
	var info model.SystemInfo
	for _, raw := range strings.Split(out, "###") {
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if len(lines) < 2 {
			continue
		}
		value := strings.TrimSpace(lines[1])
		switch strings.TrimSpace(lines[0]) {
		case "HOST":
			info.Hostname = value
		case "OS":
			info.OS = strings.Trim(strings.TrimPrefix(value, "PRETTY_NAME="), `"`)
		case "KERNEL":
			info.Kernel = value
		case "ARCH":
			info.Arch = value
		case "UPTIME":
			sec, _ := strconv.ParseUint(value, 10, 64)
			info.UptimeSeconds = sec
		case "LOAD":
			fields := strings.Fields(value)
			if len(fields) >= 3 {
				info.Load1, _ = strconv.ParseFloat(fields[0], 64)
				info.Load5, _ = strconv.ParseFloat(fields[1], 64)
				info.Load15, _ = strconv.ParseFloat(fields[2], 64)
			}
		}
	}
	return info, nil
}

// ListProcesses 获取按 CPU 排序的进程列表。
func (c *Collector) ListProcesses(connectionID int64) ([]model.ProcessInfo, error) {
	out, err := c.run(connectionID, `ps -eo pid=,ppid=,user=,pcpu=,pmem=,rss=,comm= --sort=-pcpu 2>/dev/null | head -n 60`)
	if err != nil {
		return nil, err
	}
	list := make([]model.ProcessInfo, 0)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		pid, _ := strconv.Atoi(fields[0])
		ppid, _ := strconv.Atoi(fields[1])
		cpu, _ := strconv.ParseFloat(fields[3], 64)
		mem, _ := strconv.ParseFloat(fields[4], 64)
		rss, _ := strconv.ParseUint(fields[5], 10, 64)
		list = append(list, model.ProcessInfo{
			PID:     pid,
			PPID:    ppid,
			User:    fields[2],
			CPU:     cpu,
			Mem:     mem,
			RSSKB:   rss,
			Command: strings.Join(fields[6:], " "),
		})
	}
	return list, nil
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// KillProcess 结束指定进程。
func (c *Collector) KillProcess(connectionID int64, pid int) (string, error) {
	if pid <= 1 {
		return "", fmt.Errorf("非法进程 PID")
	}
	out, err := c.run(connectionID, fmt.Sprintf("kill -9 %d 2>&1; echo EXIT:$?", pid))
	if err != nil {
		return "", err
	}
	if strings.Contains(out, "EXIT:0") {
		return "进程已结束", nil
	}
	return "", fmt.Errorf("结束进程失败：%s", strings.TrimSpace(out))
}

var commonServices = []string{"nginx", "mysql", "mysqld", "mariadb", "docker", "sshd", "ssh", "redis", "redis-server", "postgresql", "php-fpm"}

// ListServices 查询常见服务状态。
func (c *Collector) ListServices(connectionID int64) ([]model.ServiceInfo, error) {
	var b strings.Builder
	b.WriteString("for s in ")
	b.WriteString(strings.Join(commonServices, " "))
	b.WriteString(`; do a=$(systemctl is-active "$s" 2>/dev/null); e=$(systemctl is-enabled "$s" 2>/dev/null); echo "$s|$a|$e"; done`)
	out, err := c.run(connectionID, b.String())
	if err != nil {
		return nil, err
	}
	list := make([]model.ServiceInfo, 0)
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) != 3 {
			continue
		}
		name, active, enabled := parts[0], parts[1], parts[2]
		if enabled == "not-found" || enabled == "" {
			continue
		}
		list = append(list, model.ServiceInfo{Name: name, Active: active, Enabled: enabled})
	}
	return list, nil
}

// ControlService 启动 / 停止 / 重启服务。
func (c *Collector) ControlService(connectionID int64, name, action string) (string, error) {
	if !safeName.MatchString(name) {
		return "", fmt.Errorf("非法服务名")
	}
	switch action {
	case "start", "stop", "restart":
	default:
		return "", fmt.Errorf("不支持的操作：%s", action)
	}
	out, err := c.run(connectionID, fmt.Sprintf("systemctl %s %s 2>&1; echo EXIT:$?", action, name))
	if err != nil {
		return "", err
	}
	if strings.Contains(out, "EXIT:0") {
		return "操作成功", nil
	}
	return "", fmt.Errorf("操作失败：%s", strings.TrimSpace(strings.ReplaceAll(out, "EXIT:", "退出码 ")))
}

// PanelCommands 返回常见面板的一键安装命令（仅展示）。
func PanelCommands() []model.PanelCommand {
	return []model.PanelCommand{
		{
			Name:        "宝塔面板",
			Description: "Linux 服务器运维面板，支持网站/FTP/数据库/监控",
			Command:     "wget -O install.sh https://download.bt.cn/install/install_lts.sh && bash install.sh ed8484bec",
		},
		{
			Name:        "1Panel",
			Description: "现代化开源 Linux 运维管理面板",
			Command:     "curl -sSL https://resource.fit2cloud.com/1panel/package/quick_start.sh -o quick_start.sh && bash quick_start.sh",
		},
		{
			Name:        "aaPanel",
			Description: "宝塔国际版面板（英文界面）",
			Command:     "wget -O install.sh http://www.aapanel.com/script/install_6.0_en.sh && bash install.sh aapanel",
		},
	}
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}
