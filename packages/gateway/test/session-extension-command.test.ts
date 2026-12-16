import { mkdir, mkdtemp, readdir, readFile, realpath, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { ModelRuntime } from "@earendil-works/pi-coding-agent"
import { fauxAssistantMessage, fauxProvider } from "@earendil-works/pi-ai/providers/faux"
import type { Command, ServerMessage } from "@piggy/protocol"
import { afterAll, beforeAll, expect, it } from "vitest"
import { WebSocket } from "ws"

import Gateway from "../src/index.js"

type Response = Extract<ServerMessage, { type: "response" }>

const faux = fauxProvider({ api: "faux", provider: "faux", models: [{ id: "faux-1" }] })
let root: string
let workspace: string
let gateway: Gateway
let socket: WebSocket
let seq = 0
const pending = new Map<string, (message: Response) => void>()

beforeAll(async () => {
  root = await realpath(await mkdtemp(join(tmpdir(), "piggy-ext-cmd-")))
  workspace = join(root, "workspace")
  const agentDir = join(root, "agent")
  const piggyHome = join(root, "piggy")
  await mkdir(workspace)
  await mkdir(agentDir)
  await mkdir(join(piggyHome, "extensions"), { recursive: true })
  await writeFile(
    join(piggyHome, "extensions", "set-name.ts"),
    `export default function (pi) {
  pi.registerCommand("set-name", {
    description: "Set the session name",
    handler: async (args, ctx) => {
      pi.setSessionName(args.trim())
      if (ctx.hasUI) ctx.ui.notify("已重命名会话 · " + args.trim(), "info")
    },
  })
}
`,
  )
  const runtime = await ModelRuntime.create({ allowModelNetwork: false })
  runtime.registerNativeProvider(faux.provider)
  gateway = new Gateway({
    sessionDir: join(root, "sessions"),
    piggyHome,
    agentDir,
    cwd: workspace,
    port: 0,
    createRuntime: async () => runtime,
  })
  const port = await gateway.start()
  socket = new WebSocket(`ws://127.0.0.1:${port}/api/v1/pi`, {
    headers: { authorization: gateway.authorizationHeader() },
  })
  socket.on("message", (data) => {
    const message = JSON.parse(String(data)) as ServerMessage

    if (message.type === "response") pending.get(message.id)?.(message)
  })
  await new Promise((resolve) => socket.once("open", resolve))
  await new Promise<void>((resolve) => {
    socket.once("message", () => resolve())
    socket.send(JSON.stringify({ type: "hello", version: 1 }))
  })
})

afterAll(async () => {
  socket.close()
  await gateway.stop()
  await rm(root, { recursive: true, force: true, maxRetries: 5 })
})

function request(command: Command): Promise<Response> {
  const id = `t-${(seq += 1)}`
  return new Promise((resolve) => {
    pending.set(id, resolve)
    socket.send(JSON.stringify({ type: "request", id, command }))
  })
}

async function sessionEntries(sessionId: string) {
  const sessionDir = join(root, "sessions")
  const names = (await readdir(sessionDir, { recursive: true })).filter((name) =>
    String(name).includes(sessionId),
  )
  const raw = await readFile(join(sessionDir, String(names[0])), "utf8")
  return raw
    .split("\n")
    .filter(Boolean)
    .map((line) => JSON.parse(line) as Record<string, unknown>)
}

it("扩展命令在空闲与运行中都可立即执行并更新会话名", async () => {
  const created = await request({
    command: "create_session",
    cwd: workspace,
    model: { provider: "faux", id: "faux-1" },
  })

  if (!created.ok || !("session" in created.result)) throw new Error("建会话失败")
  const sessionId = created.result.session.id

  const idle = await request({ command: "prompt", sessionId, message: "/set-name 空闲标题" })
  expect(idle.ok && "session" in idle.result ? idle.result.session.name : undefined).toBe(
    "空闲标题",
  )
  expect(idle.ok && "session" in idle.result ? idle.result.session.notices : undefined).toEqual([
    expect.objectContaining({
      role: "system",
      event: {
        kind: "extension_notice",
        level: "info",
        message: "已重命名会话 · 空闲标题",
      },
    }),
  ])
  const entries = await sessionEntries(sessionId)
  expect(entries).toEqual(
    expect.arrayContaining([
      expect.objectContaining({
        type: "custom",
        customType: "piggy.command",
        data: { command: "/set-name 空闲标题" },
      }),
    ]),
  )

  let called = () => {}
  const waiting = new Promise<void>((resolve) => (called = resolve))
  faux.setResponses([
    async (_context, options) => {
      called()
      await new Promise((resolve) => options?.signal?.addEventListener("abort", resolve))
      return fauxAssistantMessage("迟到")
    },
  ])

  const prompt = request({ command: "prompt", sessionId, message: "开始长回合" })
  await waiting

  const queued = await request({
    command: "follow_up",
    sessionId,
    message: "/set-name 流式标题",
  })
  expect(queued.ok && "session" in queued.result ? queued.result.session.name : undefined).toBe(
    "流式标题",
  )
  expect(queued.ok && "session" in queued.result ? queued.result.session.queue : undefined).toEqual(
    [],
  )
  const streamed = await sessionEntries(sessionId)
  expect(streamed).toEqual(
    expect.arrayContaining([
      expect.objectContaining({
        type: "custom",
        customType: "piggy.command",
        data: { command: "/set-name 流式标题" },
      }),
    ]),
  )

  const steered = await request({
    command: "steer",
    sessionId,
    message: "/set-name 引导标题",
  })
  expect(steered.ok && "session" in steered.result ? steered.result.session.name : undefined).toBe(
    "引导标题",
  )
  expect(await sessionEntries(sessionId)).toEqual(
    expect.arrayContaining([
      expect.objectContaining({
        type: "custom",
        customType: "piggy.command",
        data: { command: "/set-name 引导标题" },
      }),
    ]),
  )

  await request({ command: "abort", sessionId })
  await prompt
})
