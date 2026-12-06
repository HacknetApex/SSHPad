package services

import (
	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/update"
	"github.com/sshgo/sshgo-desktop/internal/version"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// UpdateService 提供版本信息、更新检查与官网跳转。
type UpdateService struct{}

// NewUpdateService 创建更新服务。
func NewUpdateService() *UpdateService {
	return &UpdateService{}
}

// GetAppInfo 返回应用名称、版本与官网地址。
func (s *UpdateService) GetAppInfo() model.AppInfo {
	return model.AppInfo{
		Name:        version.AppName,
		Version:     version.Version,
		OfficialURL: version.OfficialUpdateURL,
	}
}

// CheckUpdate 执行一次更新检查，网络或解析失败时返回错误由前端按需展示。
func (s *UpdateService) CheckUpdate() (model.UpdateInfo, error) {
	remote, notes, err := update.Check()
	if err != nil {
		return model.UpdateInfo{}, err
	}
	return model.UpdateInfo{
		HasUpdate:      update.IsNewer(remote, version.Version),
		Version:        remote,
		Notes:          notes,
		CurrentVersion: version.Version,
		OfficialURL:    version.OfficialUpdateURL,
	}, nil
}

// OpenOfficialPage 使用系统默认浏览器打开官网更新页。
func (s *UpdateService) OpenOfficialPage() error {
	return application.Get().Browser.OpenURL(version.OfficialUpdateURL)
}
