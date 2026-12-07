// Pulls one version's section out of a Keep a Changelog style CHANGELOG.md,
// for the body of a GitHub release.

/**
 * The text under "## [version]" up to the next "## " heading (or the link
 * references at the bottom). Throws if the version has no section or it is empty.
 */
export function releaseNotes(changelog, version) {
  const lines = changelog.split('\n')
  const heading = new RegExp(`^## \\[?${version.replace(/\./g, '\\.')}\\]?(\\s|$)`)
  const start = lines.findIndex((l) => heading.test(l))
  if (start < 0) throw new Error(`CHANGELOG.md has no section for version ${version} ("## [${version}] - date")`)

  const body = []
  for (const line of lines.slice(start + 1)) {
    if (/^## /.test(line) || /^\[[^\]]+\]: /.test(line)) break
    body.push(line)
  }
  const text = body.join('\n').trim()
  if (!text) throw new Error(`The CHANGELOG.md section for ${version} is empty`)
  return text
}
