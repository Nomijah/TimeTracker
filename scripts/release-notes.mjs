#!/usr/bin/env node
// Usage: node scripts/release-notes.mjs 0.1.0 > notes.md
// Prints the changelog section for the version, followed by the first-launch note.
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { releaseNotes } from './changelog.mjs'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const version = (process.argv[2] ?? '').replace(/^v/, '')
if (!version) {
  console.error('Usage: release-notes.mjs <version>')
  process.exit(1)
}
try {
  const notes = releaseNotes(readFileSync(join(root, 'CHANGELOG.md'), 'utf8'), version)
  console.log(notes)
  console.log(`
---

**Installing:** TimeTracker is not signed with a paid certificate, so macOS and Windows warn the first time you open it. The README explains the one-time steps for each platform. Checksums are in \`SHA256SUMS.txt\`.`)
} catch (e) {
  console.error(e.message)
  process.exit(1)
}
