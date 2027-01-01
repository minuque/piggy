import { readFile, rm } from "node:fs/promises"
import { join, resolve } from "node:path"

import { run } from "../run.mjs"
import { assertStandaloneGatewaySurface } from "./gateway-surface.mjs"

const root = resolve(import.meta.dirname, "../..")
const releaseDir = join(root, "release/win-unpacked")

if (process.platform !== "win32") {
  throw new Error("pnpm release:win 只支持在 Windows 上构建桌面产物")
}

const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))

await rm(releaseDir, { recursive: true, force: true })
run("node", [join(root, "scripts/build/desktop.mjs"), releaseDir, "--installer"], { cwd: root })
await assertStandaloneGatewaySurface(join(releaseDir, "runtime"))
console.info(
  `Windows 桌面产物已构建到 release/（v${version}，安装包与 win-unpacked，纯原生渲染，复用本机 Node 与 Pi）。`,
)
