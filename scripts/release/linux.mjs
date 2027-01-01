import { readFile, rm } from "node:fs/promises"
import { join, resolve } from "node:path"

import { run } from "../run.mjs"
import { assertStandaloneGatewaySurface } from "./gateway-surface.mjs"

const root = resolve(import.meta.dirname, "../..")
const releaseDir = join(root, "release/linux-unpacked")
const unsigned = process.argv.includes("--unsigned")

if (process.platform !== "linux") {
  throw new Error("pnpm release:linux 只支持在 Linux 上构建桌面产物")
}

const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))

await rm(releaseDir, { recursive: true, force: true })
run(
  "node",
  [
    join(root, "scripts/build/desktop.mjs"),
    releaseDir,
    "--installer",
    ...(unsigned ? ["--unsigned"] : []),
  ],
  { cwd: root },
)
await assertStandaloneGatewaySurface(join(releaseDir, "runtime"))
console.info(
  `Linux 桌面产物已构建到 release/（v${version}，deb、tar.gz 与 install.sh${unsigned ? "，未签名，只能本机自测" : ""}）。`,
)
