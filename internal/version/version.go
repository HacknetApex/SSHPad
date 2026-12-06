// Package version 集中维护 sshGO 的版本号与更新相关常量。
// 版本号格式为 YY.M.D（年.月.日），例如 26.12.6 表示 2026 年 12 月 6 日。
package version

const (
	// Version 当前应用版本号，格式 YY.M.D。
	Version = "26.12.6"

	// AppName 产品名称。
	AppName = "sshGO"

	// UpdateCheckURL 版本更新检查接口。
	UpdateCheckURL = "https://apicheckupdate.ctxcode.cn/sshGO"

	// UpdateDownloadURL 最新安装包下载地址。
	UpdateDownloadURL = "https://apicheckupdate.ctxcode.cn/sshGO/exedownload/"

	// OfficialUpdateURL 官网更新页地址。
	OfficialUpdateURL = "https://sshgo.ctxcode.cn"
)

// UserAgent 更新检查请求使用的 User-Agent。
func UserAgent() string {
	return AppName + "/" + Version
}
