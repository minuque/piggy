import { existsSync } from "node:fs"
import { join, resolve } from "node:path"

import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const desktop = join(root, "apps/desktop")
const gatewayEntry = join(root, "packages/gateway/dist/desktop-entry.js")

if (!existsSync(gatewayEntry)) {
  run("pnpm", ["--filter", "@pig/gateway", "build"], { cwd: root })
}

run("go", ["run", "."], {
  cwd: desktop,
  env: {
    ...process.env,
    CGO_ENABLED: "0",
  },
})
