import { mkdir, mkdtemp, realpath, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { ModelRuntime } from "@earendil-works/pi-coding-agent"
import { fauxAssistantMessage, fauxProvider } from "@earendil-works/pi-ai/providers/faux"
import type { Command, ServerEvent, ServerMessage, SessionSnapshot } from "@piggy/protocol"
import { afterAll, beforeAll, expect, it } from "vitest"
import { WebSocket } from "ws"

import Gateway from "../src/index.js"

type Response = Extract<ServerMessage, { type: "response" }>

const faux = fauxProvider({ api: "faux", provider: "faux", models: [{ id: "faux-1" }] })
let root: string
let workspace: string
let piPath: string
let piggyPath: string
let gateway: Gateway
let base: string
let socket: WebSocket
let seq = 0
const pending = new Map<string, (message: Response) => void>()
const events: ServerEvent[] = []
const waiters = new Set<() => void>()

beforeAll(async () => {
  root = await realpath(await mkdtemp(join(tmpdir(), "piggy-ext-reload-")))
  workspace = join(root, "workspace")
  const agentDir = join(root, "agent")
  const piggyHome = join(root, "piggy")
  await mkdir(workspace)
  await mkdir(join(agentDir, "extensions"), { recursive: true })
  await mkdir(join(piggyHome, "extensions"), { recursive: true })
  piPath = join(agentDir, "extensions", "late.ts")
  piggyPath = join(piggyHome, "extensions", "probe.ts")
  await writeFile(
    piPath,
    `export default function (pi) { pi.registerCommand("late", { description: "late command", handler: async () => {} }) }\n`,
  )
  await writeFile(
    piggyPath,
    `export default function (pi) {
  pi.registerCommand("probe", { description: "probe command", handler: async () => {} })
  pi.on("session_start", (_event, ctx) => ctx.ui.setStatus("probe", "\\u001b[32mready\\u001b[0m"))
  pi.on("agent_start", () => { throw new Error("boom") })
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
  base = `http://127.0.0.1:${port}`
  socket = new WebSocket(`ws://127.0.0.1:${port}/api/v1/pi`, {
    headers: { authorization: gateway.authorizationHeader() },
  })
  socket.on("message", (data) => {
    const message = JSON.parse(String(data)) as ServerMessage

    if (message.type === "response") pending.get(message.id)?.(message)

    if (message.type === "event") {
      events.push(message.event)

      for (const wake of waiters) wake()
    }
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

function http(method: string, path: string, body?: unknown) {
  return fetch(`${base}${path}`, {
    method,
    headers: { authorization: gateway.authorizationHeader(), "content-type": "application/json" },
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  }).then((res) => res.json())
}

function waitForEvent<T extends ServerEvent>(
  match: (event: ServerEvent) => event is T,
): Promise<T> {
  return new Promise((resolve) => {
    const check = () => {
      const hit = events.find(match)

      if (!hit) return
      waiters.delete(check)
      resolve(hit)
    }
    waiters.add(check)
    check()
  })
}

function sessionResult(reply: Response): SessionSnapshot {
  if (!reply.ok || !("session" in reply.result)) throw new Error("请求失败")
  return reply.result.session
}

async function composerExtensions(sessionId: string): Promise<string[]> {
  const query = new URLSearchParams({ cwd: workspace, sessionId })
  const reply = await http("GET", `/api/v1/platform/skills?${query.toString()}`)
  return (reply.extensions as { name: string }[]).map((item) => item.name)
}

it("开关扩展后会话标记过期，reload 后新扩展生效、命令进补全、标记清除", async () => {
  const created = sessionResult(
    await request({
      command: "create_session",
      cwd: workspace,
      model: { provider: "faux", id: "faux-1" },
    }),
  )
  const sessionId = created.id

  expect(created.extensionsOutdated).toBeUndefined()
  expect(created.extensionUi?.statuses).toEqual({ probe: "ready" })
  expect(await composerExtensions(sessionId)).toContain("probe")
  expect(await composerExtensions(sessionId)).not.toContain("late")

  events.length = 0
  expect(
    await http("PATCH", "/api/v1/platform/extensions/enabled", { path: piPath, enabled: true }),
  ).toEqual({
    ok: true,
  })
  const outdated = await waitForEvent(
    (event): event is Extract<ServerEvent, { type: "session_snapshot" }> =>
      event.type === "session_snapshot" && event.snapshot.extensionsOutdated === true,
  )
  expect(outdated.snapshot.id).toBe(sessionId)

  const reloaded = sessionResult(await request({ command: "reload", sessionId }))
  expect(reloaded.extensionsOutdated).toBeUndefined()
  expect(reloaded.extensionUi?.statuses).toEqual({ probe: "ready" })
  expect(await composerExtensions(sessionId)).toEqual(expect.arrayContaining(["probe", "late"]))

  const listed = await http("GET", "/api/v1/platform/extensions?scope=global")
  expect(listed.pi.find((item: { path: string }) => item.path === piPath)).toMatchObject({
    origin: "pi",
    enabled: true,
    loaded: true,
    commands: ["late"],
  })
  const core = listed.piggy.find((item: { name: string }) => item.name === "file-mentions")
  expect(core).toMatchObject({ origin: "builtin", core: true, enabled: true, loaded: true })
  expect(
    await http("PATCH", "/api/v1/platform/extensions/enabled", { path: core.path, enabled: false }),
  ).not.toEqual({ ok: true })

  faux.setResponses([fauxAssistantMessage("好")])
  events.length = 0
  await request({ command: "prompt", sessionId, message: "你好" })
  const failure = await waitForEvent(
    (event): event is Extract<ServerEvent, { type: "extension_error" }> =>
      event.type === "extension_error",
  )
  expect(failure).toMatchObject({ sessionId, event: "agent_start", error: "boom" })
  expect(failure.extension).toContain("probe.ts")
})
