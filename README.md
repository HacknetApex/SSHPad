# sshGO

sshGO 是一款面向 Windows 桌面端的免费开源 SSH 管理与运维面板，基于 Go + Wails v3 + Vue 3 + TypeScript 构建。本地直连目标 SSH 服务器，不经过任何中转，连接数量不设上限，无需登录账号。

> sshGO 是独立开源品牌，与极目 / GMSSH / 宝塔 / 1Panel 无任何关联。

## 功能列表

- SSH 连接管理（连通性检测、密码/私钥认证、本地 SQLite 加密存储、无数量上限）
- 多标签终端（xterm.js，窗口自适应、复制粘贴、exit 自动关闭）
- 服务器监控面板（CPU / 内存 / 磁盘实时采集、系统信息、进程与服务管理）
- 面板安装入口（宝塔 / 1Panel 等一键安装命令生成，仅展示不执行）
- 图形化 SSH 操作（12 条预置运维快捷命令、SFTP 文件浏览/上传/下载/重命名/删除/新建文件夹）
- 版本更新检查（启动后异步检查 + 设置页手动检查）、暗色模式
- 完全免费、独立开源，无账号体系、无中转服务器

## 构建方法

环境要求：Go 1.24+、Node.js 18+、Wails v3 CLI、NSIS 3.x。

```bash
# 安装依赖
cd frontend && npm install && cd ..

# 开发模式
wails3 dev

# 生产构建
wails3 build

# 打包 NSIS 安装包
wails3 package GOOS=windows
```

## 安装包位置

`bin/sshGO-x64-installer.exe`

## 版本号规则

版本号格式为 `YY.M.D`（年.月.日），例如 `26.12.6` 表示 2026 年 12 月 6 日。版本号集中定义于 `internal/version/version.go`。

## 独立开源声明

sshGO 是独立开源项目，与极目、GMSSH、宝塔面板、1Panel 及其所属公司无任何关联，也未获得其授权或背书。
