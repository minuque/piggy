import { createHmac, randomBytes, timingSafeEqual } from "node:crypto"
import { rm } from "node:fs/promises"
import { connect, createServer, type Server, type Socket } from "node:net"
import { join } from "node:path"
import { setTimeout as delay } from "node:timers/promises"

const MAX_LINE_BYTES = 64 * 1024
const SOCKET_TIMEOUT_MS = 30_000
const RETRY_MS = 100

export interface GatewayIdentity {
  buildId: string
  pid: number
  port: number
  launchToken: string
  nodeVersion: string
  piVersion: string
  piRoot: string
  piSource: string
  nodePath: string
  entry: string
}

export interface ControlReplies {
  identify: GatewayIdentity & { working: boolean }
  stop: { stopping: true }
}

type ControlRequest = { type: keyof ControlReplies; nonce: string }

export interface ControlHandlers {
  identify(): ControlReplies["identify"]
  stop(): void
}

function hmac(secret: Buffer, text: string): Buffer {
  return createHmac("sha256", secret).update(text).digest()
}

function prove(secret: Buffer, nonce: string, payload: string): Buffer {
  return hmac(secret, `piggy-control-reply\n${nonce}\n${payload}`)
}

export function controlAddress(home: string, secret: Buffer): string {
  if (process.platform !== "win32") return join(home, "gateway.sock")
  const id = hmac(secret, "piggy-control-address").toString("hex").slice(0, 32)
  return `\\\\.\\pipe\\piggy-gateway-${id}`
}

function errorCode(error: unknown): string | undefined {
  return (error as NodeJS.ErrnoException).code
}

function dial(address: string): Promise<Socket> {
  return new Promise((resolve, reject) => {
    const socket = connect(address)
    socket.once("connect", () => resolve(socket))
    socket.once("error", reject)
  })
}

async function removeStaleSocket(address: string): Promise<void> {
  if (process.platform === "win32") return

  try {
    const socket = await dial(address)
    socket.destroy()
  } catch (error) {
    if (errorCode(error) === "ECONNREFUSED") await rm(address, { force: true })
  }
}

function readLine(socket: Socket): Promise<string> {
  return new Promise((resolve, reject) => {
    let text = ""

    socket.setEncoding("utf8")
    socket.setTimeout(SOCKET_TIMEOUT_MS, () => socket.destroy(new Error("控制通道超时")))
    socket.on("data", (chunk: string) => {
      text += chunk
      const end = text.indexOf("\n")

      if (end >= 0) resolve(text.slice(0, end))
      else if (text.length > MAX_LINE_BYTES) socket.destroy(new Error("控制通道消息过长"))
    })
    socket.once("error", reject)
    socket.once("close", () => reject(new Error("控制通道已关闭")))
  })
}

function parseRequest(line: string): ControlRequest | undefined {
  const value = JSON.parse(line) as Partial<ControlRequest>
  const known = value.type === "identify" || value.type === "stop"
  return known && typeof value.nonce === "string" ? (value as ControlRequest) : undefined
}

export class ControlChannel {
  private serve!: (handlers: ControlHandlers) => void
  private readonly handlers = new Promise<ControlHandlers>((resolve) => {
    this.serve = resolve
  })
  private stopping = false

  private constructor(
    private readonly server: Server,
    private readonly secret: Buffer,
  ) {
    server.on("connection", (socket) => {
      void this.answer(socket).catch(() => socket.destroy())
    })
  }

  static async acquire(
    address: string,
    secret: Buffer,
    waitMs: number,
  ): Promise<ControlChannel | undefined> {
    const deadline = Date.now() + waitMs

    for (;;) {
      const server = createServer()
      const channel = new ControlChannel(server, secret)

      try {
        await new Promise<void>((resolve, reject) => {
          server.once("error", reject)
          server.listen(address, () => {
            server.off("error", reject)
            resolve()
          })
        })
        return channel
      } catch (error) {
        if (errorCode(error) !== "EADDRINUSE") throw error
      }

      if (Date.now() >= deadline) return undefined
      await removeStaleSocket(address)
      await delay(RETRY_MS)
    }
  }

  open(handlers: ControlHandlers): void {
    this.serve(handlers)
  }

  beginStop(): void {
    this.stopping = true
  }

  close(): Promise<void> {
    return new Promise((resolve) => this.server.close(() => resolve()))
  }

  private async answer(socket: Socket): Promise<void> {
    socket.on("error", () => socket.destroy())
    const request = parseRequest(await readLine(socket))
    const handlers = await this.handlers

    if (!request || this.stopping) {
      socket.destroy()
      return
    }

    const reply = request.type === "identify" ? handlers.identify() : { stopping: true }
    const payload = JSON.stringify(reply)
    const proof = prove(this.secret, request.nonce, payload).toString("base64url")

    socket.end(`${JSON.stringify({ payload, proof })}\n`)
    if (request.type === "stop") handlers.stop()
  }
}

export async function requestControl<Type extends keyof ControlReplies>(
  address: string,
  secret: Buffer,
  type: Type,
): Promise<ControlReplies[Type]> {
  const socket = await dial(address)

  try {
    const nonce = randomBytes(32).toString("base64url")
    const line = readLine(socket)
    socket.write(`${JSON.stringify({ type, nonce })}\n`)
    const { payload, proof } = JSON.parse(await line) as { payload: string; proof: string }
    const expected = prove(secret, nonce, payload)
    const actual = Buffer.from(proof, "base64url")

    if (actual.byteLength !== expected.byteLength || !timingSafeEqual(actual, expected))
      throw new Error("控制通道另一端不是本机网关")
    return JSON.parse(payload) as ControlReplies[Type]
  } finally {
    socket.destroy()
  }
}
