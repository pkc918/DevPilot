# DevPilot

[![CI](https://github.com/pkc918/DevPilot/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/pkc918/DevPilot/actions/workflows/ci.yml)
[![Release](https://github.com/pkc918/DevPilot/actions/workflows/release.yml/badge.svg)](https://github.com/pkc918/DevPilot/actions/workflows/release.yml)
[![macOS 13+](https://img.shields.io/badge/macOS-13.0%2B-blue)](https://developer.apple.com/macos/)
[![Windows 10+](https://img.shields.io/badge/Windows-10%2B-0078D4)](https://www.microsoft.com/windows/)
[![Linux](https://img.shields.io/badge/Linux-x64%20%7C%20ARM64-FCC624)](https://kernel.org/)

DevPilot 是一个跨平台桌面端口监控工具，用于查看本机开发服务占用的端口、协议、进程、PID、监听地址和项目目录，并快速关闭不需要的服务。

当前实现基于 Go 和 [mygo](https://github.com/egoist/mygo) 原生 UI，从原 macOS Swift 实现和 Windows Tauri 实现重构而来，支持 macOS、Windows、Linux 三端。应用不包含 WebView、HTML、JavaScript 或 cgo 依赖。

## 功能

- **系统栏速览**：点击 macOS 菜单栏、Windows 通知区域或 Linux StatusNotifierItem 打开项目服务浮层
- **主窗口**：显示端口表格、服务统计、扫描诊断信息、手动刷新与设置入口
- **范围筛选**：切换「项目服务」和「全部端口」
- **协议筛选**：在「全部」、TCP、UDP 之间切换
- **搜索过滤**：支持端口号、进程名、父进程、PID、用户、监听地址和项目路径
- **端口分组**：同一端口的多个监听进程可展开或折叠，详情行可单独关闭
- **进程溯源**：项目服务优先显示非 shell 父进程名，便于识别 `npm`、`pnpm`、`go`、`brew` 等启动器
- **项目路径**：显示工作目录末级名称，悬停查看完整路径，点击在文件管理器中打开，右键可拷贝路径
- **一键终止**：右键服务关闭对应进程，多个进程按 PID 去重后统一处理
- **自动刷新**：默认每 3 秒扫描一次，带 2.5 秒最小间隔，可在设置中关闭
- **手动刷新**：工具栏刷新按钮或 `Cmd/Ctrl + R`
- **设置持久化**：自动刷新开关保存到平台标准用户数据目录下的 `settings.json`
- **更新检查**：通过 GitHub Releases API 获取最新版本，发现新版本后打开官方下载页

## 下载与安装

前往 [Releases](https://github.com/pkc918/DevPilot/releases) 下载对应平台的发布产物：

- macOS：`DevPilot-v<版本>.dmg`，打开后将 `DevPilot.app` 拖入 Applications
- Windows：`devpilot-setup-<版本>-amd64.exe` 或 `devpilot-setup-<版本>-arm64.exe`
- Linux：`devpilot-<版本>-linux-<架构>.tar.gz`，以及对应的 `.deb` 和 `.rpm` 包

macOS 也可以使用 Homebrew 安装：

```bash
brew install --cask pkc918/tap/devpilot
```

## 三端实现

| 平台 | 端口扫描 | 进程信息 | 终止方式 |
| --- | --- | --- | --- |
| macOS | `lsof -iTCP -sTCP:LISTEN -iUDP` | `lsof` 解析可执行文件、工作目录、用户和父进程 | 对去重后的 PID 发送 `SIGTERM` |
| Linux | `/proc/net/tcp`、`tcp6`、`udp`、`udp6` 与 socket inode 映射 | `/proc/<pid>` 读取命令、可执行文件、工作目录、父进程和 UID | 对去重后的 PID 发送 `SIGTERM` |
| Windows | IP Helper API 的 `GetExtendedTcpTable` 和 `GetExtendedUdpTable` | Toolhelp 快照、进程令牌、PEB 工作目录读取，并兼容 WOW64 目标进程 | 使用 `taskkill /PID <pid> /T`，失败后追加 `/F` |

主窗口保留关闭后隐藏到托盘的行为。托盘创建失败时，关闭主窗口会直接退出应用，避免留下无界面的后台进程。macOS 保留 Dock 图标，与 Swift 原应用一致。

## 项目结构

```text
main.go                 应用入口、单实例、窗口与托盘生命周期、菜单
model.go                端口模型、筛选、排序、分组、统计和分类规则
appstate.go             应用状态、刷新周期、终止流程、设置与更新状态
scanner*.go             三端端口扫描与系统进程解析
terminate_unix.go       Unix 进程终止
identity_*.go           平台用户身份信息
platform.go             文件管理器、剪贴板和外部链接集成
settings.go             设置加载与原子写入
update.go               GitHub Releases 更新检查
icons.go                图标资源、进程品牌识别和托盘图标生成
ui_*.go                 主窗口、设置弹层、托盘浮层和主题
resources/              应用图标与进程品牌图标
web/                    Nuxt 4 官网与 Vercel 部署配置
.github/workflows/       测试、三端构建和标签发布工作流
```

与原 macOS 和 Windows 实现的对应关系如下：

| 原实现 | mygo 重构 |
| --- | --- |
| `DevPilotApp.swift` | `main.go`、`ui_tray.go` |
| `ContentView.swift` | `ui_main.go`、`ui_components.go` |
| `SettingsView.swift` | `ui_settings.go`、`settings.go` |
| `PortUsage.swift` | `model.go` |
| `PortMonitorStore.swift` | `appstate.go` |
| `PortScanner.swift` | `scanner_darwin.go`、`scanner_lsof.go` |
| `UpdateController.swift` | `update.go` |
| `windows/src-tauri/src/scanner.rs` | `scanner_windows.go`、`scanner_wintable.go` |

## 运行要求

- 开发工具：Go 1.27.5 或更高版本，原生 UI 项目不需要 Bun 或 Node.js
- macOS：macOS 13 或更高版本，支持 Apple Silicon 与 Intel
- Windows：Windows 10 或 11，支持 x64 与 ARM64，原生 UI 不需要 WebView2 Runtime
- Linux：x64 或 ARM64，需要 GTK 4.14 或更高版本，原生 UI 不需要 WebKitGTK

Linux 托盘依赖桌面面板支持 StatusNotifierItem。KDE Plasma 和多数现代面板默认支持。GNOME 需要安装 AppIndicator 扩展后才能显示托盘图标。系统栏不可用时，仍可通过应用菜单或桌面入口打开主窗口。

## 开发与测试

```bash
go tool mygo dev
go test ./...
go tool mygo vet
```

测试覆盖端口模型、筛选搜索、分组展开、三端解析器、设置持久化、更新检查、应用状态、主窗口交互、托盘视图、最小窗口布局和真实平台监听器扫描与终止。macOS 和 Linux 的集成测试会启动临时 TCP 监听进程，验证扫描结果、项目服务分类和进程终止。

## 构建

生成 macOS、Windows 和 Linux 构建：

```bash
go tool mygo build -platform darwin/universal,windows/amd64,linux/amd64
```

产物写入 `build/`，该目录不纳入 Git 跟踪：

- macOS：通用架构 `DevPilot.app` 和 DMG，DMG 与签名在 macOS 上生成
- Windows：x64 `DevPilot.exe` 和 NSIS 安装程序。Windows 上 MyGo 会自动下载 NSIS；macOS 和 Linux 需要预装 NSIS 才生成本地安装程序
- Linux：可执行文件、`.desktop` 入口、`.tar.gz` 归档、`.deb`、`.rpm` 和 `PKGBUILD`

如只需 Windows ARM64 或 Linux ARM64，可将目标加入 `-platform`，例如：

```bash
go tool mygo build -platform windows/arm64,linux/arm64
```

为标签构建时，可以通过 `-version` 同时更新安装包元数据和应用内显示的版本：

```bash
go tool mygo build -platform darwin/universal -version v0.2.4
```

## CI 与发布

- [CI](.github/workflows/ci.yml) 在推送到 `main`、Pull Request 和手动触发时运行，检查 Go 格式与模块文件，在 macOS、Windows、Linux 上执行测试和 MyGo Vet，并构建 macOS 通用 DMG、Windows x64/ARM64 安装程序以及 Linux x64/ARM64 安装包；同时测试、类型检查并构建 `web/` 官网
- [Release](.github/workflows/release.yml) 在推送 `vX.Y.Z` 标签时运行，将标签版本注入三端安装包并更新 macOS 构建号，发布 GitHub Release，并更新 Homebrew Cask 的版本号和 DMG 校验值

## 官网

官网位于 `web/`，使用 Nuxt 4，可直接部署到 Vercel。Vercel 项目的 Root Directory 设置为 `web`，其余使用 Nuxt.js 默认配置。

```bash
pnpm --dir web install --frozen-lockfile
pnpm --dir web dev
pnpm --dir web test
pnpm --dir web typecheck
pnpm --dir web build
```

## 项目服务分类

端口被归入「项目服务」需要同时满足以下条件：

1. 协议为 TCP，状态为 `LISTEN`
2. 监听本地地址，包括 `localhost`、`*`、`0.0.0.0`、`::`、`[::]`、`::1`、`[::1]` 和 `127.*`
3. PID 大于 0，且进程属于当前用户
4. 可执行文件不在该系统对应的系统或应用安装目录中

macOS 排除 `/Applications/`、`~/Applications/`、`/usr/sbin/`、`/usr/libexec/`、`/sbin/`、`/System/Library/`、`/System/Applications/` 和 `/Library/Apple/`。

Linux 排除 `/usr/sbin/`、`/usr/libexec/`、`/sbin/`、`/lib/systemd/`、`/snap/` 和 `/var/lib/`。

Windows 在存在工作目录时以工作目录判断项目归属，排除 Windows、Program Files、ProgramData 和 AppData 目录。工作目录缺失时排除上述系统安装根目录。这个规则与原 Windows 实现一致，因此项目目录中的进程即使可执行文件位于 `Program Files`，也会被识别为项目服务。

UDP 端口会显示在「全部端口」范围中，但不会计入项目服务。

## 更新机制

原 Swift 版本使用 Sparkle。跨平台重构使用 GitHub Releases API 检查最新版本，比较当前版本与 `tag_name`，并在发现更新时显示下载入口。打开链接前会验证地址必须属于 `https://github.com/pkc918/DevPilot/releases`。

这种实现不依赖 macOS 专用的 Sparkle 框架或签名 appcast，可在 macOS、Windows、Linux 上使用同一套逻辑。

## 终止语义

- 关闭单个详情行时只终止该行对应进程
- 关闭分组行时终止该端口下所有去重后的 PID
- Unix 平台发送 `SIGTERM`，不强制杀死进程
- Windows 优先执行 `taskkill /T`，失败时执行 `taskkill /T /F`
- 终止操作完成后等待 400 毫秒并重新扫描端口状态
