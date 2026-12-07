package services

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"
	"github.com/sshgo/sshgo-desktop/internal/website"
)

// PrivilegeService 探测远程账号权限。
type PrivilegeService struct {
	pool *remote.Pool
}

// NewPrivilegeService 创建权限服务。
func NewPrivilegeService(pool *remote.Pool) *PrivilegeService {
	return &PrivilegeService{pool: pool}
}

// GetPrivilege 返回远端账号权限。
func (s *PrivilegeService) GetPrivilege(connectionID int64) model.PrivilegeInfo {
	return detectPrivilege(s.pool, connectionID)
}

func detectPrivilege(pool *remote.Pool, connectionID int64) model.PrivilegeInfo {
	info := model.PrivilegeInfo{}
	out, _, _ := pool.Run(connectionID, `printf 'U:'; whoami 2>/dev/null; printf '\nR:'; id -u 2>/dev/null; printf '\nS:'; sudo -n true 2>/dev/null && echo yes || echo no`)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "U:"):
			info.User = strings.TrimPrefix(line, "U:")
		case strings.HasPrefix(line, "R:"):
			info.IsRoot = strings.TrimPrefix(line, "R:") == "0"
		case strings.HasPrefix(line, "S:"):
			info.CanSudo = strings.TrimPrefix(line, "S:") == "yes"
		}
	}
	info.CanManage = info.IsRoot || info.CanSudo
	return info
}

// WebsiteService 提供 Nginx 站点与数据库管理能力。
type WebsiteService struct {
	pool  *remote.Pool
	files *FileService
}

// NewWebsiteService 创建网站管理服务。
func NewWebsiteService(pool *remote.Pool, files *FileService) *WebsiteService {
	return &WebsiteService{pool: pool, files: files}
}

const detectScript = `printf '###NGINX\n'; command -v nginx 2>/dev/null; nginx -v 2>&1
printf '###APACHE\n'; command -v apache2 2>/dev/null || command -v httpd 2>/dev/null
printf '###PHP\n'; ls -1 /etc/php 2>/dev/null
printf '###MYSQL\n'; command -v mysql 2>/dev/null || command -v mariadb 2>/dev/null
printf '###CERTBOT\n'; command -v certbot 2>/dev/null
printf '###CONFIG\n'; test -d /etc/nginx && echo yes || echo no`

var phpVersionPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

// Detect 探测远端 Web 环境。
func (s *WebsiteService) Detect(connectionID int64) (model.WebServerInfo, error) {
	out, _, err := s.pool.Run(connectionID, detectScript)
	if err != nil {
		return model.WebServerInfo{}, err
	}
	info := model.WebServerInfo{
		Privilege:   detectPrivilege(s.pool, connectionID),
		PHPVersions: []string{},
	}
	section := ""
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "###") {
			section = strings.TrimPrefix(line, "###")
			continue
		}
		if line == "" {
			continue
		}
		switch section {
		case "NGINX":
			if strings.Contains(line, "nginx") {
				info.NginxInstalled = true
				if strings.Contains(line, "nginx version") {
					info.NginxVersion = line
				}
			}
		case "APACHE":
			info.ApacheInstalled = true
		case "PHP":
			if phpVersionPattern.MatchString(line) {
				info.PHPVersions = append(info.PHPVersions, line)
			}
		case "MYSQL":
			info.MySQLInstalled = true
		case "CERTBOT":
			info.CertbotInstalled = true
		case "CONFIG":
			if line == "yes" {
				info.ConfigDir = "/etc/nginx"
			}
		}
	}
	return info, nil
}

// ListSites 列出 Nginx 站点。
func (s *WebsiteService) ListSites(connectionID int64) ([]model.SiteInfo, error) {
	dirs := []string{"/etc/nginx/sites-enabled", "/etc/nginx/conf.d"}
	sites := make([]model.SiteInfo, 0)
	seen := make(map[string]bool)
	for _, dir := range dirs {
		entries, err := s.files.ListDir(connectionID, dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir {
				continue
			}
			if dir == "/etc/nginx/conf.d" && !strings.HasSuffix(entry.Name, ".conf") {
				continue
			}
			if seen[entry.Path] {
				continue
			}
			content, err := s.files.ReadFileText(connectionID, entry.Path)
			if err != nil {
				continue
			}
			seen[entry.Path] = true
			sites = append(sites, website.ParseSite(entry.Path, content))
		}
	}
	return sites, nil
}

// GetSiteConfig 读取站点配置文件内容。
func (s *WebsiteService) GetSiteConfig(connectionID int64, configPath string) (string, error) {
	return s.files.ReadFileText(connectionID, configPath)
}

// CountSite 返回站点数量（用于概览）。
func (s *WebsiteService) CountSite(connectionID int64) int {
	sites, err := s.ListSites(connectionID)
	if err != nil {
		return 0
	}
	return len(sites)
}

// CreateSite 创建 Nginx 站点，可选 PHP-FPM、SSL 与数据库。
func (s *WebsiteService) CreateSite(connectionID int64, spec model.SiteSpec) (model.CommandResult, error) {
	spec.Domain = strings.TrimSpace(spec.Domain)
	spec.RootPath = strings.TrimSpace(spec.RootPath)
	if !website.ValidDomain(spec.Domain) {
		return model.CommandResult{}, fmt.Errorf("域名格式不正确")
	}
	if spec.RootPath == "" {
		spec.RootPath = "/var/www/" + spec.Domain
	}
	if !strings.HasPrefix(spec.RootPath, "/") {
		return model.CommandResult{}, fmt.Errorf("站点根目录必须是绝对路径")
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 权限，无法创建站点", priv.User)
	}

	configPath := website.ConfigPath(spec.Domain)
	if _, err := s.files.ReadFileText(connectionID, configPath); err == nil {
		return model.CommandResult{}, fmt.Errorf("站点配置已存在：%s", configPath)
	}

	if spec.EnableSSL {
		if !strings.Contains(spec.Email, "@") {
			return model.CommandResult{}, fmt.Errorf("申请 SSL 需要填写有效的邮箱")
		}
		if !s.certbotAvailable(connectionID) {
			return model.CommandResult{}, fmt.Errorf("远端未安装 certbot，无法申请 SSL")
		}
	}

	var outputs []string

	if out, code, err := s.runPrivileged(connectionID, priv, fmt.Sprintf("mkdir -p %s", shellQuote(spec.RootPath))); err != nil || code != 0 {
		return model.CommandResult{Output: out, ExitCode: code}, fmt.Errorf("创建站点目录失败：%s", strings.TrimSpace(out))
	}

	content := website.RenderSiteConfig(spec)
	if err := s.writeSystemFile(connectionID, priv, configPath, content); err != nil {
		return model.CommandResult{}, err
	}

	testOut, testCode, testErr := s.runPrivileged(connectionID, priv, "nginx -t 2>&1")
	outputs = append(outputs, testOut)
	if testErr != nil || testCode != 0 {
		_ = s.removeSystemFile(connectionID, priv, configPath)
		return model.CommandResult{Output: strings.Join(outputs, "\n"), ExitCode: testCode}, fmt.Errorf("Nginx 配置校验失败，已回滚：%s", strings.TrimSpace(testOut))
	}

	reloadOut, reloadCode, reloadErr := s.runPrivileged(connectionID, priv, "systemctl reload nginx 2>/dev/null || nginx -s reload 2>&1")
	outputs = append(outputs, reloadOut)
	if reloadErr != nil || reloadCode != 0 {
		return model.CommandResult{Output: strings.Join(outputs, "\n"), ExitCode: reloadCode}, fmt.Errorf("重载 Nginx 失败：%s", strings.TrimSpace(reloadOut))
	}

	if spec.EnableSSL {
		certCmd := fmt.Sprintf("certbot --nginx -d %s --non-interactive --agree-tos -m %s --redirect 2>&1",
			shellQuote(spec.Domain), shellQuote(strings.TrimSpace(spec.Email)))
		sslOut, sslCode, sslErr := s.runPrivileged(connectionID, priv, certCmd)
		outputs = append(outputs, sslOut)
		if sslErr != nil || sslCode != 0 {
			return model.CommandResult{Output: strings.Join(outputs, "\n"), ExitCode: sslCode}, fmt.Errorf("SSL 申请失败：%s", strings.TrimSpace(sslOut))
		}
	}

	if spec.CreateDatabase {
		dbOut, err := s.createDatabase(connectionID, priv, model.DatabaseSpec{
			Name:     spec.DBName,
			User:     spec.DBUser,
			Password: spec.DBPassword,
		})
		outputs = append(outputs, dbOut)
		if err != nil {
			return model.CommandResult{Output: strings.Join(outputs, "\n"), ExitCode: 1}, err
		}
	}

	return model.CommandResult{Output: strings.Join(outputs, "\n"), ExitCode: 0}, nil
}

// DeleteSite 删除由 SSHPad 创建的站点配置。
func (s *WebsiteService) DeleteSite(connectionID int64, configPath string) (model.CommandResult, error) {
	content, err := s.files.ReadFileText(connectionID, configPath)
	if err != nil {
		return model.CommandResult{}, fmt.Errorf("读取配置失败：%w", err)
	}
	if !strings.Contains(content, "managed-by: SSHPad") {
		return model.CommandResult{}, fmt.Errorf("仅允许删除由 SSHPad 创建的站点配置")
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 权限，无法删除站点", priv.User)
	}
	if err := s.removeSystemFile(connectionID, priv, configPath); err != nil {
		return model.CommandResult{}, err
	}
	testOut, testCode, _ := s.runPrivileged(connectionID, priv, "nginx -t 2>&1")
	if testCode != 0 {
		return model.CommandResult{Output: testOut, ExitCode: testCode}, fmt.Errorf("Nginx 配置校验失败：%s", strings.TrimSpace(testOut))
	}
	reloadOut, reloadCode, reloadErr := s.runPrivileged(connectionID, priv, "systemctl reload nginx 2>/dev/null || nginx -s reload 2>&1")
	output := testOut + "\n" + reloadOut
	if reloadErr != nil || reloadCode != 0 {
		return model.CommandResult{Output: output, ExitCode: reloadCode}, fmt.Errorf("重载 Nginx 失败：%s", strings.TrimSpace(reloadOut))
	}
	return model.CommandResult{Output: output, ExitCode: 0}, nil
}

// ReloadNginx 校验并重载 Nginx。
func (s *WebsiteService) ReloadNginx(connectionID int64) (model.CommandResult, error) {
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 权限，无法重载 Nginx", priv.User)
	}
	out, code, err := s.runPrivileged(connectionID, priv, "nginx -t 2>&1 && (systemctl reload nginx 2>/dev/null || nginx -s reload 2>&1)")
	if err != nil {
		return model.CommandResult{}, err
	}
	if code != 0 {
		return model.CommandResult{Output: out, ExitCode: code}, fmt.Errorf("重载 Nginx 失败：%s", strings.TrimSpace(out))
	}
	return model.CommandResult{Output: out, ExitCode: 0}, nil
}

// CreateDatabase 创建 MySQL 数据库与用户。
func (s *WebsiteService) CreateDatabase(connectionID int64, spec model.DatabaseSpec) (string, error) {
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return "", fmt.Errorf("当前账号 %s 没有 Root 权限，无法创建数据库", priv.User)
	}
	return s.createDatabase(connectionID, priv, spec)
}

// ListDatabases 列出远端 MySQL/MariaDB 数据库。
func (s *WebsiteService) ListDatabases(connectionID int64) ([]string, error) {
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return nil, fmt.Errorf("当前账号 %s 没有 Root 权限，无法读取数据库列表", priv.User)
	}
	out, code, err := s.runPrivileged(connectionID, priv, `mysql -N -e "SHOW DATABASES" 2>&1`)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("读取数据库失败：%s", strings.TrimSpace(out))
	}
	list := make([]string, 0)
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			list = append(list, name)
		}
	}
	return list, nil
}

// DropDatabase 删除指定数据库。
func (s *WebsiteService) DropDatabase(connectionID int64, name string) (string, error) {
	if !identifierPattern.MatchString(name) {
		return "", fmt.Errorf("数据库名只能包含字母、数字、下划线")
	}
	switch name {
	case "mysql", "information_schema", "performance_schema", "sys":
		return "", fmt.Errorf("不允许删除系统数据库 %s", name)
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return "", fmt.Errorf("当前账号 %s 没有 Root 权限，无法删除数据库", priv.User)
	}
	out, code, err := s.runPrivileged(connectionID, priv,
		"mysql -e "+shellQuote("DROP DATABASE `"+name+"`")+" 2>&1")
	if err != nil {
		return out, err
	}
	if code != 0 {
		return out, fmt.Errorf("删除数据库失败：%s", strings.TrimSpace(out))
	}
	return out, nil
}

var identifierPattern = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func (s *WebsiteService) createDatabase(connectionID int64, priv model.PrivilegeInfo, spec model.DatabaseSpec) (string, error) {
	if !identifierPattern.MatchString(spec.Name) || !identifierPattern.MatchString(spec.User) {
		return "", fmt.Errorf("数据库名与用户名只能包含字母、数字、下划线")
	}
	if spec.Password == "" || strings.ContainsAny(spec.Password, `'"\`) {
		return "", fmt.Errorf("数据库密码不能为空且不能包含引号或反斜杠")
	}
	sql := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s`; CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s'; GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost'; FLUSH PRIVILEGES;",
		spec.Name, spec.User, spec.Password, spec.Name, spec.User,
	)
	out, code, err := s.runPrivileged(connectionID, priv, "mysql -e "+shellQuote(sql)+" 2>&1")
	if err != nil {
		return out, err
	}
	if code != 0 {
		return out, fmt.Errorf("创建数据库失败：%s", strings.TrimSpace(out))
	}
	return out, nil
}

func (s *WebsiteService) runPrivileged(connectionID int64, priv model.PrivilegeInfo, command string) (string, int, error) {
	if priv.IsRoot {
		return s.pool.Run(connectionID, command)
	}
	if priv.CanSudo {
		return s.pool.Run(connectionID, "sudo -n sh -c "+shellQuote(command))
	}
	return "", -1, fmt.Errorf("当前账号没有 Root 权限")
}

func (s *WebsiteService) writeSystemFile(connectionID int64, priv model.PrivilegeInfo, target, content string) error {
	if err := s.files.WriteFileText(connectionID, target, content); err == nil {
		return nil
	}
	if !priv.CanSudo {
		return fmt.Errorf("写入 %s 失败：权限不足，请使用 Root 或免密 sudo 账号", target)
	}
	tmp := fmt.Sprintf("/tmp/sshgo-%d.conf", time.Now().UnixNano())
	if err := s.files.WriteFileText(connectionID, tmp, content); err != nil {
		return fmt.Errorf("写入临时文件失败：%w", err)
	}
	out, code, err := s.pool.Run(connectionID,
		fmt.Sprintf("sudo -n install -m 644 %s %s && rm -f %s", shellQuote(tmp), shellQuote(target), shellQuote(tmp)))
	if err != nil || code != 0 {
		return fmt.Errorf("写入 %s 失败：%s", target, strings.TrimSpace(out))
	}
	return nil
}

func (s *WebsiteService) removeSystemFile(connectionID int64, priv model.PrivilegeInfo, target string) error {
	if err := s.files.Delete(connectionID, target); err == nil {
		return nil
	}
	if !priv.CanSudo {
		return fmt.Errorf("删除 %s 失败：权限不足", target)
	}
	out, code, err := s.pool.Run(connectionID, fmt.Sprintf("sudo -n rm -f %s", shellQuote(target)))
	if err != nil || code != 0 {
		return fmt.Errorf("删除 %s 失败：%s", target, strings.TrimSpace(out))
	}
	return nil
}

func (s *WebsiteService) certbotAvailable(connectionID int64) bool {
	out, code, err := s.pool.Run(connectionID, "command -v certbot 2>/dev/null")
	return err == nil && code == 0 && strings.TrimSpace(out) != ""
}
