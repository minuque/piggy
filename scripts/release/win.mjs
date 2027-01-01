import { readFile, rm, writeFile } from "node:fs/promises"
import { join, resolve } from "node:path"

import { run } from "../run.mjs"
import { assertStandaloneGatewaySurface } from "./gateway-surface.mjs"
import { platformDir, pruneLocalReleases } from "./layout.mjs"
import { sandboxConfig } from "./sandbox.mjs"

const root = resolve(import.meta.dirname, "../..")

if (process.platform !== "win32") {
  throw new Error("pnpm release:win 只支持在 Windows 上构建桌面产物")
}

const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))

const outputDir = platformDir(root, version, "windows-amd64")
const unpackedDir = join(outputDir, "unpacked")

await rm(outputDir, { recursive: true, force: true })
run("node", [join(root, "scripts/build/desktop.mjs"), unpackedDir, "--installer"], { cwd: root })
await assertStandaloneGatewaySurface(join(unpackedDir, "runtime"))
await writeFile(
  join(outputDir, "sandbox.wsb"),
  sandboxConfig({ hostDir: outputDir, installer: `piggy-setup-${version}-amd64.exe` }),
)
const stale = await pruneLocalReleases(root, version)

console.info(`Windows 桌面产物已构建到 ${outputDir}，双击 sandbox.wsb 可在沙盒里试装。`)
if (stale.length) console.info(`已清理本地旧版本：${stale.join("、")}`)
