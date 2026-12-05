# Digital Wellbeing

[中文](README.md) | [English](README.en.md)

[![Release](https://img.shields.io/github/v/release/kasamorin/digital-wellbeing)](https://github.com/kasamorin/digital-wellbeing/releases)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](COPYING)

A lightweight pomodoro-style break reminder built with **Go + MyGo** native UI (GTK3, no WebView).

> **Note:** This project is entirely developed by AI. `main` holds the Go + MyGo
> implementation, currently released as **v2.0.0**. The old C/C++ version is
> preserved in the `v1.x` tags and Git history.

## How it works

- **Work timer** (default 25 minutes) — no window during focus time
- **Pre-notification** via D-Bus desktop notifications with 5 minutes left
- **Fullscreen break overlay** when work time ends
  - Large countdown (MM:SS) computed from a deadline, so it never drifts
  - "Skip Break" button and Esc shortcut; skipping only hides the overlay
  - Always on top and excluded from the taskbar (topmost works on X11; Wayland decides)
- Repeats until you quit from the tray or send SIGTERM/SIGINT
- Single instance: a second launch exits immediately
- Writes an XDG autostart entry on first run, then respects the user's choice

KISS has two sides here: development stays clean, standardized and easy to change;
usage stays simple to install, easy to understand, and explicit when something fails.

## Requirements

- **Runtime**: a Linux desktop with GTK3 (`libgtk-3-0` / `gtk3`) and D-Bus notifications
- **Build from source**: Go 1.27.3 or newer
- No cgo, Qt6, json-c, gettext or libnotify needed: MyGo loads GTK3 via purego and
  talks to `org.freedesktop.Notifications` over D-Bus.

## Installation

### Release tarball (works across distributions)

[Releases](https://github.com/kasamorin/digital-wellbeing/releases) ship two tarballs:

| Arch | Tarball |
|------|---------|
| x86_64 | `digital-wellbeing-2.0.0-linux-amd64.tar.gz` |
| aarch64 | `digital-wellbeing-2.0.0-linux-arm64.tar.gz` |

**`install.sh` is a separate companion asset in the Release, not a file inside the
tarball.** Download the matching `.tar.gz` and `install.sh` into the same directory:

```bash
sha256sum -c digital-wellbeing-2.0.0-linux-amd64.tar.gz.sha256
sha256sum -c install.sh.sha256
sh install.sh ./digital-wellbeing-2.0.0-linux-amd64.tar.gz
```

If `install.sh` and the tarball are in the same directory, plain `sh install.sh`
also detects the current architecture. The script installs for the current user
into `~/.local/digital-wellbeing.app`, links the command in `~/.local/bin`, and
adds a desktop entry under `~/.local/share/applications`. No root is needed.
Use `sh install.sh --uninstall` to remove it.

### Debian / Ubuntu

```bash
sudo apt install ./digital-wellbeing_2.0.0_amd64.deb
```

### Fedora / RHEL-like

```bash
sudo dnf install ./digital-wellbeing-2.0.0-1.x86_64.rpm
```

### Arch Linux

MyGo does not produce `.pkg.tar.zst` directly; it produces a `PKGBUILD`. After a
local build, `build/linux-amd64/` already contains the `PKGBUILD`, the matching
tarball and the two icons it references. Build and install from that directory:

```bash
cd build/linux-amd64
makepkg -si
# package only: makepkg
# result: digital-wellbeing-2.0.0-1-x86_64.pkg.tar.zst
```

When installing from a Release, download `PKGBUILD-x86_64` / `PKGBUILD-aarch64`,
the matching tarball, and `digital-wellbeing-256x256.png` /
`digital-wellbeing-512x512.png` into one directory, rename it to `PKGBUILD`,
then run `makepkg -si`. `makepkg -s` installs the `gtk3` dependency if needed.

### Gentoo

An ebuild lives at `gentoo/app-misc/digital-wellbeing/digital-wellbeing-2.0.0.ebuild`.
Copy it into a local overlay; Portage fetches the vendor tarball from the release:

```bash
mkdir -p /var/db/repos/local/app-misc/digital-wellbeing
cp gentoo/app-misc/digital-wellbeing/*.ebuild /var/db/repos/local/app-misc/digital-wellbeing/
emerge --ask app-misc/digital-wellbeing
```

The ebuild is keyworded `~amd64 ~arm64`. Its only runtime dependency is
`x11-libs/gtk+:3`; Go dependencies are supplied offline by `${P}-vendor.tar.xz`.

No official packages are provided for other distributions (Alpine, openSUSE,
etc.); use the generic tarball or build from source.

### Build from source

```bash
# Just the executable
go build -o digital-wellbeing .

# Full set: tarball + install.sh + deb + rpm + PKGBUILD under build/linux-<arch>/
go tool mygo build -platform linux/amd64
```

MyGo cross-compiles without cgo, so an aarch64 package can be built on x86_64.

## Usage

```bash
digital-wellbeing              # normal run; logs go to stderr
digital-wellbeing --help       # print help
digital-wellbeing --daemon     # legacy, ignored (always foreground)
```

Tray menu:

- **Settings...**: open the settings window (durations, autostart, language)
- **Quit**: stop the loop and exit

### Settings window

Duration fields accept whole numbers from 1 to 1440. Invalid input shows an
explanatory message in the window and is never written to the config file.
Saved durations take effect from the **next work period**. Autostart and language
are persisted by MyGo in each platform's user data location.

The config file can still be edited directly:
`~/.config/digital-wellbeing/config.json` (honours `XDG_CONFIG_HOME`, created on
first run):

```json
{
  "workMinutes": 25,
  "breakMinutes": 5
}
```

| Key | Default | Valid range |
|-----|---------|-------------|
| `workMinutes` | 25 | 1–1440 |
| `breakMinutes` | 5 | 1–1440 |

A missing, malformed or out-of-range config falls back to defaults instead of
blocking startup. If you prefer systemd, write a user unit with `ExecStart=`
pointing at the installed binary.

## Internationalization (i18n)

MyGo's ARB-style catalogs live in `locales/`: `en.json` is the source language and
`zh-Hans.json` is the Simplified Chinese localization. The app follows the system
locale by default; the settings window also offers System / English / 简体中文.
After changing messages run:

```bash
go tool mygo i18n check .   # validate catalogs
go tool mygo generate .     # regenerate locales/catalog_gen.go
```

## Project layout

| Path | Purpose |
|------|---------|
| `main.go` | Entry point, overlay window, tray, notifications |
| `settings.go` | Settings window and form validation |
| `state.go` | Work/break state machine (injectable clock for tests) |
| `config.go` | XDG config loading/saving and range checks |
| `locales/` | Message catalogs and generated typed accessors |
| `resources/` | Tray icon and packaging icon |
| `mygo.json` | MyGo metadata and package formats |
| `gentoo/` | Gentoo ebuild |
| `.github/workflows/release.yml` | Dual-arch build and release on tags |

See [`docs/PACKAGING.md`](docs/PACKAGING.md) for packaging details.

## Development

```bash
go test ./...               # unit tests (config, state machine, settings validation)
go vet ./...                # static checks
go tool mygo vet .          # MyGo native UI lifetime checks
gofmt -l .                  # formatting check
```

Commit messages follow `feat:` / `fix:` / `docs:`. Agent instructions are in `AGENTS.md`.

## License

GPLv3 — see `COPYING`.
