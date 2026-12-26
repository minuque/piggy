import { spawnSync } from "node:child_process"
import { existsSync, mkdirSync, readFileSync, renameSync, rmSync } from "node:fs"
import { join, resolve } from "node:path"

import { run } from "../run.mjs"

const root = resolve(import.meta.dirname, "../..")
const desktopDir = join(root, "apps/desktop")
const suffix = process.platform === "win32" ? ".exe" : ""
const goMod = readFileSync(join(desktopDir, "go.mod"), "utf8")
const version = goMod.match(/^\s*(?:require\s+)?github\.com\/egoist\/mygo\s+(\S+)/m)?.[1]

if (!version) throw new Error("apps/desktop/go.mod 里没有 github.com/egoist/mygo")

const binDir = join(root, ".tmp/bin")
const binPath = join(binDir, `mygo-automation-${version}${suffix}`)

if (!existsSync(binPath)) {
  const partial = join(binDir, `mygo-automation-${process.pid}.partial${suffix}`)
  mkdirSync(binDir, { recursive: true })
  try {
    run(
      "go",
      ["build", "-o", partial, "github.com/egoist/mygo/plugins/automation/cmd/mygo-automation"],
      { cwd: desktopDir, capture: true, env: { ...process.env, CGO_ENABLED: "0" } },
    )
    if (!existsSync(binPath)) renameSync(partial, binPath)
  } finally {
    rmSync(partial, { force: true })
  }
}

const args = process.argv.slice(2)
const result = spawnSync(binPath, args[0] === "--" ? args.slice(1) : args, {
  stdio: "inherit",
  windowsHide: true,
})

if (result.error) throw result.error
process.exitCode = result.status ?? 1
