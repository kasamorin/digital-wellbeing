# AGENTS.md

This file provides guidance to AI coding agents working on this repository.
The `go-rewrite` branch is a Go + MyGo rewrite; the old C/C++ implementation is
kept only on the `main` branch.

## Build & dev commands

```bash
go test ./...                       # unit tests (config + state machine)
go vet ./...                        # Go static checks
go tool mygo vet .                  # MyGo native UI lifetime checks
gofmt -l .                          # formatting check
go build -o digital-wellbeing .     # executable only
go tool mygo build -platform linux/amd64   # tarball + deb + rpm + PKGBUILD
go tool mygo i18n check .           # validate message catalogs
go tool mygo generate .             # regenerate locales/catalog_gen.go
```

`mygo build` writes to `build/linux-<arch>/`. In restricted sandboxes set
`GOPROXY=https://goproxy.cn,direct`, `CGO_ENABLED=0` and a writable `GOCACHE`.

## Architecture

Single Go binary, KISS design:

- **Work phase**: no window. A D-Bus notification fires with 5 minutes left,
  then the fullscreen overlay appears.
- **Break phase**: fullscreen MyGo native UI window with a deadline-based
  countdown, "Skip Break" button and Esc shortcut. Skipping hides the window;
  the cycle still finishes the break duration.
- **Tray**: the quit entry point. Closing the overlay does not quit.
- **Single instance**: `RequestSingleInstanceLock` prevents duplicate timers.
- **Autostart**: `SetOpenAtLogin` writes XDG autostart / Run / login item; the
  app does not require systemd.

### `main.go`

Holds the window, tray and countdown deadline. `view` is called by MyGo on the
main thread and computes remaining seconds from `breakEndsAt`; `c.After(time.Second)`
keeps the countdown ticking. The timer goroutine never touches UI state directly:
`mygo.RunOnMain` wraps `showBreak` and `hideBreak`.

### `state.go`

`Machine` drives one work → break cycle. Notifications and overlay callbacks are
injected, and `now` is injectable for tests. `NewTimings` suppresses the
5-minute reminder when the work period is ≤5 minutes. `Run` returns `false` on
context cancellation.

### `config.go`

Only two fields, at `~/.config/digital-wellbeing/config.json` (respects
`XDG_CONFIG_HOME`):

```json
{
  "workMinutes": 25,
  "breakMinutes": 5
}
```

Missing, malformed or out-of-range values fall back to defaults. `SaveConfig`
creates parent directories.

### i18n

MyGo ARB-style catalogs in `locales/`: `en.json` is the source language,
`zh-Hans.json` is Simplified Chinese. All user-facing strings go through the
generated functions in `locales/catalog_gen.go`; do NOT edit that file by hand —
run `go tool mygo generate .` after changing a catalog. Keep catalogs in sync
with `go tool mygo i18n check .`.

### Packaging

- `mygo.json`: app metadata and Linux formats (`deb`, `rpm`, `pkgbuild`; the
  generic tarball is always written by MyGo).
- `.github/workflows/release.yml`: dual-arch build plus a vendor tarball job;
  publishes all artifacts on `v*` tags.
- `gentoo/app-misc/digital-wellbeing/*.ebuild`: `go-module.eclass`, offline
  vendor tarball, GTK3 runtime dependency.
- `digital-wellbeing.desktop` and `resources/icon.png`: desktop entry and icon.
- Other distributions are not officially packaged; users can build from the
  generic tarball or from source.

See `docs/PACKAGING.md` for release details.

## Coding conventions

- Go standard formatting (`gofmt`), 4-space indentation inside tabs, line length
  around 100 columns.
- Comments explain *why*, not *what*: document threading boundaries, deadlines
  and platform quirks in Chinese where the rest of the file is Chinese, in
  English otherwise.
- Keep the state machine free of UI dependencies; UI code belongs in `main.go`.
- No new CLI subcommands unless clearly needed; `-d/--daemon` and `-f/--fg` are
  accepted but ignored for compatibility.
- Do not commit build artifacts (`build/`, `vendor/`) or generated `.mo` files.

## Deliberate omissions

- Idle detection, screen locking and notification spam were removed by design.
- No CLI status queries, no new systemd self-install subcommand.
- No webview: MyGo is configured with `webview: false` for a native-only UI.
- No Nix package: users of other distributions package it themselves.
