import { readFile, rm } from "node:fs/promises"
import { join, resolve } from "node:path"

import { run } from "../run.mjs"
import { assertStandaloneGatewaySurface } from "./gateway-surface.mjs"
import { platformDir, pruneLocalReleases } from "./layout.mjs"

const root = resolve(import.meta.dirname, "../..")
const unsigned = process.argv.includes("--unsigned")

if (process.platform !== "linux") {
  throw new Error("pnpm release:linux 只支持在 Linux 上构建桌面产物")
}

const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))

const outputDir = platformDir(
  root,
  version,
  `linux-${process.arch === "arm64" ? "arm64" : "amd64"}`,
)
const unpackedDir = join(outputDir, "unpacked")

await rm(outputDir, { recursive: true, force: true })
run(
  "node",
  [
    join(root, "scripts/build/desktop.mjs"),
    unpackedDir,
    "--installer",
    ...(unsigned ? ["--unsigned"] : []),
  ],
  { cwd: root },
)
await assertStandaloneGatewaySurface(join(unpackedDir, "runtime"))
const stale = await pruneLocalReleases(root, version)

console.info(`Linux 桌面产物已构建到 ${outputDir}${unsigned ? "（未签名，只能本机自测）" : ""}。`)
if (stale.length) console.info(`已清理本地旧版本：${stale.join("、")}`)
