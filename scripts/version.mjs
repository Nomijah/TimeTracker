// Version handling shared by the bump script and its tests. The app version
// lives in build/config.yml (the source of truth) and frontend/package.json;
// the platform files (Info.plist, installer metadata, Linux package) are
// generated from the config by `wails3 task common:update:build-assets`.

export const SEMVER = /^\d+\.\d+\.\d+$/

export function validate(version) {
  if (!SEMVER.test(version)) {
    throw new Error(`"${version}" is not a version like 0.1.0 (MAJOR.MINOR.PATCH, no "v" prefix)`)
  }
  return version
}

// build/config.yml: the app version is the indented `version: "x"` under `info:`
// (the file's first line, `version: '3'`, is the Taskfile format and must stay).
const CONFIG_VERSION = /^(  version: ")([^"]*)(")/m

export function readConfigVersion(text) {
  const m = CONFIG_VERSION.exec(text)
  if (!m) throw new Error('could not find the app version in build/config.yml')
  return m[2]
}

export function setConfigVersion(text, version) {
  validate(version)
  if (!CONFIG_VERSION.test(text)) throw new Error('could not find the app version in build/config.yml')
  return text.replace(CONFIG_VERSION, `$1${version}$3`)
}

// frontend/package.json
export function readPackageVersion(text) {
  return JSON.parse(text).version
}

export function setPackageVersion(text, version) {
  validate(version)
  const json = JSON.parse(text)
  json.version = version
  return JSON.stringify(json, null, 2) + '\n'
}

// frontend/package-lock.json repeats the version at the top and for the root package.
export function readLockVersions(text) {
  const json = JSON.parse(text)
  return [json.version, json.packages?.['']?.version]
}

export function setLockVersion(text, version) {
  validate(version)
  const json = JSON.parse(text)
  json.version = version
  if (json.packages?.['']) json.packages[''].version = version
  return JSON.stringify(json, null, 2) + '\n'
}

// Files generated from the config. Read-only here: only used to check they are up to date.
const GENERATED = {
  'build/darwin/Info.plist': /<key>CFBundleShortVersionString<\/key>\s*<string>([^<]*)<\/string>/,
  'build/linux/nfpm/nfpm.yaml': /^version: "([^"]*)"/m,
  'build/windows/info.json': /"product_version":\s*"([^"]*)"/,
}

/**
 * Every place the version appears, as { where, version }. `read(path)` returns
 * a file's text, so tests can supply fixtures.
 */
export function collectVersions(read) {
  const found = [
    { where: 'build/config.yml', version: readConfigVersion(read('build/config.yml')) },
    { where: 'frontend/package.json', version: readPackageVersion(read('frontend/package.json')) },
  ]
  const [top, root] = readLockVersions(read('frontend/package-lock.json'))
  found.push({ where: 'frontend/package-lock.json', version: top })
  found.push({ where: 'frontend/package-lock.json (root package)', version: root })
  for (const [path, re] of Object.entries(GENERATED)) {
    const m = re.exec(read(path))
    found.push({ where: path, version: m ? m[1] : undefined })
  }
  return found
}

/**
 * Problems with the versions: any that disagree with the config's, and (when
 * given) a git tag that doesn't match it. Empty means all is well.
 */
export function problems(found, tag) {
  const want = found[0].version
  const out = found
    .filter((f) => f.version !== want)
    .map((f) => `${f.where} is ${f.version ?? 'missing'}, but build/config.yml says ${want}`)
  if (tag !== undefined && tag !== `v${want}`) {
    out.push(`tag ${tag} does not match version ${want} (expected v${want})`)
  }
  return out
}
