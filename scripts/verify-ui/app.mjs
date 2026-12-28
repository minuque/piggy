import { spawn, spawnSync } from "node:child_process"
import { mkdirSync, renameSync, writeFileSync } from "node:fs"
import net from "node:net"
import { dirname, join } from "node:path"

const RENDER_IDLE_MS = 600
const POINTER_IDLE_MS = 150
const SETTLE_MS = 120
const STEP_TIMEOUT_MS = 10_000
const running = new Set()
const claimedPorts = new Set()

const sleep = (ms) => new Promise((done) => setTimeout(done, ms))

async function getFreePort() {
  const port = await new Promise((done, reject) => {
    const server = net.createServer()
    server.once("error", reject)
    server.listen(0, "127.0.0.1", () => {
      const { port } = server.address()
      server.close(() => done(port))
    })
  })
  if (claimedPorts.has(port)) return getFreePort()
  claimedPorts.add(port)
  return port
}

function killTree(child) {
  if (!running.has(child)) return
  if (process.platform === "win32") {
    spawnSync("taskkill", ["/pid", String(child.pid), "/T", "/F"], {
      stdio: "ignore",
      windowsHide: true,
    })
  } else {
    child.kill("SIGTERM")
  }
}

export function killAllApps() {
  for (const child of running) killTree(child)
}

async function stop(child) {
  if (!running.has(child)) return
  const exited = new Promise((done) => child.once("exit", () => done(true)))
  killTree(child)
  if (await Promise.race([exited, sleep(5000)])) return
  child.kill("SIGKILL")
  if (!(await Promise.race([exited, sleep(5000)])))
    throw new Error(`designlab 进程 ${child.pid} 没有退出`)
}

export function createRPC(socket) {
  let nextId = 1
  let buffer = ""
  let closed = null
  const pending = new Map()

  socket.setEncoding("utf8")
  socket.on("data", (chunk) => {
    const lines = (buffer + chunk).split("\n")
    buffer = lines.pop()
    for (const line of lines) {
      if (!line.trim()) continue
      const message = JSON.parse(line)
      const entry = pending.get(message.id)
      if (!entry) continue
      pending.delete(message.id)
      if (message.error) {
        const error = new Error(`${message.error.code}: ${message.error.message}`)
        entry.reject(Object.assign(error, { code: message.error.code }))
      } else entry.resolve(message.result)
    }
  })
  socket.on("error", () => {})
  socket.on("close", () => {
    closed = new Error("designlab 已断开连接")
    for (const entry of pending.values()) entry.reject(closed)
    pending.clear()
  })

  return (method, params = {}) =>
    new Promise((resolve, reject) => {
      if (closed) return reject(closed)
      const id = nextId++
      pending.set(id, { resolve, reject })
      socket.write(`${JSON.stringify({ id, method, params })}\n`)
    })
}

function createControlClient(socket) {
  let buffer = ""
  let closed = null
  const queue = []

  socket.setEncoding("utf8")
  socket.on("data", (chunk) => {
    const lines = (buffer + chunk).split("\n")
    buffer = lines.pop()
    for (const line of lines) {
      if (!line.trim()) continue
      const entry = queue.shift()
      if (!entry) continue
      const message = JSON.parse(line)
      if (message.error) entry.reject(new Error(message.error))
      else entry.resolve(message)
    }
  })
  socket.on("error", () => {})
  socket.on("close", () => {
    closed = new Error("designlab 控制通道已断开")
    while (queue.length > 0) queue.shift().reject(closed)
  })

  return (params) =>
    new Promise((resolve, reject) => {
      if (closed) return reject(closed)
      queue.push({ resolve, reject })
      socket.write(`${JSON.stringify(params)}\n`)
    })
}

async function connect(child, port, stderr, label = "自动化端口") {
  const deadline = performance.now() + 20_000
  while (performance.now() < deadline) {
    if (!running.has(child)) throw new Error(`designlab 提前退出: ${stderr().trim() || "无输出"}`)
    const socket = await new Promise((done) => {
      const candidate = net.createConnection({ host: "127.0.0.1", port })
      candidate.once("connect", () => done(candidate))
      candidate.once("error", () => done(null))
    })
    if (socket) return socket
    await sleep(50)
  }
  throw new Error(`等待 designlab ${label}超时`)
}

async function poll(attempt, message) {
  const deadline = performance.now() + STEP_TIMEOUT_MS
  while (performance.now() < deadline) {
    const value = await attempt()
    if (value) return value
    await sleep(80)
  }
  throw new Error(message)
}

export function findByText(nodes, text) {
  const shown = nodes.filter(
    (node) =>
      node.bounds.width > 0 && node.bounds.height > 0 && !node.states?.includes("offscreen"),
  )
  return (
    shown.find((node) => [node.label, node.value].includes(text)) ??
    shown.find((node) => [node.label, node.value].some((value) => value?.includes(text)))
  )
}

async function settle(call, window, timeout = RENDER_IDLE_MS) {
  try {
    await call("idle", { window, timeout })
  } catch (error) {
    if (error.code !== "timeout") throw error
  }
  await sleep(SETTLE_MS)
}

export function clickPoint({ x, y, width, height }, scale) {
  return { x: (x + width / 2) * scale, y: (y + height / 2) * scale }
}

async function runStep(call, window, { action, value }, scale) {
  const nodes = async () => (await call("tree", { window })).nodes ?? []

  if (action === "press") {
    const ready = await poll(async () => {
      const node = (await nodes()).find((candidate) => String(candidate.key) === value)
      return node && !node.states?.includes("disabled") ? node : null
    }, `没有可按的元素 key=${value}`)
    await call("act", { window, id: ready.id, action: "press" })
  } else {
    const node = await poll(
      async () => findByText(await nodes(), value),
      `界面上没有出现文字「${value}」`,
    )
    if (action === "click-text") {
      await call("input", {
        window,
        events: [{ type: "click", ...clickPoint(node.bounds, scale), button: "left" }],
      })
    }
  }
  await settle(call, window)
}

export async function openApp({
  binPath,
  args,
  stateDir,
  steps = [],
  headless = false,
  scale = 1,
  control = false,
}) {
  const port = await getFreePort()
  const address = `tcp:127.0.0.1:${port}`
  const controlPort = control ? await getFreePort() : null
  const launchArgs = controlPort ? [...args, "-control", `tcp:127.0.0.1:${controlPort}`] : args
  let stderr = ""
  mkdirSync(stateDir, { recursive: true })
  const child = spawn(binPath, launchArgs, {
    cwd: stateDir,
    env: {
      ...process.env,
      APPDATA: stateDir,
      XDG_CONFIG_HOME: stateDir,
      PIGGY_HOME: join(stateDir, "piggy"),
      PIGGY_DISABLE_SOUND: "1",
      MYGO_AUTOMATION: address,
      MYGO_LOCALE: "zh-Hans",
    },
    stdio: ["ignore", "ignore", "pipe"],
  })
  child.once("error", (error) => {
    stderr += error.message
    running.delete(child)
  })
  running.add(child)
  child.once("exit", () => running.delete(child))
  child.stderr.on("data", (chunk) => (stderr += chunk))

  let socket
  let controlSocket
  const close = async () => {
    controlSocket?.destroy()
    socket?.destroy()
    await stop(child)
  }
  try {
    socket = await connect(child, port, () => stderr)
    const call = createRPC(socket)
    const opened = await poll(
      async () => (await call("windows")).windows?.[0],
      "designlab 没有打开窗口",
    ).catch((error) => {
      throw stderr.trim() ? new Error(`${error.message}: ${stderr.trim()}`) : error
    })
    let controlCall = null
    if (controlPort) {
      controlSocket = await connect(child, controlPort, () => stderr, "控制端口")
      controlCall = createControlClient(controlSocket)
    }
    await settle(call, opened.id)
    if (!headless) {
      await call("input", { window: opened.id, events: [{ type: "pointerMove", x: 1, y: 1 }] })
      await settle(call, opened.id, POINTER_IDLE_MS)
    }
    for (const step of steps) await runStep(call, opened.id, step, scale)
    return {
      pid: child.pid,
      focused: (await call("windows")).windows?.[0]?.focused ?? false,
      address,
      title: opened.title.replace(/^Design Lab · /, ""),
      exited: new Promise((done) => {
        if (running.has(child)) child.once("exit", done)
        else done()
      }),
      switchView: async ({ page, theme, part = "", bare, width = 0, height = 0 }) => {
        if (!controlCall) throw new Error("当前 designlab 实例未启用控制通道")
        const resp = await controlCall({ page, theme, part, bare, width, height })
        await settle(call, opened.id)
        return resp
      },
      capture: async (file) => {
        const { png } = await call("capture", { window: opened.id })
        mkdirSync(dirname(file), { recursive: true })
        writeFileSync(`${file}.${process.pid}.partial`, Buffer.from(png, "base64"))
        renameSync(`${file}.${process.pid}.partial`, file)
      },
      close,
    }
  } catch (error) {
    await close()
    throw error
  }
}
