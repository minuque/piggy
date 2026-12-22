import { access, mkdir, mkdtemp, readFile, realpath, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { ModelRuntime, SessionManager } from "@earendil-works/pi-coding-agent"
import {
  fauxAssistantMessage,
  fauxProvider,
  fauxToolCall,
} from "@earendil-works/pi-ai/providers/faux"
import type { Command, ServerEvent, ServerMessage, SessionTranscriptPage } from "@piggy/protocol"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { WebSocket } from "ws"

import Gateway from "../src/index.js"

type Reply = Extract<ServerMessage, { type: "response" }>

const SLEEP = `node -e "require('fs').writeFileSync('started','');setTimeout(()=>{},20000)"`
const closers: Array<() => Promise<void>> = []
let root: string
let cwd: string
let faux: ReturnType<typeof fauxProvider>

beforeEach(async () => {
  root = await realpath(await mkdtemp(join(tmpdir(), "piggy-external-")))
  cwd = join(root, "work")
  faux = fauxProvider({ api: "faux", provider: "faux", models: [{ id: "faux-1" }] })
  await mkdir(cwd)
  await mkdir(join(root, "agent"))
})

afterEach(async () => {
  for (const close of closers.splice(0).reverse()) await close()
  await rm(root, { recursive: true, force: true, maxRetries: 5 })
})

const answer = (text: string, stopReason = "stop") =>
  ({ ...fauxAssistantMessage(text), stopReason, provider: "faux", model: "faux-1" }) as never

function externalPi(...entries: never[]) {
  const pi = SessionManager.create(cwd, join(root, "sessions"), { id: "s-1" })
  pi.appendModelChange("faux", "faux-1")
  pi.appendMessage({ role: "user", content: "外部提问", timestamp: 1000 })
  for (const entry of entries) pi.appendMessage(entry)
  return { pi, path: pi.getSessionFile() as string }
}

async function boot() {
  const runtime = await ModelRuntime.create({ allowModelNetwork: false })
  runtime.registerNativeProvider(faux.provider)
  const gateway = new Gateway({
    sessionDir: join(root, "sessions"),
    piggyHome: join(root, "piggy"),
    agentDir: join(root, "agent"),
    cwd,
    port: 0,
    createRuntime: async () => runtime,
  })
  const port = await gateway.start()
  const headers = { authorization: gateway.authorizationHeader() }
  const socket = new WebSocket(`ws://127.0.0.1:${port}/api/v1/pi`, { headers })
  const events: ServerEvent[] = []
  const pending = new Map<string, (reply: Reply) => void>()
  let seq = 0

  await new Promise<void>((resolve) => {
    socket.once("open", () => socket.send(JSON.stringify({ type: "hello", version: 1 })))
    socket.on("message", (data) => {
      const message = JSON.parse(String(data)) as ServerMessage

      if (message.type === "hello") resolve()
      if (message.type === "event") events.push(message.event)
      if (message.type === "response") pending.get(message.id)?.(message)
    })
  })
  let stopped: Promise<void> | undefined
  const stop = () => {
    socket.close()
    return (stopped ??= gateway.stop())
  }
  closers.push(stop)

  return {
    events,
    stop,
    request: (command: Command) =>
      new Promise<Reply>((resolve) => {
        const id = `r-${(seq += 1)}`
        pending.set(id, resolve)
        socket.send(JSON.stringify({ type: "request", id, command }))
      }),
    page: async () => {
      const url = `http://127.0.0.1:${port}/api/v1/platform/transcript?sessionId=s-1`
      const page = (await (await fetch(url, { headers })).json()) as SessionTranscriptPage

      if (!("items" in page)) throw new Error("expected a full page")
      return page
    },
  }
}

const sleeping = () =>
  fauxAssistantMessage(fauxToolCall("bash", { command: SLEEP }), { stopReason: "toolUse" })
const toolStarted = () => vi.waitFor(() => access(join(cwd, "started")), 4000)
const attach = { command: "attach_session", sessionId: "s-1" } as const
const prompt = { command: "prompt", sessionId: "s-1", message: "继续" } as const
const released = (events: ServerEvent[]) =>
  events.filter((event) => event.type === "session_released")

describe("外部回合没结束：只看不写", () => {
  it("拒绝挂载且一个字节都不写；外部写完后可以直接挂载", async () => {
    const { pi, path } = externalPi()
    const before = await readFile(path)
    const client = await boot()

    expect((await client.page()).externalTurn).toBe(true)
    expect(await client.request(attach)).toMatchObject({
      ok: false,
      error: { code: "session_locked" },
    })
    expect(await readFile(path)).toEqual(before)

    await client.request({ command: "watch_session", sessionId: "s-1" })
    pi.appendMessage(answer("外部回答"))
    await vi.waitFor(() =>
      expect(client.events).toContainEqual({ type: "session_file_changed", sessionId: "s-1" }),
    )
    expect(await client.page()).toMatchObject({ externalTurn: false })
    expect(await client.request(attach)).toMatchObject({ ok: true })
  })

  it("接着写要带看到的文件版本；外部又写过就拒绝，没写过就从最新一步继续并留下记录", async () => {
    const { pi } = externalPi()
    const client = await boot()
    const stale = (await client.page()).version as string

    pi.appendMessage(answer("外部又走了一步", "toolUse"))
    expect(await client.request({ ...attach, takeover: stale })).toMatchObject({
      ok: false,
      error: { code: "session_changed_elsewhere" },
    })

    const { version } = await client.page()
    const reply = await client.request({ ...attach, takeover: version as string })
    expect(reply).toMatchObject({
      ok: true,
      result: { session: { notices: [{ event: { kind: "session_continued" } }] } },
    })
  })

  it("分叉一份不碰原文件，新会话直接可用", async () => {
    const { path } = externalPi()
    const before = await readFile(path)
    const client = await boot()

    const fork = await client.request({ command: "fork_session", sessionId: "s-1" })
    expect(fork).toMatchObject({ ok: true })
    expect(await readFile(path)).toEqual(before)
  })
})

describe("piggy 打开着会话时外部写入：立刻让出", () => {
  it("空闲时让出并通知客户端，外部回合结束前不能再挂载", async () => {
    const { pi } = externalPi(answer("第一答"))
    const client = await boot()

    expect(await client.request(attach)).toMatchObject({ ok: true })
    pi.appendMessage({ role: "user", content: "外部追问", timestamp: 3000 })
    await vi.waitFor(() => expect(released(client.events)).toHaveLength(1), 5000)
    expect(await client.request(attach)).toMatchObject({
      ok: false,
      error: { code: "session_locked" },
    })
  })

  it("运行中让出：停下自己的回合，不再写进外部的分支，排队消息退回", async () => {
    const { pi, path } = externalPi(answer("第一答"))
    const client = await boot()

    faux.setResponses([sleeping(), sleeping(), fauxAssistantMessage("不该出现")])
    await client.request(attach)
    const running = client.request(prompt)
    await toolStarted()
    await client.request({ command: "follow_up", sessionId: "s-1", message: "排队的话" })

    const mine = pi.appendMessage({ role: "user", content: "外部追问", timestamp: 3000 })
    await vi.waitFor(
      () =>
        expect(released(client.events)).toMatchObject([
          { interrupted: true, restored: { text: "排队的话" } },
        ]),
      4000,
    )
    await running
    await new Promise((resolve) => setTimeout(resolve, 500))

    const branch = SessionManager.open(path).getBranch()
    expect(branch.filter((entry) => entry.type === "message").at(-1)?.id).toBe(mine)
    expect(await readFile(path, "utf8")).not.toContain("不该出现")
  })
})

describe("自己中断的回合：重启后不用再接管", () => {
  it("网关在工具运行中消失，重开直接可用", async () => {
    const { path } = externalPi(answer("第一答"))
    const first = await boot()

    faux.setResponses([sleeping(), sleeping()])
    await first.request(attach)
    void first.request(prompt)
    await toolStarted()
    const crashed = await readFile(path)
    const turn = await readFile(join(root, "piggy/open-turns/s-1"))
    await first.stop()
    await writeFile(path, crashed)
    await writeFile(join(root, "piggy/open-turns/s-1"), turn)

    const second = await boot()
    expect((await second.page()).externalTurn).toBe(false)
    expect(await second.request(attach)).toMatchObject({ ok: true })
  })

  it("选了从这里继续但还没发消息，重启后仍可用", async () => {
    externalPi()
    const first = await boot()
    const { version } = await first.page()
    await first.request({ ...attach, takeover: version as string })
    await first.stop()

    expect(await (await boot()).request(attach)).toMatchObject({ ok: true })
  })
})
