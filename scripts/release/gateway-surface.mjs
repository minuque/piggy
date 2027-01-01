import { spawn } from "node:child_process"
import { once } from "node:events"
import { existsSync } from "node:fs"
import { mkdtemp, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { pathToFileURL } from "node:url"

async function assertControlStop(runtimeDir, home, child) {
  const dist = (path) => import(pathToFileURL(join(runtimeDir, "gateway/dist", path)).href)
  const { controlAddress, requestControl } = await dist("infra/control-channel.js")
  const { loadBrowserSecret } = await dist("auth/browser-session.js")
  const secret = await loadBrowserSecret(join(home, "browser-session-secret"))
  const address = controlAddress(home, secret)
  const { pid } = await requestControl(address, secret, "identify")

  if (pid !== child.pid) throw new Error(`控制通道应答的进程是 ${pid}，应为 ${child.pid}`)
  const exited = once(child, "exit", { signal: AbortSignal.timeout(8_000) })
  await requestControl(address, secret, "stop")
  const [code] = await exited

  if (code !== 0) throw new Error(`本机网关停止时退出码为 ${code}`)
}

export async function assertStandaloneGatewaySurface(runtimeDir) {
  const entry = join(runtimeDir, "gateway/dist/desktop-entry.js")

  if (!existsSync(entry)) {
    throw new Error("缺少 runtime/gateway/dist/desktop-entry.js")
  }

  const tempHome = await mkdtemp(join(tmpdir(), "piggy-release-check-"))
  const child = spawn(process.execPath, [entry, "--port", "0", "--require-local-pi"], {
    env: { ...process.env, PIGGY_HOME: tempHome, PIGGY_SESSION_DIR: join(tempHome, "sessions") },
    stdio: ["ignore", "pipe", "pipe"],
    windowsHide: true,
  })

  try {
    const ready = await new Promise((resolveReady, rejectReady) => {
      let buffer = ""
      const timer = setTimeout(() => rejectReady(new Error("本机网关启动超时")), 15_000)

      child.once("exit", (code) => {
        clearTimeout(timer)
        rejectReady(new Error(`本机网关启动前退出（${code}）`))
      })
      child.stdout.on("data", (chunk) => {
        buffer += chunk.toString("utf8")

        for (const line of buffer.split(/\r?\n/)) {
          if (!line.startsWith("__PIGGY_IPC__:")) continue
          const msg = JSON.parse(line.slice("__PIGGY_IPC__:".length))

          if (msg.type === "ready") {
            clearTimeout(timer)
            resolveReady(msg)
            return
          }

          if (msg.type === "failed") {
            clearTimeout(timer)
            rejectReady(new Error(msg.message))
            return
          }
        }
      })
    })
    const origin = `http://127.0.0.1:${ready.port}`
    const auth = { authorization: `Bearer ${ready.launchToken}` }
    const health = await fetch(`${origin}/health`)

    if (!health.ok) throw new Error(`/health ${health.status}`)
    const anonymous = await fetch(`${origin}/api/v1/platform/context-usage`)

    if (anonymous.status !== 401)
      throw new Error(`未认证的平台接口应返回 401，实际 ${anonymous.status}`)
    const probe = await fetch(`${origin}/api/v1/platform/context-usage`, { headers: auth })

    if (probe.status !== 400) throw new Error(`/api/v1/platform/context-usage ${probe.status}`)
    await new Promise((resolveOpen, rejectOpen) => {
      const socket = new WebSocket(`${origin.replace(/^http/, "ws")}/api/v1/pi`, {
        headers: auth,
      })
      const timer = setTimeout(() => {
        socket.close()
        rejectOpen(new Error("WebSocket 升级超时"))
      }, 8_000)

      socket.addEventListener("open", () => {
        clearTimeout(timer)
        socket.close()
        resolveOpen()
      })
      socket.addEventListener("error", () => {
        clearTimeout(timer)
        rejectOpen(new Error("WebSocket 升级失败"))
      })
    })
    await assertControlStop(runtimeDir, tempHome, child)
  } finally {
    if (child.exitCode === null) child.kill()
    await rm(tempHome, { recursive: true, force: true })
  }
}
