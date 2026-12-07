# Releasing

A release is built by GitHub Actions when you push a version tag. Nothing is published until you press the button on the draft.

## Steps

1. **Pick the version** (`MAJOR.MINOR.PATCH`) and set it everywhere with one command:

   ```sh
   node scripts/bump-version.mjs 0.2.0
   ```

   It updates `build/config.yml`, `frontend/package.json` and the lock file, then regenerates the platform files (macOS plist, Windows installer metadata, Linux package) with `wails3 task common:update:build-assets`. Check the result with `node scripts/bump-version.mjs --check`.

2. **Update `CHANGELOG.md`.** Rename `[Unreleased]` content into a `## [0.2.0] - YYYY-MM-DD` section and fix the links at the bottom. The release notes are taken from that section, and the release workflow stops if it is missing or empty.

3. **Commit and tag, then push:**

   ```sh
   git commit -am "Release 0.2.0"
   git tag v0.2.0
   git push && git push --tags
   ```

   The tag must be `v` plus the version. The workflow checks that they match and stops if not.

4. **Wait for the workflow** (Actions tab → *Release*). It builds macOS (universal), Windows and Linux in parallel, then creates a **draft** release with the installers, `SHA256SUMS.txt` and the changelog notes.

5. **Review the draft** on the Releases page, download and try the installers, then publish it.

## Trying the build without releasing

Run the workflow by hand: Actions → *Release* → *Run workflow*. It builds everything and attaches the files to that run (under *Artifacts*) but creates no release. Do this after changing anything under `build/` or the workflow itself.

## What gets built

| Platform | File | Notes |
| --- | --- | --- |
| macOS | `TimeTracker-<version>-macos-universal.dmg` | Apple Silicon and Intel in one app, signed ad hoc (`codesign -s -`), not notarised. Built locally with `wails3 task release:macos`. |
| Windows | `TimeTracker-<version>-windows-amd64-setup.exe` | NSIS installer, per-user install (no administrator rights). |
| Linux | `TimeTracker-<version>-linux-amd64.AppImage` and `.deb` | Needs GTK 4 and WebKitGTK 6.0. |

None of these use a paid signing certificate, so the first launch shows an OS warning (the README explains how to get past it). Automatic updates are planned for 1.0 (see `docs/PLAN.md`); until then people update by installing the new version over the old one.
