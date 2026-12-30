# Digital Wellbeing

[中文](README.md) | [English](README.en.md)

[![Release](https://img.shields.io/github/v/release/kasamorin/digital-wellbeing)](https://github.com/kasamorin/digital-wellbeing/releases)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](COPYING)

A lightweight pomodoro-style break reminder that helps you focus and take regular
breaks, with per-day focus statistics.

> **Note:** This project is entirely developed by AI. The current stable release is
> **v2.3.3**. The old C/C++ implementation is preserved in the `v1.x` tags and Git history.
> v2.3.3 upgrades MyGo to v1.0.0-beta.19 and moves the sources into
> `cmd/digital-wellbeing/`. The CLI matches or exceeds the GUI: all five settings
> are readable and writable from the command line, and daily statistics can be
> listed as a table.

## How it works

- **Work timer** (default 25 minutes) — no window during focus time
- **Pre-notification** via D-Bus desktop notifications with 5 minutes left
- **Fullscreen break overlay** when work time ends
  - Large countdown (MM:SS) computed from a deadline, so it never drifts
  - "Skip Break" button and a configurable end-break shortcut (`Ctrl+Q` by
    default; `Esc` or button-only also available); skipping only hides the overlay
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
- Notifications use `org.freedesktop.Notifications`; no cgo is needed to build or run

## Installation

### Release tarball (works across distributions)

[Releases](https://github.com/kasamorin/digital-wellbeing/releases) ship two tarballs:

| Arch | Tarball |
|------|---------|
| x86_64 | `digital-wellbeing-2.3.3-linux-amd64.tar.gz` |
| aarch64 | `digital-wellbeing-2.3.3-linux-arm64.tar.gz` |

**`install.sh` is a separate companion asset in the Release, not a file inside the
tarball.** Download the matching `.tar.gz` and `install.sh` into the same directory:

```bash
sha256sum -c digital-wellbeing-2.3.3-linux-amd64.tar.gz.sha256
sha256sum -c install.sh.sha256
sh install.sh ./digital-wellbeing-2.3.3-linux-amd64.tar.gz
```

If `install.sh` and the tarball are in the same directory, plain `sh install.sh`
also detects the current architecture. The script installs for the current user
into `~/.local/digital-wellbeing.app`, links the command in `~/.local/bin`, and
adds a desktop entry under `~/.local/share/applications`. No root is needed.
Use `sh install.sh --uninstall` to remove it.

### Debian / Ubuntu

```bash
sudo apt install ./digital-wellbeing_2.3.3_amd64.deb
```

### Fedora / RHEL-like

```bash
sudo dnf install ./digital-wellbeing-2.3.3-1.x86_64.rpm
```

### Arch Linux (recommended: install the Release package)

Releases provide `digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst` for direct installation:

```bash
sha256sum -c digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst.sha256
sudo pacman -U ./digital-wellbeing-2.3.3-1-x86_64.pkg.tar.zst
```

CI builds it by running `makepkg` on the packaging config inside an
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

An ebuild lives at `gentoo/app-misc/digital-wellbeing/digital-wellbeing-2.3.3.ebuild`.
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
go build -o digital-wellbeing ./cmd/digital-wellbeing

# Full set: tarball + install.sh + deb + rpm + PKGBUILD under build/linux-<arch>/
go tool mygo build -platform linux/amd64
```

MyGo locates the entry package and icon through `main` / `icon` in `mygo.json`, and
cross-compiles without cgo, so an aarch64 package can be built on x86_64.

## Usage

```bash
digital-wellbeing              # normal run; logs go to stderr
digital-wellbeing --help       # print help
digital-wellbeing --daemon     # legacy, ignored (always foreground)
digital-wellbeing stats        # statistics for the last 7 days (read-only)
digital-wellbeing stats today  # statistics for today
digital-wellbeing stats all    # statistics for the whole history
digital-wellbeing stats days   # 14-day daily detail table
digital-wellbeing config              # show all settings
digital-wellbeing config show         # same
digital-wellbeing config set <key> <value> # change one setting
```

The CLI matches or exceeds the GUI: every setting in the settings window can be
viewed and changed from the command line, and the daily statistics table is
available to scripts. All subcommands run before MyGo starts, need no display,
and keep their output separate from tray logs. Exit codes: 0 success, 1 read/write
failure, 2 argument error; errors go to stderr.

Tray menu:

- **Settings...**: open the settings window (durations, end-break shortcut, autostart, language)
- **Statistics...**: open the statistics window (14-day bar chart + scrollable daily detail)
- **Quit**: stop the loop and exit

### Settings

Use the tray settings window or the command line:

```bash
digital-wellbeing config set workMinutes 30
digital-wellbeing config set breakMinutes 5
digital-wellbeing config set endBreakKey ctrl+q     # ctrl+q | esc | button
digital-wellbeing config set openAtLogin true       # true | false
digital-wellbeing config set language zh-Hans       # system | en | zh-Hans
```

`config` / `config show` prints all five values as stable `key=value` lines for
script parsing:

```
workMinutes=25
breakMinutes=5
endBreakKey=ctrl+q
openAtLogin=false
language=system
```

Duration fields accept whole numbers from 1 to 1440. Invalid input shows an
explanatory message in the window and returns exit code 2 in the CLI; neither
writes a bad config. Saved durations take effect from the **next work period**.
The end-break shortcut takes effect immediately. Autostart and language write the
same XDG files as the GUI and take effect on the next launch for a running
instance (in the GUI, saving language through MyGo switches the UI immediately).

"End break" can be `Ctrl+Q` (default), `Esc`, or "Button only". In button-only
mode you must click "Skip Break", so a stray keypress cannot bypass the break.

The config file can still be edited directly:
`~/.config/digital-wellbeing/config.json` (honours `XDG_CONFIG_HOME`, created on
first run):

```json
{
  "workMinutes": 25,
  "breakMinutes": 5,
  "endBreakKey": "ctrl+q"
}
```

| Key | Default | Valid values |
|-----|---------|--------------|
| `workMinutes` | 25 | 1–1440 |
| `breakMinutes` | 5 | 1–1440 |
| `endBreakKey` | `ctrl+q` | `ctrl+q` / `esc` / `button` |

A missing, malformed or out-of-range config falls back to defaults instead of
blocking startup; older configs without `endBreakKey` receive the default. If you
prefer systemd, write a user unit with `ExecStart=` pointing at the installed
binary.

### Statistics

Only two event kinds are recorded, appended to
`~/.local/share/digital-wellbeing/history.jsonl` (honours `XDG_DATA_HOME`):

| Event | When | Fields |
|-------|------|--------|
| `done` | A full work period finishes and the break starts | timestamp + work minutes |
| `skipped` | "Skip Break" or the configured end-break shortcut is used | timestamp |

- A work period counts as done as soon as it finishes, even if the break is
  skipped afterwards. Skipping is legitimate and never reduces focus time.
- Skipped breaks are counted separately; they never inflate the pomodoro count.
- The file is append-only and malformed lines are ignored, so a damaged history
  file cannot break reminders.
- The GUI always shows the last 14 days: the blue bar is focused minutes, the
  small amber mark on top is that day's skips. A table below lists date,
  completed count, minutes, skipped count and a total row. The window scrolls
  with the wheel, so everything is reachable without resizing the window.
- `stats [today|week|all]` prints three lines — completed count, focus minutes
  and skipped count — for `week` (default), `today` or `all`.
- `stats days` prints the same 14-day daily table as the GUI (tab-separated, with
  a total row), using the exact same aggregation as the chart.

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

```text
.
├── cmd/digital-wellbeing/            # Go entry package (sources and embedded icon)
│   ├── main.go                       # entry point, fullscreen overlay, tray, notifications, hooks
│   ├── cli.go / cli_test.go          # CLI routing and config settings subcommand
│   ├── platform_settings.go          # XDG read/write for autostart and language (shared with GUI)
│   ├── settings.go / settings_test.go # settings window, signal-based form and validation
│   ├── state.go / state_test.go      # work/break state machine (injectable clock for tests)
│   ├── stats.go / stats_test.go      # statistics event store, aggregation and stats CLI
│   ├── stats_ui.go                   # statistics window, scroll container and bar chart
│   ├── config.go / config_test.go    # XDG config loading/saving and range checks
│   └── resources/icon.png            # single icon for both tray and packaging (go:embed)
├── locales/                          # message catalogs and generated typed accessors
├── gentoo/                           # Gentoo ebuild
├── docs/PACKAGING.md                 # packaging and release notes
├── .github/workflows/                # CI and Release pipelines
├── mygo.json                         # MyGo metadata (main / icon / formats / version)
├── digital-wellbeing.desktop         # desktop entry
├── go.mod / go.sum                   # Go module and tool dependencies
├── AGENTS.md                         # AI agent rules (CLAUDE.md points here)
├── README.md / README.en.md          # Chinese default and English translation
└── COPYING                           # GPLv3 license
```

See [`docs/PACKAGING.md`](docs/PACKAGING.md) for packaging details.

## Development

```bash
go test ./...               # unit tests (config, state machine, settings, statistics, CLI)
go vet ./...                # static checks
go tool mygo vet .          # MyGo UI lifetime checks
gofmt -l .                  # formatting check
```

Pushes to `main` and pull requests targeting `main` automatically run the same
checks and report status before merge. When porting code from MyGo 0.x, use
`go tool mygo migrate-ui .` to preview and `go tool mygo migrate-ui -write .` to
apply mechanical rewrites, then handle signals and drawing APIs by hand. Commit
messages follow Conventional Commits, kept small and without asking for
confirmation each time. Any new GUI capability must be mirrored in the CLI to
keep them at parity. Agent instructions are in `AGENTS.md`.

## License

GPLv3 — see `COPYING`.
