# Digital Wellbeing

[中文](README.md) | [English](README.en.md)

[![Release](https://img.shields.io/github/v/release/kasamorin/digital-wellbeing)](https://github.com/kasamorin/digital-wellbeing/releases)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](COPYING)

一个轻量级的番茄工作法休息提醒工具，帮你专注工作、按时休息，并统计每天的专注时长。

> **注意：** 本项目完全由 AI 开发。当前稳定版为 **v2.3.3**。旧 C/C++ 实现保留在 `v1.x` tag 与 Git 历史中。
> v2.3.3 将 MyGo 升级到 v1.0.0-beta.19，并把源码整理到 `cmd/digital-wellbeing/`；CLI 与 GUI 功能对等或更强：
> 可读写五项设置并输出 14 天逐日明细。

## 工作原理

- **工作计时器**（默认 25 分钟）—— 专注时段，桌面无窗口
- **预通知**：工作结束前 5 分钟通过 D-Bus 桌面通知提醒
- **全屏休息覆盖窗口**：工作时间结束时弹出
  - 大字号倒计时（MM:SS），按截止时间计算，不随重绘漂移
  - "跳过休息"按钮和可配置的结束快捷键（默认 `Ctrl+Q`，可选 `Esc` 或仅按钮）；跳过只关窗口，不影响周期
  - 始终置顶、不显示在任务栏（X11 下置顶有效，Wayland 由合成器决定）
- 循环重复，直到从托盘退出或收到 SIGTERM/SIGINT
- 单实例：重复启动会直接退出，避免两个计时器同时弹窗
- 首次运行自动写入 XDG 自启动项；之后尊重用户/系统的选择
- **统计**：每次完成工作期、每次跳过休息都追加一条事件，可在 GUI 或 CLI 中查看

KISS 有两层含义：开发层保持模块清晰、标准化、易维护；使用层做到安装简单、
界面够用、错误可读。新增功能必须同时服务这两层。

## 依赖

- **运行**：Linux 桌面，GTK 4 运行库（`libgtk-4-1` / `gtk4`）、D-Bus 通知服务
- **从源码构建**：Go 1.27.3 或更新版本
- 通知走 `org.freedesktop.Notifications`；构建与运行都不需要 cgo

## 安装

### Release 通用压缩包（推荐，跨发行版）

[Releases](https://github.com/kasamorin/digital-wellbeing/releases) 提供两个架构的压缩包：

| 架构 | 压缩包 |
|------|--------|
| x86_64 | `digital-wellbeing-2.3.3-linux-amd64.tar.gz` |
| aarch64 | `digital-wellbeing-2.3.3-linux-arm64.tar.gz` |

**`install.sh` 是 Release 中单独提供的配套脚本，不在压缩包内部。** 请把对应架构的
`.tar.gz` 和 `install.sh` 下载到同一目录，然后：

```bash
sha256sum -c digital-wellbeing-2.3.3-linux-amd64.tar.gz.sha256
sha256sum -c install.sh.sha256
sh install.sh ./digital-wellbeing-2.3.3-linux-amd64.tar.gz
```

如果 `install.sh` 和压缩包在同一目录，直接 `sh install.sh` 也会自动识别当前机器架构。
脚本以当前用户安装到 `~/.local/digital-wellbeing.app`，命令链接放在 `~/.local/bin`，
桌面入口放在 `~/.local/share/applications`，不需要 root。卸载用 `sh install.sh --uninstall`。

### Debian / Ubuntu

```bash
sudo apt install ./digital-wellbeing_2.3.3_amd64.deb
```

### Fedora / RHEL 系

```bash
sudo dnf install ./digital-wellbeing-2.3.3-1.x86_64.rpm
```

### Arch Linux（推荐：直接安装 Release 包）

Release 提供 x86_64 的 `digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst`，可直接安装：

```bash
sha256sum -c digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst.sha256
sudo pacman -U ./digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst
```

包在 CI 中用 `archlinux:base-devel` 容器对打包配置执行 `makepkg` 得到，
声明依赖 `gtk4`，安装内容与本地构建完全一致。

如果想自己构建，本地 `build/linux-amd64/` 里已有 `PKGBUILD`、对应 tarball 和两张图标：

```bash
cd build/linux-amd64
makepkg -si
# 只打包不安装：makepkg
```

从 Release 自行构建时，下载 `PKGBUILD-x86_64`、同架构 tarball 和
`digital-wellbeing-256x256.png` / `digital-wellbeing-512x512.png` 到同一目录，
改名为 `PKGBUILD` 后同样执行 `makepkg -si`。aarch64 请使用通用 tarball：
Arch Linux 官方上游只发布 x86_64 包。

### Gentoo

仓库中提供 ebuild：`gentoo/app-misc/digital-wellbeing/digital-wellbeing-2.3.3.ebuild`。
把它放进本地 overlay，再让 Portage 从 Release 自动获取 vendor tarball：

```bash
mkdir -p /var/db/repos/local/app-misc/digital-wellbeing
cp gentoo/app-misc/digital-wellbeing/*.ebuild /var/db/repos/local/app-misc/digital-wellbeing/
emerge --ask app-misc/digital-wellbeing
```

ebuild 目前标记为 `~amd64 ~arm64`，需要接受 testing 关键字。
运行时依赖为 `x11-libs/gtk+:4`，Go 依赖由 `${P}-vendor.tar.xz` 离线提供。

其他发行版（如 Alpine、openSUSE 等）暂不提供官方包，可自行用通用 tarball 或源码打包。

### 从源码构建

```bash
# 只编译可执行文件
go build -o digital-wellbeing ./cmd/digital-wellbeing

# 用 MyGo 产出 tarball + install.sh + deb + rpm + PKGBUILD（输出在 build/linux-<arch>/）
go tool mygo build -platform linux/amd64
```

MyGo 通过 `mygo.json` 的 `main` / `icon` 字段定位入口包和图标，交叉编译不需要 cgo，
因此在 x86_64 上也能生成 aarch64 包。

## 使用方法

```bash
digital-wellbeing              # 正常运行，日志写到 stderr
digital-wellbeing --help       # 显示帮助
digital-wellbeing --daemon     # 兼容旧参数，已废弃（始终前台运行）
digital-wellbeing stats        # 最近 7 天统计（只读）
digital-wellbeing stats today  # 今日统计
digital-wellbeing stats all    # 全部历史统计
digital-wellbeing stats days   # 最近 14 天逐日明细表
digital-wellbeing config              # 查看全部设置
digital-wellbeing config show         # 同上
digital-wellbeing config set <键> <值> # 修改单项设置
```

CLI 与 GUI 功能对等或更强：GUI 设置窗口能改的每一项，命令行都能查看和修改，
统计明细也能在脚本里直接读取。所有子命令在 MyGo 启动前执行，无需图形环境，
输出不混入托盘日志。退出码：0 成功，1 读/写失败，2 参数错误；错误走 stderr。

托盘图标菜单：

- **设置...**：打开设置窗口（时长、结束休息快捷键、开机自启、语言）
- **统计...**：打开统计窗口（14 天柱状图 + 每日明细，支持滚轮滚动）
- **退出**：结束循环并退出

### 设置

可通过托盘的设置窗口，也可用命令行：

```bash
digital-wellbeing config set workMinutes 30
digital-wellbeing config set breakMinutes 5
digital-wellbeing config set endBreakKey ctrl+q     # ctrl+q | esc | button
digital-wellbeing config set openAtLogin true       # true | false
digital-wellbeing config set language zh-Hans       # system | en | zh-Hans
```

`config` / `config show` 以稳定的 `key=value` 形式打印五项当前值，方便脚本解析：

```
workMinutes=25
breakMinutes=5
endBreakKey=ctrl+q
openAtLogin=false
language=system
```

时长输入只接受 1–1440 的整数；填错会在窗口内提示具体规则、在 CLI 返回退出码 2，
都不会写入坏配置。保存后时长从**下一个工作期**开始生效；结束休息快捷键立即生效；
开机自启和语言写入与 GUI 相同的 XDG 文件，对正在运行的实例在下次启动时生效
（其中语言在 GUI 里通过 MyGo 保存时会即时切换界面）。

"结束休息"可选 `Ctrl+Q`（默认）、`Esc` 或"仅按钮"。"仅按钮"下必须点击"跳过休息"按钮，
避免全屏休息被误触的按键绕过。

配置文件仍可直接编辑：`~/.config/digital-wellbeing/config.json`（遵循 `XDG_CONFIG_HOME`，首次运行自动生成）：

```json
{
  "workMinutes": 25,
  "breakMinutes": 5,
  "endBreakKey": "ctrl+q"
}
```

| 键 | 默认值 | 有效范围 |
|----|--------|----------|
| `workMinutes` | 25 | 1–1440 |
| `breakMinutes` | 5 | 1–1440 |
| `endBreakKey` | `ctrl+q` | `ctrl+q` / `esc` / `button` |

配置文件缺失、格式错误或值越界时会回退到默认值，不会阻止启动；旧配置缺少 `endBreakKey` 时会补上默认值。
需要 systemd 管理的用户可自行编写用户单元，`ExecStart=` 指向本机实际二进制路径即可。

### 统计功能

统计只记录两类事件，写入 `~/.local/share/digital-wellbeing/history.jsonl`（遵循 `XDG_DATA_HOME`）：

| 事件 | 触发时机 | 字段 |
|------|----------|------|
| `done` | 工作期跑满、进入休息的那一刻 | 时间戳 + 工作分钟数 |
| `skipped` | 点击"跳过休息"或按配置的结束快捷键 | 时间戳 |

- 工作期跑满就记 `done`，即使随后跳过休息；跳过是合法操作，不影响专注时长。
- 跳过次数单独统计，不计入番茄数和专注分钟。
- 文件按行追加；坏行会跳过，文件损坏不影响提醒本身。
- GUI 固定显示最近 14 天：蓝色柱高是当天专注分钟，柱顶琥珀色短条是当天跳过次数；下方表格给出日期、完成数、分钟数、跳过数与合计。窗口内容支持滚轮滚动，不必拉大窗口即可看全。
- `stats [today|week|all]` 输出三行：完成数、专注分钟、跳过数，默认 `week`。
- `stats days` 输出与 GUI 明细表一致的 14 天逐日数据（制表符分隔，含合计行），与柱状图口径完全相同。

统计只读，不提供编辑、删除、目标设定或导出。

## 国际化 (i18n)

使用 MyGo 的 ARB 风格 JSON 目录，位于 `locales/`：`en.json` 是源语言，`zh-Hans.json` 是简体中文本地化。
默认跟随系统语言，也可在设置窗口中选择"跟随系统 / English / 简体中文"。CLI 按 `LC_ALL` / `LANG` 的 `zh` 前缀选择中文。添加消息后运行：

```bash
go tool mygo i18n check .   # 校验目录是否完整
go tool mygo generate .     # 重新生成 locales/catalog_gen.go
```

## 项目结构

```text
.
├── cmd/digital-wellbeing/             # Go 入口包（源码与内嵌图标）
│   ├── main.go                        # 入口、全屏覆盖窗口、托盘、通知与记录点
│   ├── cli.go / cli_test.go           # CLI 路由与 config 设置子命令
│   ├── platform_settings.go           # 开机自启与语言的 XDG 文件读写（GUI/CLI 同源）
│   ├── settings.go / settings_test.go # 设置窗口、信号化表单与校验
│   ├── state.go / state_test.go       # 工作/休息状态机（可注入时钟，便于单测）
│   ├── stats.go / stats_test.go       # 统计事件存储、日期聚合与 stats CLI
│   ├── stats_ui.go                    # 统计窗口、滚动容器与柱状图
│   ├── config.go / config_test.go     # XDG 配置文件读写与范围校验
│   └── resources/icon.png             # 托盘与打包共用的唯一图标（go:embed）
├── locales/                     # MyGo 消息目录及生成的类型化访问器
├── gentoo/                      # Gentoo ebuild
├── docs/PACKAGING.md            # 打包与发布说明
├── .github/workflows/           # CI 与 Release 流水线
├── mygo.json                    # MyGo 元数据（main / icon / 打包格式 / 版本）
├── digital-wellbeing.desktop    # 桌面入口
├── go.mod / go.sum              # Go 模块与工具依赖
├── AGENTS.md                    # AI agent 规则（CLAUDE.md 指向它）
├── README.md / README.en.md     # 中文默认说明与英文翻译
└── COPYING                      # GPLv3 许可证
```

更多打包细节见 [`docs/PACKAGING.md`](docs/PACKAGING.md)。

## 开发

```bash
go test ./...               # 单元测试（配置、状态机、设置校验、统计聚合、CLI）
go vet ./...                # 静态检查
go tool mygo vet .          # MyGo UI 生命周期检查
gofmt -l .                  # 格式检查
```

推送到 `main` 或针对 `main` 的 PR 会自动运行同一组检查，并在合并前给出状态。
从 MyGo 0.x 迁移代码时可用 `go tool mygo migrate-ui .` 预览、`go tool mygo migrate-ui -write .` 应用机械改写，
再人工处理信号化和绘制 API。提交信息遵循 Conventional Commits，小粒度提交且不必逐次征询确认。
新增 GUI 能力时必须同步补齐 CLI，保持两者对等。AI agent 说明见 `AGENTS.md`。

## 许可证

GPLv3 — 详见 `COPYING`。
