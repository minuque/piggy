import { readdir, rm } from "node:fs/promises"
import { join } from "node:path"

import { compareVersions, parseVersion } from "./version.mjs"

const KEEP_VERSIONS = 2

export function platformDir(root, version, target) {
  return join(root, "release", version, target)
}

/**
 * @param {string} root
 * @param {string} version
 */
export async function pruneLocalReleases(root, version, keep = KEEP_VERSIONS) {
  const releases = join(root, "release")
  const entries = await readdir(releases, { withFileTypes: true })
  const older = entries
    .filter((entry) => entry.isDirectory() && parseVersion(entry.name) && entry.name !== version)
    .map((entry) => entry.name)
    .sort((a, b) => compareVersions(b, a))
  const stale = older.slice(Math.max(0, keep - 1))

  for (const name of stale) await rm(join(releases, name), { recursive: true, force: true })
  return stale
}
