// Package quickcmds 提供预置运维快捷命令的注册表。
package quickcmds

import (
	"github.com/sshgo/sshgo-desktop/internal/model"
)

var registry = []model.QuickCommand{
	{ID: "disk-usage", Name: "磁盘占用排行", Description: "查看根目录下各目录占用空间", Command: "du -sh /* 2>/dev/null | sort -rh | head -n 15", Category: "磁盘"},
	{ID: "df-h", Name: "磁盘使用情况", Description: "查看各分区容量与使用率", Command: "df -h", Category: "磁盘"},
	{ID: "free-h", Name: "内存使用情况", Description: "查看内存与交换分区", Command: "free -h", Category: "系统"},
	{ID: "uptime", Name: "系统负载", Description: "查看运行时间与平均负载", Command: "uptime", Category: "系统"},
	{ID: "top-mem", Name: "内存占用进程", Description: "按内存排序的前 15 个进程", Command: "ps aux --sort=-%mem | head -n 15", Category: "进程"},
	{ID: "listen-ports", Name: "监听端口", Description: "查看当前监听的 TCP 端口", Command: "ss -tlnp 2>/dev/null || netstat -tlnp 2>/dev/null", Category: "网络"},
	{ID: "last-login", Name: "最近登录", Description: "查看最近的用户登录记录", Command: "last -n 20 2>/dev/null", Category: "安全"},
	{ID: "nginx-error", Name: "Nginx 错误日志", Description: "查看最后 200 行错误日志", Command: "tail -n 200 /var/log/nginx/error.log 2>/dev/null || echo '未找到 Nginx 错误日志'", Category: "日志"},
	{ID: "journal", Name: "系统日志", Description: "查看最近 200 行 systemd 日志", Command: "journalctl -n 200 --no-pager 2>/dev/null || tail -n 200 /var/log/syslog 2>/dev/null", Category: "日志"},
	{ID: "apt-clean", Name: "清理 APT 缓存", Description: "清理 Debian/Ubuntu 软件包缓存", Command: "apt-get clean 2>&1; echo 'APT 缓存已清理'", Category: "清理"},
	{ID: "yum-clean", Name: "清理 YUM 缓存", Description: "清理 CentOS/RHEL 软件包缓存", Command: "yum clean all 2>&1", Category: "清理"},
	{ID: "restart-nginx", Name: "重启 Nginx", Description: "重启 nginx 服务", Command: "systemctl restart nginx 2>&1; echo EXIT:$?", Category: "服务"},
}

var index = func() map[string]model.QuickCommand {
	m := make(map[string]model.QuickCommand, len(registry))
	for _, c := range registry {
		m[c.ID] = c
	}
	return m
}()

// List 返回全部快捷命令。
func List() []model.QuickCommand {
	result := make([]model.QuickCommand, len(registry))
	copy(result, registry)
	return result
}

// Get 按 ID 查找快捷命令。
func Get(id string) (model.QuickCommand, bool) {
	c, ok := index[id]
	return c, ok
}
