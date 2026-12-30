# AGENTS.md

This file provides guidance to AI coding agents working on this repository.
`main` is the Go + MyGo implementation; the old C/C++ version is preserved only
in the `v1.x` tags and Git history. The current released version is `2.3.3`;
development tracks MyGo v1.0.0-beta.19. The project is a pomodoro break
reminder: describe it by what it does, not by the UI toolkit it happens to use.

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
- Commit without asking for confirmation. Keep commits small and focused on a
  single concern, and use Conventional Commits (`feat:`, `fix:`, `docs:`,
  `chore:`, `ci:`, `refactor:`, `test:`), with an optional scope where helpful.
- CLI parity: the CLI must provide functionality equal to or greater than the
  GUI. No capability may be GUI-only; anything the GUI can do must also be
  reachable from the CLI.
- `README.md` is the default and must stay in Chinese; `README.en.md` is the
  English translation. Keep existing README badges/screenshots untouched.
- Do not add `CONTRIBUTING.md`. Do not add a separate `LICENSE` file: the
  existing `COPYING` is the only license text.
- Do not commit prebuilt binaries, build artifacts (`build/`, `vendor/`) or
  generated gettext `.mo` files.
- Do not submit to AUR. Other distributions are not officially packaged;
  users may build from the generic tarball or from source.
- Releases are built by GitHub Actions from `v*` tags, on `main` only. The
  released version is `2.3.3`; `mygo.json`, the ebuild filename and the tag
  must agree. The release workflow also verifies that the tag commit is an
  ancestor of `main`. Do not install Docker locally or reproduce packaging in
  containers.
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
- Upgrade MyGo only when v1.0.0 stable ships, or a beta fixes a problem we
  actually hit. Do not chase every beta; `v2.3.3` is the rollback point. After
  any upgrade run the full check list below plus a GUI smoke test.
- This machine is Bedrock Linux. The Gentoo stratum can be used for ebuild
  checks when needed; `strat` may fail in a restricted sandbox because it
  needs `CAP_SYS_CHROOT`, but binaries under
  `/bedrock/strata/gentoo/usr/bin/` can still be called directly.

## Build & dev commands

```bash
go test ./...                              # unit tests (config, state, settings, stats, CLI)
go vet ./...                               # Go static checks
go tool mygo vet .                         # MyGo UI lifetime checks
gofmt -l .                                 # formatting check
go build -o digital-wellbeing ./cmd/digital-wellbeing  # executable only
go tool mygo generate .                    # regenerate locales/catalog_gen.go after catalog edits
go tool mygo i18n check .                  # validate message catalogs
go tool mygo migrate-ui .                  # preview 0.x -> 1.0 mechanical rewrites
go tool mygo migrate-ui -write .           # apply them, then review the diff
go tool mygo build -platform linux/amd64   # tarball + deb + rpm + PKGBUILD
```

`mygo.json` points `main` at `./cmd/digital-wellbeing` and `icon` at
`cmd/digital-wellbeing/resources/icon.png` (the single icon used for both
`go:embed` and packaging). Keep both fields in sync if the layout changes.
`mygo build` writes to `build/linux-<arch>/`. In restricted sandboxes set
`GOPROXY=https://goproxy.cn,direct`, `CGO_ENABLED=0` and a writable `GOCACHE`
(and `GOTMPDIR` plus `GOFLAGS=-mod=vendor` when the security center blocks
module-cache reads). A full local `mygo build` may still be blocked by the
sandbox; CI is the authoritative packaging path.
`digital-wellbeing stats [today|week|all|days]` and
`digital-wellbeing config [show|set ...]` can be run directly against the built
binary to check the CLI without starting the GUI.

## Architecture

Single Go binary in the standard `cmd/<app>` layout, KISS design:

- **Work phase**: no window. A D-Bus notification fires with 5 minutes left,
  then the fullscreen overlay appears.
- **Break phase**: fullscreen window with a deadline-based countdown, a "Skip
  Break" button and a configurable end-break shortcut (`Ctrl+Q` by default,
  `Esc` or button-only also available). Skipping hides the window; the cycle
  still finishes the break duration.
- **Tray**: opens Settings, Statistics or quits. Closing the overlay does not quit.
- **Single instance**: `RequestSingleInstanceLock` is taken before `App.Run`, so
  duplicate timers cannot start.
- **Autostart**: `SetOpenAtLogin` writes XDG autostart / Run / login item; the
  app does not require systemd.
- **Statistics**: `done` is recorded when a work period finishes, `skipped` when
  the break is skipped. Data feeds a read-only GUI chart and CLI summary.

All Go source files below live in `cmd/digital-wellbeing/` as `package main`.

### MyGo v1 UI model

A view is `func()` and runs **once** when the window opens. Elements are retained;
properties bound to `*ui.Signal` update in place. Do not rebuild trees from a
timer or read mutable fields directly in a view.

- Styles are attributes from `github.com/egoist/mygo/style` (imported as `s`
  where the receiver is not `s`); use `.Style(s.Gap(12), s.FontSize(22))`, not
  the removed fluent style methods.
- Text/card values are signals or binding functions. `ui.TextInput`, `ui.Switch`
  and `ui.Segmented` take signals, not pointers to plain fields.
- `ui.Table` takes items, a key function, columns and a cell builder;
  `ui.ListState` is gone. Sorting and selection are explicit signals.
- `ui.ScrollView().Style(s.Grow(1), ...)` scrolls its children with the wheel;
  size the root to `s.Width(s.Fill), s.Height(s.Fill)` and give the ScrollView
  `s.Grow(1)` so content taller than the window is reachable without resizing.
  Inside a ScrollView, let a Table take its natural height (no `s.Grow`) to avoid
  nested scroll areas fighting each other.
- `Element.Draw` does not track signals. Keep an `ui.Element` reference and call
  `Repaint()` from a `ui.Effect` when the painted data changes. Painter text is
  shaped first with `p.ShapeText` and painted with `p.Text`.
- `ui.Shortcut(mods, key, fn)` fires while its view's window is active. For
  runtime-configurable keys, register each candidate and check the current
  config inside `fn` rather than capturing a stale value.
- `Context.After(d, fn)` runs `fn` once and returns a cancel function; it is not
  a request for another frame. The countdown uses a ticker goroutine that posts
  updates with `RunOnMain`, which still exists in v1.

### `main.go`

Holds the windows, tray, countdown signal and ticker, and embeds
`resources/icon.png` for the tray icon. `view` binds the countdown text to
`a.countdown` and the hint to `a.hint`; the timer goroutine never touches UI
state directly: `mygo.RunOnMain` wraps `showBreak`, `hideBreak` and
`updateCountdown`. The break shortcuts are registered once and gate on
`a.currentConfig().EndBreakKey`; `refreshHint` updates the hint signal after a
settings save so text and behaviour stay in sync.

The timer loop reads a config snapshot at the start of each cycle, so settings
changes apply from the next work period without locks inside the state machine.
Recording hooks live in the callbacks (`onBreak` records `done`, `skipBreak`
records `skipped`); `state.go` stays free of IO.

### `cli.go` and `platform_settings.go`

`runCLI` runs before `App.Run` and routes `--help`, `stats` and `config`;
unknown flags print help and return exit code 2, while `-d/--daemon` and
`-f/--fg` fall through to the GUI. Exit codes: 0 success, 1 IO failure, 2 usage.

`config [show | set <key> <value>]` covers all five GUI settings: `workMinutes`,
`breakMinutes`, `endBreakKey` in `config.json`, plus `openAtLogin` and `language`
through `platform_settings.go`. It prints stable `key=value` lines for scripts.
`platform_settings.go` reads/writes the same XDG files as MyGo (`autostart/<identifier>.desktop`
and `<name>/locale`), formatted to match MyGo v1.0.0-beta.19, because MyGo's
`SetOpenAtLogin` / `SetLocale` require the main-thread event loop that the CLI
does not start. Keep these formats in sync when upgrading MyGo. Settings changed
from the CLI take effect for a running GUI instance on its next launch (durations
from the next work period); `cli_test.go` verifies the on-disk format.

### `settings.go`

Owns the settings window and form signals. `parseMinutes` validates input before
writing config. Reopening the window resets existing signals instead of replacing
the state struct, so the retained view keeps working. Autostart and language are
delegated to `mygo.App.SetOpenAtLogin` / `SetLocale`, which persist those choices
on each platform; `refreshHint` is called after saving so the break overlay
reflects both the new shortcut and the new language.

### `stats.go` and `stats_ui.go`

`stats.go` is the data and CLI layer with no MyGo UI dependency: it appends JSONL
events to `$XDG_DATA_HOME/digital-wellbeing/history.jsonl` (or `~/.local/share`),
skips malformed lines, buckets events into local calendar days and prints the
`stats` CLI summary (`today|week|all`) or the 14-day `days` detail table with the
same aggregation as the GUI. `recordEvent` serializes appends because both the
timer goroutine and the main thread can write.

`stats_ui.go` owns the statistics window. Its root fills the window and wraps all
content in a `ui.ScrollView` so the 14-day bar chart, the 14-row detail table and
the total line are all reachable by scrolling. The bar chart uses the v1
`Element.Draw(func(*ui.Painter, ui.Rect))` API with `Fill` / `ShapeText` / `Text`.
The day slice lives in a signal; a `ui.Effect` repaints the chart when it changes.
The window is read-only and refreshes on open.

### `state.go`

`Machine` drives one work → break cycle. Notifications and overlay callbacks are
injected, and `now` is injectable for tests. `NewTimings` suppresses the
5-minute reminder when the work period is ≤5 minutes. `Run` returns `false` on
context cancellation.

### `config.go`

Three fields, at `~/.config/digital-wellbeing/config.json` (respects
`XDG_CONFIG_HOME`):

```json
{
  "workMinutes": 25,
  "breakMinutes": 5,
  "endBreakKey": "ctrl+q"
}
```

`endBreakKey` is one of `ctrl+q` (default), `esc` or `button` (button only).
Missing, malformed or out-of-range values fall back to defaults, so older config
files without `endBreakKey` keep working. `SaveConfig` creates parent directories.
Language and autostart are deliberately NOT stored here: MyGo already persists
them (and `platform_settings.go` mirrors those files for the CLI).

### i18n

MyGo ARB-style catalogs in `locales/`: `en.json` is the source language,
`zh-Hans.json` is Simplified Chinese. All user-facing strings — including CLI
help and errors — go through the generated functions in `locales/catalog_gen.go`;
do NOT edit that file by hand — run `go tool mygo generate .` after changing a
catalog. Keep catalogs in sync with `go tool mygo i18n check .`. The CLI selects
Chinese from the `zh` prefix of `LC_ALL` / `LANG` before MyGo starts.

### Packaging

- `mygo.json` and the ebuild filename carry the release version (currently
  `2.3.3`); they must agree with the `v*` tag.
- `mygo.json`: `main` and `icon` paths, app metadata, i18n directory and Linux
  formats (`deb`, `rpm`, `pkgbuild`; the generic tarball is always written by
  MyGo). Windows are hosted with `webview: false`.
- `.github/workflows/ci.yml`: gofmt, tests, vet, MyGo checks and build on pushes
  to `main` and PRs targeting `main`.
- `.github/workflows/release.yml`: version and tag-source check, dual-arch build
  with GTK 4 installed, `archpkg` job producing a pacman-installable `.pkg.tar.zst`,
  vendor tarball job and release publishing. All assets get `.sha256` files.
- `gentoo/app-misc/digital-wellbeing/*.ebuild`: `go-module.eclass`, offline
  vendor tarball, GTK4 runtime dependency (`x11-libs/gtk+:4`); compiles
  `./cmd/digital-wellbeing` and installs `cmd/digital-wellbeing/resources/icon.png`.
- `digital-wellbeing.desktop` and `cmd/digital-wellbeing/resources/icon.png`:
  desktop entry and the single shared icon.
- No Nix and no AUR. Other distributions build from the generic tarball/source.

See `docs/PACKAGING.md` for release details.

## Coding conventions

- Go standard formatting (`gofmt`), 4-space indentation inside tabs, line length
  around 100 columns.
- Comments explain *why*, not *what*: document threading boundaries, deadlines
  and platform quirks in Chinese where the rest of the file is Chinese, in
  English otherwise.
- Keep the state machine free of UI and IO dependencies; UI code belongs in
  `cmd/digital-wellbeing/{main.go,settings.go,stats_ui.go}`, CLI code in
  `cmd/digital-wellbeing/{cli.go,stats.go}`.
- CLI subcommands are `stats` and `config`; `-d/--daemon` and `-f/--fg` are
  accepted but ignored for compatibility. Keep CLI parity when adding features.
- Validate user input at the boundary and show a specific error; never write an
  invalid config silently.
- Do not commit build artifacts (`build/`, `vendor/`) or generated `.mo` files.

## Deliberate omissions

- Idle detection, screen locking and notification spam were removed by design.
- Statistics are read-only: no goals, streaks, categories, export or history editing.
- No WebView is used; window hosting is delegated to MyGo.
- No Nix package, no AUR package, no local Docker-based packaging.
- No `CONTRIBUTING.md` and no additional `LICENSE` file.
