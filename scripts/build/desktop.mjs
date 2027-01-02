import { existsSync } from "node:fs"
import { cp, mkdir, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises"
import { createRequire } from "node:module"
import { homedir, tmpdir } from "node:os"
import { dirname, join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

import { ensureGatewayDist } from "../ensure-gateway-dist.mjs"
import { run } from "../run.mjs"
import { selectReleaseArtifacts } from "./artifacts.mjs"

const root = resolve(import.meta.dirname, "../..")
const desktop = join(root, "apps/desktop")
const args = process.argv.slice(2)
const withInstaller = args.includes("--installer")
const unsigned = args.includes("--unsigned")
const forceBuild = args.includes("--force")
const outDir = resolve(args.find((arg) => !arg.startsWith("--")) ?? join(desktop, "build"))
const runtimeDir = join(desktop, "runtime")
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

async function updaterKeyEnv() {
  if (unsigned) return { MYGO_UPDATER_PRIVATE_KEY: undefined }
  if (process.env.MYGO_UPDATER_PRIVATE_KEY) return {}
  const keyFile = join(
    process.env.APPDATA ?? join(homedir(), ".config"),
    "mygo",
    "update-keys",
    "mygo-update.key",
  )
  if (!existsSync(keyFile))
    throw new Error(`缺少更新签名私钥：设置 MYGO_UPDATER_PRIVATE_KEY，或放到 ${keyFile}`)
  return { MYGO_UPDATER_PRIVATE_KEY: (await readFile(keyFile, "utf8")).trim() }
}

function hostTarget() {
  const goos =
    process.platform === "win32" ? "windows" : process.platform === "darwin" ? "darwin" : "linux"
  const goarch = process.arch === "arm64" ? "arm64" : process.arch === "ia32" ? "386" : "amd64"
  return `${goos}/${goarch}`
}

const target = args.find((arg) => arg.startsWith("--target="))?.slice(9) ?? hostTarget()
const targetOs = target.split("/")[0]
const binName = { windows: "piggy.exe", darwin: "piggy.app" }[targetOs] ?? "piggy"

if (forceBuild) run("pnpm", ["--filter", "@piggy/gateway", "build"], { cwd: root })
else ensureGatewayDist(root)

const gatewayOut = join(runtimeDir, "gateway")
const nodeModulesOut = join(gatewayOut, "node_modules")

await rm(runtimeDir, { recursive: true, force: true })
await mkdir(nodeModulesOut, { recursive: true })

await copyWorkspaceDist("packages/gateway", gatewayOut)
await copyWorkspaceDist("packages/protocol", join(nodeModulesOut, "@piggy/protocol"))
await copyWorkspaceDist("packages/environment", join(nodeModulesOut, "@piggy/environment"))
await copyWorkspaceDist("packages/extensions", join(nodeModulesOut, "@piggy/extensions"))

for (const name of ["ws", "undici"]) await copyRuntimePackage(name, nodeModulesOut)

await mkdir(outDir, { recursive: true })

const goMod = await readFile(join(desktop, "go.mod"), "utf8")
const mygoMatch = goMod.match(/github\.com\/egoist\/mygo\s+(v[^\s]+)/)

if (!mygoMatch) {
  throw new Error("未在 apps/desktop/go.mod 中找到 github.com/egoist/mygo 版本")
}

const mygoCli = `github.com/egoist/mygo/cmd/mygo@${mygoMatch[1]}`
const stageDir = await mkdtemp(join(tmpdir(), "piggy-mygo-build-"))

try {
  run(
    "go",
    [
      "run",
      mygoCli,
      "build",
      "-platform",
      target,
      "-version",
      version,
      ...(withInstaller ? [] : ["-skip-installer", "-skip-dmg"]),
      "-skip-notarize",
      "-o",
      stageDir,
    ],
    {
      cwd: desktop,
      env: { ...process.env, CGO_ENABLED: "0", ...(withInstaller ? await updaterKeyEnv() : {}) },
    },
  )

  const platformOut = join(stageDir, target.replace("/", "-"))
  await cp(join(platformOut, binName), join(outDir, binName), { recursive: true, force: true })
  if (targetOs !== "darwin")
    await cp(runtimeDir, join(outDir, "runtime"), { recursive: true, force: true })
  if (withInstaller) {
    const artifacts = selectReleaseArtifacts(targetOs, await readdir(platformOut), {
      signed: !unsigned,
      installer: targetOs === "linux" || target === hostTarget(),
    })
    const releaseDir = dirname(outDir)
    for (const name of artifacts)
      await cp(join(platformOut, name), join(releaseDir, name), {
        recursive: true,
        force: true,
      })
    const sumsPath = join(stageDir, "SHA256SUMS")
    if (existsSync(sumsPath)) {
      await cp(sumsPath, join(releaseDir, "SHA256SUMS"), { force: true })
      artifacts.push("SHA256SUMS")
    }
    console.info(`Release artifacts: ${artifacts.join(", ")}`)
  }
} finally {
  await rm(stageDir, { recursive: true, force: true })
}

console.info(`Desktop bundle built at ${outDir}`)
