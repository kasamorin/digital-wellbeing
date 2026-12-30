# 打包与发布说明

本文说明 Go/MyGo 版本的产物名称、校验方式以及各发行版接入方式。
当前稳定版为 **2.3.3**。常规检查定义在 `.github/workflows/ci.yml`，发布流水线定义在
`.github/workflows/release.yml`，推送 `v*` tag 时触发。版本以 `mygo.json`、ebuild
文件名和 tag 三者一致为准，且 tag 指向的提交必须来自 `main`。

`mygo.json` 的 `main` 指向 `./cmd/digital-wellbeing`，`icon` 指向
`cmd/digital-wellbeing/resources/icon.png`；该图标同时被 `go:embed` 用作托盘图标，
仓库内只保留这一份。Gentoo ebuild 直接编译 `./cmd/digital-wellbeing`。

## 一次 Release 会产出什么

`mygo build` 对每个平台生成：

| 产物 | 文件名示例（2.3.3 / x86_64） | 说明 |
|------|------------------------------|------|
| 通用压缩包 | `digital-wellbeing-2.3.3-linux-amd64.tar.gz` | 跨发行版便携包 |
| 配套安装脚本 | `install.sh` | **不在 tarball 内**，由 Release 单独提供 |
| Debian 包 | `digital-wellbeing_2.3.3_amd64.deb` | Debian / Ubuntu |
| RPM 包 | `digital-wellbeing-2.3.3-1.x86_64.rpm` | Fedora / RHEL 系 |
| PKGBUILD | `PKGBUILD-x86_64` | Arch Linux 自行用 `makepkg` 构建时使用 |
| 图标 | `digital-wellbeing-256x256.png`、`digital-wellbeing-512x512.png` | PKGBUILD 的 `source` 所需 |
| Arch 安装包 | `digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst` | 由 CI 调用 `makepkg` 生成，可直接 `pacman -U` |
| Gentoo vendor 包 | `digital-wellbeing-2.3.3-vendor.tar.xz` | ebuild 离线构建 Go 依赖 |

aarch64 对应 `digital-wellbeing-2.3.3-linux-arm64.tar.gz` 和 `PKGBUILD-aarch64`；
不生成 aarch64 的 `.pkg.tar.zst`，因为 Arch Linux 官方上游只发布 x86_64。
输出目录为 `build/linux-amd64/` 或 `build/linux-arm64/`。工作流把产物拷到仓库根目录，
逐个生成 `.sha256`，再以 `build-x86_64` / `build-aarch64` artifact 上传。
`install.sh` 和两张图标与架构无关，只在 x86_64 job 上传一次。

### 工作流结构

- `ci`：`push` 到 `main` 以及针对 `main` 的 PR 都会触发。依次运行 gofmt、
  `go test ./...`、`go vet ./...`、`go tool mygo vet .`、`go tool mygo i18n check .`
  和 `go build ./cmd/digital-wellbeing`。它只做检查，不产出 Release 资产。
- `check-version`：比对 tag、`mygo.json` 的 `version` 和 ebuild 文件名，三者必须一致；
  同时用 `git merge-base --is-ancestor` 确认 tag 指向的提交是 `main` 的祖先，
  防止从其他分支发版。build / vendor / archpkg 都依赖它，校验失败时不会浪费构建。
- `build`：双架构 `go tool mygo build`。runner 安装 `libgtk-4-1` 作为窗口宿主运行库。
  收集 tarball / deb / rpm / PKGBUILD / 图标 / `install.sh` 及各自 `.sha256`。
- `archpkg`：下载 `build-x86_64` artifact，在 `archlinux:base-devel` 容器里对
  MyGo 生成的 `PKGBUILD` 执行 `makepkg --nodeps --noconfirm --clean`。`package()` 只复制
  tarball 内容，因此容器里不需要安装 `gtk4`；makepkg 拒绝 root，所以先建普通用户再用
  `su` 执行。产出 `.pkg.tar.zst` 和 `.sha256` 后作为 artifact 上传。
- `vendor`：`go mod vendor` 并打成 `${P}-vendor.tar.xz`，供 Gentoo ebuild 离线构建。
- `release`：合并全部 artifact，用 `softprops/action-gh-release` 发布；
  `permissions.contents: write` 是必需的。

其他发行版不提供官方包，使用者可基于通用 tarball 自行打包。

## 本地复现

```bash
export GOPROXY=https://goproxy.cn,direct
go tool mygo build -platform linux/amd64
# 产物在 build/linux-amd64/：tarball、install.sh、deb、rpm、PKGBUILD、图标
```

交叉编译不需要 cgo，因此在 x86_64 上也能生成 aarch64 包。
重新构建全部 MyGo 格式不需要本机安装打包工具（MyGo 自己写 deb/rpm/归档）。

本地 Arch 打包不需要额外下载任何东西，直接在构建目录执行：

```bash
cd build/linux-amd64
makepkg -si
# 或只生成 digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst：makepkg
```

本地不会自动生成 `.pkg.tar.zst`，这一步由 Release 的 `archpkg` job 完成。
不要在受限沙盒里为此安装 Docker：CI 是可信的打包路径。

## 校验

每个资产都有同名 `.sha256`：

```bash
sha256sum -c digital-wellbeing-2.3.3-linux-amd64.tar.gz.sha256
sha256sum -c digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst.sha256
sha256sum -c install.sh.sha256
```

PKGBUILD 内的 `sha256sums` 由 MyGo 生成时写入，覆盖 tarball 和两张图标；
CI 的 `archpkg` job 使用同一份 PKGBUILD，因此校验和天然一致。
Gentoo 的 vendor tarball 由 ebuild 的 `SRC_URI` 声明，Portage 会用 Manifest 校验。
维护者更新 ebuild 时记得执行 `ebuild <ebuild> manifest` 生成/更新校验和。

## 各发行版接入要点

### Arch Linux

推荐直接安装 Release 中的 `digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst`：

```bash
sudo pacman -U ./digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst
```

如果想自己构建，下载 `PKGBUILD-x86_64`、同架构 tarball 和两张图标到同一目录，
改名为 `PKGBUILD` 再 `makepkg -si`。自行维护 PKGBUILD 时应声明
`arch=('x86_64')`（或 aarch64 的 `arch=('aarch64')`），不要写 `arch=('any')`：
MyGo 的产物按架构区分。

### Gentoo

ebuild 位于 `gentoo/app-misc/digital-wellbeing/`，使用 `go-module.eclass`：

- `SRC_URI` 同时包含源码 tag 和 `${P}-vendor.tar.xz`
- `src_compile` 用 `ego build ./cmd/digital-wellbeing`，不联网拉 Go 模块
- `RDEPEND` 为 `x11-libs/gtk+:4`
- 安装二进制、`.desktop` 和来自 `cmd/digital-wellbeing/resources/icon.png` 的 32×32 图标

关键字为 `~amd64 ~arm64`，普通 stable 系统需要 `package.accept_keywords` 或
自行去掉 `~`。本机若是 Bedrock Linux，可在 Gentoo stratum 内用
`/bedrock/strata/gentoo/usr/bin/ebuild` 或 `strat gentoo ebuild` 做 manifest / 语法检查；
`strat` 需要 `CAP_SYS_CHROOT`，受限沙盒里可能不可用。

## 未来平台

`mygo.json` 当前只声明 Linux 打包格式。MyGo 本身支持 Windows（NSIS 安装包）和 macOS
（`.app` / `.dmg`），应用代码使用了跨平台的托盘、通知和 `SetOpenAtLogin` API，
因此后续扩展主要是：

1. 在 `mygo.json` 增加对应平台配置与图标
2. CI 增加 windows/macos runner
3. 翻译目录补充平台相关文案

不要为 Windows 引入 systemd / XDG 假设；自启动、托盘退出和单实例已经由 MyGo 抽象。
统计历史路径目前按 XDG 数据目录解析，扩展其他平台时需要另做路径分支。
