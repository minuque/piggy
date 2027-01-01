import { readdir, readFile } from "node:fs/promises"
import { join } from "node:path"

const macAssets = (arch) => ({
  installer: (version) => `piggy-${version}-${arch}.dmg`,
  script: "install.sh",
})

const TARGETS = {
  "windows-amd64": {
    installer: (version) => `piggy-setup-${version}-amd64.exe`,
    script: "install.ps1",
  },
  "darwin-arm64": macAssets("arm64"),
  "darwin-amd64": macAssets("amd64"),
}

export const RELEASE_TARGETS = Object.keys(TARGETS)
export const MUTABLE_ASSETS = new Set([
  "SHA256SUMS",
  ...Object.values(TARGETS).map(({ script }) => script),
  ...RELEASE_TARGETS.map(manifestName),
])

export function manifestName(target) {
  return `update-${target}.json`
}

export function installerName(target, version) {
  return TARGETS[target].installer(version)
}

export function archiveName(target, version) {
  return `piggy-${version}-${target}.tar.gz`
}

/**
 * @param {Record<string, string>} dirs
 * @param {string} version
 */
export async function collectReleaseFiles(dirs, version) {
  const files = new Map()

  for (const [target, dir] of Object.entries(dirs)) {
    const entries = new Set(await readdir(dir).catch(() => []))
    const required = [installerName(target, version), archiveName(target, version)]
    const mutable = [TARGETS[target].script, manifestName(target)]
    const missing = [...required, ...mutable].find((name) => !entries.has(name))

    if (missing) throw new Error(`缺少发布产物：${join(dir, missing)}`)
    const manifest = JSON.parse(await readFile(join(dir, manifestName(target)), "utf8"))

    if (manifest.version !== version)
      throw new Error(
        `${join(dir, manifestName(target))} 的版本是 ${manifest.version}，应为 ${version}`,
      )
    const deltas = [...entries]
      .filter(
        (name) => name.startsWith("piggy-") && name.endsWith(`-to-${version}-${target}.delta`),
      )
      .sort()
    const sums = target.startsWith("windows-") && entries.has("SHA256SUMS") ? ["SHA256SUMS"] : []

    for (const name of [...required, ...deltas, ...sums, ...mutable]) {
      const filePath = join(dir, name)
      const existing = files.get(name)

      if (existing && !(await readFile(existing)).equals(await readFile(filePath)))
        throw new Error(`${existing} 与 ${filePath} 同名但内容不同，发布后只能留一份`)
      if (!existing) files.set(name, filePath)
    }
  }
  const list = [...files].map(([name, filePath]) => ({ name, filePath }))

  return [
    ...list.filter(({ name }) => !MUTABLE_ASSETS.has(name)),
    ...list.filter(({ name }) => MUTABLE_ASSETS.has(name)),
  ]
}
