import assert from 'node:assert/strict'
import { test } from 'node:test'
import { releaseNotes } from './changelog.mjs'

const log = `# Changelog

## [Unreleased]

## [0.2.0] - 2027-01-10

### Added
- Week view.

## [0.1.0] - 2026-12-07

### Added
- Log time.
- Reminders.

### Fixed
- Nothing yet.

[Unreleased]: https://example.com/compare/v0.2.0...HEAD
[0.1.0]: https://example.com/releases/tag/v0.1.0
`

test('returns the section for a version, without the heading', () => {
  const notes = releaseNotes(log, '0.1.0')
  assert.ok(notes.startsWith('### Added\n- Log time.'))
  assert.ok(notes.includes('### Fixed'))
  assert.ok(!notes.includes('## [0.1.0]'))
})

test('stops at the next version heading', () => {
  const notes = releaseNotes(log, '0.2.0')
  assert.ok(notes.includes('- Week view.'))
  assert.ok(!notes.includes('Log time'))
})

test('stops at the link references at the bottom', () => {
  assert.ok(!releaseNotes(log, '0.1.0').includes('example.com'))
})

test('a version that is not in the changelog is an error', () => {
  assert.throws(() => releaseNotes(log, '0.3.0'), /no section for version 0\.3\.0/)
})

test('an empty section is an error, so an empty release is never published', () => {
  assert.throws(() => releaseNotes('## [0.1.0] - 2026-12-07\n\n## [0.0.1]\n- x', '0.1.0'), /is empty/)
})

test('does not confuse 0.1.0 with 0.1.01 or 10.1.0', () => {
  assert.throws(() => releaseNotes('## [10.1.0] - x\n- a\n', '0.1.0'), /no section/)
  assert.throws(() => releaseNotes('## [0.1.01] - x\n- a\n', '0.1.0'), /no section/)
})

test('accepts a heading without brackets', () => {
  assert.equal(releaseNotes('## 0.1.0 - 2026-12-07\n- a\n', '0.1.0'), '- a')
})
