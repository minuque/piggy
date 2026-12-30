import { spawn, spawnSync } from "node:child_process"
import { createHash, randomBytes } from "node:crypto"
import { readFileSync } from "node:fs"
import http from "node:http"

const WS_MAGIC = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
const KIND_JSON = 1
const KIND_BINARY = 2

const ALLOWED_EVENTS = new Set([
  "pointerMove",
  "pointerDown",
  "pointerUp",
  "wheel",
  "key",
  "text",
  "theme",
  "reset",
])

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

export function encodeWsHeader(opcode, len) {
  let header
  if (len < 126) {
    header = Buffer.allocUnsafe(2)
    header[0] = 0x80 | opcode
    header[1] = len
  } else if (len < 65536) {
    header = Buffer.allocUnsafe(4)
    header[0] = 0x80 | opcode
    header[1] = 126
    header.writeUInt16BE(len, 2)
  } else {
    header = Buffer.allocUnsafe(10)
    header[0] = 0x80 | opcode
    header[1] = 127
    header.writeBigUInt64BE(BigInt(len), 2)
  }
  return header
}

export function encodeWsFrame(opcode, payload) {
  const buf = Buffer.isBuffer(payload) ? payload : Buffer.from(payload, "utf8")
  return Buffer.concat([encodeWsHeader(opcode, buf.length), buf])
}

class WsConnection {
  constructor(socket, onText, onClose) {
    this.socket = socket
    this.onText = onText
    this.onClose = onClose
    this.buf = Buffer.alloc(0)
    this.closed = false

    socket.setNoDelay(true)
    socket.on("data", (chunk) => this.onData(chunk))
    socket.on("error", () => this.close())
    socket.on("close", () => this.handleClosed())
  }

  onData(chunk) {
    this.buf = this.buf.length ? Buffer.concat([this.buf, chunk]) : chunk
    while (this.buf.length >= 2) {
      const b0 = this.buf[0]
      const b1 = this.buf[1]
      const opcode = b0 & 0x0f
      const masked = (b1 & 0x80) !== 0
      let len = b1 & 0x7f
      let off = 2
      if (len === 126) {
        if (this.buf.length < 4) return
        len = this.buf.readUInt16BE(2)
        off = 4
      } else if (len === 127) {
        if (this.buf.length < 10) return
        len = Number(this.buf.readBigUInt64BE(2))
        off = 10
      }
      const need = off + (masked ? 4 : 0) + len
      if (this.buf.length < need) return
      let payload
      if (masked) {
        const mask = this.buf.subarray(off, off + 4)
        off += 4
        payload = Buffer.allocUnsafe(len)
        for (let i = 0; i < len; i++) payload[i] = this.buf[off + i] ^ mask[i & 3]
      } else {
        payload = this.buf.subarray(off, off + len)
      }
      this.buf = this.buf.subarray(need)

      if (opcode === 0x08) {
        this.close()
        return
      }
      if (opcode === 0x09) {
        this.sendRaw(0x0a, payload)
        continue
      }
      if (opcode === 0x01) {
        this.onText(payload.toString("utf8"))
      }
    }
  }

  sendRaw(opcode, payload) {
    if (this.closed || this.socket.destroyed || !this.socket.writable) return
    const buf = Buffer.isBuffer(payload) ? payload : Buffer.from(payload, "utf8")
    const header = encodeWsHeader(opcode, buf.length)
    this.socket.cork()
    this.socket.write(header)
    this.socket.write(buf)
    this.socket.uncork()
  }

  sendJSON(obj) {
    this.sendRaw(0x01, JSON.stringify(obj))
  }

  sendBinary(buf) {
    this.sendRaw(0x02, buf)
  }

  handleClosed() {
    if (this.closed) return
    this.closed = true
    this.onClose()
  }

  close() {
    if (this.closed) return
    try {
      this.socket.end(encodeWsFrame(0x08, Buffer.alloc(0)))
    } catch {}
    this.socket.destroy()
    this.handleClosed()
  }
}

class LiveWorker {
  constructor(binPath, cwd, onPacket) {
    this.binPath = binPath
    this.cwd = cwd
    this.onPacket = onPacket
    this.child = null
    this.chunks = []
    this.buffered = 0
    this.expectKind = 0
    this.expectLen = -1
    this.readyPromise = null
  }

  consume(bytes) {
    const out = Buffer.allocUnsafe(bytes)
    let copied = 0
    while (copied < bytes) {
      const head = this.chunks[0]
      const take = Math.min(head.length, bytes - copied)
      head.copy(out, copied, 0, take)
      copied += take
      if (take === head.length) this.chunks.shift()
      else this.chunks[0] = head.subarray(take)
    }
    this.buffered -= bytes
    return out
  }

  ensureStarted() {
    if (this.child && this.child.exitCode === null) return this.readyPromise
    this.chunks = []
    this.buffered = 0
    this.expectKind = 0
    this.expectLen = -1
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
      child.stderr.setEncoding("utf8")
      child.stderr.on("data", (chunk) => {
        stderr += chunk
      })
      child.stdout.on("data", (chunk) => {
        this.chunks.push(chunk)
        this.buffered += chunk.length
        while (true) {
          if (this.expectLen < 0) {
            if (this.buffered < 5) return
            const hdr = this.consume(5)
            this.expectKind = hdr[0]
            this.expectLen = hdr.readUInt32BE(1)
          }
          if (this.buffered < this.expectLen) return
          const kind = this.expectKind
          const payload = this.consume(this.expectLen)
          this.expectLen = -1
          if (kind === KIND_JSON) {
            let msg
            try {
              msg = JSON.parse(payload.toString("utf8"))
            } catch {
              continue
            }
            if (msg.type === "ready" && !settled) {
              settled = true
              resolve()
              continue
            }
            this.onPacket(KIND_JSON, msg)
          } else if (kind === KIND_BINARY) {
            this.onPacket(KIND_BINARY, payload)
          }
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
          reject(new Error(`live 进程退出 (${code}): ${stderr.trim() || "无输出"}`))
        } else {
          this.onPacket(KIND_JSON, { type: "closed", code })
        }
      })
    })
    return this.readyPromise
  }

  async send(cmd) {
    await this.ensureStarted()
    if (!this.child || this.child.exitCode !== null || !this.child.stdin.writable) {
      throw new Error("live 进程未就绪")
    }
    this.child.stdin.write(`${JSON.stringify(cmd)}\n`)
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
  workDir,
  onPlayNative,
}) {
  const token = randomBytes(24).toString("hex")
  const rawHtml = readFileSync(reviewHtmlPath, "utf8")
  const targetsById = new Map(targets.map((target) => [target.id, target]))
  const sockets = new Set()
  let activeItemId = null
  let worker = null

  const broadcastJSON = (msg) => {
    for (const ws of sockets) ws.sendJSON(msg)
  }
  const broadcastBinary = (buf) => {
    for (const ws of sockets) ws.sendBinary(buf)
  }

  const getWorker = () => {
    if (!worker) {
      worker = new LiveWorker(afterBin, workDir, (kind, data) => {
        if (kind === KIND_BINARY) broadcastBinary(data)
        else broadcastJSON({ ...data, itemId: activeItemId })
      })
    }
    return worker
  }

  const isAllowedOrigin = (origin, port) => {
    if (!origin) return true
    return origin === `http://127.0.0.1:${port}` || origin === "http://127.0.0.1:3425"
  }

  const handleClientMessage = async (ws, text) => {
    let msg
    try {
      msg = JSON.parse(text)
    } catch {
      ws.sendJSON({ type: "error", error: "无效指令" })
      return
    }
    try {
      if (msg.type === "open") {
        const target = targetsById.get(String(msg.itemId ?? ""))
        if (!target) {
          ws.sendJSON({ type: "error", error: "未知条目" })
          return
        }
        const theme = msg.theme === "dark" ? "dark" : "light"
        const scale = Math.min(2, Math.max(1, Number(msg.scale) || target.options.scale || 2))
        activeItemId = target.id
        await getWorker().send({
          type: "open",
          scenario: target.scenario,
          theme,
          bare: Boolean(target.options.bare),
          part: target.options.part ?? "",
          session: target.options.session ?? "",
          update: target.options.update ?? "none",
          width: target.options.width > 0 ? target.options.width : 0,
          height: target.options.height > 0 ? target.options.height : 0,
          scale,
          lightTheme: target.options.lightTheme ?? "",
          darkTheme: target.options.darkTheme ?? "",
          steps: target.options.steps ?? [],
        })
        ws.sendJSON({ type: "opened", itemId: target.id })
        return
      }
      if (msg.type === "playNative") {
        if (!onPlayNative) {
          ws.sendJSON({ type: "error", error: "未启用原生窗口" })
          return
        }
        const target = targetsById.get(String(msg.itemId ?? activeItemId ?? ""))
        if (!target) {
          ws.sendJSON({ type: "error", error: "未知条目" })
          return
        }
        await onPlayNative(target, msg.theme === "dark" ? "dark" : "light")
        ws.sendJSON({ type: "nativeOpened", itemId: target.id })
        return
      }
      if (ALLOWED_EVENTS.has(msg.type)) {
        if (worker) await worker.send(msg)
        return
      }
    } catch (error) {
      ws.sendJSON({ type: "error", error: error.message })
    }
  }

  const server = http.createServer((req, res) => {
    const { port } = server.address()
    const origin = req.headers.origin
    if (!isAllowedOrigin(origin, port)) {
      res.writeHead(403, { "content-type": "application/json" })
      res.end(JSON.stringify({ error: "forbidden origin" }))
      return
    }
    const url = new URL(req.url, `http://127.0.0.1:${port}`)
    if (req.method === "GET" && url.pathname === "/") {
      const page = injectLiveBootstrap(rawHtml, {
        wsUrl: `ws://127.0.0.1:${port}/ws?token=${token}`,
        nativePlay: Boolean(onPlayNative),
      })
      res.writeHead(200, {
        "content-type": "text/html; charset=utf-8",
        "cache-control": "no-store",
      })
      res.end(page)
      return
    }
    res.writeHead(404, { "content-type": "application/json" })
    res.end(JSON.stringify({ error: "not found" }))
  })

  server.on("upgrade", (req, socket) => {
    const { port } = server.address()
    const origin = req.headers.origin
    const url = new URL(req.url, `http://127.0.0.1:${port}`)
    const key = req.headers["sec-websocket-key"]
    if (
      url.pathname !== "/ws" ||
      url.searchParams.get("token") !== token ||
      !isAllowedOrigin(origin, port) ||
      !key
    ) {
      socket.write("HTTP/1.1 403 Forbidden\r\n\r\n")
      socket.destroy()
      return
    }
    const accept = createHash("sha1")
      .update(key + WS_MAGIC)
      .digest("base64")
    socket.write(
      [
        "HTTP/1.1 101 Switching Protocols",
        "Upgrade: websocket",
        "Connection: Upgrade",
        `Sec-WebSocket-Accept: ${accept}`,
        "",
        "",
      ].join("\r\n"),
    )
    const ws = new WsConnection(
      socket,
      (text) => {
        void handleClientMessage(ws, text)
      },
      () => {
        sockets.delete(ws)
      },
    )
    sockets.add(ws)
    ws.sendJSON({ type: "connected" })
  })

  await new Promise((resolve, reject) => {
    server.once("error", reject)
    server.listen(0, "127.0.0.1", resolve)
  })
  const { port } = server.address()
  const url = `http://127.0.0.1:${port}/`
  const wsUrl = `ws://127.0.0.1:${port}/ws?token=${token}`

  const close = () =>
    new Promise((resolve) => {
      if (worker) {
        worker.close()
        worker = null
      }
      for (const ws of sockets) ws.close()
      sockets.clear()
      server.close(() => resolve())
    })

  return { url, wsUrl, port, token, close }
}
