package model

// PrivilegeInfo 远程账号的系统管理权限。
type PrivilegeInfo struct {
	User      string `json:"user"`
	IsRoot    bool   `json:"isRoot"`
	CanSudo   bool   `json:"canSudo"`
	CanManage bool   `json:"canManage"`
}

// WebServerInfo 远端 Web 与数据库环境探测结果。
type WebServerInfo struct {
	Privilege        PrivilegeInfo `json:"privilege"`
	NginxInstalled   bool          `json:"nginxInstalled"`
	NginxVersion     string        `json:"nginxVersion"`
	ApacheInstalled  bool          `json:"apacheInstalled"`
	PHPVersions      []string      `json:"phpVersions"`
	MySQLInstalled   bool          `json:"mysqlInstalled"`
	CertbotInstalled bool          `json:"certbotInstalled"`
	ConfigDir        string        `json:"configDir"`
}

// SiteInfo Nginx 站点信息。
type SiteInfo struct {
	Name       string   `json:"name"`
	ConfigPath string   `json:"configPath"`
	Domains    []string `json:"domains"`
	Root       string   `json:"root"`
	SSL        bool     `json:"ssl"`
	Managed    bool     `json:"managed"`
	Enabled    bool     `json:"enabled"`
}

// SiteSpec 创建站点参数。
type SiteSpec struct {
	Domain         string `json:"domain"`
	RootPath       string `json:"rootPath"`
	PHPVersion     string `json:"phpVersion"`
	EnableSSL      bool   `json:"enableSSL"`
	Email          string `json:"email"`
	CreateDatabase bool   `json:"createDatabase"`
	DBName         string `json:"dbName"`
	DBUser         string `json:"dbUser"`
	DBPassword     string `json:"dbPassword"`
}

// DatabaseSpec 创建数据库参数。
type DatabaseSpec struct {
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
}
