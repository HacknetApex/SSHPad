// Package model 定义 SSHPad 的核心数据结构。
package model

// FileEntry 远程文件 / 目录条目。
type FileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode"`
	ModTime string `json:"modTime"`
}

// QuickCommand 预置运维快捷命令。
type QuickCommand struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Command     string `json:"command"`
	Category    string `json:"category"`
}

// CommandResult 快捷命令执行结果。
type CommandResult struct {
	Output   string `json:"output"`
	ExitCode int    `json:"exitCode"`
}

// DiskPartition 远程磁盘分区信息。
type DiskPartition struct {
	Device  string  `json:"device"`
	FSType  string  `json:"fsType"`
	Mount   string  `json:"mount"`
	TotalKB uint64  `json:"totalKb"`
	UsedKB  uint64  `json:"usedKb"`
	Percent float64 `json:"percent"`
}

// TrashItem 回收站条目。
type TrashItem struct {
	Name         string `json:"name"`
	OriginalPath string `json:"originalPath"`
	BaseName     string `json:"baseName"`
	IsDir        bool   `json:"isDir"`
	SizeKB       uint64 `json:"sizeKb"`
	DeletedAt    string `json:"deletedAt"`
	TrashPath    string `json:"trashPath"`
}
