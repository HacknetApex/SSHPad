package services

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/sshgo/sshgo-desktop/internal/model"
	"github.com/sshgo/sshgo-desktop/internal/remote"
)

// DockerService 提供远端 Docker 安装、容器、镜像、网络、卷与 Compose 管理。
type DockerService struct {
	pool *remote.Pool
	files *FileService
	emit func(name string, data ...any) bool

	mu      sync.Mutex
	streams map[string]*dockerStream
	seq     int64
}

type dockerStream struct {
	stop     func()
	reader   io.ReadCloser
	stopOnce sync.Once
	doneOnce sync.Once
}

// NewDockerService 创建 Docker 服务。
func NewDockerService(pool *remote.Pool, files *FileService, emit func(name string, data ...any) bool) *DockerService {
	return &DockerService{
		pool:    pool,
		files:   files,
		emit:    emit,
		streams: make(map[string]*dockerStream),
	}
}

const dockerDetectScript = `printf '###DOCKER\n'; command -v docker 2>/dev/null; docker --version 2>&1
printf '###COMPOSE\n'; docker compose version 2>&1
printf '###DAEMON\n'; docker info --format '{{.ServerVersion}}' 2>&1
printf '###MIRRORS\n'; cat /etc/docker/daemon.json 2>/dev/null`

// Detect 探测远端 Docker 环境。
func (s *DockerService) Detect(connectionID int64) (model.DockerInfo, error) {
	out, _, err := s.pool.Run(connectionID, dockerDetectScript)
	if err != nil {
		return model.DockerInfo{}, err
	}
	info := model.DockerInfo{
		Privilege:       detectPrivilege(s.pool, connectionID),
		RegistryMirrors: []string{},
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
		case "DOCKER":
			if strings.Contains(line, "Docker version") || strings.HasPrefix(line, "/usr/bin/docker") || strings.HasPrefix(line, "/usr/local/bin/docker") {
				info.Installed = true
				if strings.Contains(line, "Docker version") {
					info.Version = line
				}
			}
		case "COMPOSE":
			lower := strings.ToLower(line)
			if !strings.Contains(lower, "unknown command") && !strings.Contains(lower, "not found") && !strings.Contains(lower, "not a docker command") {
				info.ComposeInstalled = true
			}
		case "DAEMON":
			if !strings.Contains(strings.ToLower(line), "cannot connect") && !strings.Contains(strings.ToLower(line), "permission denied") && !strings.Contains(strings.ToLower(line), "error") {
				info.DaemonRunning = true
			}
		case "MIRRORS":
			// 汇总完整 JSON 后再解析
		}
	}
	mirrorStart := strings.Index(out, "###MIRRORS")
	if mirrorStart >= 0 {
		raw := out[mirrorStart+len("###MIRRORS"):]
		var daemon struct {
			RegistryMirrors []string `json:"registry-mirrors"`
		}
		if json.Unmarshal([]byte(strings.TrimSpace(raw)), &daemon) == nil {
			info.RegistryMirrors = daemon.RegistryMirrors
		}
	}
	return info, nil
}

// Install 安装 Docker 并启动守护进程。
func (s *DockerService) Install(connectionID int64) (model.CommandResult, error) {
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 权限，无法安装 Docker", priv.User)
	}
	info, _ := s.Detect(connectionID)
	if info.Installed {
		return model.CommandResult{Output: "Docker 已安装：" + info.Version, ExitCode: 0}, nil
	}
	out, code, err := runSystemCommand(s.pool, connectionID, priv, "curl -fsSL https://get.docker.com | sh 2>&1")
	if err != nil {
		return model.CommandResult{}, err
	}
	if code != 0 {
		return model.CommandResult{Output: out, ExitCode: code}, fmt.Errorf("Docker 安装失败：%s", strings.TrimSpace(out))
	}
	startOut, startCode, startErr := runSystemCommand(s.pool, connectionID, priv, "systemctl enable --now docker 2>/dev/null || service docker start 2>&1")
	output := out + "\n" + startOut
	if startErr != nil {
		return model.CommandResult{}, startErr
	}
	if startCode != 0 {
		return model.CommandResult{Output: output, ExitCode: startCode}, fmt.Errorf("Docker 启动失败：%s", strings.TrimSpace(startOut))
	}
	return model.CommandResult{Output: output, ExitCode: 0}, nil
}

// ConfigureMirrors 写入镜像加速地址并重启 Docker。
func (s *DockerService) ConfigureMirrors(connectionID int64, mirrors []string) (model.CommandResult, error) {
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 权限，无法配置镜像加速", priv.User)
	}
	cleaned := make([]string, 0, len(mirrors))
	for _, m := range mirrors {
		m = strings.TrimSpace(m)
		if strings.HasPrefix(m, "http://") || strings.HasPrefix(m, "https://") {
			cleaned = append(cleaned, m)
		}
	}
	if len(cleaned) == 0 {
		cleaned = []string{"https://docker.1ms.run"}
	}

	existing := map[string]any{}
	if raw, err := s.files.ReadFileText(connectionID, "/etc/docker/daemon.json"); err == nil && strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &existing)
	}
	existing["registry-mirrors"] = cleaned
	data, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return model.CommandResult{}, err
	}
	if err := s.writeSystemFile(connectionID, priv, "/etc/docker/daemon.json", string(data)+"\n"); err != nil {
		return model.CommandResult{}, err
	}
	out, code, err := runSystemCommand(s.pool, connectionID, priv, "systemctl restart docker 2>/dev/null || service docker restart 2>&1")
	result := model.CommandResult{Output: "已写入镜像加速：\n" + strings.Join(cleaned, "\n") + "\n" + out, ExitCode: code}
	if err != nil {
		return model.CommandResult{}, err
	}
	if code != 0 {
		return result, fmt.Errorf("重启 Docker 失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// ListContainers 列出容器。
func (s *DockerService) ListContainers(connectionID int64, all bool) ([]model.ContainerInfo, error) {
	priv := detectPrivilege(s.pool, connectionID)
	args := "ps --format '{{json .}}'"
	if all {
		args = "ps --all --format '{{json .}}'"
	}
	out, code, err := s.runDocker(connectionID, priv, args)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("%s", strings.TrimSpace(out))
	}
	list := make([]model.ContainerInfo, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw map[string]string
		if json.Unmarshal([]byte(line), &raw) != nil {
			continue
		}
		list = append(list, model.ContainerInfo{
			ID:      raw["ID"],
			Name:    raw["Names"],
			Image:   raw["Image"],
			State:   raw["State"],
			Status:  raw["Status"],
			Ports:   raw["Ports"],
			Created: raw["RunningFor"],
		})
	}
	return list, nil
}

var safeNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

// ContainerAction 对容器执行启停/重启/删除。
func (s *DockerService) ContainerAction(connectionID int64, id, action string) (model.CommandResult, error) {
	if !safeNamePattern.MatchString(id) {
		return model.CommandResult{}, fmt.Errorf("容器 ID 不合法")
	}
	priv := detectPrivilege(s.pool, connectionID)
	var args string
	switch action {
	case "start", "stop", "restart":
		args = fmt.Sprintf("%s %s 2>&1", action, id)
	case "remove":
		args = fmt.Sprintf("rm -f %s 2>&1", id)
	default:
		return model.CommandResult{}, fmt.Errorf("不支持的操作：%s", action)
	}
	out, code, err := s.runDocker(connectionID, priv, args)
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("操作失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// ListImages 列出镜像。
func (s *DockerService) ListImages(connectionID int64) ([]model.ImageInfo, error) {
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, "images --format '{{json .}}'")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("%s", strings.TrimSpace(out))
	}
	list := make([]model.ImageInfo, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw map[string]string
		if json.Unmarshal([]byte(line), &raw) != nil {
			continue
		}
		list = append(list, model.ImageInfo{
			ID:         raw["ID"],
			Repository: raw["Repository"],
			Tag:        raw["Tag"],
			Size:       raw["Size"],
			Created:    raw["CreatedSince"],
		})
	}
	return list, nil
}

// PullImage 流式拉取镜像，返回 streamId。
func (s *DockerService) PullImage(connectionID int64, image string) (string, error) {
	if !safeNamePattern.MatchString(strings.ReplaceAll(strings.ReplaceAll(image, "/", "_"), ":", "_")) || strings.Contains(image, " ") {
		return "", fmt.Errorf("镜像名称不合法")
	}
	return s.startStream(connectionID, "pull", image)
}

// RemoveImage 删除镜像。
func (s *DockerService) RemoveImage(connectionID int64, id string) (model.CommandResult, error) {
	if !safeNamePattern.MatchString(id) {
		return model.CommandResult{}, fmt.Errorf("镜像 ID 不合法")
	}
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, fmt.Sprintf("rmi -f %s 2>&1", id))
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("删除镜像失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// ListNetworks 列出网络。
func (s *DockerService) ListNetworks(connectionID int64) ([]model.NetworkInfo, error) {
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, "network ls --format '{{json .}}'")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("%s", strings.TrimSpace(out))
	}
	list := make([]model.NetworkInfo, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw map[string]string
		if json.Unmarshal([]byte(line), &raw) != nil {
			continue
		}
		list = append(list, model.NetworkInfo{
			ID:     raw["ID"],
			Name:   raw["Name"],
			Driver: raw["Driver"],
			Scope:  raw["Scope"],
		})
	}
	return list, nil
}

// CreateNetwork 创建网络。
func (s *DockerService) CreateNetwork(connectionID int64, name, driver string) (model.CommandResult, error) {
	if !safeNamePattern.MatchString(name) {
		return model.CommandResult{}, fmt.Errorf("网络名称不合法")
	}
	if driver == "" {
		driver = "bridge"
	}
	if !safeNamePattern.MatchString(driver) {
		return model.CommandResult{}, fmt.Errorf("驱动名称不合法")
	}
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, fmt.Sprintf("network create --driver %s %s 2>&1", driver, name))
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("创建网络失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// RemoveNetwork 删除网络。
func (s *DockerService) RemoveNetwork(connectionID int64, id string) (model.CommandResult, error) {
	if !safeNamePattern.MatchString(id) {
		return model.CommandResult{}, fmt.Errorf("网络 ID 不合法")
	}
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, fmt.Sprintf("network rm %s 2>&1", id))
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("删除网络失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// ListVolumes 列出数据卷。
func (s *DockerService) ListVolumes(connectionID int64) ([]model.VolumeInfo, error) {
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, "volume ls --format '{{json .}}'")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("%s", strings.TrimSpace(out))
	}
	list := make([]model.VolumeInfo, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw map[string]string
		if json.Unmarshal([]byte(line), &raw) != nil {
			continue
		}
		list = append(list, model.VolumeInfo{
			Name:       raw["Name"],
			Driver:     raw["Driver"],
			Mountpoint: raw["Mountpoint"],
		})
	}
	return list, nil
}

// CreateVolume 创建数据卷。
func (s *DockerService) CreateVolume(connectionID int64, name string) (model.CommandResult, error) {
	if !safeNamePattern.MatchString(name) {
		return model.CommandResult{}, fmt.Errorf("卷名称不合法")
	}
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, fmt.Sprintf("volume create %s 2>&1", name))
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("创建数据卷失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// RemoveVolume 删除数据卷。
func (s *DockerService) RemoveVolume(connectionID int64, name string) (model.CommandResult, error) {
	if !safeNamePattern.MatchString(name) {
		return model.CommandResult{}, fmt.Errorf("卷名称不合法")
	}
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, fmt.Sprintf("volume rm %s 2>&1", name))
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("删除数据卷失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// ListComposeProjects 列出 Compose 项目。
func (s *DockerService) ListComposeProjects(connectionID int64) ([]model.ComposeProject, error) {
	priv := detectPrivilege(s.pool, connectionID)
	out, code, err := s.runDocker(connectionID, priv, "compose ls --format json 2>&1")
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return []model.ComposeProject{}, nil
	}
	trimmed := strings.TrimSpace(out)
	if trimmed == "" {
		return []model.ComposeProject{}, nil
	}
	var list []model.ComposeProject
	if json.Unmarshal([]byte(trimmed), &list) != nil {
		return []model.ComposeProject{}, nil
	}
	return list, nil
}

// ComposeUp 写入 Compose 文件并后台启动。
func (s *DockerService) ComposeUp(connectionID int64, spec model.ComposeSpec) (model.CommandResult, error) {
	name := strings.TrimSpace(spec.Name)
	if !safeNamePattern.MatchString(name) {
		return model.CommandResult{}, fmt.Errorf("项目名称只能包含字母、数字、下划线、点与短横线")
	}
	if strings.TrimSpace(spec.Content) == "" {
		return model.CommandResult{}, fmt.Errorf("Compose 内容不能为空")
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 权限，无法部署 Compose", priv.User)
	}
	dir := "/opt/sshgo/compose/" + name
	if _, code, _ := runSystemCommand(s.pool, connectionID, priv, fmt.Sprintf("mkdir -p %s", shellQuote(dir))); code != 0 {
		return model.CommandResult{}, fmt.Errorf("创建 Compose 目录失败")
	}
	composePath := dir + "/docker-compose.yml"
	if err := s.writeSystemFile(connectionID, priv, composePath, spec.Content); err != nil {
		return model.CommandResult{}, err
	}
	out, code, err := runSystemCommand(s.pool, connectionID, priv, fmt.Sprintf("docker compose -f %s up -d 2>&1 || docker-compose -f %s up -d 2>&1", shellQuote(composePath), shellQuote(composePath)))
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("Compose 部署失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// ComposeDown 停止并移除 Compose 项目。
func (s *DockerService) ComposeDown(connectionID int64, name string) (model.CommandResult, error) {
	if !safeNamePattern.MatchString(name) {
		return model.CommandResult{}, fmt.Errorf("项目名称不合法")
	}
	priv := detectPrivilege(s.pool, connectionID)
	if !priv.CanManage {
		return model.CommandResult{}, fmt.Errorf("当前账号 %s 没有 Root 权限，无法停止 Compose", priv.User)
	}
	composePath := "/opt/sshgo/compose/" + name + "/docker-compose.yml"
	out, code, err := runSystemCommand(s.pool, connectionID, priv, fmt.Sprintf("docker compose -f %s down 2>&1 || docker-compose -f %s down 2>&1", shellQuote(composePath), shellQuote(composePath)))
	if err != nil {
		return model.CommandResult{}, err
	}
	result := model.CommandResult{Output: out, ExitCode: code}
	if code != 0 {
		return result, fmt.Errorf("Compose 停止失败：%s", strings.TrimSpace(out))
	}
	return result, nil
}

// StartStream 启动容器日志或镜像拉取流，返回 streamId。
func (s *DockerService) StartStream(connectionID int64, kind, target string) (string, error) {
	if strings.TrimSpace(target) == "" {
		return "", fmt.Errorf("目标不能为空")
	}
	return s.startStream(connectionID, kind, target)
}

func (s *DockerService) startStream(connectionID int64, kind, target string) (string, error) {
	if strings.ContainsAny(target, " \t\n'\"`$") {
		return "", fmt.Errorf("目标包含非法字符")
	}
	priv := detectPrivilege(s.pool, connectionID)
	var args string
	switch kind {
	case "log":
		args = fmt.Sprintf("logs -f --tail 200 %s 2>&1", target)
	case "pull":
		args = fmt.Sprintf("pull %s 2>&1", target)
	default:
		return "", fmt.Errorf("不支持的流类型：%s", kind)
	}
	cmd := "docker " + args
	if !priv.IsRoot && priv.CanSudo {
		cmd = "sudo -n " + cmd
	}
	reader, stop, err := s.pool.Stream(connectionID, cmd)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.seq++
	id := fmt.Sprintf("docker-%d-%d", connectionID, s.seq)
	handle := &dockerStream{stop: stop, reader: reader}
	s.streams[id] = handle
	s.mu.Unlock()
	go s.pump(id, kind, handle)
	return id, nil
}

func (s *DockerService) pump(id, kind string, handle *dockerStream) {
	buf := make([]byte, 4096)
	for {
		n, err := handle.reader.Read(buf)
		if n > 0 {
			s.emitEvent(model.StreamEvent{StreamID: id, Kind: kind, Data: string(buf[:n])})
		}
		if err != nil {
			_ = handle.reader.Close()
			s.mu.Lock()
			delete(s.streams, id)
			s.mu.Unlock()
			handle.doneOnce.Do(func() {
				event := model.StreamEvent{StreamID: id, Kind: kind, Done: true}
				if err != io.EOF {
					event.Error = err.Error()
				}
				s.emitEvent(event)
			})
			return
		}
	}
}

// StopStream 停止指定流。
func (s *DockerService) StopStream(streamID string) {
	s.mu.Lock()
	handle := s.streams[streamID]
	delete(s.streams, streamID)
	s.mu.Unlock()
	if handle == nil {
		return
	}
	handle.stopOnce.Do(func() {
		handle.stop()
	})
}

func (s *DockerService) emitEvent(event model.StreamEvent) {
	if s.emit != nil {
		s.emit("docker:stream", event)
	}
}

func (s *DockerService) runDocker(connectionID int64, priv model.PrivilegeInfo, args string) (string, int, error) {
	cmd := "docker " + args
	if !priv.IsRoot && priv.CanSudo {
		cmd = "sudo -n " + cmd
	}
	return s.pool.Run(connectionID, cmd)
}

func (s *DockerService) writeSystemFile(connectionID int64, priv model.PrivilegeInfo, target, content string) error {
	if err := s.files.WriteFileText(connectionID, target, content); err == nil {
		return nil
	}
	if !priv.CanSudo {
		return fmt.Errorf("写入 %s 失败：权限不足", target)
	}
	tmp := fmt.Sprintf("/tmp/sshgo-docker-%d.json", time.Now().UnixNano())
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

func runSystemCommand(pool *remote.Pool, connectionID int64, priv model.PrivilegeInfo, command string) (string, int, error) {
	if priv.IsRoot {
		return pool.Run(connectionID, command)
	}
	if priv.CanSudo {
		return pool.Run(connectionID, "sudo -n sh -c "+shellQuote(command))
	}
	return "", -1, fmt.Errorf("当前账号没有 Root 权限")
}
