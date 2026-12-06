import { mkdir, readFile } from "node:fs/promises"
import { join, resolve } from "node:path"

import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const desktop = join(root, "apps/desktop")
const outDir = resolve(process.argv[2] ?? join(desktop, "build"))
const runtimeDir = join(outDir, "runtime")
const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))

run("node", [join(root, "scripts/build-desktop-runtime.mjs"), runtimeDir], { cwd: root })
await mkdir(outDir, { recursive: true })

const isWindows = process.platform === "win32"
const binName = isWindows ? "pig.exe" : "pig"
const ldflags = isWindows
  ? `-s -w -H=windowsgui -X main.appVersion=${version}`
  : `-s -w -X main.appVersion=${version}`

run("go", ["build", `-ldflags=${ldflags}`, "-o", join(outDir, binName), "."], {
  cwd: desktop,
  env: { ...process.env, CGO_ENABLED: "0" },
})

console.info(`Desktop bundle built at ${outDir}`)
