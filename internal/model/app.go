package model

// ManagedApp 应用中心中的可管理应用。
type ManagedApp struct {
	Key          string        `json:"key"`
	Name         string        `json:"name"`
	Category     string        `json:"category"`
	Description  string        `json:"description"`
	Installed    bool          `json:"installed"`
	Version      string        `json:"version"`
	CanUninstall bool          `json:"canUninstall"`
	Panel        bool          `json:"panel"`
	Privilege    PrivilegeInfo `json:"privilege"`
}

// AuthItem 授权应用检测项。
type AuthItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
	OK    bool   `json:"ok"`
}

// BatchExecResult 批量执行单台机器的结果。
type BatchExecResult struct {
	ConnectionID int64  `json:"connectionId"`
	Name         string `json:"name"`
	Host         string `json:"host"`
	Output       string `json:"output"`
	ExitCode     int    `json:"exitCode"`
	Error        string `json:"error"`
}

// BatchAddItem 批量添加机器的输入项。
type BatchAddItem struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	AuthType string `json:"authType"`
}

// BatchAddResult 批量添加结果。
type BatchAddResult struct {
	Name    string `json:"name"`
	Host    string `json:"host"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}
