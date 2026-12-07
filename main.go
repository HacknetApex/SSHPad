package main

import (
	"embed"
	"log"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/monitor"
	"github.com/sshgo/sshgo-desktop/internal/remote"
	"github.com/sshgo/sshgo-desktop/internal/services"
	"github.com/sshgo/sshgo-desktop/internal/store"
	"github.com/sshgo/sshgo-desktop/internal/terminal"
	"github.com/sshgo/sshgo-desktop/internal/update"
	"github.com/sshgo/sshgo-desktop/internal/version"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 前端静态资源通过 go:embed 嵌入二进制，运行时无需外部文件。
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 注册终端相关自定义事件，便于生成强类型的前端绑定。
	application.RegisterEvent[model.TerminalData]("terminal:data")
	application.RegisterEvent[model.TerminalExit]("terminal:exit")
	application.RegisterEvent[model.UpdateInfo]("update:available")
	application.RegisterEvent[model.MonitorUpdate]("monitor:metrics")
	application.RegisterEvent[model.StreamEvent]("docker:stream")
	application.RegisterEvent[model.UpdateProgress]("update:progress")

	db, err := store.New()
	if err != nil {
		log.Fatalf("初始化本地数据库失败: %v", err)
	}

	var app *application.App
	emit := func(name string, data ...any) bool {
		if app == nil {
			return false
		}
		return app.Event.Emit(name, data...)
	}
	terminalManager := terminal.NewManager(emit)
	collector := monitor.New(db)
	monitorHub := monitor.NewHub(db, collector, emit)
	remotePool := remote.New(db)
	fileService := services.NewFileService(remotePool)
	websiteService := services.NewWebsiteService(remotePool, fileService)
	privilegeService := services.NewPrivilegeService(remotePool)
	dockerService := services.NewDockerService(remotePool, fileService, emit)
	sessionService := services.NewSessionService(remotePool)
	systemService := services.NewSystemService(remotePool, fileService)
	appService := services.NewAppService(remotePool)
	utilsService := services.NewUtilsService(remotePool)

	app = application.New(application.Options{
		Name:        "SSHPad",
		Description: "SSHPad - 免费开源的 Windows SSH 管理与运维面板",
		Services: []application.Service{
			application.NewService(services.NewConnectionService(db)),
			application.NewService(services.NewTerminalService(db, terminalManager)),
			application.NewService(services.NewMonitorService(collector, monitorHub)),
			application.NewService(fileService),
			application.NewService(services.NewCommandService(remotePool)),
			application.NewService(websiteService),
			application.NewService(privilegeService),
			application.NewService(dockerService),
			application.NewService(sessionService),
			application.NewService(systemService),
			application.NewService(appService),
			application.NewService(utilsService),
			application.NewService(services.NewUpdateService(emit)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "SSHPad",
		Width:            1280,
		Height:           820,
		MinWidth:         960,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(17, 20, 28),
		URL:              "/",
	})

	// 启动后延迟 3 秒异步检查更新；网络或解析失败时静默忽略。
	go func() {
		time.Sleep(3 * time.Second)
		remoteVersion, notes, err := update.Check()
		if err != nil || !update.IsNewer(remoteVersion, version.Version) {
			return
		}
		app.Event.Emit("update:available", model.UpdateInfo{
			HasUpdate:      true,
			Version:        remoteVersion,
			Notes:          notes,
			CurrentVersion: version.Version,
			OfficialURL:    version.OfficialUpdateURL,
		})
	}()

	// 按设置页配置的频率定时采集所有连接并推送给前端。
	monitorHub.Start()

	runErr := app.Run()
	monitorHub.Stop()
	terminalManager.CloseAll()
	collector.CloseAll()
	remotePool.CloseAll()
	_ = db.Close()

	if runErr != nil {
		log.Fatal(runErr)
	}
}
