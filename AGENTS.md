# AGENTS.md

This file provides guidance to AI coding agents working on this repository.
`main` is the Go + MyGo implementation; the old C/C++ version is preserved only
in the `v1.x` tags and Git history.

## KISS, as defined by the maintainer

- **Development KISS**: clean, standardized, predictable structure. Small
  modules with clear boundaries, standard Go/MyGo APIs, no duplicated state,
  and unit tests for anything with rules (parsing, ranges, transitions).
- **Usage KISS**: simple installation, easy daily use, few failure modes, and
  errors that are understandable and recoverable. Prefer one obvious tray
  entry, bounded forms, and validation at the input boundary.
- A feature is acceptable only if it serves both layers. Do not add UI or
  options that make development messy without making usage simpler.

## Project rules decided by the maintainer (do not re-litigate)

- This is a public repository. Preserve commit history; do not rewrite or
  force-push history unless explicitly asked.
- `README.md` is the default and must stay in Chinese; `README.en.md` is the
  English translation. Keep existing README badges/screenshots untouched.
- Do not add `CONTRIBUTING.md`. Do not add a separate `LICENSE` file: the
  existing `COPYING` is the only license text.
- Do not commit prebuilt binaries, build artifacts (`build/`, `vendor/`) or
  generated gettext `.mo` files.
- Do not submit to AUR. Other distributions are not officially packaged;
  users may build from the generic tarball or from source.
- Releases are built by GitHub Actions from `v*` tags. Current stable line is
  `v2.x`; the version in `mygo.json` must match the ebuild filename and the
  tag. Do not install Docker locally or reproduce packaging in containers.
- Gentoo support means an in-tree ebuild, not merely a generic tarball.
  Nix packaging is explicitly out of scope: users package it themselves.
- When editing documentation, rewrite the whole file. Do not make incremental
  paragraph-by-paragraph patches.
- Verify technical claims against official docs (GitHub, Arch, Go, MyGo) via
  targeted web search. Avoid downloading large documentation sets locally.
- `origin` is sufficient for normal work; do not configure `upstream` unless
  the user explicitly asks.
- Write comments and documentation for nontrivial code, and run the relevant
  checks after every change.
- This machine is Bedrock Linux. The Gentoo stratum can be used for ebuild
  checks when needed; `strat` may fail in a restricted sandbox because it
  needs `CAP_SYS_CHROOT`, but binaries under
  `/bedrock/strata/gentoo/usr/bin/` can still be called directly.

## Build & dev commands

```bash
go test ./...                       # unit tests (config + state machine + settings)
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
A full local `mygo build` may still be blocked by the sandbox; CI is the
authoritative packaging path.

## Architecture

Single Go binary, KISS design:

- **Work phase**: no window. A D-Bus notification fires with 5 minutes left,
  then the fullscreen overlay appears.
- **Break phase**: fullscreen MyGo native UI window with a deadline-based
  countdown, "Skip Break" button and Esc shortcut. Skipping hides the window;
  the cycle still finishes the break duration.
- **Tray**: opens Settings or quits. Closing the overlay does not quit.
- **Single instance**: `RequestSingleInstanceLock` prevents duplicate timers.
- **Autostart**: `SetOpenAtLogin` writes XDG autostart / Run / login item; the
  app does not require systemd.

### `main.go`

Holds the windows, tray and countdown deadline. `view` is called by MyGo on the
main thread and computes remaining seconds from `breakEndsAt`; `c.After(time.Second)`
keeps the countdown ticking. The timer goroutine never touches UI state directly:
`mygo.RunOnMain` wraps `showBreak` and `hideBreak`.

The timer loop reads a config snapshot at the start of each cycle, so settings
changes apply from the next work period without locks inside the state machine.

### `settings.go`

Owns the settings window and form state. It validates minute fields with
`parseMinutes`, writes durations with `SaveConfig`, and delegates autostart and
language to `mygo.App.SetOpenAtLogin` / `SetLocale`, which persist those choices
on each platform. The window is created on demand and reused until closed.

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
creates parent directories. Language and autostart are deliberately NOT stored
here: MyGo already persists them.

### i18n

MyGo ARB-style catalogs in `locales/`: `en.json` is the source language,
`zh-Hans.json` is Simplified Chinese. All user-facing strings go through the
generated functions in `locales/catalog_gen.go`; do NOT edit that file by hand —
run `go tool mygo generate .` after changing a catalog. Keep catalogs in sync
with `go tool mygo i18n check .`.

### Packaging

- Current version: `2.0.0` (`mygo.json` and the ebuild filename must agree).
- `mygo.json`: app metadata and Linux formats (`deb`, `rpm`, `pkgbuild`; the
  generic tarball is always written by MyGo).
- `.github/workflows/release.yml`: dual-arch build plus a vendor tarball job;
  publishes all artifacts on `v*` tags, including `install.sh` and the icons
  referenced by the generated `PKGBUILD`.
- `gentoo/app-misc/digital-wellbeing/*.ebuild`: `go-module.eclass`, offline
  vendor tarball, GTK3 runtime dependency.
- `digital-wellbeing.desktop` and `resources/icon.png`: desktop entry and icon.
- No Nix and no AUR. Other distributions build from the generic tarball/source.

See `docs/PACKAGING.md` for release details.

## Coding conventions

- Go standard formatting (`gofmt`), 4-space indentation inside tabs, line length
  around 100 columns.
- Comments explain *why*, not *what*: document threading boundaries, deadlines
  and platform quirks in Chinese where the rest of the file is Chinese, in
  English otherwise.
- Keep the state machine free of UI dependencies; UI code belongs in `main.go`
  and `settings.go`.
- No new CLI subcommands unless clearly needed; `-d/--daemon` and `-f/--fg` are
  accepted but ignored for compatibility.
- Validate user input at the boundary and show a specific error; never write an
  invalid config silently.
- Do not commit build artifacts (`build/`, `vendor/`) or generated `.mo` files.

## Deliberate omissions

- Idle detection, screen locking and notification spam were removed by design.
- No CLI status queries, no new systemd self-install subcommand.
- No webview: MyGo is configured with `webview: false` for a native-only UI.
- No Nix package, no AUR package, no local Docker-based packaging.
- No `CONTRIBUTING.md` and no additional `LICENSE` file.
