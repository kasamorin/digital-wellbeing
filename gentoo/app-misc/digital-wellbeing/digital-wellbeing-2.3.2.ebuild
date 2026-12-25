# Copyright 2026 kasamorin
# Distributed under the terms of the GNU General Public License v3

EAPI=8

# go-module.eclass 提供 ego build，并在 src_unpack 自动解包
# ${P}-vendor.tar.xz 到 vendor/，因此 Portage 无需联网拉 Go 模块。
inherit go-module

DESCRIPTION="Pomodoro-style break reminder with a fullscreen countdown"
HOMEPAGE="https://github.com/kasamorin/digital-wellbeing"

SRC_URI="
	https://github.com/kasamorin/digital-wellbeing/archive/refs/tags/v${PV}.tar.gz -> ${P}.tar.gz
	https://github.com/kasamorin/digital-wellbeing/releases/download/v${PV}/${P}-vendor.tar.xz
"

LICENSE="GPL-3"
SLOT="0"
KEYWORDS="~amd64 ~arm64"

# 番茄工作法休息提醒工具；GTK 4 为窗口宿主所需运行库。
RDEPEND="x11-libs/gtk+:4"
DEPEND="${RDEPEND}"
BDEPEND=">=dev-lang/go-1.27.3"

src_compile() {
	ego build -trimpath -ldflags="-s -w" ./cmd/digital-wellbeing
}

src_install() {
	dobin digital-wellbeing

	# 用 insinto 安装，避免依赖额外 eclass 提供的 doicon/domenu 助手。
	insinto /usr/share/applications
	doins digital-wellbeing.desktop
	insinto /usr/share/icons/hicolor/32x32/apps
	newins cmd/digital-wellbeing/resources/icon.png digital-wellbeing.png

	einstalldocs
}
