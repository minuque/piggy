import assert from "node:assert/strict"
import { AsyncLocalStorage } from "node:async_hooks"
import { spawn } from "node:child_process"
import { once } from "node:events"
import { existsSync } from "node:fs"
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import net from "node:net"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"

import { ModelRuntime } from "@earendil-works/pi-coding-agent"

import {
  fauxAssistantMessage,
  fauxProvider,
  fauxText,
  fauxThinking,
  fauxToolCall,
} from "../../packages/gateway/node_modules/@earendil-works/pi-ai/dist/providers/faux.js"
import { loadBrowserSecret } from "../../packages/gateway/dist/auth/browser-session.js"
import { Gateway } from "../../packages/gateway/dist/index.js"
import {
  controlAddress,
  requestControl,
} from "../../packages/gateway/dist/infra/control-channel.js"
import { run } from "../run.mjs"

export { fauxAssistantMessage, fauxText, fauxThinking, fauxToolCall }

export const root = resolve(import.meta.dirname, "../..")
export const desktopDir = join(root, "apps/desktop")
export const gatewayEntry = join(root, "packages/gateway/dist/desktop-entry.js")

export const FAUX_MODEL = { provider: "faux", id: "faux-1" }

export function sleep(ms) {
  return new Promise((resolveSleep) => setTimeout(resolveSleep, ms))
}

function listenEphemeral() {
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

const claimedPorts = new Set()

export async function getFreePort() {
  for (;;) {
    const port = await listenEphemeral()
    if (claimedPorts.has(port)) continue
    claimedPorts.add(port)
    return port
  }
}

export function ensureArtifacts(workDir, tags = "e2e") {
  if (!existsSync(gatewayEntry)) {
    run("pnpm", ["--filter", "@piggy/gateway", "build"], { cwd: root })
  }
  const binPath = join(workDir, process.platform === "win32" ? "piggy-e2e.exe" : "piggy-e2e")
  run("go", ["build", "-tags", tags, "-o", binPath, "."], {
    cwd: desktopDir,
    env: { ...process.env, CGO_ENABLED: "0" },
  })
  return binPath
}

function connectTCP(port) {
  return new Promise((resolveSock, reject) => {
    const sock = net.createConnection({ host: "127.0.0.1", port })
    sock.once("connect", () => resolveSock(sock))
    sock.once("error", reject)
  })
}

const connectionLost = () => new Error("automation connection closed: the app exited mid-scenario")

const RPC_TIMEOUT_MS = 30_000

function createRPC(socket) {
  let nextId = 1
  let buffer = ""
  const pending = new Map()
  let closed = false

  socket.on("close", () => {
    closed = true
    for (const { reject } of pending.values()) reject(connectionLost())
    pending.clear()
  })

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
      if (closed) return rejectCall(connectionLost())
      const id = nextId++
      const timer = setTimeout(() => {
        pending.delete(id)
        rejectCall(new Error(`automation ${method} did not answer within ${RPC_TIMEOUT_MS} ms`))
      }, RPC_TIMEOUT_MS)
      pending.set(id, {
        resolve: (result) => {
          clearTimeout(timer)
          resolveCall(result)
        },
        reject: (error) => {
          clearTimeout(timer)
          rejectCall(error)
        },
      })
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

const hasExited = (child) => child.exitCode !== null || child.signalCode !== null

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

async function terminate(child) {
  if (hasExited(child) || !child.pid) return
  const exited = once(child, "exit", { signal: AbortSignal.timeout(10_000) })
  killProcessTree(child.pid)
  try {
    await exited
  } catch {
    child.kill("SIGKILL")
    console.warn(`e2e: process ${child.pid} did not exit after being killed`)
  }
}

const scope = new AsyncLocalStorage()

export async function runWithDeadline(task, timeoutMs) {
  const run = { children: new Set(), expired: false }
  const work = scope.run(run, task)
  let timer
  const deadline = new Promise((_, reject) => {
    timer = setTimeout(() => {
      run.expired = true
      reject(new Error(`scenario did not finish within ${timeoutMs} ms`))
    }, timeoutMs)
  })

  try {
    await Promise.race([work, deadline])
  } catch (error) {
    if (run.expired) {
      await Promise.all([...run.children].map(terminate))
      await Promise.race([work.catch(() => {}), sleep(15_000)])
    }
    throw error
  } finally {
    clearTimeout(timer)
  }
}

export function createDriver(call, windowId) {
  const getNodes = async () => {
    const tree = await call("tree", { window: windowId })
    return tree.nodes ?? []
  }

  const getTexts = async () => {
    const nodes = await getNodes()
    return nodes.flatMap((n) => [n.label, n.value].filter(Boolean))
  }

  const waitForText = async (match, timeoutMs = 15_000) => {
    const deadline = performance.now() + timeoutMs
    let lastTexts = []

    while (performance.now() < deadline) {
      lastTexts = await getTexts()
      if (
        lastTexts.some((text) =>
          typeof match === "string" ? text.includes(match) : match.test(text),
        )
      ) {
        return lastTexts
      }
      await sleep(80)
    }

    throw new Error(
      `timeout waiting for text ${String(match)}; visible: ${JSON.stringify(lastTexts)}`,
    )
  }

  const waitForNoText = async (match, timeoutMs = 10_000) => {
    const deadline = performance.now() + timeoutMs
    let lastTexts = []

    while (performance.now() < deadline) {
      lastTexts = await getTexts()
      if (
        !lastTexts.some((text) =>
          typeof match === "string" ? text.includes(match) : match.test(text),
        )
      ) {
        return
      }
      await sleep(80)
    }

    throw new Error(
      `timeout waiting for text to disappear: ${String(match)}; visible: ${JSON.stringify(lastTexts.slice(0, 40))}`,
    )
  }

  const waitForNoKey = async (key, timeoutMs = 10_000) => {
    const deadline = performance.now() + timeoutMs

    while (performance.now() < deadline) {
      const nodes = await getNodes()
      if (!nodes.some((n) => n.key === key)) return
      await sleep(80)
    }

    throw new Error(`timeout waiting for key to disappear: ${key}`)
  }

  const waitForKey = async (key, timeoutMs = 10_000) => {
    const deadline = performance.now() + timeoutMs

    while (performance.now() < deadline) {
      const nodes = await getNodes()
      const hit = nodes.find((n) => n.key === key)
      if (hit) return hit
      await sleep(80)
    }

    throw new Error(`timeout waiting for key ${key}`)
  }

  const actWithRetry = async (attempt) => {
    const deadline = performance.now() + 10_000
    let lastError = null
    while (performance.now() < deadline) {
      try {
        if (await attempt()) return
      } catch (err) {
        if (!String(err?.message ?? err).startsWith("no_element")) throw err
        lastError = err
      }
      await sleep(80)
    }
    throw lastError ?? new Error("timeout waiting for element to be present and enabled")
  }

  const pressKey = async (key) =>
    actWithRetry(async () => {
      const node = await waitForKey(key)
      if ((node.states ?? []).includes("disabled")) return false
      await call("act", { window: windowId, key, action: "press" })
      return true
    })

  const findNodeByText = async (match, timeoutMs = 10_000) => {
    const deadline = performance.now() + timeoutMs

    while (performance.now() < deadline) {
      const nodes = await getNodes()
      const hit = nodes.find((n) => {
        const text = n.label || n.value || ""
        return typeof match === "string" ? text.includes(match) : match.test(text)
      })
      if (hit) return hit
      await sleep(80)
    }

    throw new Error(`timeout waiting for node matching ${String(match)}`)
  }

  const clickText = async (match, button = "left") => {
    const node = await findNodeByText(match)
    const x = node.bounds.x + node.bounds.width / 2
    const y = node.bounds.y + node.bounds.height / 2
    await call("input", { window: windowId, events: [{ type: "click", x, y, button }] })
  }

  const hoverText = async (match) => {
    const moveToText = async () => {
      const node = await findNodeByText(match)
      const x = node.bounds.x + node.bounds.width / 2
      const y = node.bounds.y + node.bounds.height / 2
      await call("input", { window: windowId, events: [{ type: "pointerMove", x, y }] })
    }
    await moveToText()
    try {
      await idle(3000)
    } catch {}
    await moveToText()
  }

  const clickLastText = async (match, button = "left") => {
    await findNodeByText(match)
    const nodes = await getNodes()
    const matches = nodes.filter((n) => {
      const text = n.label || n.value || ""
      return typeof match === "string" ? text.includes(match) : match.test(text)
    })
    const node = matches[matches.length - 1]
    const x = node.bounds.x + node.bounds.width / 2
    const y = node.bounds.y + node.bounds.height / 2
    await call("input", { window: windowId, events: [{ type: "click", x, y, button }] })
  }

  const interactiveRoles = new Set([
    "button",
    "disclosure",
    "switch",
    "checkBox",
    "radio",
    "tab",
    "menuItem",
    "toggleButton",
    "popUpButton",
    "comboBox",
  ])

  const actOnFreshNode = async (resolveNode, action) =>
    actWithRetry(async () => {
      const node = await resolveNode()
      if (!node) return false
      await call("act", { window: windowId, id: node.id, action })
      return true
    })

  const pressText = async (match) =>
    actOnFreshNode(async () => {
      await findNodeByText(match)
      const nodes = await getNodes()
      const matches = nodes.filter((n) => {
        const text = n.label || n.value || ""
        return typeof match === "string" ? text.includes(match) : match.test(text)
      })
      return (
        [...matches].reverse().find((n) => interactiveRoles.has(n.role)) ??
        matches[matches.length - 1] ??
        null
      )
    }, "press")

  const focusKey = async (key) =>
    actWithRetry(async () => {
      await waitForKey(key)
      await call("act", { window: windowId, key, action: "focus" })
      return true
    })

  const focusText = async (match) => actOnFreshNode(() => findNodeByText(match), "focus")

  const type = async (text) => {
    await call("input", { window: windowId, events: [{ type: "text", text }] })
  }

  const key = async (spec) => {
    const keySpec = process.platform === "darwin" ? spec.replace(/^Ctrl\+/, "Cmd+") : spec
    await call("input", { window: windowId, events: [{ type: "key", key: keySpec }] })
  }

  const keysWithPrefix = async (prefix) => {
    const nodes = await getNodes()
    return nodes
      .filter((n) => n.key?.startsWith(prefix))
      .sort((a, b) => a.bounds.x - b.bounds.x || a.bounds.y - b.bounds.y)
  }

  const dragKey = async (fromKey, toKey) =>
    dragNodes(await waitForKey(fromKey), await waitForKey(toKey))

  const dragText = async (fromMatch, toMatch) =>
    dragNodes(await findNodeByText(fromMatch), await findNodeByText(toMatch))

  const dragNodes = async (from, to) => {
    const x0 = from.bounds.x + from.bounds.width / 2
    const y0 = from.bounds.y + from.bounds.height / 2
    const x1 = to.bounds.x + 3
    const y1 = to.bounds.y + Math.min(3, to.bounds.height / 2)
    const steps = Array.from({ length: 8 }, (_, i) => ({
      type: "pointerMove",
      x: x0 + ((x1 - x0) * (i + 1)) / 8,
      y: y0 + ((y1 - y0) * (i + 1)) / 8,
    }))
    await call("input", {
      window: windowId,
      events: [{ type: "pointerDown", x: x0, y: y0 }, ...steps],
    })
    await sleep(100)
    await call("input", {
      window: windowId,
      events: [
        { type: "pointerMove", x: x1, y: y1 },
        { type: "pointerUp", x: x1, y: y1 },
      ],
    })
  }

  const idle = async (timeout = 1000) => {
    await call("idle", { window: windowId, timeout })
  }

  const capture = async (filePath) => {
    const res = await call("capture", { window: windowId })
    if (filePath && res.png) {
      await writeFile(filePath, Buffer.from(res.png, "base64"))
    }
    return res
  }

  const waitForComposerChange = async (previous, timeoutMs = 10_000) => {
    const deadline = performance.now() + timeoutMs

    while (performance.now() < deadline) {
      const value = await composerValue()
      if (value !== previous) return value
      await sleep(80)
    }

    throw new Error(`timeout waiting for composer to change from ${JSON.stringify(previous)}`)
  }

  const composerValue = async () =>
    (await getNodes()).find((n) => n.label === "消息输入框")?.value ?? ""

  return {
    windowId,
    composerValue,
    waitForComposerChange,
    call,
    getNodes,
    getTexts,
    waitForText,
    waitForNoText,
    waitForKey,
    waitForNoKey,
    pressKey,
    pressText,
    clickText,
    clickLastText,
    hoverText,
    focusText,
    focusKey,
    keysWithPrefix,
    dragKey,
    dragText,
    type,
    key,
    idle,
    capture,
  }
}

export async function createSandbox(prefix, { onboarded = true, suggestion = false } = {}) {
  const dir = await mkdtemp(join(tmpdir(), `piggy-e2e-${prefix}-`))
  const sessionDir = join(dir, "sessions")
  const piggyHome = join(dir, "home")
  const agentDir = join(dir, "agent")
  const cwd = join(dir, "workspace")
  await mkdir(sessionDir, { recursive: true })
  await mkdir(piggyHome, { recursive: true })
  await mkdir(agentDir, { recursive: true })
  await mkdir(cwd, { recursive: true })
  if (onboarded) {
    await writeFile(join(piggyHome, "preferences.json"), `${JSON.stringify({ onboarded: true })}\n`)
  }
  if (!suggestion) {
    await writeFile(
      join(piggyHome, "extensions.json"),
      JSON.stringify({
        enabled: [],
        disabled: [join(root, "packages/extensions/dist/prompt-suggestion/index.js")],
      }),
    )
  }
  return {
    dir,
    sessionDir,
    piggyHome,
    agentDir,
    cwd,
    cleanup: () =>
      rm(dir, { recursive: true, force: true, maxRetries: 5 }).catch((error) =>
        console.warn(`e2e: sandbox not removed: ${error.message}`),
      ),
  }
}

export async function startFauxGateway(sandbox, { responses = [], tokensPerSecond = 200 } = {}) {
  const faux = fauxProvider({
    api: "faux",
    provider: FAUX_MODEL.provider,
    models: [
      { id: FAUX_MODEL.id, name: "E2e Faux", reasoning: true, contextWindow: 200_000 },
      { id: "faux-fast", name: "E2e Faux Fast", reasoning: false, contextWindow: 128_000 },
    ],
    tokensPerSecond,
  })
  if (responses.length > 0) {
    faux.setResponses(responses)
  }

  const gw = new Gateway({
    sessionDir: sandbox.sessionDir,
    piggyHome: sandbox.piggyHome,
    agentDir: sandbox.agentDir,
    cwd: sandbox.cwd,
    worktreeBase: join(sandbox.dir, "worktrees"),
    port: 0,
    experimentalExtensions: true,
    createRuntime: async () => {
      const runtime = await ModelRuntime.create({
        allowModelNetwork: false,
        authPath: join(sandbox.agentDir, "auth.json"),
        modelsPath: join(sandbox.agentDir, "models.json"),
      })
      runtime.registerNativeProvider(faux.provider)
      return runtime
    },
  })
  const port = await gw.start()
  return {
    gateway: gw,
    faux,
    origin: `http://127.0.0.1:${port}`,
    token: gw.launchToken,
    stop: () => gw.stop(),
  }
}

export async function controlGateway(sandbox, type) {
  const secret = await loadBrowserSecret(join(sandbox.piggyHome, "browser-session-secret"))
  return requestControl(controlAddress(sandbox.piggyHome, secret), secret, type)
}

const PORT_CONFLICT = /address already in use|only one usage of each socket address|bind:/i
const LAUNCH_ATTEMPTS = 3

async function spawnNative(binPath, envOverrides) {
  for (let attempt = 1; ; attempt++) {
    const run = scope.getStore()
    if (run?.expired) throw new Error("scenario deadline passed; not launching another window")

    const autoPort = await getFreePort()
    const stderrChunks = []
    const child = spawn(binPath, [], {
      cwd: root,
      env: {
        ...process.env,
        PIGGY_GATEWAY_PORT: "0",
        PIGGY_GATEWAY_ENTRY: gatewayEntry,
        PIGGY_APP_NAME: `piggy-e2e-${process.pid}-${autoPort}`,
        PIGGY_DISABLE_SOUND: "1",
        MYGO_AUTOMATION: `tcp:127.0.0.1:${autoPort}`,
        MYGO_LOCALE: "zh-Hans",
        ...envOverrides,
      },
      stdio: ["ignore", "pipe", "pipe"],
    })
    child.stderr.on("data", (chunk) => stderrChunks.push(chunk.toString("utf8")))
    run?.children.add(child)
    const stderr = () => stderrChunks.join("")

    try {
      const socket = await waitForAutomation(child, autoPort, 20_000)
      return { child, socket, stderr }
    } catch (error) {
      await terminate(child)
      if (attempt < LAUNCH_ATTEMPTS && PORT_CONFLICT.test(stderr())) continue
      if (stderr()) console.error("[native stderr]", stderr().slice(-2000))
      throw error
    }
  }
}

export async function launchNativeWindow(binPath, envOverrides, verify) {
  const startedAt = performance.now()
  const { child, socket, stderr } = await spawnNative(binPath, envOverrides)

  try {
    socket.on("error", () => {})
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
    assert.equal(windows[0].kind, "content", "window must be pure native content")
    const driver = createDriver(call, windows[0].id)
    driver.pid = child.pid
    driver.exited = async () => {
      if (!hasExited(child)) await once(child, "exit", { signal: AbortSignal.timeout(10_000) })
    }
    driver.quit = async (action) => {
      try {
        await action()
      } catch (error) {
        if (error.message !== connectionLost().message) throw error
      }
      await driver.exited()
    }
    driver.startedAt = startedAt
    driver.stderr = stderr
    await verify(driver)
  } catch (error) {
    if (stderr()) console.error("[native stderr]", stderr().slice(-2000))
    throw error
  } finally {
    socket.destroy()
    await terminate(child)
  }
}
