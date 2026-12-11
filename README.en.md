# Digital Wellbeing

[中文](README.md) | [English](README.en.md)

[![Release](https://img.shields.io/github/v/release/kasamorin/digital-wellbeing)](https://github.com/kasamorin/digital-wellbeing/releases)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](COPYING)

A lightweight pomodoro-style break reminder built with **Go + MyGo** self-drawn
native UI. No WebView is involved. On Linux, MyGo v1 uses GTK 4 as the window
host while drawing the controls itself on the GPU, so styling is not tied to a
GTK theme.

> **Note:** This project is entirely developed by AI. The stable `main` branch is
> **v2.1.0** (MyGo v0.11). The `mygo-v1` branch has been migrated as a whole to
> **MyGo v1.0.0-beta.11**, with a retained, signal-driven UI; it is not released
> yet. The version and all assets will be bumped at release time. The old C/C++
> implementation is preserved in the `v1.x` tags.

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
- **Statistics**: every completed work period and every skipped break appends one
  event, viewable from the GUI or the CLI

KISS has two sides: development stays clean, standardized and easy to change;
usage stays simple to install, easy to understand, and explicit when something
fails. A feature is welcome only when it helps both sides.

## Requirements

- **Runtime**: a Linux desktop with GTK 4 (`libgtk-4-1` / `gtk4`) and D-Bus notifications
- **Build from source**: Go 1.27.3 or newer
- No cgo, Qt6, json-c, gettext, libnotify or WebKitGTK needed. MyGo draws its own
  controls, uses GTK 4 through purego to host windows on Linux, and talks to
  `org.freedesktop.Notifications` over D-Bus.

## Installation

### Release tarball (works across distributions)

[Releases](https://github.com/kasamorin/digital-wellbeing/releases) ship two tarballs:

| Arch | Tarball |
|------|---------|
| x86_64 | `digital-wellbeing-2.1.0-linux-amd64.tar.gz` |
| aarch64 | `digital-wellbeing-2.1.0-linux-arm64.tar.gz` |

**`install.sh` is a separate companion asset in the Release, not a file inside the
tarball.** Download the matching `.tar.gz` and `install.sh` into the same directory:

```bash
sha256sum -c digital-wellbeing-2.1.0-linux-amd64.tar.gz.sha256
sha256sum -c install.sh.sha256
sh install.sh ./digital-wellbeing-2.1.0-linux-amd64.tar.gz
```

If `install.sh` and the tarball are in the same directory, plain `sh install.sh`
also detects the current architecture. The script installs for the current user
into `~/.local/digital-wellbeing.app`, links the command in `~/.local/bin`, and
adds a desktop entry under `~/.local/share/applications`. No root is needed.
Use `sh install.sh --uninstall` to remove it.

### Debian / Ubuntu

```bash
sudo apt install ./digital-wellbeing_2.1.0_amd64.deb
```

### Fedora / RHEL-like

```bash
sudo dnf install ./digital-wellbeing-2.1.0-1.x86_64.rpm
```

### Arch Linux (recommended: install the Release package)

Releases provide `digital-wellbeing-2.1.0-1-x86_64.pkg.tar.zst` for direct installation:

```bash
sha256sum -c digital-wellbeing-2.1.0-1-x86_64.pkg.tar.zst.sha256
sudo pacman -U ./digital-wellbeing-2.1.0-1-x86_64.pkg.tar.zst
```

CI builds it by running `makepkg` on the MyGo-generated `PKGBUILD` inside an
`archlinux:base-devel` container. It depends on `gtk4` and contains the same
files as a local build.

To build it yourself, `build/linux-amd64/` already contains the `PKGBUILD`, the
matching tarball and the two icons it references:

```bash
cd build/linux-amd64
makepkg -si
# package only: makepkg
```

When building from a Release, download `PKGBUILD-x86_64`, the matching tarball,
and `digital-wellbeing-256x256.png` / `digital-wellbeing-512x512.png` into one
directory, rename it to `PKGBUILD`, then run `makepkg -si`. Use the generic
tarball on aarch64: Arch Linux upstream only ships x86_64 packages.

### Gentoo

An ebuild lives at `gentoo/app-misc/digital-wellbeing/digital-wellbeing-2.1.0.ebuild`.
Copy it into a local overlay; Portage fetches the vendor tarball from the release:

```bash
mkdir -p /var/db/repos/local/app-misc/digital-wellbeing
cp gentoo/app-misc/digital-wellbeing/*.ebuild /var/db/repos/local/app-misc/digital-wellbeing/
emerge --ask app-misc/digital-wellbeing
```

The ebuild is keyworded `~amd64 ~arm64`. Its runtime dependency is
`x11-libs/gtk+:4`; Go dependencies are supplied offline by `${P}-vendor.tar.xz`.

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
digital-wellbeing stats        # statistics for the last 7 days (read-only)
digital-wellbeing stats today  # statistics for today
digital-wellbeing stats all    # statistics for the whole history
```

Tray menu:

- **Settings...**: open the settings window (durations, autostart, language)
- **Statistics...**: open the statistics window (14-day bar chart + daily detail)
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

### Statistics

Only two event kinds are recorded, appended to
`~/.local/share/digital-wellbeing/history.jsonl` (honours `XDG_DATA_HOME`):

| Event | When | Fields |
|-------|------|--------|
| `done` | A full work period finishes and the break starts | timestamp + work minutes |
| `skipped` | "Skip Break" or Esc is used | timestamp |

- A work period counts as done as soon as it finishes, even if the break is
  skipped afterwards. Skipping is legitimate and never reduces focus time.
- Skipped breaks are counted separately; they never inflate the pomodoro count.
- The file is append-only and malformed lines are ignored, so a damaged history
  file cannot break reminders.
- The GUI always shows the last 14 days: the blue bar is focused minutes, the
  small amber mark on top is that day's skips. A table below lists date,
  completed count, minutes, skipped count and a total row.
- The chart is painted with MyGo's Painter; changing data repaints only the chart
  surface instead of rebuilding the window.
- The CLI prints three lines — completed count, focus minutes and skipped count —
  for `today`, `week` (default) or `all`.

The statistics window is read-only: no editing, deletion, goals or export.

## Internationalization (i18n)

MyGo's ARB-style catalogs live in `locales/`: `en.json` is the source language and
`zh-Hans.json` is the Simplified Chinese localization. The app follows the system
locale by default; the settings window also offers System / English / 简体中文.
The CLI uses the `zh` prefix of `LC_ALL` / `LANG` to choose Chinese. After changing
messages run:

```bash
go tool mygo i18n check .   # validate catalogs
go tool mygo generate .     # regenerate locales/catalog_gen.go
```

## Project layout

| Path | Purpose |
|------|---------|
| `main.go` | Entry point, overlay window, tray, notifications and recording hooks |
| `settings.go` | Settings window with signal-based form and validation |
| `stats.go` | Statistics event store, date aggregation and CLI |
| `stats_ui.go` | Statistics window and Painter-drawn bar chart |
| `state.go` | Work/break state machine (injectable clock for tests) |
| `config.go` | XDG config loading/saving and range checks |
| `locales/` | Message catalogs and generated typed accessors |
| `resources/` | Tray icon and packaging icon |
| `mygo.json` | MyGo metadata and package formats |
| `gentoo/` | Gentoo ebuild |
| `.github/workflows/release.yml` | Dual-arch build, Arch package and release on tags |

See [`docs/PACKAGING.md`](docs/PACKAGING.md) for packaging details.

## Development

```bash
go test ./...               # unit tests (config, state machine, settings, statistics)
go vet ./...                # static checks
go tool mygo vet .          # MyGo native UI lifetime checks
gofmt -l .                  # formatting check
```

When porting code from MyGo 0.x, use `go tool mygo migrate-ui .` to preview and
`go tool mygo migrate-ui -write .` to apply mechanical rewrites, then handle
signals and drawing APIs by hand. Commit messages follow `feat:` / `fix:` / `docs:`.
Agent instructions are in `AGENTS.md`.

## License

GPLv3 — see `COPYING`.
