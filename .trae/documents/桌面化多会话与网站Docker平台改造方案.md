# sshGO 桌面化多会话 + 网站/Docker 平台改造方案（V2.0 工程修订版）

## Context

当前 sshGO 是「左侧导航 + 单页面」结构。本次改造升级为接近桌面操作系统的体验：

- 顶层浏览器式标签，每个标签 = 一台服务器的一个会话桌面；同一台机器只允许一个会话标签；另设固定「主控桌面」承载连接管理与全局设置。
- 每个桌面有独立壁纸和桌面图标（此电脑、回收站、网站管理、Docker、监控、文件、终端、快捷命令等）。
- 点击图标后，在该桌面内以可拖拽、可缩放、可最小化/最大化、可层叠的窗口打开功能。
- 多套内置主题（不使用 Windows/macOS 等品牌名）。
- 此电脑/回收站映射远端服务器；回收站删除可恢复。
- 网站管理覆盖 Nginx 站点、域名、PHP-FPM、Let's Encrypt SSL、MySQL。
- Docker 覆盖安装、1ms 镜像加速、容器/镜像/网络/卷、Compose、实时日志。
- 重启后恢复非终端窗口，终端窗口显示为未连接占位。

## 总体架构

### 1. 顶层会话标签
- 标签集合：固定「主控桌面」+ 每个服务器会话一个标签。
- `openDesktop(connectionId)` 以 `connectionId` 查重：已存在则激活，不存在才新建，确保一台机器只有一个会话桌面。
- 关闭会话标签时清理该桌面所有窗口状态、终端会话实例与日志监听流，防止内存泄漏。
- 顶栏：品牌、桌面标签条（横向滚动、在线状态点）、新建会话「+」、主题快速切换、设置入口。
- 彻底移除左侧导航，所有功能入口收敛到桌面图标与主控桌面。

### 2. 桌面与窗口管理器
状态模型：每个桌面保存 `windows: WindowState[]`，字段：`id / kind / title / x / y / w / h / z / minimized / maximized / prevRect / payload`。

拖拽与缩放（防卡顿核心）：
- 标题栏使用 `pointerdown + setPointerCapture` 拖拽。
- 高频拖拽/缩放期间（`isResizing = true`）只改 DOM 内联样式（`transform / width / height`），绝对不触发 Vue 深度响应式更新；`pointerup` 后一次性提交最终坐标到响应式状态。
- 窗口约束在桌面可视区域内，不允许拖出边界；设置最小尺寸。

终端适配（xterm 核心）：
- 拖拽/缩放期间绝对禁止调用 `term.fit()`。
- `pointerup` 后通过 `ResizeObserver` 或 `setTimeout(50ms)` 防抖再调用 `fitAddon.fit()`，避免内容错位或卡顿。

任务栏与保活：
- 桌面底部窗口任务栏列出当前桌面所有窗口，支持点击恢复/聚焦。
- 终端窗口使用 `v-show` 保活，避免切换桌面时重建 xterm；其他窗口关闭时彻底销毁。

异步加载：
- `registry.ts` 使用 `defineAsyncComponent` 映射 `kind → 组件`，非当前打开的窗口代码不进入首包，严控包体积。

### 3. 主题系统
- `frontend/src/themes.ts` 定义 5 套：深空蓝、石墨黑、深海青、晨曦白、暖纸白；每套含 CSS 变量、壁纸渐变、是否暗色、xterm 调色板。
- 通过 `document.documentElement.style.setProperty` 注入 CSS 变量与 `data-theme`；暗色主题同时加 `html.dark` 以启用 Element Plus 暗色。
- `localStorage['sshgo-theme']` 记忆；`TerminalTab.vue` 从 CSS 变量读取 xterm 主题，并在主题变化时实时更新 `term.options.theme`。

### 4. 持久化机制
- `localStorage['sshgo-desktops-v1']`：桌面及窗口几何、kind、payload。
- 状态变化后防抖 300ms 写入，避免频繁写盘。
- 启动时先加载连接列表，过滤已删除连接对应的桌面与窗口。
- 终端窗口只恢复几何位置并强制标记 `disconnected`（显示「重新连接」占位，不自动重连）；非终端窗口完整恢复几何与状态。

### 5. 权限探测与防呆（全局）
- 新建 `internal/priv/priv.go`（或复用现有服务）：探测 `id -u`、`sudo -n true`，返回 `PrivilegeInfo{IsRoot, HasPasswordlessSudo, CanManageSystem}`。
- 网站管理、Docker 安装/镜像加速、写 `/etc/*` 等操作前先探测；无权限时前端将管理入口置灰并显示 Lock 状态与「需要 Root 权限」，严禁让用户点击后满屏报错。
- 提权统一使用 `sudo -n`，失败立即返回明确文案，不挂起等待密码。

## 分阶段实施

### 阶段 1：桌面壳 + 窗口管理器 + 主题
新增前端：
- `frontend/src/themes.ts`
- `frontend/src/desktop/types.ts`、`desktopStore.ts`、`persistence.ts`、`registry.ts`
- `frontend/src/components/desktop/TopTabBar.vue`、`Desktop.vue`、`WindowFrame.vue`、`DesktopIcon.vue`、`Taskbar.vue`
- `frontend/src/views/desktop/MasterDesktop.vue`、`ServerDesktop.vue`
- `frontend/src/windows/*Window.vue` 包装层（先接 Connections/Settings/Panel/Files/Terminal/QuickCommands）

改造：
- `App.vue` 重写为顶栏 + 激活桌面。
- `store.ts` 保留 appInfo/updateState/monitorState，桌面会话状态迁移到 `desktopStore.ts`。
- `main.css` 改为多主题 CSS 变量与桌面/窗口样式。
- `ConnectionsView.vue` 的「连接」改为 `openDesktop(conn)`。
- `SettingsView.vue` 新增主题选择卡片。
- `TerminalTab.vue` 主题动态化。

验收：多会话标签唯一、拖拽/缩放/最小化/最大化/层叠、主题切换与重启记忆、非终端窗口恢复、终端窗口显示未连接占位。

### 阶段 2：此电脑 / 回收站 / 文件窗口
后端：
- `internal/model/files.go` 新增 `DiskPartition`、`TrashItem`。
- `internal/services/file_service.go` 新增：
  - `ReadFileText / WriteFileText`（1MB 上限，供配置/Compose 复用）
  - `DiskPartitions(connectionID)`：解析 `df -Pk`，过滤伪文件系统，返回挂载点/容量/使用率
  - 回收站：`~/.sshgo-trash/<时间戳-id>/` + `manifest.jsonl`；`MoveToTrash / ListTrash / RestoreTrash / PurgeTrash / EmptyTrash`，manifest 读写加互斥保护
- 防暴雷：删除前判断大小，>100MB 时前端弹窗警告并建议直接彻底删除，避免跨文件系统移动长时间卡死。

前端：
- 从 `FilesView.vue` 抽出 `components/FileBrowser.vue`（props：connectionId、initialPath）与 `QuickCommandsPanel.vue`。
- 新增 `views/windows/ThisPcWindow.vue`、`RecycleBinWindow.vue`、`FilesWindow.vue`、`QuickCommandsWindow.vue`。
- 文件删除改为移入回收站；回收站提供恢复/彻底删除/清空。

验收：删除进回收站、恢复原位、彻底删除、清空；此电脑展示磁盘并可进入目录；大文件有警告。

### 阶段 3：网站管理
后端：
- `internal/model/website.go`：`WebServerInfo`、`SiteInfo`、`SiteSpec`、`DatabaseSpec`。
- `internal/website/`：探测（nginx/apache、PHP 版本、mysql、certbot、root/sudo）、Nginx 配置生成、MySQL 语句生成。
- `internal/services/website_service.go`：`Detect / ListSites / GetSiteConfig / CreateSite / DeleteSite / ReloadNginx / CreateDatabase`。
- 安全回滚：写配置优先 SFTP，权限不足用 `sudo -n tee`；`nginx -t` 失败自动回滚配置。
- 权限防呆：无 root/免密 sudo 时返回 `CanManage=false`，前端置灰锁定。
- `main.go` 注册 `WebsiteService`。

前端：`views/windows/WebsiteWindow.vue`（服务探测卡片、站点表格、新建站点对话框：域名/根目录/PHP 版本/SSL 邮箱/数据库、配置查看、重载、删除）。

验收：识别 Nginx、建站、`nginx -t` 通过后 reload、删除仅限 sshGO 站点、PHP/SSL/数据库按选项生成；无权限时入口锁定。

### 阶段 4：完整 Docker 平台
后端：
- `internal/model/docker.go`、`internal/model/stream.go`。
- `internal/docker/`：安装、`/etc/docker/daemon.json` 合并、容器/镜像/网络/卷命令封装、Compose 命令。
- `internal/services/docker_service.go`：`Detect / Install / ConfigureMirrors / ListContainers / ContainerAction / ListImages / PullImage / RemoveImage / 网络卷 CRUD / Compose List-Up-Down / StartStream / StopStream`。
- 镜像加速默认写入 `https://docker.1ms.run` 等。
- 流式安全：窗口关闭必须调用 `StopStream`；后端 EOF 或错误必须发送 `done` 事件并清理会话表，防日志流泄漏。
- `main.go` 注册 `docker:stream` 事件与 `DockerService`。

前端：`views/windows/DockerWindow.vue`：概览（安装/镜像加速）、容器（列表+操作+日志抽屉）、镜像（拉取进度）、网络、卷、Compose（YAML 编辑 + up/down）。日志抽屉监听 `docker:stream`，按 streamId 过滤。

验收：安装 Docker、写入 1ms 加速并重启、容器启停删、实时日志、拉镜像、Compose 起停；无权限时安装/加速入口锁定。

### 阶段 5：体验优化与交付
- 恢复标签时过滤已删除连接并提示。
- 快捷键：Ctrl+T 新建会话、Ctrl+W 关闭会话、Ctrl+Tab 切换会话。
- 标签/任务栏溢出滚动、在线状态点、桌面服务器概览小组件。
- 体积红线：抽查包体积确保 < 15MB；若重型业务超标，评估后端纯命令行化、减少前端解析库，禁止引入大型 YAML/Markdown 编辑器。
- 更新 README 功能列表。
- 最终打包并报告 `bin/sshGO-x64-installer.exe` 实际大小。

每个阶段完成后执行中文 git commit 并打包报告体积。

## 关键后端接口草案

```go
// FileService
ReadFileText(connectionID int64, path string) (string, error)
WriteFileText(connectionID int64, path, content string) error
DiskPartitions(connectionID int64) ([]model.DiskPartition, error)
MoveToTrash(connectionID int64, target string) (string, error)
ListTrash(connectionID int64) ([]model.TrashItem, error)
RestoreTrash(connectionID int64, trashPath string) (string, error)
PurgeTrash(connectionID int64, trashPath string) error
EmptyTrash(connectionID int64) error

// 权限探测
GetPrivilege(connectionID int64) (model.PrivilegeInfo, error)

// WebsiteService
Detect(connectionID int64) (model.WebServerInfo, error)
ListSites(connectionID int64) ([]model.SiteInfo, error)
GetSiteConfig(connectionID int64, configPath string) (string, error)
CreateSite(connectionID int64, spec model.SiteSpec) (model.CommandResult, error)
DeleteSite(connectionID int64, configPath string) (model.CommandResult, error)
ReloadNginx(connectionID int64) (model.CommandResult, error)
CreateDatabase(connectionID int64, spec model.DatabaseSpec) (string, error)

// DockerService
Detect(connectionID int64) (model.DockerInfo, error)
Install(connectionID int64) (model.CommandResult, error)
ConfigureMirrors(connectionID int64, mirrors []string) (model.CommandResult, error)
ListContainers(connectionID int64, all bool) ([]model.ContainerInfo, error)
ContainerAction(connectionID int64, id, action string) (model.CommandResult, error)
StartStream(connectionID int64, kind, target string) (string, error)
StopStream(streamID string)
// 网络/卷/Compose 同理
```

## 主要风险与处理（V2.0 工程防线）
- 窗口拖拽/缩放引发 xterm 崩溃或卡顿：高频期间只动 DOM 样式，不触发 Vue 深度响应；结束后防抖再 `fitAddon.fit()`。
- 包体积超标：`registry.ts` 必须使用 `defineAsyncComponent`；重型能力后端命令行化，禁止引入大型编辑器依赖。
- 权限报错满屏飞：操作 `/etc/nginx`、Docker 前先探测 `sudo -n true`；无权限直接置灰锁定，不允许点进去看报错。
- 回收站阻塞主线程：删除 >100MB 文件时警告并建议直接彻底删除。
- 流式日志泄漏：窗口关闭必须 `StopStream`；后端 EOF/错误必须发 `done` 并清理会话表。
- 恢复失效：启动时过滤已删除连接；终端窗口恢复为「重新连接」占位。
- 会话唯一：所有入口统一走 `openDesktop` 查重。
- certbot/mysql 交互：全部非交互参数；MySQL 凭据走临时 defaults 文件并在结束后删除。

## 验证
1. `go build .`、`go test ./...`（`go build ./...` 因 build/ios 报错属既有现象）。
2. `cd frontend; npm run build`（vue-tsc 类型检查）。
3. `wails3 package GOOS=windows`（PATH 含 Go bin 与 NSIS），记录安装包体积。
4. 启动冒烟：进程存活、窗口标题 sshGO、多桌面/窗口拖拽缩放、主题切换、重启恢复非终端窗口。
5. 远端流程（需可达 Linux 主机）：建站（Nginx/PHP/SSL/MySQL）→ `nginx -t` → reload → 访问验证；Docker 安装 → 1ms 加速 → 拉镜像 → 运行容器 → 实时日志 → Compose。
6. 无权限账号验证：网站/Docker 入口应显示锁定与「需要 Root 权限」提示。
