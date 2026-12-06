import { cp, mkdir, readFile, rm, writeFile } from "node:fs/promises"
import { createRequire } from "node:module"
import { dirname, join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const desktop = join(root, "apps/desktop")
const outDir = resolve(process.argv[2] ?? join(desktop, "build"))
const runtimeDir = join(outDir, "runtime")
const gatewayPkgDir = join(root, "packages/gateway")
const req = createRequire(pathToFileURL(join(gatewayPkgDir, "package.json")).href)
const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))

function stripWorkspacePackageJson(raw) {
  const pkg = JSON.parse(raw)
  return JSON.stringify(
    {
      name: pkg.name,
      version: pkg.version,
      type: pkg.type ?? "module",
      main: pkg.main,
      exports: pkg.exports,
    },
    null,
    2,
  )
}

async function copyWorkspaceDist(pkgRelDir, targetDir) {
  const srcDir = join(root, pkgRelDir)
  await mkdir(targetDir, { recursive: true })
  await cp(join(srcDir, "dist"), join(targetDir, "dist"), { recursive: true })
  const raw = await readFile(join(srcDir, "package.json"), "utf8")
  await writeFile(join(targetDir, "package.json"), stripWorkspacePackageJson(raw), "utf8")
}

async function copyRuntimePackage(name, targetNodeModules) {
  const pkgJsonPath = req.resolve(`${name}/package.json`)
  const pkgDir = dirname(pkgJsonPath)
  await cp(pkgDir, join(targetNodeModules, name), {
    recursive: true,
    filter: (src) => !src.endsWith(".d.ts") && !src.endsWith(".map"),
  })
}

run("pnpm", ["--filter", "@pig/gateway", "build"], { cwd: root })

const gatewayOut = join(runtimeDir, "gateway")
const nodeModulesOut = join(gatewayOut, "node_modules")

await rm(runtimeDir, { recursive: true, force: true })
await mkdir(nodeModulesOut, { recursive: true })

await copyWorkspaceDist("packages/gateway", gatewayOut)
await copyWorkspaceDist("packages/protocol", join(nodeModulesOut, "@pig/protocol"))
await copyWorkspaceDist("packages/environment", join(nodeModulesOut, "@pig/environment"))
await copyWorkspaceDist("packages/extensions", join(nodeModulesOut, "@pig/extensions"))

for (const name of ["ws", "undici"]) await copyRuntimePackage(name, nodeModulesOut)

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
