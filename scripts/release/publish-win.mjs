import { existsSync } from "node:fs"
import { mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

import { run } from "../run.mjs"
import { platformDir } from "./layout.mjs"
import { syncReleaseToR2 } from "./sync-r2.mjs"

const DEFAULT_MIRROR_BASE = "https://dl.pipiggy.com"
const DEFAULT_RELEASE_BASE = "https://github.com/minuque/piggy/releases/download"
const DEFAULT_RETRY_DELAYS_MS = [2000, 4000, 8000, 15000]
const defaultSleep = (ms) => new Promise((done) => setTimeout(done, ms))

async function collectReleaseOutputs(outputDir, version) {
  const requiredOutputs = [
    `piggy-setup-${version}-amd64.exe`,
    `piggy-${version}-windows-amd64.tar.gz`,
    "update-windows-amd64.json",
    "install.ps1",
  ]
  const entries = new Set(await readdir(outputDir))
  const deltaSuffix = `-to-${version}-windows-amd64.delta`
  const deltas = [...entries]
    .filter((name) => name.startsWith("piggy-") && name.endsWith(deltaSuffix))
    .sort()
  const optional = entries.has("SHA256SUMS") ? ["SHA256SUMS"] : []
  return [...requiredOutputs, ...deltas, ...optional]
}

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

async function assertHeadReachable(url, { expectedSize, fetchImpl }) {
  const response = await fetchImpl(url, { method: "HEAD" })
  if (!response.ok) {
    throw new Error(`HEAD ${url} 返回 HTTP ${response.status}`)
  }
  if (expectedSize) {
    const rawLength = response.headers?.get?.("content-length")
    if (rawLength && Number(rawLength) !== expectedSize) {
      throw new Error(`${url} 大小不匹配：期望 ${expectedSize}，实际 ${rawLength}`)
    }
  }
}

export async function verifyPublishedRelease({
  version,
  mirrorSynced = false,
  expectedSignature = "",
  mirrorBase = DEFAULT_MIRROR_BASE,
  releaseBase = DEFAULT_RELEASE_BASE,
  fetchImpl = fetch,
  retryDelaysMs = DEFAULT_RETRY_DELAYS_MS,
  sleep = defaultSleep,
}) {
  const tag = `v${version}`
  const tarName = `piggy-${version}-windows-amd64.tar.gz`
  const setupName = `piggy-setup-${version}-amd64.exe`
  const cleanReleaseBase = releaseBase.replace(/\/+$/, "")
  const releaseManifestUrl = `${cleanReleaseBase}/${tag}/update-windows-amd64.json`

  const releaseManifest = await retryAsync(
    () => fetchManifest(releaseManifestUrl, { version, expectedSignature, fetchImpl }),
    retryDelaysMs,
    sleep,
  )
  const releaseTarUrl = releaseManifest.url || `${cleanReleaseBase}/${tag}/${tarName}`
  const releaseSetupUrl = `${cleanReleaseBase}/${tag}/${setupName}`
  await retryAsync(
    () => assertHeadReachable(releaseTarUrl, { expectedSize: releaseManifest.size, fetchImpl }),
    retryDelaysMs,
    sleep,
  )
  await retryAsync(() => assertHeadReachable(releaseSetupUrl, { fetchImpl }), retryDelaysMs, sleep)

  const checked = [releaseManifestUrl, releaseTarUrl, releaseSetupUrl]

  if (mirrorSynced) {
    const cleanMirrorBase = mirrorBase.replace(/\/+$/, "")
    const mirrorManifestUrl = `${cleanMirrorBase}/update-windows-amd64.json`
    const mirrorTarUrl = `${cleanMirrorBase}/${tarName}`
    const mirrorSetupUrl = `${cleanMirrorBase}/${setupName}`

    const mirrorManifest = await retryAsync(
      () => fetchManifest(mirrorManifestUrl, { version, expectedSignature, fetchImpl }),
      retryDelaysMs,
      sleep,
    )
    await retryAsync(
      () => assertHeadReachable(mirrorTarUrl, { expectedSize: mirrorManifest.size, fetchImpl }),
      retryDelaysMs,
      sleep,
    )
    await retryAsync(() => assertHeadReachable(mirrorSetupUrl, { fetchImpl }), retryDelaysMs, sleep)
    checked.push(mirrorManifestUrl, mirrorTarUrl, mirrorSetupUrl)
  }

  return { checked }
}

async function main() {
  const root = resolve(import.meta.dirname, "../..")
  const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))
  const tag = `v${version}`
  const outputDir = platformDir(root, version, "windows-amd64")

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
    const outputs = await collectReleaseOutputs(outputDir, version)
    const files = outputs.map((name) => join(outputDir, name))
    for (const file of files) if (!existsSync(file)) throw new Error(`缺少 ${file}`)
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
    const missing = outputs.filter((name) => !uploaded.has(name))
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

  run("pnpm", ["check:touched"], { cwd: root })
  run("pnpm", ["test:e2e"], { cwd: root })
  run("node", [join(root, "scripts/release/win.mjs")], { cwd: root })

  const localManifestPath = join(outputDir, "update-windows-amd64.json")
  const localManifest = existsSync(localManifestPath)
    ? JSON.parse(await readFile(localManifestPath, "utf8"))
    : {}

  const dir = await mkdtemp(join(tmpdir(), "piggy-release-"))
  const notesFile = join(dir, "notes.md")
  let mirror = { synced: false, files: [], deleted: [] }

  try {
    await writeFile(notesFile, notes)
    await uploadAssets(target, notesFile)
    mirror = await syncReleaseToR2({ root, version, releaseDir: outputDir, required: false })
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

  const verified = await verifyPublishedRelease({
    version,
    mirrorSynced: mirror.synced,
    expectedSignature: localManifest.signature ?? "",
  })
  console.info(`发版后线上验活通过（${verified.checked.length} 项）`)

  run("gh", ["workflow", "run", "pages.yml", "--repo", "minuque/piggy", "--ref", "main"], {
    cwd: root,
  })

  console.info(`${tag} 已发布：https://github.com/minuque/piggy/releases/tag/${tag}`)
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  await main()
}
