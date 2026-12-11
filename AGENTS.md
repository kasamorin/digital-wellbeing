# AGENTS.md

This file provides guidance to AI coding agents working on this repository.
`main` is the Go + MyGo implementation; the old C/C++ version is preserved only
in the `v1.x` tags and Git history. The current release is `2.3.0` on
MyGo v1.0.0-beta.11. The project is a pomodoro break reminder: describe it by
what it does, not by the UI toolkit it happens to use.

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
- Releases are built by GitHub Actions from `v*` tags, on `main` only. Current
  version is `2.3.0`; `mygo.json`, the ebuild filename and the tag must agree.
  The release workflow also verifies that the tag commit is an ancestor of `main`.
  Do not install Docker locally or reproduce packaging in containers.
- Gentoo support means an in-tree ebuild, not merely a generic tarball.
  Nix packaging is explicitly out of scope: users package it themselves.
- Arch Linux releases must include a `.pkg.tar.zst` that `pacman -U` can install
  directly. CI builds it from the MyGo-generated `PKGBUILD` on x86_64; do not
  add an aarch64 pacman package.
- When editing documentation, rewrite the whole file. Do not make incremental
  paragraph-by-paragraph patches.
- Describe the application by its function (a pomodoro break reminder). Do not
  put toolkit details such as "native UI", "GTK-only" or "no WebKit" into the
  project description; runtime dependencies belong only in the requirements
  and packaging sections.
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
go test ./...                       # unit tests (config, state, settings, stats)
go vet ./...                        # Go static checks
go tool mygo vet .                  # MyGo UI lifetime checks
gofmt -l .                          # formatting check
go build -o digital-wellbeing .     # executable only
go tool mygo build -platform linux/amd64   # tarball + deb + rpm + PKGBUILD
go tool mygo i18n check .           # validate message catalogs
go tool mygo generate .             # regenerate locales/catalog_gen.go
go tool mygo migrate-ui .           # preview 0.x -> 1.0 mechanical rewrites
go tool mygo migrate-ui -write .    # apply them, then review the diff
```

`mygo build` writes to `build/linux-<arch>/`. In restricted sandboxes set
`GOPROXY=https://goproxy.cn,direct`, `CGO_ENABLED=0` and a writable `GOCACHE`.
A full local `mygo build` may still be blocked by the sandbox; CI is the
authoritative packaging path. `digital-wellbeing stats [today|week|all]` can be
run directly against the built binary to check the CLI without starting the GUI.

## Architecture

Single Go binary, KISS design:

- **Work phase**: no window. A D-Bus notification fires with 5 minutes left,
  then the fullscreen overlay appears.
- **Break phase**: fullscreen window with a deadline-based countdown, "Skip
  Break" button and Esc shortcut. Skipping hides the window; the cycle still
  finishes the break duration.
- **Tray**: opens Settings, Statistics or quits. Closing the overlay does not quit.
- **Single instance**: `RequestSingleInstanceLock` is taken before `App.Run`, so
  duplicate timers cannot start.
- **Autostart**: `SetOpenAtLogin` writes XDG autostart / Run / login item; the
  app does not require systemd.
- **Statistics**: `done` is recorded when a work period finishes, `skipped` when
  the break is skipped. Data feeds a read-only GUI chart and CLI summary.

### MyGo v1 UI model

A view is `func()` and runs **once** when the window opens. Elements are retained;
properties bound to `*ui.Signal` update in place. Do not rebuild trees from a
timer or read mutable fields directly in a view.

- Styles are attributes from `github.com/egoist/mygo/style` (imported as `s`
  where the receiver is not `s`); use `.Style(s.Gap(12), s.FontSize(22))`, not
  the removed fluent style methods.
- Text/card values are signals or binding functions. `ui.TextInput`, `ui.Switch`
  and `ui.Segmented` take signals, not pointers to plain fields.
- `ui.Table` takes items, a key function and a cell builder; `ui.ListState` is
  gone. Sorting and selection are explicit signals.
- `Element.Draw` does not track signals. Keep an `ui.Element` reference and call
  `Repaint()` from a `ui.Effect` when the painted data changes. Painter text is
  shaped first with `p.ShapeText` and painted with `p.Text`.
- `Context.After(d, fn)` runs `fn` once and returns a cancel function; it is not
  a request for another frame. The countdown uses a ticker goroutine that posts
  updates with `RunOnMain`, which still exists in v1.

### `main.go`

Holds the windows, tray, countdown signal and ticker. `view` binds the countdown
text to `a.countdown`; the timer goroutine never touches UI state directly:
`mygo.RunOnMain` wraps `showBreak`, `hideBreak` and `updateCountdown`.

The timer loop reads a config snapshot at the start of each cycle, so settings
changes apply from the next work period without locks inside the state machine.
Recording hooks live in the callbacks (`onBreak` records `done`, `skipBreak`
records `skipped`); `state.go` stays free of IO.

### `settings.go`

Owns the settings window and form signals. `parseMinutes` validates input before
writing config. Reopening the window resets existing signals instead of replacing
the state struct, so the retained view keeps working. Autostart and language are
delegated to `mygo.App.SetOpenAtLogin` / `SetLocale`, which persist those choices
on each platform.

### `stats.go` and `stats_ui.go`

`stats.go` is the data and CLI layer with no MyGo UI dependency: it appends JSONL
events to `$XDG_DATA_HOME/digital-wellbeing/history.jsonl` (or `~/.local/share`),
skips malformed lines, buckets events into local calendar days and prints the
`stats` CLI summary. `recordEvent` serializes appends because both the timer
goroutine and the main thread can write.

`stats_ui.go` owns the statistics window. The 14-day bar chart uses the v1
`Element.Draw(func(*ui.Painter, ui.Rect))` API with `Fill` / `ShapeText` / `Text`.
The day slice lives in a signal; a `ui.Effect` repaints the chart when it changes.
The window is read-only and refreshes on open.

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
with `go tool mygo i18n check .`. The CLI selects Chinese from the `zh` prefix of
`LC_ALL` / `LANG` before MyGo starts.

### Packaging

- Current version: `2.3.0` (`mygo.json` and the ebuild filename must agree).
- `mygo.json`: app metadata, i18n directory and Linux formats (`deb`, `rpm`,
  `pkgbuild`; the generic tarball is always written by MyGo). Windows are hosted
  with `webview: false`.
- `.github/workflows/ci.yml`: gofmt, tests, vet, MyGo checks and build on pushes
  to `main` and PRs targeting `main`.
- `.github/workflows/release.yml`: version and tag-source check, dual-arch build
  with GTK 4 installed, `archpkg` job producing a pacman-installable `.pkg.tar.zst`,
  vendor tarball job and release publishing. All assets get `.sha256` files.
- `gentoo/app-misc/digital-wellbeing/*.ebuild`: `go-module.eclass`, offline
  vendor tarball, GTK4 runtime dependency (`x11-libs/gtk+:4`).
- `digital-wellbeing.desktop` and `resources/icon.png`: desktop entry and icon.
- No Nix and no AUR. Other distributions build from the generic tarball/source.

See `docs/PACKAGING.md` for release details.

## Coding conventions

- Go standard formatting (`gofmt`), 4-space indentation inside tabs, line length
  around 100 columns.
- Comments explain *why*, not *what*: document threading boundaries, deadlines
  and platform quirks in Chinese where the rest of the file is Chinese, in
  English otherwise.
- Keep the state machine free of UI and IO dependencies; UI code belongs in
  `main.go`, `settings.go` and `stats_ui.go`.
- The only CLI subcommand is `stats`; `-d/--daemon` and `-f/--fg` are accepted
  but ignored for compatibility. Do not add other subcommands without a clear need.
- Validate user input at the boundary and show a specific error; never write an
  invalid config silently.
- Do not commit build artifacts (`build/`, `vendor/`) or generated `.mo` files.

## Deliberate omissions

- Idle detection, screen locking and notification spam were removed by design.
- Statistics are read-only: no goals, streaks, categories, export or history editing.
- No WebView is used; window hosting is delegated to MyGo.
- No Nix package, no AUR package, no local Docker-based packaging.
- No `CONTRIBUTING.md` and no additional `LICENSE` file.
