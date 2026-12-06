package model

// DockerInfo 远端 Docker 环境。
type DockerInfo struct {
	Privilege        PrivilegeInfo `json:"privilege"`
	Installed        bool          `json:"installed"`
	Version          string        `json:"version"`
	ComposeInstalled bool          `json:"composeInstalled"`
	DaemonRunning    bool          `json:"daemonRunning"`
	RegistryMirrors  []string      `json:"registryMirrors"`
}

// ContainerInfo Docker 容器信息。
type ContainerInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	State   string `json:"state"`
	Status  string `json:"status"`
	Ports   string `json:"ports"`
	Created string `json:"created"`
}

// ImageInfo Docker 镜像信息。
type ImageInfo struct {
	ID         string `json:"id"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Size       string `json:"size"`
	Created    string `json:"created"`
}

// NetworkInfo Docker 网络信息。
type NetworkInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Driver string `json:"driver"`
	Scope  string `json:"scope"`
}

// VolumeInfo Docker 卷信息。
type VolumeInfo struct {
	Name       string `json:"name"`
	Driver     string `json:"driver"`
	Mountpoint string `json:"mountpoint"`
}

// ComposeProject Docker Compose 项目。
type ComposeProject struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	ConfigFiles string `json:"configFiles"`
}

// ComposeSpec Compose 部署参数。
type ComposeSpec struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}
