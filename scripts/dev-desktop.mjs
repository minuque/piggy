import { existsSync } from "node:fs"
import { join, resolve } from "node:path"

import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const desktop = join(root, "apps/desktop")
const gatewayEntry = join(root, "packages/gateway/dist/desktop-entry.js")
const webIndex = join(root, "apps/web/dist/index.html")

if (!existsSync(gatewayEntry) || !existsSync(webIndex)) {
  run("pnpm", ["--filter", "@pig/gateway", "build"], { cwd: root })
}

run("go", ["run", "."], {
  cwd: desktop,
  env: {
    ...process.env,
    CGO_ENABLED: "0",
    PIG_DEVTOOLS: process.env.PIG_DEVTOOLS ?? "1",
  },
})
