# Changelog

All notable changes to TimeTracker are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-07

First release.

### Added

- **Log your hours per project.** Add a time slot with a project, a start and end time or a length, and an optional note. The When field understands `09:00–11:30`, `2h 30m`, `2` (two hours) and `1,45` (one hour 45 minutes).
- **Timer.** Press **Start timer** next to *Add entry* when you begin working on a project; a banner shows the running time. Forgot to start it? Type the time you started in the **When** field first (like `9` or `09:30`) and the timer counts from then. **Pause** it for a break and **Resume** afterwards: each stretch you worked becomes its own entry when you press **Stop timer**, so breaks are never counted. A timer that runs past midnight is saved as one entry per day.
- A timer stops by itself two hours after your work day ends, with the entry ending at that time; a timer you left paused ends then too, saving what it had recorded. If it is still running at midnight you are asked, by notification and in the window, whether to keep it running.
- "Nothing logged" reminders pause while a timer is running.
- **Day view** with the day's total, arrows to move between days, and editing and deleting of entries.
- **Projects**: add, rename, pick a colour and archive them. Archived projects keep their old entries.
- **Lives in the menu bar.** Click the tray icon to open the window under it; it hides when you click away. No Dock icon on macOS.
- **Reminders**: at set times on chosen weekdays, or when nothing has been logged for a while. They only appear during your work hours. Clicking one opens today's entry form.
- **Settings**: work hours and days, reminders, launch at login, and six colour schemes (plum & coral by default).
- Everything is stored locally in a SQLite file. Your data is backed up automatically before the app upgrades its database.
- Downloads: a universal macOS app (Apple Silicon and Intel) as a `.dmg`, a Windows installer, and a Linux AppImage and `.deb`.

### Known limitations

- The app is not signed with a paid certificate, so macOS and Windows show a warning the first time you open it (the README explains how to get past it).
- There are no automatic updates yet. To update, download the new version and install it over the old one.
- The Windows and Linux builds have had much less testing than the macOS one.
- On Linux the tray icon needs a desktop that supports it (on GNOME, the AppIndicator extension). Without one, TimeTracker opens as an ordinary window instead.

[Unreleased]: https://github.com/Nomijah/TimeTracker/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/Nomijah/TimeTracker/releases/tag/v0.1.0
