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
- Go owns the database, the reminder loop, and all OS integration: tray, notifications, launch at login, updater.
- The frontend only calls Go services through the generated bindings and listens for events. The frontend never touches the database and never runs timers.
- Schema changes go only through numbered migrations.
- Times are stored as local ISO strings (`YYYY-MM-DDTHH:MM`); local time is a deliberate choice, so don't store UTC. Durations are computed and never stored.
- A slot never crosses midnight: start and end must be on the same date. Enforce this in the Go service and in the schema (CHECK constraint).
- Reminder logic takes an injectable clock so it can be unit tested.
- On macOS the app is an accessory app: no Dock icon, and the window is attached to the tray icon.

## Code layout
- `internal/db`: opens SQLite, runs numbered migrations from `internal/db/migrations/NNNN_name.sql` (tracked in `PRAGMA user_version`; the file is copied to `*.bak-*` before any pending migration runs on an existing database).
- `internal/service`: Wails services (`ProjectService`, `EntryService`). All validation lives here; the schema CHECKs are a second line of defence.
- `internal/theme`: the color schemes. `schemes.json` is the single source of truth (colors are never hard-coded elsewhere); Go serves it to the frontend, and `frontend/src/lib/theme.ts` turns the chosen scheme into CSS variables that `app.css` derives everything from. The choice is saved in the `settings` table (`color_scheme`).
- `internal/timeparse`: parses "09:00–11:30" and "2h 30m".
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
- Until the first release, migration 1 may still be edited. After v0.1.0 never edit a shipped migration; add a new one.

## Workflow
- Work on one milestone at a time (M0–M5 in `docs/PLAN.md`), and tick its tasks off there when they're done.
- Run the Go and frontend tests before calling a task done.
- Test macOS notifications in a packaged `.app`, not in `wails3 dev`.
- When unsure about a Wails v3 API, check the docs or source for the pinned version instead of guessing.
