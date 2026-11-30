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

## Workflow
- Work on one milestone at a time (M0–M5 in `docs/PLAN.md`), and tick its tasks off there when they're done.
- Run the Go and frontend tests before calling a task done.
- Test macOS notifications in a packaged `.app`, not in `wails3 dev`.
- When unsure about a Wails v3 API, check the docs or source for the pinned version instead of guessing.
