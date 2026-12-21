import { mkdir, mkdtemp, realpath, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { ModelRuntime } from "@earendil-works/pi-coding-agent"
import { fauxProvider } from "@earendil-works/pi-ai/providers/faux"
import type { Command, ServerMessage, TranscriptProgress } from "@piggy/protocol"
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
const progress: TranscriptProgress[] = []
const histories: Array<Extract<ServerMessage, { type: "event" }>["event"]> = []

beforeAll(async () => {
  root = await realpath(await mkdtemp(join(tmpdir(), "piggy-shell-")))
  workspace = join(root, "workspace")
  await mkdir(workspace)
  await mkdir(join(root, "agent"))
  const runtime = await ModelRuntime.create({ allowModelNetwork: false })
  runtime.registerNativeProvider(faux.provider)
  gateway = new Gateway({
    sessionDir: join(root, "sessions"),
    piggyHome: join(root, "piggy"),
    agentDir: join(root, "agent"),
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

    if (message.type === "event" && message.event.type === "session_progress")
      progress.push(message.event.progress)

    if (message.type === "event" && message.event.type === "session_history")
      histories.push(message.event)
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

it("运行 shell 命令时推送运行中条目，结束后换成会话里的执行记录", async () => {
  const created = await request({
    command: "create_session",
    cwd: workspace,
    model: { provider: "faux", id: "faux-1" },
  })

  if (!created.ok || !("session" in created.result)) throw new Error("建会话失败")
  const sessionId = created.result.session.id

  const ran = await request({ command: "shell", sessionId, line: "echo piggy-shell" })
  expect(ran.ok && "session" in ran.result ? ran.result.session.phase : undefined).toBe("idle")

  const started = progress.find((p) => p.type === "item_started" && p.item.role === "shell")
  const finished = progress.find((p) => p.type === "item_finished" && p.item.role === "shell")
  expect(started?.type === "item_started" ? started.item : undefined).toMatchObject({
    role: "shell",
    command: "echo piggy-shell",
    status: "running",
  })
  expect(finished?.type === "item_finished" ? finished.item : undefined).toMatchObject({
    role: "shell",
    status: "complete",
    exitCode: 0,
    output: expect.stringContaining("piggy-shell"),
  })
  expect(finished?.type === "item_finished" ? finished.replaces : undefined).toBe(
    started?.type === "item_started" ? started.item.id : "",
  )

  const quiet = await request({
    command: "shell",
    sessionId,
    line: "echo quiet",
    excludeFromContext: true,
  })
  expect(quiet.ok).toBe(true)

  await request({ command: "sync_history", sessionId })
  const last = histories.at(-1)
  const items = last?.type === "session_history" && "items" in last.page ? last.page.items : []
  expect(items.filter((item) => item.role === "shell")).toEqual([
    expect.objectContaining({ command: "echo piggy-shell", exitCode: 0 }),
    expect.objectContaining({ command: "echo quiet", excludeFromContext: true }),
  ])
})
