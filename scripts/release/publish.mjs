import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

import { run } from "../run.mjs"
import {
  archiveName,
  collectReleaseFiles,
  fileSha256,
  installerName,
  manifestName,
  RELEASE_TARGETS,
} from "./assets.mjs"
import { releaseDirs, syncReleaseToR2 } from "./sync-r2.mjs"

const DEFAULT_MIRROR_BASE = "https://dl.pipiggy.com"
const DEFAULT_RELEASE_BASE = "https://github.com/minuque/piggy/releases/download"
const DEFAULT_RETRY_DELAYS_MS = [2000, 4000, 8000, 15000]
const defaultSleep = (ms) => new Promise((done) => setTimeout(done, ms))

async function retryAsync(fn, retryDelaysMs, sleep) {
  let lastError
  for (let attempt = 0; attempt <= retryDelaysMs.length; attempt += 1) {
    try {
      return await fn(attempt)
    } catch (error) {
      lastError = error
      if (attempt === retryDelaysMs.length) break
      await sleep(retryDelaysMs[attempt])
    }
  }
  throw lastError
}

async function fetchManifest(url, { version, expectedSignature, fetchImpl }) {
  const response = await fetchImpl(url, {
    headers: { "cache-control": "no-cache" },
  })
  if (!response.ok) {
    throw new Error(`${url} 返回 HTTP ${response.status}`)
  }
  const manifest = await response.json()
  if (manifest?.version !== version) {
    throw new Error(`${url} 版本不匹配：期望 ${version}，实际 ${manifest?.version ?? "空"}`)
  }
  if (expectedSignature && manifest?.signature !== expectedSignature) {
    throw new Error(`${url} 签名与本地产物不一致`)
  }
  return manifest
}

async function assertDownloadable(url, { expectedSize, fetchImpl }) {
  const response = await fetchImpl(url, { headers: { range: "bytes=0-0" } })
  await response.arrayBuffer()
  if (response.status !== 206) throw new Error(`下载 ${url} 返回 HTTP ${response.status}`)
  const size = Number(response.headers.get("content-range")?.split("/")[1])
  if (expectedSize && size !== expectedSize) {
    throw new Error(`${url} 大小不匹配：期望 ${expectedSize}，实际 ${size}`)
  }
}

async function fetchChecksums(url, { installer, expectedSha256, fetchImpl }) {
  const response = await fetchImpl(url, {
    headers: { "cache-control": "no-cache" },
  })
  if (!response.ok) {
    throw new Error(`${url} 返回 HTTP ${response.status}`)
  }
  const sums = new Map()
  for (const line of (await response.text()).replaceAll("\r\n", "\n").split("\n")) {
    const match = /^([0-9a-fA-F]{64}) [ *](.+)$/.exec(line.trimEnd())
    if (match) sums.set(match[2], match[1].toLowerCase())
  }
  const actual = sums.get(installer)
  if (!actual) {
    throw new Error(`${url} 缺少 ${installer} 的校验条目`)
  }
  if (expectedSha256 && actual !== expectedSha256.toLowerCase()) {
    throw new Error(`${url} 中 ${installer} 的 SHA-256 与本地产物不一致`)
  }
}

export async function verifyPublishedRelease({
  version,
  target = "windows-amd64",
  mirrorSynced = false,
  expectedSignature = "",
  expectedInstallerSha256 = "",
  mirrorBase = DEFAULT_MIRROR_BASE,
  releaseBase = DEFAULT_RELEASE_BASE,
  fetchImpl = fetch,
  retryDelaysMs = DEFAULT_RETRY_DELAYS_MS,
  sleep = defaultSleep,
}) {
  const tag = `v${version}`
  const tarName = archiveName(target, version)
  const setupName = installerName(target, version)
  const cleanReleaseBase = releaseBase.replace(/\/+$/, "")
  const releaseManifestUrl = `${cleanReleaseBase}/${tag}/${manifestName(target)}`
  const releaseChecksumsUrl = `${cleanReleaseBase}/${tag}/SHA256SUMS`

  const releaseManifest = await retryAsync(
    () => fetchManifest(releaseManifestUrl, { version, expectedSignature, fetchImpl }),
    retryDelaysMs,
    sleep,
  )
  const releaseTarUrl = releaseManifest.url || `${cleanReleaseBase}/${tag}/${tarName}`
  const releaseSetupUrl = `${cleanReleaseBase}/${tag}/${setupName}`
  await retryAsync(
    () => assertDownloadable(releaseTarUrl, { expectedSize: releaseManifest.size, fetchImpl }),
    retryDelaysMs,
    sleep,
  )
  await retryAsync(() => assertDownloadable(releaseSetupUrl, { fetchImpl }), retryDelaysMs, sleep)
  await retryAsync(
    () =>
      fetchChecksums(releaseChecksumsUrl, {
        installer: setupName,
        expectedSha256: expectedInstallerSha256,
        fetchImpl,
      }),
    retryDelaysMs,
    sleep,
  )

  const checked = [releaseManifestUrl, releaseTarUrl, releaseSetupUrl, releaseChecksumsUrl]

  if (mirrorSynced) {
    const cleanMirrorBase = mirrorBase.replace(/\/+$/, "")
    const mirrorManifestUrl = `${cleanMirrorBase}/${manifestName(target)}`
    const mirrorTarUrl = `${cleanMirrorBase}/${tarName}`
    const mirrorSetupUrl = `${cleanMirrorBase}/${setupName}`
    const mirrorChecksumsUrl = `${cleanMirrorBase}/SHA256SUMS`

    const mirrorManifest = await retryAsync(
      () => fetchManifest(mirrorManifestUrl, { version, expectedSignature, fetchImpl }),
      retryDelaysMs,
      sleep,
    )
    await retryAsync(
      () => assertDownloadable(mirrorTarUrl, { expectedSize: mirrorManifest.size, fetchImpl }),
      retryDelaysMs,
      sleep,
    )
    await retryAsync(() => assertDownloadable(mirrorSetupUrl, { fetchImpl }), retryDelaysMs, sleep)
    await retryAsync(
      () =>
        fetchChecksums(mirrorChecksumsUrl, {
          installer: setupName,
          expectedSha256: expectedInstallerSha256,
          fetchImpl,
        }),
      retryDelaysMs,
      sleep,
    )
    checked.push(mirrorManifestUrl, mirrorTarUrl, mirrorSetupUrl, mirrorChecksumsUrl)
  }

  return { checked }
}

async function main() {
  const root = resolve(import.meta.dirname, "../..")
  const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))
  const tag = `v${version}`
  const dirs = releaseDirs(root, version)
  const { "windows-amd64": _, "linux-amd64": __, ...macDirs } = dirs
  const checksumsPath = join(root, "release", version, "SHA256SUMS")

  const sameTagReleases = () => {
    const releases = JSON.parse(
      run("gh", ["api", "repos/minuque/piggy/releases?per_page=100"], { cwd: root, capture: true }),
    )
    return releases.filter((release) => release.tag_name === tag)
  }

  const singleRelease = () => {
    const releases = sameTagReleases()
    if (releases.length > 1)
      throw new Error(
        `GitHub 上有 ${releases.length} 条 ${tag} 的 release，资产会被劈到不同 release 里，先在 GitHub 上删掉多余的：\n${releases
          .map(
            (release) =>
              `  ${release.id} draft=${release.draft} ${release.assets.map((asset) => asset.name).join("、") || "没有资产"}`,
          )
          .join("\n")}`,
      )
    const release = releases[0]
    if (release && !release.draft) throw new Error(`${tag} 已经发布过，不能覆盖已发布的资产`)
    return release
  }

  const uploadAssets = async (target, notesFile) => {
    const outputs = await collectReleaseFiles(dirs, version, { checksumsPath })
    const files = outputs.map(({ filePath }) => filePath)
    if (singleRelease()) {
      run("gh", ["release", "upload", tag, ...files, "--repo", "minuque/piggy", "--clobber"], {
        cwd: root,
      })
    } else {
      run(
        "gh",
        [
          "release",
          "create",
          tag,
          ...files,
          "--repo",
          "minuque/piggy",
          "--draft",
          "--target",
          target,
          "--title",
          tag,
          "--notes-file",
          notesFile,
        ],
        { cwd: root },
      )
    }
    const uploaded = new Set(singleRelease()?.assets.map((asset) => asset.name))
    const missing = outputs.map(({ name }) => name).filter((name) => !uploaded.has(name))
    if (missing.length) throw new Error(`${tag} 草稿缺少 ${missing.join("、")}`)
  }

  const changelogSection = async (file) => {
    const text = (await readFile(join(root, file), "utf8")).replaceAll("\r\n", "\n")
    const start = text.indexOf(`\n## ${version}\n`)
    if (start < 0) throw new Error(`${file} 里没有 ${version} 这一节`)
    const body = text.slice(start + `\n## ${version}\n`.length)
    const end = body.indexOf("\n## ")
    const section = (end < 0 ? body : body.slice(0, end)).trim()
    if (!section.replace(/^###.*$/gm, "").trim())
      throw new Error(`${file} 里 ${version} 这一节还是空的，先写发布说明`)
    return section
  }

  const notes = [
    await changelogSection("apps/desktop/resources/CHANGELOG.md"),
    await changelogSection("apps/desktop/resources/CHANGELOG.en.md"),
  ].join("\n\n---\n\n")
  const target = run("git", ["rev-parse", "HEAD"], { cwd: root, capture: true }).trim()

  singleRelease()
  await collectReleaseFiles(macDirs, version)

  run("pnpm", ["check:touched"], { cwd: root })
  run("pnpm", ["test:e2e"], { cwd: root })
  run("node", [join(root, "scripts/release/win.mjs")], { cwd: root })
  run("node", [join(root, "scripts/release/linux.mjs")], { cwd: root })

  const dir = await mkdtemp(join(tmpdir(), "piggy-release-"))
  const notesFile = join(dir, "notes.md")
  let mirror = { synced: false, files: [], deleted: [] }

  try {
    await writeFile(notesFile, notes)
    await uploadAssets(target, notesFile)
    mirror = await syncReleaseToR2({ root, version, dirs, required: false })
    if (mirror.synced) {
      console.info(`${tag} 已同步到 R2 镜像：${mirror.files.join("、")}`)
      if (mirror.deleted.length > 0) {
        console.info(`已清理 R2 旧版本文件：${mirror.deleted.join("、")}`)
      }
    } else {
      console.info(
        "未配置 R2 凭据（.env.r2 或 R2_*），跳过镜像同步；配好后可运行 pnpm release:sync 补传。",
      )
    }
    run(
      "gh",
      [
        "release",
        "edit",
        tag,
        "--repo",
        "minuque/piggy",
        "--draft=false",
        "--latest",
        "--target",
        target,
        "--title",
        tag,
        "--notes-file",
        notesFile,
      ],
      { cwd: root },
    )
  } finally {
    await rm(dir, { recursive: true, force: true })
  }

  for (const published of RELEASE_TARGETS) {
    const manifest = JSON.parse(
      await readFile(join(dirs[published], manifestName(published)), "utf8"),
    )
    const expectedInstallerSha256 = await fileSha256(
      join(dirs[published], installerName(published, version)),
    )
    const { checked } = await verifyPublishedRelease({
      version,
      target: published,
      mirrorSynced: mirror.synced,
      expectedSignature: manifest.signature,
      expectedInstallerSha256,
    })
    console.info(`${published} 发版后线上验活通过（${checked.length} 项）`)
  }

  run("gh", ["workflow", "run", "pages.yml", "--repo", "minuque/piggy", "--ref", "main"], {
    cwd: root,
  })

  console.info(`${tag} 已发布：https://github.com/minuque/piggy/releases/tag/${tag}`)
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  await main()
}
