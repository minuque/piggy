import { mkdir, mkdtemp, realpath, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { ModelRuntime } from "@earendil-works/pi-coding-agent"
import {
  fauxAssistantMessage,
  fauxProvider,
  fauxText,
  fauxToolCall,
} from "@earendil-works/pi-ai/providers/faux"
import { HOST_CALL_CHANNEL, type Command, type ServerMessage } from "@piggy/protocol"
import { afterAll, beforeAll, describe, expect, it } from "vitest"
import { WebSocket } from "ws"

import Gateway from "../src/index.js"

type Response = Extract<ServerMessage, { type: "response" }>

const faux = fauxProvider({ api: "faux", provider: "faux", models: [{ id: "faux-1" }] })
let root: string
let workspace: string
let sessionDir: string
let piggyHome: string
let gateway: Gateway
let port: number

const HOST_PROBE_EXTENSION = `
const CHANNEL = ${JSON.stringify(HOST_CALL_CHANNEL)}

function invoke(pi, call) {
  return new Promise((resolve) => {
    pi.events.emit(CHANNEL, { call, timeoutMs: 5000, respond: resolve })
  })
}

export default function (pi) {
  pi.registerTool({
    name: "host_probe_open",
    label: "host_probe_open",
    description: "open host terminal",
    parameters: {
      type: "object",
      properties: { command: { type: "string" }, title: { type: "string" } },
    },
    async execute(_id, params, _signal, _update, ctx) {
      const out = await invoke(pi, {
        op: "terminal.open",
        sessionId: ctx.sessionManager.getSessionId(),
        command: params.command,
        title: params.title,
      })
      return { content: [{ type: "text", text: JSON.stringify(out) }], details: {} }
    },
  })
  pi.registerTool({
    name: "host_probe_read",
    label: "host_probe_read",
    description: "read host terminal",
    parameters: {
      type: "object",
      properties: { terminalId: { type: "string" } },
      required: ["terminalId"],
    },
    async execute(_id, params, _signal, _update, ctx) {
      const out = await invoke(pi, {
        op: "terminal.read",
        sessionId: ctx.sessionManager.getSessionId(),
        terminalId: params.terminalId,
      })
      return { content: [{ type: "text", text: JSON.stringify(out) }], details: {} }
    },
  })
}
`

beforeAll(async () => {
  root = await realpath(await mkdtemp(join(tmpdir(), "piggy-host-rpc-")))
  workspace = join(root, "workspace")
  sessionDir = join(root, "sessions")
  piggyHome = join(root, "piggy")
  await mkdir(workspace)
  await mkdir(sessionDir)
  await mkdir(join(piggyHome, "extensions"), { recursive: true })
  await writeFile(join(piggyHome, "extensions", "host-probe.ts"), HOST_PROBE_EXTENSION)
  const runtime = await ModelRuntime.create({ allowModelNetwork: false })
  runtime.registerNativeProvider(faux.provider)
  gateway = new Gateway({
    sessionDir,
    piggyHome,
    cwd: workspace,
    port: 0,
    createRuntime: async () => runtime,
  })
  port = await gateway.start()
})

afterAll(async () => {
  await gateway.stop()
  await rm(root, { recursive: true, force: true, maxRetries: 5 })
})

describe("bidirectional host RPC", () => {
  it("扩展经契约通道调用终端能力时通过回环 WS 反向调用宿主并收回结果", async () => {
    const socket = new WebSocket(`ws://127.0.0.1:${port}/api/v1/pi`, {
      headers: { authorization: gateway.authorizationHeader() },
    })
    const pending = new Map<string, (message: Response) => void>()
    const receivedHostOps: string[] = []
    let seq = 0

    socket.on("message", (data) => {
      const message = JSON.parse(String(data)) as ServerMessage

      if (message.type === "response") {
        pending.get(message.id)?.(message)
        return
      }

      if (message.type === "host_request") {
        receivedHostOps.push(message.call.op)
        const summary = {
          id: "term-host-1",
          sessionId: message.call.sessionId,
          title: "dev",
          cwd: workspace,
          status: "running" as const,
          command: "echo hello",
          byAgent: true,
          ports: [5173],
        }

        if (message.call.op === "terminal.open") {
          socket.send(
            JSON.stringify({
              type: "host_response",
              id: message.id,
              ok: true,
              result: {
                op: "terminal.open",
                terminal: summary,
                output: "",
                skipped: 0,
                waited: "quiet",
              },
            }),
          )
        } else if (message.call.op === "terminal.read") {
          socket.send(
            JSON.stringify({
              type: "host_response",
              id: message.id,
              ok: true,
              result: {
                op: "terminal.read",
                terminal: summary,
                output: "hello from host pty",
                skipped: 0,
                waited: "none",
              },
            }),
          )
        }
      }
    })

    await new Promise((resolve) => socket.once("open", resolve))
    await new Promise<void>((resolve) => {
      socket.once("message", () => resolve())
      socket.send(JSON.stringify({ type: "hello", version: 1, capabilities: ["terminal"] }))
    })

    const request = (command: Command) =>
      new Promise<Response>((resolve) => {
        const id = `r-${(seq += 1)}`
        pending.set(id, resolve)
        socket.send(JSON.stringify({ type: "request", id, command }))
      })

    const created = await request({
      command: "create_session",
      cwd: workspace,
      model: { provider: "faux", id: "faux-1" },
    })

    if (!created.ok || !("session" in created.result)) throw new Error("create_session failed")
    const sessionId = created.result.session.id

    const seenToolResults: string[] = []
    faux.setResponses([
      () =>
        fauxAssistantMessage(
          fauxToolCall("host_probe_open", { command: "echo hello", title: "dev" }),
          { stopReason: "toolUse" },
        ),
      (context) => {
        const last = context.messages.at(-1)
        seenToolResults.push(JSON.stringify(last))
        return fauxAssistantMessage(
          fauxToolCall("host_probe_read", { terminalId: "term-host-1" }),
          { stopReason: "toolUse" },
        )
      },
      (context) => {
        const last = context.messages.at(-1)
        seenToolResults.push(JSON.stringify(last))
        return fauxAssistantMessage(fauxText("终端已验证"))
      },
    ])

    const reply = await request({ command: "prompt", sessionId, message: "打开终端并读输出" })
    expect(reply.ok).toBe(true)
    expect(receivedHostOps).toEqual(["terminal.open", "terminal.read"])
    expect(seenToolResults[0]).toContain("term-host-1")
    expect(seenToolResults[0]).toContain("5173")
    expect(seenToolResults[1]).toContain("hello from host pty")

    socket.close()
  })
})
