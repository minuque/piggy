import { createHash } from "node:crypto"
import { readdir, readFile, writeFile } from "node:fs/promises"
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
  "linux-amd64": {
    installer: (version) => `piggy_${version}_amd64.deb`,
    script: "install.sh",
  },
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

function isManifestName(name) {
  return name.startsWith("update-") && name.endsWith(".json")
}

export async function fileSha256(filePath) {
  return createHash("sha256")
    .update(await readFile(filePath))
    .digest("hex")
}

export async function formatReleaseChecksums(files) {
  const rows = await Promise.all(
    files
      .filter(({ name }) => name !== "SHA256SUMS" && !isManifestName(name))
      .map(async ({ name, filePath, content }) => ({
        name,
        sum: content
          ? createHash("sha256").update(content).digest("hex")
          : await fileSha256(filePath),
      })),
  )

  rows.sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0))
  return rows.map(({ sum, name }) => `${sum}  ${name}\n`).join("")
}

/**
 * @param {Record<string, string>} dirs
 * @param {string} version
 * @param {{ checksumsPath?: string }} [options]
 */
export async function collectReleaseFiles(dirs, version, { checksumsPath } = {}) {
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

    for (const name of [...required, ...deltas, ...mutable]) {
      const filePath = join(dir, name)
      const existing = files.get(name)

      if (existing && !(await readFile(existing)).equals(await readFile(filePath)))
        throw new Error(`${existing} 与 ${filePath} 同名但内容不同，发布后只能留一份`)
      if (!existing) files.set(name, filePath)
    }
  }
  const list = [...files].map(([name, filePath]) => ({ name, filePath }))
  const immutable = list.filter(({ name }) => !MUTABLE_ASSETS.has(name))
  const scripts = list.filter(
    ({ name }) => MUTABLE_ASSETS.has(name) && !isManifestName(name) && name !== "SHA256SUMS",
  )
  const manifests = list.filter(({ name }) => isManifestName(name))
  const checksumsText = await formatReleaseChecksums([...immutable, ...scripts])
  let checksumsEntry

  if (checksumsPath) {
    await writeFile(checksumsPath, checksumsText, "utf8")
    checksumsEntry = { name: "SHA256SUMS", filePath: checksumsPath }
  } else {
    checksumsEntry = { name: "SHA256SUMS", content: Buffer.from(checksumsText, "utf8") }
  }

  return [...immutable, ...scripts, checksumsEntry, ...manifests]
}
