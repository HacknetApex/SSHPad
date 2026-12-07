// Package model 定义 SSHPad 的核心数据结构。
package model

// UpdateInfo 版本更新检查结果。
type UpdateInfo struct {
	HasUpdate      bool   `json:"hasUpdate"`
	Version        string `json:"version"`
	Notes          string `json:"notes"`
	CurrentVersion string `json:"currentVersion"`
	OfficialURL    string `json:"officialUrl"`
}

// UpdateProgress 更新包下载进度。
type UpdateProgress struct {
	Percent    int   `json:"percent"`
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
}

// AppInfo 应用基础信息。
type AppInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	OfficialURL string `json:"officialUrl"`
}
