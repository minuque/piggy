import { spawn, spawnSync } from "node:child_process"
import { mkdirSync, renameSync, writeFileSync } from "node:fs"
import net from "node:net"
import { dirname, join } from "node:path"

const RENDER_IDLE_MS = 600
const POINTER_IDLE_MS = 150
const SETTLE_MS = 120
const STEP_TIMEOUT_MS = 10_000
const CONNECT_POLL_MS = 15
const TREE_POLL_MS = 20
const GRACEFUL_QUIT_MS = 350
const running = new Set()
const claimedPorts = new Set()

const sleep = (ms) =>
  new Promise((done) => {
    const timer = setTimeout(done, ms)
    timer.unref?.()
  })

function waitExit(child, ms) {
  if (!running.has(child)) return Promise.resolve(true)
  return new Promise((done) => {
    const onExit = () => {
      clearTimeout(timer)
      done(true)
    }
    const timer = setTimeout(() => {
      child.off("exit", onExit)
      done(false)
    }, ms)
    timer.unref?.()
    child.once("exit", onExit)
  })
}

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

async function stop(child, quitGracefully) {
  if (!running.has(child)) return
  if (quitGracefully) {
    try {
      await quitGracefully()
    } catch {}
    if (await waitExit(child, GRACEFUL_QUIT_MS)) return
  }
  killTree(child)
  if (await waitExit(child, 5000)) return
  child.kill("SIGKILL")
  if (!(await waitExit(child, 5000))) throw new Error(`designlab 进程 ${child.pid} 没有退出`)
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
    await sleep(CONNECT_POLL_MS)
  }
  throw new Error(`等待 designlab ${label}超时`)
}

async function poll(attempt, message) {
  const deadline = performance.now() + STEP_TIMEOUT_MS
  while (performance.now() < deadline) {
    const value = await attempt()
    if (value) return value
    await sleep(TREE_POLL_MS)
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

async function settle(call, window, timeout = RENDER_IDLE_MS, headless = false) {
  try {
    await call("idle", { window, timeout })
  } catch (error) {
    if (error.code !== "timeout") throw error
  }
  if (!headless) await sleep(SETTLE_MS)
}

export function clickPoint({ x, y, width, height }, scale) {
  return { x: (x + width / 2) * scale, y: (y + height / 2) * scale }
}

function parseScrollSpec(raw) {
  let text = String(raw ?? "").trim()
  if (!text) throw new Error("scroll 步骤缺少滚动量")
  let target = ""
  const idx = text.lastIndexOf(":")
  if (idx > 0) {
    target = text.slice(0, idx).trim()
    text = text.slice(idx + 1).trim()
  }
  const parts = text.split(",").map((part) => Number(part.trim()))
  if (parts.length === 1 && Number.isFinite(parts[0])) return { target, dx: 0, dy: parts[0] }
  if (parts.length === 2 && parts.every(Number.isFinite))
    return { target, dx: parts[0], dy: parts[1] }
  throw new Error(`无效 scroll 格式：${raw}`)
}

async function runStep(call, window, { action, value }, scale) {
  const nodes = async () => (await call("tree", { window })).nodes ?? []

  if (action === "press") {
    const ready = await poll(async () => {
      const node = (await nodes()).find((candidate) => String(candidate.key) === value)
      return node && !node.states?.includes("disabled") ? node : null
    }, `没有可按的元素 key=${value}`)
    await call("act", { window, id: ready.id, action: "press" })
  } else if (action === "hover") {
    const trimmed = String(value ?? "").trim()
    if (!trimmed || trimmed === "out" || trimmed === "none") {
      await call("input", { window, events: [{ type: "pointerMove", x: 1, y: 1 }] })
    } else {
      const node = await poll(
        async () => findByText(await nodes(), trimmed),
        `界面上没有可悬停的文字「${trimmed}」`,
      )
      await call("input", {
        window,
        events: [{ type: "pointerMove", ...clickPoint(node.bounds, scale) }],
      })
    }
  } else if (action === "focus") {
    const node = await poll(
      async () => findByText(await nodes(), value),
      `界面上没有可聚焦的文字「${value}」`,
    )
    await call("input", {
      window,
      events: [{ type: "click", ...clickPoint(node.bounds, scale), button: "left" }],
    })
  } else if (action === "type") {
    await call("input", { window, events: [{ type: "text", text: value }] })
  } else if (action === "key") {
    await call("input", { window, events: [{ type: "key", key: value }] })
  } else if (action === "scroll") {
    const { target, dx, dy } = parseScrollSpec(value)
    let point = { x: 480 * scale, y: 360 * scale }
    if (target) {
      const node = await poll(
        async () => findByText(await nodes(), target),
        `界面上没有滚动目标「${target}」`,
      )
      point = clickPoint(node.bounds, scale)
    } else {
      const win = (await call("windows")).windows?.find((item) => item.id === window)
      if (win?.bounds) point = clickPoint(win.bounds, 1)
    }
    await call("input", {
      window,
      events: [{ type: "wheel", ...point, dx, dy }],
    })
  } else if (action === "advance") {
    const ms = Number(
      String(value ?? "")
        .replace(/ms$/i, "")
        .trim(),
    )
    if (!Number.isFinite(ms) || ms < 0) throw new Error(`无效 advance 毫秒值：${value}`)
    await sleep(ms)
    return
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
  let controlCall = null
  const close = async () => {
    const quit = controlCall ? () => controlCall({ quit: true }) : null
    await stop(child, quit)
    controlSocket?.destroy()
    socket?.destroy()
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
    if (controlPort) {
      controlSocket = await connect(child, controlPort, () => stderr, "控制端口")
      controlCall = createControlClient(controlSocket)
    }
    await settle(call, opened.id, RENDER_IDLE_MS, headless)
    if (!headless) {
      await call("input", { window: opened.id, events: [{ type: "pointerMove", x: 1, y: 1 }] })
      await settle(call, opened.id, POINTER_IDLE_MS, false)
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
        await settle(call, opened.id, RENDER_IDLE_MS, headless)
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
