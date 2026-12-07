package website

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
)

var domainPattern = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+$`)

// ValidDomain 校验域名格式。
func ValidDomain(domain string) bool {
	return domainPattern.MatchString(strings.TrimSpace(domain))
}

var invalidFileChars = regexp.MustCompile(`[^a-zA-Z0-9.-]`)

// ConfigPath 返回 SSHPad 为指定域名生成的 Nginx 配置文件路径。
func ConfigPath(domain string) string {
	return "/etc/nginx/conf.d/sshgo-" + invalidFileChars.ReplaceAllString(domain, "_") + ".conf"
}

// RenderSiteConfig 生成静态站点（可选 PHP-FPM）的 Nginx 配置。
func RenderSiteConfig(spec model.SiteSpec) string {
	phpBlock := ""
	if strings.TrimSpace(spec.PHPVersion) != "" {
		socket := fmt.Sprintf("/run/php/php%s-fpm.sock", spec.PHPVersion)
		phpBlock = fmt.Sprintf(`
    location ~ \.php$ {
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        fastcgi_pass unix:%s;
    }
`, socket)
	}
	return fmt.Sprintf(`# managed-by: SSHPad
# 由 SSHPad 生成于 %s
server {
    listen 80;
    listen [::]:80;
    server_name %s;
    root %s;
    index index.html index.htm;

    access_log /var/log/nginx/%s.access.log;
    error_log /var/log/nginx/%s.error.log;

    location / {
        try_files $uri $uri/ =404;
    }
%s}
`, time.Now().Format("2006-01-02 15:04:05"), spec.Domain, spec.RootPath, spec.Domain, spec.Domain, phpBlock)
}

var (
	serverNamePattern = regexp.MustCompile(`(?m)^\s*server_name\s+([^;]+);`)
	rootPattern       = regexp.MustCompile(`(?m)^\s*root\s+([^;]+);`)
	listenSSLPattern  = regexp.MustCompile(`(?m)^\s*listen\s+[^;]*443`)
	sslCertPattern    = regexp.MustCompile(`(?m)^\s*ssl_certificate\s+`)
)

// ParseSite 从 Nginx 配置文本解析站点信息。
func ParseSite(configPath, content string) model.SiteInfo {
	site := model.SiteInfo{
		Name:       strings.TrimSuffix(fileBase(configPath), ".conf"),
		ConfigPath: configPath,
		Enabled:    true,
		Managed:    strings.Contains(content, "managed-by: SSHPad"),
		Domains:    []string{},
		SSL:        listenSSLPattern.MatchString(content) || sslCertPattern.MatchString(content),
	}
	if m := serverNamePattern.FindStringSubmatch(content); len(m) == 2 {
		site.Domains = strings.Fields(m[1])
	}
	if len(site.Domains) > 0 {
		site.Name = site.Domains[0]
	}
	if m := rootPattern.FindStringSubmatch(content); len(m) == 2 {
		site.Root = strings.TrimSpace(m[1])
	}
	return site
}

func fileBase(p string) string {
	index := strings.LastIndex(p, "/")
	if index < 0 {
		return p
	}
	return p[index+1:]
}
