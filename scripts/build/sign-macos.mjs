import { cp, rm } from "node:fs/promises"

import { run } from "../run.mjs"

const app = process.argv[2]
const signedApp = process.env.PIGGY_SIGNED_MAC_APP

if (!app) throw new Error("用法：node scripts/build/sign-macos.mjs <piggy.app>")

if (signedApp) {
  await rm(app, { recursive: true, force: true })
  await cp(signedApp, app, { recursive: true })
} else if (process.platform === "darwin") {
  run("codesign", ["--force", "--deep", "--sign", "-", app])
} else {
  throw new Error("macOS 应用只能在 Mac 上签名：先用 mac 工作流打包，再运行 pnpm release:mac")
}
