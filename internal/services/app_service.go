package services

import (
	"fmt"
	"strings"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"
)

// AppService 提供应用中心的远端检测、安装与卸载能力。
// 所有安装命令都在目标服务器上执行，不会在本机安装任何内容。
type AppService struct {
	pool *remote.Pool
}

// NewAppService 创建应用中心服务。
func NewAppService(pool *remote.Pool) *AppService {
	return &AppService{pool: pool}
}

type appDef struct {
	Key          string
	Name         string
	Category     string
	Description  string
	Detect       string
	Panel        bool
	CanUninstall bool
	Install      map[string]string
	Uninstall    map[string]string
	Packages     string
}

var managedApps = []appDef{
	{
		Key: "nginx", Name: "Nginx", Category: "Web 服务",
		Description: "高性能 HTTP 与反向代理服务器，网站搭建的基础组件。",
		Detect:      `command -v nginx && nginx -v`,
		CanUninstall: true,
		Packages:    "nginx",
		Install: map[string]string{
			"apt": "apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y nginx",
			"dnf": "dnf install -y nginx || yum install -y nginx",
			"yum": "yum install -y nginx",
			"apk": "apk add nginx",
		},
	},
	{
		Key: "docker", Name: "Docker", Category: "容器",
		Description: "容器运行时，用于部署容器化应用与 Compose 项目。",
		Detect:      `command -v docker && docker --version`,
		Install: map[string]string{
			"apt": "curl -fsSL https://get.docker.com | sh && systemctl enable --now docker",
			"dnf": "curl -fsSL https://get.docker.com | sh && systemctl enable --now docker",
			"yum": "curl -fsSL https://get.docker.com | sh && systemctl enable --now docker",
			"apk": "apk add docker && rc-update add docker default && service docker start",
		},
	},
	{
		Key: "mysql", Name: "MySQL", Category: "数据库",
		Description: "关系型数据库服务，可用于网站与业务数据存储。",
		Detect:      `command -v mysql && mysql --version`,
		CanUninstall: true,
		Packages:    "mysql-server",
		Install: map[string]string{
			"apt": "apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y mysql-server",
			"dnf": "dnf install -y mysql-server || yum install -y mysql-server",
			"yum": "yum install -y mysql-server",
			"apk": "apk add mysql mysql-client",
		},
	},
	{
		Key: "redis", Name: "Redis", Category: "数据库",
		Description: "内存键值数据库，常用于缓存、会话与消息队列。",
		Detect:      `(command -v redis-server && redis-server --version) || (command -v redis-cli && redis-cli --version)`,
		CanUninstall: true,
		Packages:    "redis",
		Install: map[string]string{
			"apt": "apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y redis-server",
			"dnf": "dnf install -y redis || yum install -y redis",
			"yum": "yum install -y redis",
			"apk": "apk add redis",
		},
	},
	{
		Key: "php", Name: "PHP-FPM", Category: "运行环境",
		Description: "PHP 运行环境，配合 Nginx 运行动态网站。",
		Detect:      `(command -v php && php -v | head -n1) || (command -v php-fpm && php-fpm -v)`,
		CanUninstall: true,
		Packages:    "php-fpm",
		Install: map[string]string{
			"apt": "apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y php-fpm php-cli",
			"dnf": "dnf install -y php-fpm php-cli || yum install -y php-fpm php-cli",
			"yum": "yum install -y php-fpm php-cli",
			"apk": "apk add php php-fpm",
		},
	},
	{
		Key: "nodejs", Name: "Node.js", Category: "运行环境",
		Description: "JavaScript 服务端运行环境，适合前端与 Node 应用。",
		Detect:      `command -v node && node -v`,
		CanUninstall: true,
		Packages:    "nodejs",
		Install: map[string]string{
			"apt": "apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y nodejs npm",
			"dnf": "dnf install -y nodejs npm || yum install -y nodejs npm",
			"yum": "yum install -y nodejs npm",
			"apk": "apk add nodejs npm",
		},
	},
	{
		Key: "python3", Name: "Python3", Category: "运行环境",
		Description: "Python 3 运行环境与 pip 包管理工具。",
		Detect:      `command -v python3 && python3 --version`,
		CanUninstall: true,
		Packages:    "python3",
		Install: map[string]string{
			"apt": "apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y python3 python3-pip",
			"dnf": "dnf install -y python3 python3-pip || yum install -y python3 python3-pip",
			"yum": "yum install -y python3 python3-pip",
			"apk": "apk add python3 py3-pip",
		},
	},
	{
		Key: "baota", Name: "宝塔面板", Category: "运维面板", Panel: true,
		Description: "宝塔 Linux 面板，提供网站、数据库、监控等图形化管理。",
		Detect:      `test -d /www/server/panel && echo 已安装宝塔/aaPanel`,
		Install: map[string]string{
			"apt": "wget -O install.sh https://download.bt.cn/install/install_lts.sh && bash install.sh ed8484bec",
			"dnf": "wget -O install.sh https://download.bt.cn/install/install_lts.sh && bash install.sh ed8484bec",
			"yum": "wget -O install.sh https://download.bt.cn/install/install_lts.sh && bash install.sh ed8484bec",
			"apk": "wget -O install.sh https://download.bt.cn/install/install_lts.sh && bash install.sh ed8484bec",
		},
	},
	{
		Key: "1panel", Name: "1Panel", Category: "运维面板", Panel: true,
		Description: "现代化开源 Linux 运维管理面板。",
		Detect:      `(command -v 1pctl && 1pctl version) || (test -d /opt/1panel && echo 已安装 1Panel)`,
		Install: map[string]string{
			"apt": "curl -sSL https://resource.fit2cloud.com/1panel/package/quick_start.sh -o quick_start.sh && bash quick_start.sh",
			"dnf": "curl -sSL https://resource.fit2cloud.com/1panel/package/quick_start.sh -o quick_start.sh && bash quick_start.sh",
			"yum": "curl -sSL https://resource.fit2cloud.com/1panel/package/quick_start.sh -o quick_start.sh && bash quick_start.sh",
			"apk": "curl -sSL https://resource.fit2cloud.com/1panel/package/quick_start.sh -o quick_start.sh && bash quick_start.sh",
		},
	},
	{
		Key: "aapanel", Name: "aaPanel", Category: "运维面板", Panel: true,
		Description: "宝塔国际版面板，英文界面。",
		Detect:      `test -f /www/server/panel/data/aapanel && echo 已安装 aaPanel`,
		Install: map[string]string{
			"apt": "wget -O install.sh http://www.aapanel.com/script/install_6.0_en.sh && bash install.sh aapanel",
			"dnf": "wget -O install.sh http://www.aapanel.com/script/install_6.0_en.sh && bash install.sh aapanel",
			"yum": "wget -O install.sh http://www.aapanel.com/script/install_6.0_en.sh && bash install.sh aapanel",
			"apk": "wget -O install.sh http://www.aapanel.com/script/install_6.0_en.sh && bash install.sh aapanel",
		},
	},
}

func detectionScript() string {
	var b strings.Builder
	for _, app := range managedApps {
		fmt.Fprintf(&b, "printf '###%s\\n'; %s 2>/dev/null\n", app.Key, app.Detect)
	}
	return b.String()
}

func cleanVersion(text string) string {
	line := strings.TrimSpace(strings.Split(text, "\n")[0])
	if len(line) > 80 {
		line = line[:80]
	}
	return line
}

// ListApps 检测远端应用安装状态。
func (s *AppService) ListApps(connectionID int64) ([]model.ManagedApp, error) {
	priv := detectPrivilege(s.pool, connectionID)
	out, _, err := s.pool.Run(connectionID, detectionScript())
	if err != nil {
		return nil, err
	}
	sections := make(map[string]string)
	current := ""
	var b strings.Builder
	flush := func() {
		if current != "" {
			sections[current] = strings.TrimSpace(b.String())
		}
		b.Reset()
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "###") {
			flush()
			current = strings.TrimPrefix(line, "###")
			continue
		}
		if current != "" {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	flush()

	list := make([]model.ManagedApp, 0, len(managedApps))
	for _, app := range managedApps {
		text := sections[app.Key]
		installed := strings.TrimSpace(text) != ""
		list = append(list, model.ManagedApp{
			Key:          app.Key,
			Name:         app.Name,
			Category:     app.Category,
			Description:  app.Description,
			Installed:    installed,
			Version:      cleanVersion(text),
			CanUninstall: app.CanUninstall && installed,
			Panel:        app.Panel,
			Privilege:    priv,
		})
	}
	return list, nil
}

func (s *AppService) packageManager(connectionID int64) string {
	out, _, err := s.pool.Run(connectionID,
		`for m in apt-get dnf yum apk; do if command -v $m >/dev/null 2>&1; then echo $m; break; fi; done`)
	if err != nil {
		return ""
	}
	switch strings.TrimSpace(out) {
	case "apt-get":
		return "apt"
	case "dnf":
		return "dnf"
	case "yum":
		return "yum"
	case "apk":
		return "apk"
	}
	return ""
}

func findApp(key string) (appDef, bool) {
	for _, app := range managedApps {
		if app.Key == key {
			return app, true
		}
	}
	return appDef{}, false
}

// Install 在远端服务器安装指定应用。
func (s *AppService) Install(connectionID int64, key string) (model.CommandResult, error) {
	app, ok := findApp(key)
	if !ok {
		return model.CommandResult{}, fmt.Errorf("未知应用：%s", key)
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 或免密 sudo 权限，无法安装应用", priv.User)
	}
	manager := s.packageManager(connectionID)
	command, ok := app.Install[manager]
	if !ok {
		return model.CommandResult{}, fmt.Errorf("未识别远端包管理器，无法安装 %s", app.Name)
	}
	out, code, err := runPrivilegedCmd(s.pool, connectionID, priv, command)
	if err != nil {
		return model.CommandResult{Output: out, ExitCode: code}, err
	}
	if code != 0 {
		return model.CommandResult{Output: out, ExitCode: code}, fmt.Errorf("%s 安装失败：%s", app.Name, lastLine(out))
	}
	return model.CommandResult{Output: out, ExitCode: 0}, nil
}

// Uninstall 卸载远端包管理器安装的应用。
func (s *AppService) Uninstall(connectionID int64, key string) (model.CommandResult, error) {
	app, ok := findApp(key)
	if !ok {
		return model.CommandResult{}, fmt.Errorf("未知应用：%s", key)
	}
	if !app.CanUninstall {
		return model.CommandResult{}, fmt.Errorf("%s 不支持一键卸载", app.Name)
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 或免密 sudo 权限，无法卸载应用", priv.User)
	}
	manager := s.packageManager(connectionID)
	command, ok := app.Uninstall[manager]
	if !ok {
		command = uninstallCommand(manager, app.Packages)
	}
	if command == "" {
		return model.CommandResult{}, fmt.Errorf("未识别远端包管理器，无法卸载 %s", app.Name)
	}
	out, code, err := runPrivilegedCmd(s.pool, connectionID, priv, command)
	if err != nil {
		return model.CommandResult{Output: out, ExitCode: code}, err
	}
	if code != 0 {
		return model.CommandResult{Output: out, ExitCode: code}, fmt.Errorf("%s 卸载失败：%s", app.Name, lastLine(out))
	}
	return model.CommandResult{Output: out, ExitCode: 0}, nil
}

func uninstallCommand(manager, packages string) string {
	switch manager {
	case "apt":
		return "DEBIAN_FRONTEND=noninteractive apt-get remove -y " + packages
	case "dnf":
		return "dnf remove -y " + packages
	case "yum":
		return "yum remove -y " + packages
	case "apk":
		return "apk del " + packages
	}
	return ""
}

func lastLine(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 0 {
		return ""
	}
	return strings.TrimSpace(lines[len(lines)-1])
}

func runPrivilegedCmd(pool *remote.Pool, connectionID int64, priv model.PrivilegeInfo, command string) (string, int, error) {
	if priv.IsRoot {
		return pool.Run(connectionID, command)
	}
	if priv.CanSudo {
		return pool.Run(connectionID, "sudo -n sh -c "+shellQuote(command))
	}
	return "", -1, fmt.Errorf("当前账号没有 Root 权限")
}

func valueOr(out, fallback string) string {
	if strings.TrimSpace(out) == "" {
		return fallback
	}
	return cleanVersion(out)
}

// GetAuthorization 返回授权应用检测结果。
func (s *AppService) GetAuthorization(connectionID int64) ([]model.AuthItem, error) {
	script := `printf '###U\n'; whoami 2>/dev/null
printf '###UID\n'; id -u 2>/dev/null
printf '###SUDO\n'; sudo -n true 2>/dev/null && echo yes || echo no
printf '###SUDOLIST\n'; sudo -n -l 2>/dev/null | head -n 6
printf '###ROOTLOGIN\n'; grep -Ei '^[[:space:]]*PermitRootLogin' /etc/ssh/sshd_config 2>/dev/null
printf '###PASSAUTH\n'; grep -Ei '^[[:space:]]*PasswordAuthentication' /etc/ssh/sshd_config 2>/dev/null
printf '###PANEL\n'; test -d /www/server/panel && echo 宝塔/aaPanel; command -v 1pctl >/dev/null 2>&1 && echo 1Panel`
	out, _, err := s.pool.Run(connectionID, script)
	if err != nil {
		return nil, err
	}
	sections := make(map[string]string)
	current := ""
	var b strings.Builder
	flush := func() {
		if current != "" {
			sections[current] = strings.TrimSpace(b.String())
		}
		b.Reset()
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "###") {
			flush()
			current = strings.TrimPrefix(line, "###")
			continue
		}
		if current != "" {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	flush()

	user := valueOr(sections["U"], "未知")
	uid := strings.TrimSpace(sections["UID"])
	root := uid == "0"
	sudo := strings.TrimSpace(sections["SUDO"]) == "yes"
	rootLogin := valueOr(sections["ROOTLOGIN"], "未显式配置")
	passAuth := valueOr(sections["PASSAUTH"], "未显式配置")
	panel := valueOr(sections["PANEL"], "未检测到面板授权")
	sudoList := valueOr(sections["SUDOLIST"], "无免密 sudo 权限")

	return []model.AuthItem{
		{Label: "当前账号", Value: user, OK: true},
		{Label: "Root 账号", Value: map[bool]string{true: "是", false: "否"}[root], OK: root},
		{Label: "免密 sudo", Value: map[bool]string{true: "可用", false: "不可用"}[sudo], OK: sudo},
		{Label: "Root 登录策略", Value: rootLogin, OK: true},
		{Label: "密码登录策略", Value: passAuth, OK: true},
		{Label: "sudo 权限", Value: sudoList, OK: sudo},
		{Label: "面板授权", Value: panel, OK: panel != "未检测到面板授权"},
	}, nil
}
