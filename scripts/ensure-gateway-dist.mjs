import { existsSync, readdirSync, statSync } from "node:fs"
import { join } from "node:path"

import { run } from "./run.mjs"

const SOURCE_DIRS = [
  "packages/protocol/src",
  "packages/environment/src",
  "packages/extensions/src",
  "packages/gateway/src",
]

function latestMtimeMs(dir) {
  if (!existsSync(dir)) return 0
  let latest = 0
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) {
      latest = Math.max(latest, latestMtimeMs(full))
    } else if (entry.isFile()) {
      latest = Math.max(latest, statSync(full).mtimeMs)
    }
  }
  return latest
}

export function ensureGatewayDist(root) {
  const gatewayEntry = join(root, "packages/gateway/dist/desktop-entry.js")
  let needBuild = !existsSync(gatewayEntry)
  if (!needBuild) {
    const builtAt = statSync(gatewayEntry).mtimeMs
    for (const rel of SOURCE_DIRS) {
      if (latestMtimeMs(join(root, rel)) > builtAt) {
        needBuild = true
        break
      }
    }
  }
  if (needBuild) {
    run("pnpm", ["--filter", "@piggy/gateway", "build"], { cwd: root })
  }
}
