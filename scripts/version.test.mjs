import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  collectVersions,
  problems,
  readConfigVersion,
  setConfigVersion,
  setLockVersion,
  setPackageVersion,
  validate,
} from './version.mjs'

const config = `version: '3'

info:
  companyName: "TimeTracker"
  productIdentifier: "io.github.nomijah.timetracker"
  version: "0.0.1" # The application version
#   version: "9.9.9"
`

test('validate accepts MAJOR.MINOR.PATCH only', () => {
  assert.equal(validate('0.1.0'), '0.1.0')
  assert.equal(validate('12.3.456'), '12.3.456')
  for (const bad of ['v0.1.0', '0.1', '1.2.3.4', '1.2.3-beta', '', 'latest', ' 1.2.3']) {
    assert.throws(() => validate(bad), /not a version/, bad)
  }
})

test('config version is read and set without touching anything else', () => {
  assert.equal(readConfigVersion(config), '0.0.1')
  const out = setConfigVersion(config, '0.2.0')
  assert.equal(readConfigVersion(out), '0.2.0')
  assert.ok(out.startsWith("version: '3'\n"), "the Taskfile `version: '3'` must stay")
  assert.ok(out.includes('# The application version'), 'the comment must stay')
  assert.ok(out.includes('#   version: "9.9.9"'), 'commented-out examples must stay')
  assert.equal(out.replace('0.2.0', '0.0.1'), config)
})

test('config without a version is an error, not a silent no-op', () => {
  assert.throws(() => readConfigVersion("version: '3'\n"), /could not find/)
  assert.throws(() => setConfigVersion("version: '3'\n", '1.0.0'), /could not find/)
})

test('package.json keeps its shape and ends with a newline', () => {
  const text = JSON.stringify({ name: 'frontend', version: '0.0.0', scripts: { test: 'vitest' } }, null, 2) + '\n'
  const out = setPackageVersion(text, '0.1.0')
  assert.equal(JSON.parse(out).version, '0.1.0')
  assert.equal(JSON.parse(out).name, 'frontend')
  assert.ok(out.endsWith('}\n'))
})

test('the lock file is updated in both places', () => {
  const lock = JSON.stringify({ name: 'frontend', version: '0.0.0', packages: { '': { name: 'frontend', version: '0.0.0' } } })
  const out = JSON.parse(setLockVersion(lock, '0.3.0'))
  assert.equal(out.version, '0.3.0')
  assert.equal(out.packages[''].version, '0.3.0')
})

function fixtures(over = {}) {
  const files = {
    'build/config.yml': config.replace('0.0.1', '0.1.0'),
    'frontend/package.json': JSON.stringify({ version: '0.1.0' }),
    'frontend/package-lock.json': JSON.stringify({ version: '0.1.0', packages: { '': { version: '0.1.0' } } }),
    'build/darwin/Info.plist': '<key>CFBundleShortVersionString</key>\n\t\t<string>0.1.0</string>',
    'build/linux/nfpm/nfpm.yaml': 'name: "timetracker"\nversion: "0.1.0"\n',
    'build/windows/info.json': '{ "fixed": { "product_version": "0.1.0" } }',
    ...over,
  }
  return (path) => files[path]
}

test('check passes when everything agrees, with or without a matching tag', () => {
  const found = collectVersions(fixtures())
  assert.equal(found.length, 7)
  assert.deepEqual(problems(found), [])
  assert.deepEqual(problems(found, 'v0.1.0'), [])
})

test('check names each file that disagrees', () => {
  const found = collectVersions(
    fixtures({
      'frontend/package.json': JSON.stringify({ version: '0.0.9' }),
      'build/darwin/Info.plist': '<key>CFBundleShortVersionString</key><string>0.0.1</string>',
    }),
  )
  const out = problems(found)
  assert.equal(out.length, 2)
  assert.match(out[0], /frontend\/package\.json is 0\.0\.9, but build\/config\.yml says 0\.1\.0/)
  assert.match(out[1], /Info\.plist is 0\.0\.1/)
})

test('check reports a version that is missing from a generated file', () => {
  const out = problems(collectVersions(fixtures({ 'build/linux/nfpm/nfpm.yaml': 'name: x\n' })))
  assert.equal(out.length, 1)
  assert.match(out[0], /nfpm\.yaml is missing/)
})

test('check rejects a tag that does not match the version', () => {
  const found = collectVersions(fixtures())
  assert.match(problems(found, 'v0.2.0')[0], /tag v0\.2\.0 does not match version 0\.1\.0 \(expected v0\.1\.0\)/)
  assert.match(problems(found, '0.1.0')[0], /expected v0\.1\.0/) // the "v" is required
})
