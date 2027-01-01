import { existsSync } from "node:fs"
import { cp, mkdir, mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"

import { run } from "../run.mjs"
import { assertStandaloneGatewaySurface } from "./gateway-surface.mjs"
import { platformDir, pruneLocalReleases } from "./layout.mjs"

const REPO = "minuque/piggy"
const ARCHES = ["arm64", "amd64"]
const root = resolve(import.meta.dirname, "../..")
const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))
const builder = join(root, "scripts/build/desktop.mjs")

async function buildOnMac() {
  const arch = process.arch === "arm64" ? "arm64" : "amd64"
  const outputDir = platformDir(root, version, `darwin-${arch}`)
  const unpackedDir = join(outputDir, "unpacked")

  await rm(outputDir, { recursive: true, force: true })
  run("node", [builder, unpackedDir, "--installer", "--unsigned"], { cwd: root })
  await assertStandaloneGatewaySurface(join(unpackedDir, "piggy.app/Contents/Resources/runtime"))
  run("tar", ["-czf", "piggy-app.tgz", "-C", "unpacked", "piggy.app"], { cwd: outputDir })
  console.info(`macOS ${arch} 应用已构建到 ${outputDir}，更新清单要在存有签名私钥的机器上补。`)
}

function findRun() {
  const index = process.argv.indexOf("--run")

  if (index >= 0) return process.argv[index + 1]
  const head = run("git", ["rev-parse", "HEAD"], { cwd: root, capture: true }).trim()
  const args = ["run", "list", "--repo", REPO, "--workflow", "mac.yml", "--commit", head]
  const runs = JSON.parse(
    run("gh", [...args, "--status", "success", "--json", "databaseId"], { capture: true }),
  )

  if (!runs.length)
    throw new Error(
      `${head.slice(0, 9)} 还没有成功的 Mac 打包，先运行 gh workflow run mac.yml，或用 --run <编号> 指定`,
    )
  return String(runs[0].databaseId)
}

async function signUpdates() {
  const runId = findRun()
  const work = await mkdtemp(join(tmpdir(), "piggy-mac-"))

  try {
    run("gh", ["run", "download", runId, "--repo", REPO, "--dir", work], { cwd: root })
    for (const arch of ARCHES) {
      const source = join(work, `mac-${arch}`)
      const dmg = `piggy-${version}-${arch}.dmg`

      if (!existsSync(join(source, dmg)))
        throw new Error(`Mac 打包 ${runId} 里没有 ${dmg}，版本可能对不上`)
      const outputDir = platformDir(root, version, `darwin-${arch}`)
      await rm(outputDir, { recursive: true, force: true })
      await mkdir(outputDir, { recursive: true })
      run("tar", ["-xzf", "piggy-app.tgz"], { cwd: source })
      run(
        "node",
        [builder, join(outputDir, "unpacked"), "--installer", `--target=darwin/${arch}`],
        {
          cwd: root,
          env: { ...process.env, PIGGY_SIGNED_MAC_APP: join(source, "piggy.app") },
        },
      )
      await cp(join(source, dmg), join(outputDir, dmg))
      console.info(`macOS ${arch} 产物已放到 ${outputDir}`)
    }
  } finally {
    await rm(work, { recursive: true, force: true })
  }
  const stale = await pruneLocalReleases(root, version)

  if (stale.length) console.info(`已清理本地旧版本：${stale.join("、")}`)
}

await (process.platform === "darwin" ? buildOnMac() : signUpdates())
