package services

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/update"
	"github.com/sshgo/sshgo-desktop/internal/version"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows/registry"
)

// UpdateService 提供版本信息、更新检查、更新包下载与自动安装。
type UpdateService struct {
	emit func(name string, data ...any) bool
}

// NewUpdateService 创建更新服务。
func NewUpdateService(emit func(name string, data ...any) bool) *UpdateService {
	return &UpdateService{emit: emit}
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

// DownloadUpdate 下载最新安装包并返回本地路径，下载过程通过事件推送进度。
func (s *UpdateService) DownloadUpdate() (string, error) {
	path, err := update.Download(func(downloaded, total int64) {
		percent := -1
		if total > 0 {
			percent = int(downloaded * 100 / total)
		}
		s.emit("update:progress", model.UpdateProgress{
			Percent:    percent,
			Downloaded: downloaded,
			Total:      total,
		})
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

// InstallUpdate 在后台启动安装包完成覆盖升级，安装到原路径后重新启动 SSHPad。
// NSIS 安装包会在原安装目录上直接覆盖旧文件，等同于卸载旧版本后安装新版本，
// 同时保留原有安装路径与本地数据。
func (s *UpdateService) InstallUpdate(installerPath string) error {
	if _, err := os.Stat(installerPath); err != nil {
		return fmt.Errorf("更新包不存在：%w", err)
	}

	exePath := installedExePath()
	dir := ""
	if exePath != "" {
		dir = filepath.Dir(exePath)
	}

	cmd := exec.Command("powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-Command", updateScript(installerPath, dir, exePath))
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动安装程序失败：%w", err)
	}

	// 给安装脚本留出启动时间，随后退出当前进程以释放被占用的文件。
	go func() {
		time.Sleep(800 * time.Millisecond)
		application.Get().Quit()
	}()
	return nil
}

// installedExePath 从卸载注册表项读取当前安装的 exe 路径。
func installedExePath() string {
	const key = `Software\Microsoft\Windows\CurrentVersion\Uninstall\SSHPadSSHPad`
	for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
		k, err := registry.OpenKey(root, key, registry.QUERY_VALUE|registry.WOW64_64KEY)
		if err != nil {
			continue
		}
		icon, _, err := k.GetStringValue("DisplayIcon")
		_ = k.Close()
		if err != nil {
			continue
		}
		if idx := strings.Index(icon, ","); idx > 0 {
			icon = icon[:idx]
		}
		icon = strings.Trim(strings.TrimSpace(icon), `"`)
		if _, err := os.Stat(icon); err == nil {
			return icon
		}
	}
	return ""
}

// updateScript 生成 PowerShell 更新指令：等待当前进程退出后静默覆盖安装，并重新启动 SSHPad。
func updateScript(installerPath, dir, exePath string) string {
	quote := func(p string) string {
		return strings.ReplaceAll(p, "'", "''")
	}
	var b strings.Builder
	b.WriteString("Start-Sleep -Seconds 2; ")
	if dir == "" {
		// 未检测到已安装版本时直接运行安装程序界面。
		b.WriteString(fmt.Sprintf("Start-Process -FilePath '%s'", quote(installerPath)))
		return b.String()
	}
	// 使用原始命令行参数传递 /D=，确保 NSIS 收到不带引号、位于最后的安装路径。
	b.WriteString(fmt.Sprintf(
		"$psi = New-Object System.Diagnostics.ProcessStartInfo; $psi.FileName = '%s'; $psi.Arguments = '/S /D=%s'; $psi.UseShellExecute = $true; ",
		quote(installerPath), quote(dir),
	))
	b.WriteString("$p = [System.Diagnostics.Process]::Start($psi); if ($p) { $p.WaitForExit() }; ")
	if exePath != "" {
		b.WriteString(fmt.Sprintf("Start-Process -FilePath '%s'", quote(exePath)))
	}
	return b.String()
}
