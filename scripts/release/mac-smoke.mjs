import { existsSync, realpathSync } from "node:fs"
import { homedir } from "node:os"
import { join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

import { ensureGatewayDist } from "../ensure-gateway-dist.mjs"
import { run } from "../run.mjs"

const root = resolve(import.meta.dirname, "../..")
const APP = "/Applications/piggy.app"
const TIMEOUT_MS = 60_000
const [dmg, screenshot] = process.argv.slice(2)

if (process.platform !== "darwin" || !process.env.CI)
  throw new Error("只在 CI 的 Mac 上运行：它会覆盖 /Applications/piggy.app")

if (dmg !== "--installed") {
  const volume = "/tmp/piggy-dmg"

  run("hdiutil", ["attach", dmg, "-nobrowse", "-readonly", "-mountpoint", volume])
  run("ditto", [join(volume, "piggy.app"), APP])
  run("hdiutil", ["detach", volume])
}

ensureGatewayDist(root)
const load = (path) => import(pathToFileURL(join(root, "packages/gateway/dist", path)).href)
const { controlAddress, requestControl } = await load("infra/control-channel.js")
const { loadBrowserSecret } = await load("auth/browser-session.js")
const home = join(homedir(), ".piggy")
const secretFile = join(home, "browser-session-secret")

async function waitForGateway() {
  const deadline = Date.now() + TIMEOUT_MS
  let lastError = new Error("网关没有写出密钥文件")

  while (Date.now() < deadline) {
    try {
      if (existsSync(secretFile)) {
        const secret = await loadBrowserSecret(secretFile)
        return await requestControl(controlAddress(home, secret), secret, "identify")
      }
    } catch (error) {
      lastError = error
    }
    await new Promise((done) => setTimeout(done, 500))
  }
  throw new Error("从访达方式启动后，网关一直没有就绪", { cause: lastError })
}

try {
  run("codesign", ["--verify", "--deep", "--strict", "--verbose=2", APP])
  run("open", [APP])
  const gateway = await waitForGateway()

  console.info(`网关就绪：Node ${gateway.nodePath}，Pi ${gateway.piVersion} ${gateway.piRoot}`)
  if (realpathSync(gateway.nodePath) !== realpathSync(process.execPath))
    throw new Error(`应用没用登录 shell 里的 Node：${gateway.nodePath}`)
  await new Promise((done) => setTimeout(done, 3000))
} finally {
  if (screenshot) run("screencapture", ["-x", screenshot])
  run("pkill", ["-x", "piggy"])
}
