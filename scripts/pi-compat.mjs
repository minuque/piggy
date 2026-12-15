import { spawnSync } from "node:child_process"
import { mkdtemp, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

import { ensureGatewayDist } from "./ensure-gateway-dist.mjs"
import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const dist = join(root, "packages/gateway/dist")
const PI_PACKAGES = ["gateway", "extensions", "environment"]
const LINK_PROBE = `
import { join } from "node:path"
import { pathToFileURL } from "node:url"
const [dist, piRoot] = process.argv.slice(1)
const load = (file) => import(pathToFileURL(join(dist, file)).href)
const { locateLocalPi } = await load("system/pi-locator.js")
const { registerPiModuleLoader } = await load("system/pi-loader.js")
registerPiModuleLoader(locateLocalPi({ env: { PIGGY_PI_ROOT: piRoot }, allowWorkspaceFallback: false }))
await load("index.js")
`

function node(args, env) {
  const result = spawnSync(process.execPath, args, {
    cwd: root,
    encoding: "utf8",
    windowsHide: true,
    env: { ...process.env, ...env },
  })

  if (result.status !== 0)
    throw new Error(`${args.join(" ")} 失败\n${result.stdout}${result.stderr}`)
  return result.stdout
}

async function checkVersion(version) {
  const prefix = await mkdtemp(join(tmpdir(), `piggy-pi-${version}-`))

  try {
    run(process.platform === "win32" ? "npm.cmd" : "npm", [
      "install",
      "--prefix",
      prefix,
      "--ignore-scripts",
      "--no-audit",
      "--no-fund",
      "--no-save",
      `@earendil-works/pi-coding-agent@${version}`,
    ])
    const piRoot = join(prefix, "node_modules/@earendil-works/pi-coding-agent")
    const report = JSON.parse(
      node([join(dist, "desktop-entry.js"), "--preflight"], { PIGGY_PI_ROOT: piRoot })
        .trim()
        .split("\n")
        .at(-1),
    )

    if (!report.ok) throw new Error(`Pi ${version} 预检失败: ${JSON.stringify(report.checks)}`)
    node(["--input-type=module", "-e", LINK_PROBE, dist, piRoot])

    for (const name of PI_PACKAGES) {
      run(
        "pnpm",
        ["exec", "vitest", "run", "--config", join(root, "scripts/pi-compat/vitest.config.mjs")],
        {
          cwd: join(root, "packages", name),
          env: { ...process.env, PI_COMPAT_ROOT: prefix },
        },
      )
    }

    console.log(`Pi ${version} 兼容`)
  } finally {
    await rm(prefix, { recursive: true, force: true })
  }
}

ensureGatewayDist(root)
const { MIN_PI_VERSION } = await import(pathToFileURL(join(dist, "system/pi-locator.js")).href)
const versions = process.argv.slice(2)

for (const version of versions.length > 0 ? versions : [MIN_PI_VERSION.join(".")]) {
  await checkVersion(version)
}
