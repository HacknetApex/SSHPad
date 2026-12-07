// Package model 定义 SSHPad 的核心数据结构。
package model

// Connection 表示一个保存的 SSH 连接配置。
type Connection struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	AuthType string `json:"authType"` // password | key
	// Password / PrivateKey / Passphrase 仅在保存时由前端提交，
	// 列表查询时不会返回明文，避免凭据泄露到界面层。
	Password   string `json:"password"`
	PrivateKey string `json:"privateKey"`
	Passphrase string `json:"passphrase"`
	CreatedAt  string `json:"createdAt"`
}

// ConnectivityResult 连通性检测结果。
type ConnectivityResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}
