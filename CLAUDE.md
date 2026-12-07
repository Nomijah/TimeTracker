# Time tracker (Wails v3 + Svelte)

Menu bar app for logging hours per project, with reminders. Runs mainly on macOS, and also on Windows and Linux.
The full plan is in `docs/PLAN.md`. Read it before starting a milestone.

## Stack
- Wails v3 (Go 1.26+), pinned to an exact version in `go.mod`. Never use `@latest`.
- Svelte 5 + TypeScript + Vite frontend, from the Wails Svelte template.
- SQLite via `modernc.org/sqlite`, accessed only from Go.
- Tests: `go test ./...` for Go and Vitest for the frontend.

## Commands
- `wails3 dev`: run the app with hot reload
- `wails3 build`: production build
- `wails3 generate bindings`: run after changing any Go service (bindings are gitignored; CI regenerates them)
- Frontend (in `frontend/`): `npm run lint`, `npm run format:check`, `npm run check`, `npm test`
- Go: `go vet ./...`, `golangci-lint run ./...`, `go test ./...` (run `npm run build` in `frontend/` first so `frontend/dist` exists)

## Architecture rules
- Go owns the database, the reminder loop, the stopwatch timer, and all OS integration: tray, notifications, launch at login, updater.
- The frontend only calls Go services through the generated bindings and listens for events. The frontend never touches the database and never decides anything based on time. It may run a one-second ticker to redraw an elapsed time, but the start time and every decision come from Go.
- Schema changes go only through numbered migrations.
- Times are stored as local ISO strings (`YYYY-MM-DDTHH:MM`); local time is a deliberate choice, so don't store UTC. Durations are computed and never stored.
- A slot never crosses midnight: start and end must be on the same date. Enforce this in the Go service and in the schema (CHECK constraint).
- Reminder logic takes an injectable clock so it can be unit tested.
- On macOS the app is an accessory app: no Dock icon, and the window is attached to the tray icon.

## Code layout
- `internal/db`: opens SQLite, runs numbered migrations from `internal/db/migrations/NNNN_name.sql` (tracked in `PRAGMA user_version`; the file is copied to `*.bak-*` before any pending migration runs on an existing database).
- `internal/service`: Wails services (`ProjectService`, `EntryService`). All validation lives here; the schema CHECKs are a second line of defence.
- `internal/theme`: the color schemes. `schemes.json` is the single source of truth (colors are never hard-coded elsewhere); Go serves it to the frontend, and `frontend/src/lib/theme.ts` turns the chosen scheme into CSS variables that `app.css` derives everything from. The choice is saved in the `settings` table (`color_scheme`).
- `internal/reminder`: the reminder engine. `Engine.Tick` decides what is due from a `Store`, a `Notifier` and an injectable `Clock` (all fakes in tests); `SQLStore` is the database side, and `LoadSchedule`/`SaveSchedule` own the working hours in the `settings` table (`work_start`, `work_end`, `work_days`). `main.go` runs it every minute once the app has started.
- `internal/service/reminders.go` and `notify.go`: reminder CRUD with validation, and the "send a test notification" button's backend.
- `internal/desktop/notifier.go`: wraps Wails' notification service. A click on a notification shows the window and emits `showToday`; showing the window emits `windowShown` (the frontend focuses the When field on both).
- `internal/timer`: the start/stop timer. `Manager` keeps the one timer in the `timer` table (so it survives a restart) and turns it into entries when stopped. A timer is a series of stretches: Pause ends the current stretch (kept in `timer_segment`) and Resume starts a new one, and when the timer stops each stretch becomes its own entry, split per day if it crosses midnight; `Watcher` stops a forgotten timer and asks the midnight question. The rules are pure functions (`Spans`, `Cutoff`). `service.TimerService` only hands calls to the Manager. Go emits `timerChanged` whenever the timer changes, including by itself, and the day view reloads.
- `internal/timeparse`: parses "09:00–11:30" and "2h 30m".
- `internal/desktop`: the native shell. `window.go` builds the window options for two modes: a frameless popover attached to the tray icon (hidden at start, hides on blur or Escape; 420×640) and an ordinary window (520×720) used when the desktop has no tray. `tray.go` builds the tray icon and menu (Open, Launch at login, Quit). `sni/` checks for a StatusNotifier watcher on Linux (without one the tray icon never appears, so the app falls back to the ordinary window).
- `internal/desktop/icons`: the monochrome tray icons (tracked, embedded): `mac-template.png` (black, tinted by macOS), `win-light.png` / `win-dark.png` (black / white for the taskbar), `linux.png` (neutral grey: Wails reuses one icon for light and dark panels on Linux). All derived from the icon kit's menu-bar glyph.
- `internal/service/launch.go`: launch at login, over Wails' `app.Autostart`. The OS registration is the source of truth (nothing in the database). It emits the `launchAtLogin` event so the tray menu and an open Settings page stay in sync.
- `scripts/`: release helpers (plain Node, tested with `node --test "scripts/*.test.mjs"`). `bump-version.mjs` sets the version in `build/config.yml`, `frontend/package.json` and the lock file and regenerates the platform files, `--check` verifies they agree (CI runs it), `release-notes.mjs` pulls a version's section out of `CHANGELOG.md`. See `docs/RELEASING.md`.
- `Taskfile.yml` `release:macos`: universal, ad-hoc signed `TimeTracker.app` in a `.dmg`. The DMG background and icon in `build/darwin/` are ours (the Wails ones were removed).
- `frontend/src/lib`: Svelte components, plus `api.ts`, the only file that imports the generated bindings (tests mock it).
- The database is in the OS user config dir (`TimeTracker/timetracker.db`); set `TIMETRACKER_DB` to use another file, e.g. for development.

## Images
- `images/` is the untracked source art kit (all schemes, SVG masters). Don't commit it. Only the files the app actually uses are tracked: `build/appicon.png` (full-bleed, Linux), `build/darwin/icons.icns` and `build/windows/icon.ico`.
- Those icons are finished files from the kit. `generate:icons` in `build/Taskfile.yml` is a no-op on purpose (the Wails generator takes one image and can't make both a macOS icon and a full-bleed Windows one). To change the icon, replace the three files.
- The Wails Icon Composer logo (`appicon.icon`, `Assets.car`) and `CFBundleIconName` were removed, because they take precedence over `icons.icns` on macOS.

## Decisions
- In the When field a bare number is hours ("2" = 2h) and "1,45" or "1.45" is 1h 45m: the part after the separator is minutes, and only ,15 ,30 and ,45 are accepted. With an `h` suffix a decimal is real decimal hours ("1.5h" = 1h 30m).
- A duration-only entry ("2h 30m", "2", "1,45") starts where the day's latest entry ends, or at 09:00 on an empty day. It is rejected if it would reach midnight.
- Project names are unique ignoring case (`COLLATE NOCASE` in migration 1). Entries can't be added to an archived project, but existing entries on one can still be edited.
- Each color scheme's text must stay readable: `theme.test.ts` checks contrast for every scheme in `schemes.json` (text 7:1, muted text 4.5:1, accent 3:1, text on accent buttons 4.5:1). Add a scheme and the tests tell you if it's too faint.
- Reminder rules: nothing fires outside working hours or on non-working days (a reminder at or after the end of work hours never fires; the Settings page warns about that). A scheduled reminder fires once when the clock passes its time; the first tick after launch never fires reminders from the past, and a reminder more than 15 minutes late (e.g. after sleep) is skipped. An idle reminder counts from the end of today's latest entry, or from the start of work if nothing is logged yet today, and waits the same time again before repeating.
- Weekdays are ISO numbers (Monday=1 … Sunday=7) everywhere, and weeks start on Monday in the UI.
- Svelte doesn't notice when the user changes a DOM input and the state doesn't change. After a rejected save, put the saved value back explicitly (re-create the input with `{#key}`, or reset `checked`), and don't let a reload clear an error message that was just shown.
- Starting a timer from an earlier time: the text in the When field is the start time when **Start timer** is pressed ("9", "9:30", "09:30"), so a bare number means a clock time there but hours for **Add entry**. It must be today and not in the future, and not so early that the timer would already be past its auto-stop cutoff (that is refused with a message suggesting an entry instead). Parsing and all checks are in Go (`Manager.StartFrom`).
- Timer rules: Stop saves the time as entries, one per stretch worked (seconds are dropped; a stretch under a minute saves nothing). Entries are start/end slots and durations are computed, so a pause is never a gap inside one entry: it separates two entries. Nothing is saved until Stop, and Discard throws away every stretch. A timer that crosses midnight is split into one entry per day, each day ending at 23:59 and the next starting at 00:00 (the one minute between is not counted). A timer stops by itself two hours after the end of the work day on the day it started, and its entry ends exactly then, even if the app wasn't running (a timer started after that moment has no such limit). A timer still running at midnight triggers a notification with Keep running / Stop timer buttons and a banner in the window; no answer means it keeps running, and it asks again after the next midnight. "Stop" from that question ends the timer at midnight, however late it is answered. A paused timer isn't counting time, so it never gets the midnight question; it ends by itself at the same moment a running timer would (or at midnight, if it was started after that moment), saving its recorded stretches and sending a notification. Idle reminders pause while a timer exists, running or paused; scheduled ones don't.
- Until the first release, migration 1 may still be edited. After v0.1.0 never edit a shipped migration; add a new one.

## Menu bar app notes
- The window is hidden when it loses focus. To keep it open while debugging in `wails3 dev`, temporarily set `HideOnFocusLost: false` in `internal/desktop/window.go`.
- Test the tray, the Dock-icon behaviour and launch at login in the packaged app (`wails3 package`), not just `wails3 dev`: `wails3 dev` runs an unbundled binary, where launch-at-login registers a LaunchAgent pointing at the dev build.
- Tray appearance and window placement can't be tested in CI. Check them by hand on each OS before a release.

## Workflow
- Work on one milestone at a time (M0–M5 in `docs/PLAN.md`), and tick its tasks off there when they're done.
- Run the Go and frontend tests before calling a task done.
- Test macOS notifications in a packaged `.app`, not in `wails3 dev`.
- A visual check on a hand-written mock page proves nothing is wired up: it can show a tab the real app doesn't have. Cover navigation and wiring with tests of the real `App`, and make scripted edits assert that their pattern matched.
- When unsure about a Wails v3 API, check the docs or source for the pinned version instead of guessing.
