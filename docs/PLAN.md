# Time Tracker App — Project Plan

Nov 30, 2026 · @Petter

## Overview

A small menu bar app for logging hours per project, built with Wails v3 (Go) and Svelte, released free on GitHub. It runs mainly on macOS, with Windows and Linux builds from the same code.

The app does three things: you add projects by hand, you log time slots per day with an optional note, and it reminds you to log at set times or after a period without logging.

Guiding principles:

- **Fast to log.** Opening the popover and saving an entry should take under 10 seconds.
- **Local only.** Data lives in a SQLite file on the user's machine. No accounts, no server.
- **Small and quiet.** Low memory use, no Dock icon on macOS, reminders only during working hours.

## Tech stack

Wails v3 with a Svelte 5 frontend, SQLite for storage, and Wails' built-in tray, notification and updater features. Pin Wails to an exact stable version (v3.1.0 or later) in `go.mod` and CI, never `@latest`.

| Part | Choice | Why |
| --- | --- | --- |
| App shell | Wails v3 (Go 1.26+) | Small native app; stable tray API since v3.0 |
| Frontend | Svelte 5 + TypeScript + Vite | Official Wails template, small bundles |
| Styling | Plain CSS with variables | Few dependencies; easy light/dark themes |
| Storage | SQLite via `modernc.org/sqlite`, accessed only from Go | Pure Go driver; one owner of the data |
| Frontend ↔ Go | Wails services with generated TypeScript bindings | Typed calls, no hand-written IPC |
| Tray popover | Wails system tray with an attached window | Window opens under the menu bar icon |
| Reminders | Wails notifications + a Go ticker goroutine | Timing lives in Go, not the webview |
| Launch at login | Go autostart library or a macOS LaunchAgent | Check first whether Wails v3 offers it natively |
| Updates | Wails v3 updater + GitHub Releases | Built in since v3 |
| CI / releases | GitHub Actions running the `wails3` build and package tasks | One job per OS on tag push |
| Tests | Vitest (frontend), `go test` (Go) | Covers summaries and reminder logic |

## Features

The MVP covers exactly what you need daily: projects, time slots, a day view, reminders and a menu bar popover. Everything else waits until the MVP has been used for a couple of weeks.

| Feature | Scope | Notes |
| --- | --- | --- |
| Add, rename, archive projects | MVP | Archive instead of delete so old entries keep their project |
| Project colors | MVP | Small palette; helps scanning the day view |
| Log a time slot (project, start, end, note) | MVP | Accept "09:00–11:30" or a duration like "2h 30m" |
| Day view with daily total | MVP | Today by default; arrows to move between days |
| Edit and delete entries | MVP | Delete asks for confirmation |
| Menu bar popover | MVP | Tray icon on Windows and Linux |
| Scheduled reminders | MVP | Times plus weekdays, e.g. 11:45 and 16:30 Mon–Fri |
| Inactivity reminder | MVP | Nothing logged for N hours, within working hours only |
| Launch at login | MVP | Toggle in settings |
| Week summary per project | v1.0 | The numbers you copy into your timesheet |
| CSV export | v1.0 | Date range picker |
| Auto-updates | v1.0 | From GitHub Releases |
| Start/stop timer | v0.1 | Creates the slot for you; pause and resume (one entry per stretch); stops by itself 2 h after work ends; asks at midnight |
| Snooze from the notification | Later | "Remind me in 30 min" |
| Overlap warning | Later | Flags slots that overlap on the same day |
| Global keyboard shortcut | Later | Opens the popover from anywhere |
| Today's total in the menu bar | Later | e.g. "5h 20m" next to the icon |

## Data model

Four SQLite tables in the app's data directory, created through numbered migrations so the schema can change safely after release.

```sql
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL UNIQUE,
  color       TEXT NOT NULL DEFAULT '#4f7cff',
  archived    INTEGER NOT NULL DEFAULT 0,
  created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE entries (
  id          INTEGER PRIMARY KEY,
  project_id  INTEGER NOT NULL REFERENCES projects(id),
  start_at    TEXT NOT NULL,   -- local ISO time, e.g. 2026-12-01T09:00
  end_at      TEXT NOT NULL,
  note        TEXT,
  created_at  TEXT NOT NULL DEFAULT (datetime('now')),
  CHECK (end_at > start_at),
  CHECK (substr(start_at, 1, 10) = substr(end_at, 1, 10))  -- same day
);
CREATE INDEX idx_entries_start ON entries(start_at);

CREATE TABLE reminders (
  id            INTEGER PRIMARY KEY,
  kind          TEXT NOT NULL CHECK (kind IN ('scheduled', 'idle')),
  time          TEXT,            -- 'HH:MM' for scheduled
  weekdays      TEXT,            -- e.g. '1,2,3,4,5' (Mon=1)
  idle_minutes  INTEGER,         -- for idle
  enabled       INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE settings (
  key    TEXT PRIMARY KEY,
  value  TEXT NOT NULL
);  -- work_start, work_end, work_days, launch_at_login
```

**Decided:** times are stored as local wall-clock time, which keeps day views and totals simple. A slot can't cross midnight: the entry form rejects an end time on a later day, and the database enforces it too. Durations are computed from start and end, never stored.

## Architecture

Go owns the database, the reminder timer and everything that talks to the OS. The Svelte UI calls Go services through generated bindings, and listens for events such as a clicked reminder.

&#91;embedded content: app architecture · frontend, Go core, storage and OS\]

Reminder loop rules:

- Runs every 60 seconds, but only fires within working hours on working days.
- **Scheduled:** fires once when the clock passes a reminder's time on a matching weekday.
- **Idle:** fires when the latest entry ended more than `idle_minutes` ago, then waits that long again before repeating.
- Clicking a notification should open the popover on today's entry form. Check early in M3 whether Wails notifications report clicks on desktop; if not, show a dot on the tray icon until something is logged.

## Milestones

Six milestones, each ending in something you can run. After M2 you can start using the app for your own work, which is the best test of the rest.

&#91;embedded content: roadmap · 6 milestones, in order\]

**M0 · Project setup**

- [x] Install Go 1.26+ and the `wails3` CLI, pinned to an exact version
- [x] `wails3 init` with the Svelte + TypeScript template; set app name and bundle identifier
- [x] Add Prettier, ESLint, Vitest, `go vet` and `golangci-lint`
- [x] CI workflow: build and test on macOS, Windows and Linux for every push

**M1 · Core logging**

- [x] SQLite with `modernc.org/sqlite`, database in the app data folder, migration runner
- [x] Go services: projects CRUD, add/update/delete entry, `ListDay`; generate TypeScript bindings
- [x] Duration parser for "2h 30m" and "09:00–11:30", with unit tests
- [x] Projects view, Today view with daily total, day navigation, entry form

**Appearance** (added after M1)

- [x] Six color schemes from the icon kit, switchable in a Settings tab and remembered; default plum & coral. The template background photo is gone: every color comes from the scheme.
- [x] Plum & coral app icon in the macOS, Windows and Linux build files

**M2 · Menu bar**

Built, unit-tested and confirmed by hand on macOS. Windows and Linux haven't been looked at yet (they can't be tested in CI).

- [x] Tray icon as a macOS template image, so it adapts to light and dark menu bars (monochrome icons for every platform: template on macOS, black/white pair on Windows, neutral grey on Linux)
- [x] Frameless, hidden window attached to the tray icon, hidden on blur (popover 420×640)
- [x] Accessory activation policy on macOS (no Dock icon). Verified: the packaged app is a `UIElement` process.
- [x] Tray menu with Quit; launch-at-login toggle (also in Settings; Wails has a native autostart manager, so no extra library)
- [ ] Linux without a tray (e.g. GNOME without the AppIndicator extension): opens an ordinary 520×720 window instead, so the app stays reachable (the window options are unit-tested; the D-Bus detection is only type-checked and needs a real Linux desktop)
- [ ] Look at the tray and popover on Windows and Linux (icon visibility on light and dark taskbars/panels, popover placement)

**M3 · Reminders**

Built, unit-tested and confirmed by hand on macOS. Notifications confirmed working on a packaged, ad-hoc signed `.app` on macOS. Windows and Linux haven't been tried.

- [x] Settings view: work hours and work days
- [x] Reminder list: add, edit, enable and disable (and delete)
- [x] Go reminder loop (goroutine + ticker) with an injectable clock, so the logic is unit tested
- [x] Wails notifications wired up and tested in a packaged `.app` (Settings has a "Send a test notification" button)
- [x] Clicking a notification opens the popover on today's entry form. Confirmed by hand that a click opens the app; that it lands on the Day view with the When field focused is covered by tests only.

**M4 · Release v0.1**

Everything is prepared. The macOS part is verified here; the Windows and Linux builds, the workflow itself, the screenshot and the tag are still to do. How to release is in `docs/RELEASING.md`.

- [ ] Release workflow on version tags: one job per OS running the `wails3` package tasks, universal macOS build. Written (`.github/workflows/release.yml`, with a manual dry-run mode) and its YAML checks out, but it has never run: do a manual run from the Actions tab before tagging.
- [x] Ad-hoc signing with `codesign --force --deep -s -` on the `.app`, then wrap it in a `.dmg`. Verified locally with `wails3 task release:macos`: universal binary (x86_64 + arm64), signature verifies, the `.dmg` verifies and holds `TimeTracker.app` and an Applications shortcut, and the app launches.
- [ ] README: install and first-launch steps per platform, screenshot. Written; the screenshot of the popover is missing (add `docs/screenshot.png`).
- [ ] LICENSE and CHANGELOG; tag `v0.1.0`. MIT `LICENSE` and `CHANGELOG.md` are written, and the version is already 0.1.0 everywhere (`node scripts/bump-version.mjs --check`). The tag is the last step, after the workflow dry run and the screenshot.

**M5 · Version 1.0**

- [x] Week view with totals per project (Week tab: projects × Monday–Sunday, with day and week totals; `EntryService.ListWeek`)
- [ ] CSV export for a date range
- [ ] Wails updater pointed at GitHub Releases, with an update prompt in the app
- [ ] Tag `v1.0.0` and confirm a v0.1 install updates to it

## Distribution

Releases are built by GitHub Actions on every version tag and published as GitHub Releases. Nothing is signed with paid certificates.

| Platform | Artifacts | Signing | User's first launch |
| --- | --- | --- | --- |
| macOS | Universal `.app` in a `.dmg` (Apple Silicon + Intel) | Ad-hoc (`codesign -s -`) | System Settings → Privacy & Security → Open Anyway, or `xattr -dr com.apple.quarantine` |
| Windows | NSIS `.exe` installer | None | SmartScreen: More info → Run anyway |
| Linux | `.AppImage` and `.deb` | None | Make the AppImage executable |

Release steps:

1. Bump the version in the Wails build config and `package.json` (one script does both).
2. Update `CHANGELOG.md`.
3. Tag and push: `git tag v0.2.0 && git push --tags`.
4. The release workflow builds and packages each platform and uploads the files to a draft release.
5. Review the draft and publish it.

In M5, check how the Wails v3 updater verifies downloads and what it reads from GitHub Releases. If it uses a signing key, keep the private key in GitHub Actions secrets and a password manager: losing it means existing installs can no longer update.

The README needs install steps per platform, the first-launch instructions above, and a screenshot of the popover.

## Risks and open questions

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Wails v3 is a young stable line (v3.0 shipped autumn 2026) | Bugs in tray, notifications or packaging | Pin an exact version; read release notes before upgrading |
| Notifications may not show during `wails3 dev` on macOS | Reminders look broken during development | Test reminders with a packaged, ad-hoc signed `.app` |
| Users stuck at the Gatekeeper block | Fewer installs, confused issues | Clear README steps with screenshots |
| Tray window placement differs on Windows/Linux | Window appears in odd places | Fall back to a centered window; test on each OS before v1.0 |
| Linux tray support varies by desktop | No tray icon on some setups | Document supported desktops; allow opening as a normal window |
| Schema changes after users have data | Data loss on update | Numbered migrations from day one; back up the DB file before migrating |
| Losing an updater signing key | No more auto-updates for existing users | Store it in a password manager and GitHub secrets |

Open questions:

- [x] App name: **TimeTracker**, bundle ID `io.github.nomijah.timetracker`. Icon still open (default Wails icon for now).
- [x] Round durations in summaries? No: the week view shows exact minutes.
- [x] Week starts on Monday (the week view too).
