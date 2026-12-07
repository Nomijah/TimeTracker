# TimeTracker

A small menu bar app for logging your hours per project, with reminders so you don't forget.

- **Fast to log.** Click the icon, type `2h` or `09:00–11:30`, press Enter.
- **Local only.** Your data lives in a SQLite file on your own computer. No account, no server.
- **Small and quiet.** It lives in the menu bar (no Dock icon on macOS) and only reminds you during your work hours.

<!-- A screenshot of the popover belongs here: add it as docs/screenshot.png and show it with
     ![TimeTracker](docs/screenshot.png) -->

## Install

Download the file for your system from the [latest release](https://github.com/Nomijah/TimeTracker/releases/latest).

TimeTracker is not signed with a paid developer certificate, so macOS and Windows show a warning the first time you open it. The steps below get you past it once; after that it opens normally.

### macOS (12 or newer)

1. Open `TimeTracker-<version>-macos-universal.dmg` and drag **TimeTracker** onto **Applications**. It works on both Apple Silicon and Intel Macs.
2. Open TimeTracker from Applications. macOS says it can't verify the app. Either:
   - open **System Settings → Privacy & Security**, scroll down to the message about TimeTracker and click **Open Anyway**, or
   - run `xattr -dr com.apple.quarantine /Applications/TimeTracker.app` in Terminal and open the app again.
3. Click **Allow** when it asks to send notifications (that's how reminders reach you).

The icon appears in the menu bar. There is no Dock icon.

### Windows (10 or newer)

1. Run `TimeTracker-<version>-windows-amd64-setup.exe`. It installs just for you and doesn't need administrator rights.
2. If Windows SmartScreen says it protected your PC, click **More info**, then **Run anyway**.
3. The icon appears in the notification area. On Windows 11 it may start out hidden behind the **^** arrow: drag it onto the taskbar to keep it visible.

### Linux

TimeTracker needs GTK 4 and WebKitGTK 6.0 (Ubuntu 24.04 or newer, Debian 13 or newer, or similar).

- **AppImage:** `chmod +x TimeTracker-*.AppImage`, then run it.
- **Debian and Ubuntu:** `sudo apt install ./TimeTracker-*.deb`

The tray icon needs a desktop that supports it (KDE does; on GNOME install the *AppIndicator* extension). Without one, TimeTracker opens as an ordinary window instead.

You can check a download against `SHA256SUMS.txt` on the release page.

## Using it

Click the icon to open the window; it hides again when you click away or press Esc.

**Logging time.** Pick a project and type in the **When** field. It understands:

| You type | It means |
| --- | --- |
| `09:00–11:30` (or `9-11:30`) | from 09:00 to 11:30 |
| `2h 30m`, `45m`, `1.5h` | that much time |
| `2` | 2 hours |
| `1,45` | 1 hour 45 minutes (after the comma only `15`, `30` and `45` work) |

A length with no start time begins where your last entry that day ended, or at 09:00 if there is none. A slot can't cross midnight.

**Timer.** To track time as you work, pick a project and press **Start timer** instead of typing a time. If you started working a while ago, type the time you started in the **When** field first (`9` or `09:30`) and the timer counts from then; the time has to be earlier today. (With **Add entry**, a plain `9` still means nine hours.) Use **Pause** for a break and **Resume** afterwards; the paused time isn't counted. Press **Stop timer** when you finish and the entries are made for you: one for each stretch you worked, so a day with a break gives two entries. A stretch under a minute isn't saved. The timer keeps running if you close the window or quit the app. It stops by itself two hours after your work day ends (the entry ends at that time; a timer you left paused ends then too, and keeps what it had recorded), and if it's still running at midnight you're asked whether to keep it going.

**Projects** can be renamed, recoloured and archived. Archived projects keep their old entries.

**Reminders** (Settings): at a set time on the days you choose, or after a period with nothing logged. They only appear during the work hours you set, and clicking one opens today's entry form. *Send a test notification* checks that notifications work.

**Settings** also has launch at login and six colour schemes.

### Your data

Everything is in one file, `timetracker.db`:

| System | Folder |
| --- | --- |
| macOS | `~/Library/Application Support/TimeTracker/` |
| Windows | `%AppData%\TimeTracker\` |
| Linux | `~/.config/TimeTracker/` |

Before the app changes the database for a new version it saves a copy next to it (`timetracker.db.bak-…`). Uninstalling the app does not delete your data. To start fresh or to remove everything, delete that folder.

## Building from source

You need Go 1.26 or newer, Node.js 22 or newer, and the Wails CLI at the exact version the project uses:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
cd frontend && npm ci && cd ..
```

On Linux also install `libgtk-4-dev`, `libwebkitgtk-6.0-dev` and `pkg-config`.

| Command | What it does |
| --- | --- |
| `wails3 dev` | run the app with hot reload |
| `wails3 package` | build a package for your system into `bin/` |
| `go test ./...` | Go tests (build the frontend first: `npm run build` in `frontend/`) |
| `npm test` (in `frontend/`) | frontend tests |

Test the tray, notifications and launch at login in a packaged build, not in `wails3 dev`. More about how the code is organised is in [CLAUDE.md](CLAUDE.md), and the project plan is in [docs/PLAN.md](docs/PLAN.md). To make a release, see [docs/RELEASING.md](docs/RELEASING.md).

## License

[MIT](LICENSE). Copyright (c) 2026 Nomijah.
