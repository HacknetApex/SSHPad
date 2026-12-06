// Package model 定义 sshGO 的核心数据结构。
package model

// UpdateInfo 版本更新检查结果。
type UpdateInfo struct {
	HasUpdate      bool   `json:"hasUpdate"`
	Version        string `json:"version"`
	Notes          string `json:"notes"`
	CurrentVersion string `json:"currentVersion"`
	OfficialURL    string `json:"officialUrl"`
}

// AppInfo 应用基础信息。
type AppInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	OfficialURL string `json:"officialUrl"`
}
