import { join, resolve } from "node:path"

import { ensureGatewayDist } from "./ensure-gateway-dist.mjs"
import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const desktop = join(root, "apps/desktop")

ensureGatewayDist(root)

run("go", ["run", ...(process.env.PIGGY_PPROF ? ["-tags", "pprof"] : []), "."], {
  cwd: desktop,
  env: {
    ...process.env,
    CGO_ENABLED: "0",
  },
})
