import assert from "node:assert/strict"
import { spawn } from "node:child_process"
import { existsSync } from "node:fs"
import { mkdtemp, rm } from "node:fs/promises"
import net from "node:net"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"

import { run } from "./run.mjs"

const root = resolve(import.meta.dirname, "..")
const desktopDir = join(root, "apps/desktop")
const gatewayEntry = join(root, "packages/gateway/dist/desktop-entry.js")

if (!existsSync(gatewayEntry)) {
  run("pnpm", ["--filter", "@pig/gateway", "build"], { cwd: root })
}

function getFreePort() {
  return new Promise((resolvePort, reject) => {
    const srv = net.createServer()
    srv.once("error", reject)
    srv.listen(0, "127.0.0.1", () => {
      const addr = srv.address()
      const port = typeof addr === "object" && addr ? addr.port : 0
      srv.close(() => resolvePort(port))
    })
  })
}

function sleep(ms) {
  return new Promise((resolveSleep) => setTimeout(resolveSleep, ms))
}

function connectTCP(port) {
  return new Promise((resolveSock, reject) => {
    const sock = net.createConnection({ host: "127.0.0.1", port })
    sock.once("connect", () => resolveSock(sock))
    sock.once("error", reject)
  })
}

function createRPC(socket) {
  let nextId = 1
  let buffer = ""
  const pending = new Map()

  socket.on("data", (chunk) => {
    buffer += chunk.toString("utf8")
    let idx = buffer.indexOf("\n")

    while (idx >= 0) {
      const line = buffer.slice(0, idx).trim()
      buffer = buffer.slice(idx + 1)
      idx = buffer.indexOf("\n")

      if (!line) continue
      const msg = JSON.parse(line)
      const entry = pending.get(msg.id)

      if (entry) {
        pending.delete(msg.id)
        if (msg.error) entry.reject(new Error(`${msg.error.code}: ${msg.error.message}`))
        else entry.resolve(msg.result)
      }
    }
  })

  return (method, params = {}) =>
    new Promise((resolveCall, rejectCall) => {
      const id = nextId++
      pending.set(id, { resolve: resolveCall, reject: rejectCall })
      socket.write(`${JSON.stringify({ id, method, params })}\n`)
    })
}

async function waitForAutomation(child, port, timeoutMs) {
  const deadline = performance.now() + timeoutMs

  while (performance.now() < deadline) {
    if (child.exitCode !== null) throw new Error(`native binary exited early (${child.exitCode})`)

    try {
      return await connectTCP(port)
    } catch {
      await sleep(50)
    }
  }

  throw new Error(`timeout waiting for automation port ${port}`)
}

async function waitForText(call, windowId, match, timeoutMs = 15_000) {
  const deadline = performance.now() + timeoutMs

  while (performance.now() < deadline) {
    const tree = await call("tree", { window: windowId })
    const texts = (tree.nodes ?? []).map((n) => n.label || n.value || "").filter(Boolean)

    if (texts.some((text) => (typeof match === "string" ? text.includes(match) : match.test(text))))
      return texts
    await sleep(100)
  }

  throw new Error(`timeout waiting for text ${String(match)}`)
}

function killProcessTree(pid) {
  if (!pid) return

  if (process.platform === "win32") {
    spawn("taskkill", ["/pid", String(pid), "/T", "/F"], { stdio: "ignore", windowsHide: true })
  } else {
    try {
      process.kill(pid, "SIGTERM")
    } catch {}
  }
}

async function runScenario(binPath, envOverrides, verify) {
  const autoPort = await getFreePort()
  const child = spawn(binPath, [], {
    cwd: root,
    env: {
      ...process.env,
      PIG_GATEWAY_PORT: "0",
      PIG_GATEWAY_ENTRY: gatewayEntry,
      PIG_APP_NAME: `pig-e2e-${process.pid}-${autoPort}`,
      MYGO_AUTOMATION: `tcp:127.0.0.1:${autoPort}`,
      ...envOverrides,
    },
    stdio: ["ignore", "pipe", "pipe"],
  })
  let socket

  try {
    socket = await waitForAutomation(child, autoPort, 20_000)
    const call = createRPC(socket)
    let windows = []
    const deadline = performance.now() + 10_000

    while (performance.now() < deadline) {
      const res = await call("windows")
      windows = res.windows ?? []
      if (windows.length > 0) break
      await sleep(50)
    }

    assert.ok(windows.length > 0, "native window should open")
    assert.equal(windows[0].kind, "content", "window must be pure native content, not webview page")
    await verify(call, windows[0].id)
  } finally {
    if (socket) socket.destroy()
    killProcessTree(child.pid)
    await sleep(300)
  }
}

const workDir = await mkdtemp(join(tmpdir(), "pig-native-e2e-"))
const binPath = join(workDir, process.platform === "win32" ? "pig-e2e.exe" : "pig-e2e")
const sessionDir = join(workDir, "sessions")
const pigHome = join(workDir, "home")

try {
  run("go", ["build", "-tags", "e2e", "-o", binPath, "."], {
    cwd: desktopDir,
    env: { ...process.env, CGO_ENABLED: "0" },
  })

  await runScenario(
    binPath,
    { PIG_FORCE_SETUP: "1", PIG_SESSION_DIR: sessionDir, PIG_HOME: pigHome },
    async (call, winId) => {
      await waitForText(call, winId, "首次启动环境准备")
      await waitForText(call, winId, "检测项")
      console.log("e2e: onboarding scenario passed")
    },
  )

  await runScenario(
    binPath,
    { PIG_SESSION_DIR: sessionDir, PIG_HOME: pigHome, PIG_CWD: root },
    async (call, winId) => {
      await waitForText(call, winId, "0 个会话", 20_000)
      await call("act", { window: winId, key: "toggle-filepane", action: "press" })
      await waitForText(call, winId, "变更")
      await call("act", { window: winId, key: "filepane-close", action: "press" })
      await call("act", { window: winId, key: "open-settings", action: "press" })
      await waitForText(call, winId, "界面偏好")
      await call("act", { window: winId, key: "stab:4", action: "press" })
      await waitForText(call, winId, "内置扩展")
      await call("act", { window: winId, key: "settings-back", action: "press" })
      await waitForText(call, winId, "+ 新会话")
      console.log("e2e: workbench + filepane + settings scenario passed")
    },
  )
} finally {
  await rm(workDir, { recursive: true, force: true, maxRetries: 5 })
}
