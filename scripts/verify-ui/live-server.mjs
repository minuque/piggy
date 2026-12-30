import { spawn, spawnSync } from "node:child_process"
import { randomBytes } from "node:crypto"
import { readFileSync } from "node:fs"
import http from "node:http"
import { join } from "node:path"

function killChild(child) {
  if (!child || child.exitCode !== null || child.killed) return
  if (process.platform === "win32") {
    spawnSync("taskkill", ["/pid", String(child.pid), "/T", "/F"], {
      stdio: "ignore",
      windowsHide: true,
    })
  } else {
    try {
      child.kill("SIGTERM")
    } catch {}
  }
}

class LiveWorker {
  constructor(side, binPath, cwd, onMessage) {
    this.side = side
    this.binPath = binPath
    this.cwd = cwd
    this.onMessage = onMessage
    this.child = null
    this.buffer = ""
    this.readyPromise = null
    this.sendChain = Promise.resolve()
  }

  ensureStarted() {
    if (this.child && this.child.exitCode === null) return this.readyPromise
    this.buffer = ""
    this.readyPromise = new Promise((resolve, reject) => {
      let settled = false
      let stderr = ""
      const child = spawn(this.binPath, ["-live", "-freeze-time", "-no-notices"], {
        cwd: this.cwd,
        env: {
          ...process.env,
          PIGGY_DISABLE_SOUND: "1",
          MYGO_LOCALE: "zh-Hans",
        },
        stdio: ["pipe", "pipe", "pipe"],
        windowsHide: true,
      })
      this.child = child
      child.stdout.setEncoding("utf8")
      child.stderr.setEncoding("utf8")
      child.stderr.on("data", (chunk) => {
        stderr += chunk
      })
      child.stdout.on("data", (chunk) => {
        const lines = (this.buffer + chunk).split("\n")
        this.buffer = lines.pop()
        for (const line of lines) {
          const trimmed = line.trim()
          if (!trimmed) continue
          let msg
          try {
            msg = JSON.parse(trimmed)
          } catch {
            continue
          }
          if (msg.type === "ready" && !settled) {
            settled = true
            resolve()
            continue
          }
          this.onMessage(this.side, msg)
        }
      })
      child.once("error", (err) => {
        if (!settled) {
          settled = true
          reject(err)
        }
      })
      child.once("exit", (code) => {
        if (this.child === child) this.child = null
        if (!settled) {
          settled = true
          reject(new Error(`${this.side} live 进程退出 (${code}): ${stderr.trim() || "无输出"}`))
        } else {
          this.onMessage(this.side, { type: "closed", code })
        }
      })
    })
    return this.readyPromise
  }

  send(cmd) {
    const task = this.sendChain.then(async () => {
      await this.ensureStarted()
      if (!this.child || this.child.exitCode !== null || !this.child.stdin.writable) {
        throw new Error(`${this.side} live 进程未就绪`)
      }
      this.child.stdin.write(`${JSON.stringify(cmd)}\n`)
    })
    this.sendChain = task.catch(() => {})
    return task
  }

  close() {
    const child = this.child
    this.child = null
    this.readyPromise = null
    if (!child) return
    try {
      child.stdin?.end()
    } catch {}
    killChild(child)
  }
}

function readJsonBody(req, limit = 256 * 1024) {
  return new Promise((resolve, reject) => {
    let size = 0
    const chunks = []
    req.on("data", (chunk) => {
      size += chunk.length
      if (size > limit) {
        reject(new Error("请求体过大"))
        req.destroy()
        return
      }
      chunks.push(chunk)
    })
    req.on("end", () => {
      const raw = Buffer.concat(chunks).toString("utf8").trim()
      if (!raw) return resolve({})
      try {
        resolve(JSON.parse(raw))
      } catch {
        reject(new Error("无效 JSON"))
      }
    })
    req.on("error", reject)
  })
}

export function openInBrowser(url) {
  if (process.platform === "win32") {
    spawn("cmd", ["/c", "start", "", url], {
      detached: true,
      stdio: "ignore",
      windowsHide: true,
    }).unref()
  } else if (process.platform === "darwin") {
    spawn("open", [url], { detached: true, stdio: "ignore" }).unref()
  } else {
    spawn("xdg-open", [url], { detached: true, stdio: "ignore" }).unref()
  }
}

export function injectLiveBootstrap(html, config) {
  const snippet = `<script>window.__VERIFY_UI_LIVE__=${JSON.stringify(config).replaceAll("<", "\\u003c")}</script>`
  return html.includes("</head>")
    ? html.replace("</head>", `${snippet}\n</head>`)
    : `${snippet}\n${html}`
}

export async function startLiveServer({
  reviewHtmlPath,
  targets,
  afterBin,
  beforeSources,
  workDir,
  onPlayNative,
}) {
  const token = randomBytes(24).toString("hex")
  const rawHtml = readFileSync(reviewHtmlPath, "utf8")
  const targetsById = new Map(targets.map((target) => [target.id, target]))
  const clients = new Set()
  const workers = new Map()
  let activeItemId = null
  let activeBeforeKey = null

  const broadcast = (payload) => {
    const line = `data: ${JSON.stringify(payload)}\n\n`
    for (const res of clients) {
      if (!res.writableEnded) res.write(line)
    }
  }

  const onWorkerMessage = (side, msg) => {
    broadcast({ ...msg, side, itemId: activeItemId })
  }

  const getAfterWorker = () => {
    if (!workers.has("after")) {
      workers.set("after", new LiveWorker("after", afterBin, workDir, onWorkerMessage))
    }
    return workers.get("after")
  }

  const getBeforeWorker = (beforeInfo) => {
    const key = `before:${beforeInfo.binPath}`
    if (activeBeforeKey && activeBeforeKey !== key && workers.has(activeBeforeKey)) {
      workers.get(activeBeforeKey).close()
      workers.delete(activeBeforeKey)
    }
    if (!workers.has(key)) {
      workers.set(key, new LiveWorker("before", beforeInfo.binPath, workDir, onWorkerMessage))
    }
    activeBeforeKey = key
    return workers.get(key)
  }

  const isAllowedOrigin = (origin, port) => {
    if (!origin) return true
    return origin === `http://127.0.0.1:${port}` || origin === "http://127.0.0.1:3425"
  }

  const server = http.createServer(async (req, res) => {
    const { port } = server.address()
    const origin = req.headers.origin
    if (!isAllowedOrigin(origin, port)) {
      res.writeHead(403, { "content-type": "application/json" })
      res.end(JSON.stringify({ error: "forbidden origin" }))
      return
    }
    if (origin) {
      res.setHeader("access-control-allow-origin", origin)
      res.setHeader("access-control-allow-headers", "content-type,x-live-token")
      res.setHeader("access-control-allow-methods", "GET,POST,OPTIONS")
    }
    if (req.method === "OPTIONS") {
      res.writeHead(204)
      res.end()
      return
    }

    const url = new URL(req.url, `http://127.0.0.1:${port}`)
    if (req.method === "GET" && url.pathname === "/") {
      const page = injectLiveBootstrap(rawHtml, {
        base: `http://127.0.0.1:${port}`,
        token,
        nativePlay: Boolean(onPlayNative),
      })
      res.writeHead(200, {
        "content-type": "text/html; charset=utf-8",
        "cache-control": "no-store",
      })
      res.end(page)
      return
    }

    const reqToken = req.headers["x-live-token"] || url.searchParams.get("token")
    if (reqToken !== token) {
      res.writeHead(401, { "content-type": "application/json" })
      res.end(JSON.stringify({ error: "unauthorized" }))
      return
    }

    if (req.method === "GET" && url.pathname === "/api/stream") {
      res.writeHead(200, {
        "content-type": "text/event-stream; charset=utf-8",
        "cache-control": "no-cache, no-transform",
        connection: "keep-alive",
      })
      res.write(`data: ${JSON.stringify({ type: "connected" })}\n\n`)
      clients.add(res)
      const heartbeat = setInterval(() => {
        if (!res.writableEnded) res.write(": ping\n\n")
      }, 15_000)
      heartbeat.unref?.()
      req.on("close", () => {
        clearInterval(heartbeat)
        clients.delete(res)
      })
      return
    }

    try {
      if (req.method === "POST" && url.pathname === "/api/open") {
        const body = await readJsonBody(req)
        const target = targetsById.get(String(body.itemId ?? ""))
        if (!target) {
          res.writeHead(404, { "content-type": "application/json" })
          res.end(JSON.stringify({ error: "未知条目" }))
          return
        }
        const theme = body.theme === "dark" ? "dark" : "light"
        activeItemId = target.id
        const openCmd = {
          type: "open",
          scenario: target.scenario,
          theme,
          bare: Boolean(target.options.bare),
          part: target.options.part ?? "",
          session: target.options.session ?? "",
          update: target.options.update ?? "none",
          width: target.options.width > 0 ? target.options.width : 0,
          height: target.options.height > 0 ? target.options.height : 0,
          scale: Math.min(2, Math.max(1, target.options.scale || 2)),
          lightTheme: target.options.lightTheme ?? "",
          darkTheme: target.options.darkTheme ?? "",
          steps: target.options.steps ?? [],
        }

        const beforeInfo = beforeSources.get(target.id)
        const tasks = [getAfterWorker().send(openCmd)]
        let beforeLive = false
        let beforeReason = null
        if (beforeInfo?.binPath && beforeInfo.supportsLive) {
          beforeLive = true
          tasks.push(getBeforeWorker(beforeInfo).send(openCmd))
        } else if (beforeInfo) {
          beforeReason = beforeInfo.reason ?? "Before 提交不支持 Live 试玩，已保留静态对比图"
        }
        await Promise.all(tasks)
        res.writeHead(200, { "content-type": "application/json" })
        res.end(JSON.stringify({ ok: true, itemId: target.id, beforeLive, beforeReason }))
        return
      }

      if (req.method === "POST" && url.pathname === "/api/event") {
        const body = await readJsonBody(req)
        const ev = body.event
        if (!ev || typeof ev.type !== "string") {
          res.writeHead(400, { "content-type": "application/json" })
          res.end(JSON.stringify({ error: "缺少 event.type" }))
          return
        }
        const allowedTypes = new Set([
          "pointerMove",
          "pointerDown",
          "pointerUp",
          "wheel",
          "key",
          "text",
          "theme",
          "reset",
        ])
        if (!allowedTypes.has(ev.type)) {
          res.writeHead(400, { "content-type": "application/json" })
          res.end(JSON.stringify({ error: `不支持的事件类型 ${ev.type}` }))
          return
        }
        const side = body.target ?? "both"
        const sends = []
        if ((side === "both" || side === "after") && workers.has("after")) {
          sends.push(workers.get("after").send(ev))
        }
        if (
          (side === "both" || side === "before") &&
          activeBeforeKey &&
          workers.has(activeBeforeKey)
        ) {
          sends.push(workers.get(activeBeforeKey).send(ev))
        }
        await Promise.all(sends)
        res.writeHead(200, { "content-type": "application/json" })
        res.end(JSON.stringify({ ok: true }))
        return
      }

      if (req.method === "POST" && url.pathname === "/api/play-native") {
        if (!onPlayNative) {
          res.writeHead(400, { "content-type": "application/json" })
          res.end(JSON.stringify({ error: "未启用原生窗口试玩" }))
          return
        }
        const body = await readJsonBody(req)
        const target = targetsById.get(String(body.itemId ?? ""))
        if (!target) {
          res.writeHead(404, { "content-type": "application/json" })
          res.end(JSON.stringify({ error: "未知条目" }))
          return
        }
        const theme = body.theme === "dark" ? "dark" : "light"
        await onPlayNative(target, theme)
        res.writeHead(200, { "content-type": "application/json" })
        res.end(JSON.stringify({ ok: true }))
        return
      }

      res.writeHead(404, { "content-type": "application/json" })
      res.end(JSON.stringify({ error: "not found" }))
    } catch (error) {
      res.writeHead(500, { "content-type": "application/json" })
      res.end(JSON.stringify({ error: error.message }))
    }
  })

  await new Promise((resolve, reject) => {
    server.once("error", reject)
    server.listen(0, "127.0.0.1", resolve)
  })
  const { port } = server.address()
  const url = `http://127.0.0.1:${port}/`

  const close = () =>
    new Promise((resolve) => {
      for (const worker of workers.values()) worker.close()
      workers.clear()
      for (const client of clients) client.end()
      clients.clear()
      server.close(() => resolve())
    })

  return { url, port, token, close }
}

export const liveStateDir = (workDir) => join(workDir, "live")
