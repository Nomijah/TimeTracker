#!/usr/bin/env node
// Usage:
//   node scripts/bump-version.mjs 0.2.0         set the version everywhere
//   node scripts/bump-version.mjs --check       fail if the versions disagree
//   node scripts/bump-version.mjs --check --tag v0.2.0
//                                               ... or if the tag doesn't match
//   node scripts/bump-version.mjs --print       print the current version (for scripts)
import { execFileSync } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import {
  collectVersions,
  readConfigVersion,
  problems,
  setConfigVersion,
  setLockVersion,
  setPackageVersion,
  validate,
} from './version.mjs'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const read = (path) => readFileSync(join(root, path), 'utf8')
const write = (path, text) => writeFileSync(join(root, path), text)

const args = process.argv.slice(2)

if (args.length === 1 && args[0] === '--print') {
  console.log(readConfigVersion(read('build/config.yml')))
} else if (args.includes('--check')) {
  const tagAt = args.indexOf('--tag')
  const tag = tagAt >= 0 ? args[tagAt + 1] : undefined
  if (tagAt >= 0 && !tag) fail('--tag needs a value, like --tag v0.2.0')
  const found = collectVersions(read)
  for (const f of found) console.log(`${f.version ?? '(missing)'}\t${f.where}`)
  const bad = problems(found, tag)
  if (bad.length) fail(bad.join('\n') + '\n\nRun: node scripts/bump-version.mjs ' + found[0].version)
  console.log('\nAll versions agree' + (tag ? ` and match ${tag}.` : '.'))
} else if (args.length === 1 && !args[0].startsWith('-')) {
  const version = args[0].replace(/^v/, '')
  try {
    validate(version)
  } catch (e) {
    fail(e.message)
  }
  write('build/config.yml', setConfigVersion(read('build/config.yml'), version))
  write('frontend/package.json', setPackageVersion(read('frontend/package.json'), version))
  write('frontend/package-lock.json', setLockVersion(read('frontend/package-lock.json'), version))
  console.log(`Set version ${version} in build/config.yml and frontend/package.json (+ lock file).`)

  // The platform files (Info.plist, installer metadata, Linux package) are generated from the config.
  try {
    execFileSync('wails3', ['task', 'common:update:build-assets'], { cwd: root, stdio: 'inherit' })
  } catch {
    fail(
      'Could not run `wails3 task common:update:build-assets`. Install the pinned wails3 CLI, run that ' +
        'command, then check with: node scripts/bump-version.mjs --check',
    )
  }
  console.log(`\nDone. Next: update CHANGELOG.md, commit, then tag v${version}.`)
} else {
  fail('Usage: bump-version.mjs <version> | --check [--tag vX.Y.Z] | --print')
}

function fail(message) {
  console.error(message)
  process.exit(1)
}
