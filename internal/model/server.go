// Package model 定义 SSHPad 的核心数据结构。
package model

// ServerMetrics 服务器实时监控指标。
type ServerMetrics struct {
	CPUPercent    float64 `json:"cpuPercent"`
	MemUsedKB     uint64  `json:"memUsedKb"`
	MemTotalKB    uint64  `json:"memTotalKb"`
	MemPercent    float64 `json:"memPercent"`
	DiskUsedKB    uint64  `json:"diskUsedKb"`
	DiskTotalKB   uint64  `json:"diskTotalKb"`
	DiskPercent   float64 `json:"diskPercent"`
	Load1         float64 `json:"load1"`
	Load5         float64 `json:"load5"`
	Load15        float64 `json:"load15"`
	UptimeSeconds uint64  `json:"uptimeSeconds"`
	Timestamp     int64   `json:"timestamp"`

	// NetRxBps / NetTxBps 为实时网速（字节/秒），NetRxTotal / NetTxTotal 为累计流量。
	NetRxBps   uint64 `json:"netRxBps"`
	NetTxBps   uint64 `json:"netTxBps"`
	NetRxTotal uint64 `json:"-"`
	NetTxTotal uint64 `json:"-"`

	CPUTotal uint64 `json:"-"`
	CPUIdle  uint64 `json:"-"`
}

// MonitorUpdate 由后端定时采集后通过 Wails 事件推送给前端的单台机器状态。
type MonitorUpdate struct {
	ConnectionID int64         `json:"connectionId"`
	Online       bool          `json:"online"`
	LastOnline   int64         `json:"lastOnline"` // 最近一次在线时间（毫秒时间戳），从未在线为 0
	Error        string        `json:"error"`
	Metrics      ServerMetrics `json:"metrics"`
}

// SystemInfo 服务器系统信息。
type SystemInfo struct {
	Hostname      string  `json:"hostname"`
	OS            string  `json:"os"`
	Kernel        string  `json:"kernel"`
	Arch          string  `json:"arch"`
	UptimeSeconds uint64  `json:"uptimeSeconds"`
	Load1         float64 `json:"load1"`
	Load5         float64 `json:"load5"`
	Load15        float64 `json:"load15"`
}

// ProcessInfo 进程信息。
type ProcessInfo struct {
	PID     int     `json:"pid"`
	PPID    int     `json:"ppid"`
	User    string  `json:"user"`
	CPU     float64 `json:"cpu"`
	Mem     float64 `json:"mem"`
	RSSKB   uint64  `json:"rssKb"`
	Command string  `json:"command"`
}

// ServiceInfo 常见服务状态。
type ServiceInfo struct {
	Name    string `json:"name"`
	Active  string `json:"active"`
	Enabled string `json:"enabled"`
}

// PanelCommand 面板一键安装命令（仅展示，不代执行）。
type PanelCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Command     string `json:"command"`
}
