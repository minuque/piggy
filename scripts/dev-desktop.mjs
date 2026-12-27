import { join, resolve } from "node:path"

import { ensureGatewayDist } from "./ensure-gateway-dist.mjs"
import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const desktop = join(root, "apps/desktop")
const bin = join(desktop, "build/dev", process.platform === "win32" ? "piggy-dev.exe" : "piggy-dev")
const env = { ...process.env, CGO_ENABLED: "0" }

ensureGatewayDist(root)

run("go", ["build", ...(process.env.PIGGY_PPROF ? ["-tags", "pprof"] : []), "-o", bin, "."], {
  cwd: desktop,
  env,
})
run(bin, [], { cwd: desktop, env, windowsHide: false })
