package model

// SessionConnectResult 真实 SSH 会话建立结果。
type SessionConnectResult struct {
	LatencyMS int64  `json:"latencyMs"`
	User      string `json:"user"`
	Host      string `json:"host"`
}

// PortInfo 远端监听端口信息。
type PortInfo struct {
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Process  string `json:"process"`
}

// ProxyStatus 远端代理环境变量状态。
type ProxyStatus struct {
	Enabled bool   `json:"enabled"`
	Detail  string `json:"detail"`
}
