import { mkdir, mkdtemp, realpath, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { ModelRuntime, SessionManager, type SessionEntry } from "@earendil-works/pi-coding-agent"
import {
  fauxAssistantMessage,
  fauxProvider,
  fauxText,
  fauxToolCall,
  type FauxResponseStep,
} from "@earendil-works/pi-ai/providers/faux"
import {
  GATEWAY_CALL_CHANNEL,
  type Command,
  type GatewayCallOutcome,
  type ServerEvent,
  type ServerMessage,
  type SubagentCall,
  type SubagentInfo,
} from "@piggy/protocol"
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest"
import { WebSocket } from "ws"

import type { PiHostService } from "../src/app/service.js"
import Gateway from "../src/index.js"
import { disableSuggestion } from "./faux-gateway.js"

type Response = Extract<ServerMessage, { type: "response" }>

type Context = Parameters<Extract<FauxResponseStep, (...args: never[]) => unknown>>[0]

type Reply = (
  context: Context,
  signal: AbortSignal | undefined,
) => ReturnType<typeof fauxAssistantMessage> | Promise<ReturnType<typeof fauxAssistantMessage>>

const faux = fauxProvider({
  api: "faux",
  provider: "faux",
  models: [{ id: "faux-1" }, { id: "faux-2" }],
})
const modelRef = { provider: "faux", id: "faux-1" }
const replies: { match: string; reply: Reply; persistent?: boolean }[] = []
const unexpected: string[] = []
const events: ServerEvent[] = []
const pending = new Map<string, (message: Response) => void>()
let root: string
let workspace: string
let gateway: Gateway
let service: PiHostService
let socket: WebSocket
let seq = 0

function lastInput(context: Context): string {
  const message = context.messages.at(-1)!
  return typeof message.content === "string"
    ? message.content
    : message.content.map((part) => (part.type === "text" ? part.text : "")).join("")
}

const route: FauxResponseStep = async (context, options) => {
  const input = lastInput(context)

  if (input.includes("Create a concise session title")) return fauxAssistantMessage("自动标题")
  const at = replies.findIndex((item) => input.includes(item.match))

  if (at < 0) {
    unexpected.push(input)
    return fauxAssistantMessage("（没有脚本）")
  }
  const [found] = replies.splice(at, 1)
  return found!.reply(context, options?.signal)
}

const on = (match: string, reply: Reply | string) =>
  replies.push({
    match,
    reply: typeof reply === "string" ? () => fauxAssistantMessage(reply) : reply,
  })

function gate() {
  let open = () => {}
  const opened = new Promise<void>((resolve) => (open = resolve))
  let started = () => {}
  const running = new Promise<void>((resolve) => (started = resolve))
  const reply =
    (text: string): Reply =>
    async (_context, signal) => {
      started()
      await Promise.race([
        opened,
        new Promise((resolve) => signal?.addEventListener("abort", resolve, { once: true })),
      ])
      return fauxAssistantMessage(text)
    }

  return { open, running, reply }
}

beforeAll(async () => {
  root = await realpath(await mkdtemp(join(tmpdir(), "piggy-subagent-")))
  workspace = join(root, "workspace")
  await mkdir(join(workspace, "sub"), { recursive: true })
  await mkdir(join(root, "outside"))
  await writeFile(join(workspace, "notes.md"), "笔记\n")
  const runtime = await ModelRuntime.create({ allowModelNetwork: false })

  runtime.registerNativeProvider(faux.provider)
  gateway = new Gateway({
    experimentalExtensions: true,
    sessionDir: join(root, "sessions"),
    piggyHome: join(root, "home"),
    cwd: workspace,
    port: 0,
    createRuntime: async () => runtime,
  })
  service = (gateway as unknown as { hostService: PiHostService }).hostService
  await disableSuggestion(service)
  const port = await gateway.start()

  socket = new WebSocket(`ws://127.0.0.1:${port}/api/v1/pi`, {
    headers: { authorization: gateway.authorizationHeader() },
  })
  socket.on("message", (data) => {
    const message = JSON.parse(String(data)) as ServerMessage

    if (message.type === "response") pending.get(message.id)?.(message)
    else if (message.type === "event") events.push(message.event)
  })
  await new Promise((resolve) => socket.once("open", resolve))
  await new Promise<void>((resolve) => {
    socket.once("message", () => resolve())
    socket.send(JSON.stringify({ type: "hello", version: 1 }))
  })
  faux.setResponses(Array.from({ length: 200 }, () => route))
})

afterEach(() => {
  expect(unexpected.splice(0)).toEqual([])
  expect(replies.splice(0).map((item) => item.match)).toEqual([])
  events.length = 0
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

async function mainSession(): Promise<string> {
  const reply = await request({ command: "create_session", cwd: workspace, model: modelRef })

  if (!reply.ok || !("session" in reply.result)) throw new Error("建会话失败")
  return reply.result.session.id
}

function call<Op extends SubagentCall["op"]>(
  request: Extract<SubagentCall, { op: Op }>,
  signal?: AbortSignal,
) {
  return new Promise<GatewayCallOutcome<Op>>((resolve) =>
    service.eventBus.emit(GATEWAY_CALL_CHANNEL, {
      call: request,
      timeoutMs: null,
      ...(signal ? { signal } : {}),
      respond: resolve,
    }),
  )
}

async function done<Op extends SubagentCall["op"]>(request: Extract<SubagentCall, { op: Op }>) {
  const outcome = await call<Op>(request)

  if (!outcome.ok) throw new Error(outcome.error.message)
  return outcome.result
}

async function reconnectedInfo(name: string): Promise<(SubagentInfo | undefined)[]> {
  const second = new WebSocket(socket.url, {
    headers: { authorization: gateway.authorizationHeader() },
  })

  await new Promise((resolve) => second.once("open", resolve))
  const hello = await new Promise<ServerMessage>((resolve) => {
    second.once("message", (data) => resolve(JSON.parse(String(data)) as ServerMessage))
    second.send(JSON.stringify({ type: "hello", version: 1 }))
  })

  second.close()
  if (hello.type !== "hello") throw new Error("没有收到快照")
  return hello.snapshot.sessions
    .map((item) => item.subagentInfo)
    .filter((info) => info?.name === name)
}

const spawn = (sessionId: string, name: string, task: string, more: object = {}) =>
  done<"subagent.spawn">({ op: "subagent.spawn", sessionId, name, task, ...more })

const list = async (sessionId: string, archived = false) =>
  (await done<"subagent.list">({ op: "subagent.list", sessionId, archived })).subagents

const branch = (sessionId: string) => service.sessionBranch(sessionId)

const notes = (entries: SessionEntry[]) =>
  entries.flatMap((entry) =>
    entry.type === "custom_message" && entry.customType === "piggy.subagent"
      ? [String(entry.content)]
      : [],
  )

const idle = (sessionId: string) =>
  vi.waitFor(() => expect(service.liveSession(sessionId)?.getPhase() ?? "idle").toBe("idle"))

const reported = (sessionId: string, count: number) =>
  vi.waitFor(async () => {
    expect(notes(await branch(sessionId))).toHaveLength(count)
    expect(service.liveSession(sessionId)?.getPhase()).toBe("idle")
    expect(service.liveSession(sessionId)?.hasQueuedMessages()).toBe(false)
  })

describe("派发子代理", () => {
  it("工具派发：立即返回，子代理完成后自动唤醒父会话，不带父会话历史", async () => {
    const main = await mainSession()
    let seen: Context | undefined

    on("派个人", () =>
      fauxAssistantMessage(
        [
          fauxText("先派人"),
          fauxToolCall("subagent_spawn", { name: "scout", task: "查一下 notes" }),
        ],
        { stopReason: "toolUse" },
      ),
    )
    on("Started scout on faux/faux-1", "已派出，先结束")
    on("查一下 notes", (context) => {
      seen = context
      return fauxAssistantMessage("notes 里有一行笔记")
    })
    on('<sender kind="subagent" name="scout" state="idle">', "收到报告")
    expect((await request({ command: "prompt", sessionId: main, message: "派个人" })).ok).toBe(true)
    await reported(main, 1)

    expect(seen!.messages.filter((item) => item.role === "user")).toHaveLength(1)
    expect(notes(await branch(main))[0]).toContain("notes 里有一行笔记")
    const [scout] = await list(main)
    expect(scout).toMatchObject({
      name: "scout",
      state: "idle",
      model: "faux/faux-1",
      archived: false,
    })
    const listed = (await service.sessionMetadata()).find((item) => item.id === scout!.sessionId)
    expect(listed).toMatchObject({ subagent: true, parentSessionId: main, sessionName: "scout" })
    expect(events.some((event) => event.type === "subagent_updated")).toBe(true)
  })

  it("fork 带上父会话已有对话，不留下没结果的工具调用，会话文件是标准 JSONL", async () => {
    const main = await mainSession()

    on("暗号是海豚", "记住了")
    await request({ command: "prompt", sessionId: main, message: "暗号是海豚" })
    let seen: Context | undefined

    on("开个分身", () =>
      fauxAssistantMessage(
        [fauxToolCall("subagent_spawn", { name: "twin", task: "说出暗号", context: "fork" })],
        { stopReason: "toolUse" },
      ),
    )
    on("Started twin", "派了")
    on("说出暗号", (context) => {
      seen = context
      return fauxAssistantMessage("海豚")
    })
    on('name="twin" state="idle"', "知道了")
    await request({ command: "prompt", sessionId: main, message: "开个分身" })
    await reported(main, 1)

    expect(JSON.stringify(seen!.messages)).toContain("暗号是海豚")
    expect(
      seen!.messages.flatMap((item) =>
        item.role === "assistant" ? item.content.filter((part) => part.type === "toolCall") : [],
      ),
    ).toEqual([])
    const [twin] = await list(main)
    const file = service.liveSession(twin!.sessionId)!
    expect(file.subagent).toMatchObject({ context: "fork", parentSessionId: main })
    const path = (service as unknown as { sessionPaths: Map<string, string> }).sessionPaths.get(
      twin!.sessionId,
    )!
    expect(SessionManager.open(path).getHeader()).toMatchObject({ type: "session" })
  })

  it("wait 直接返回结果，不再另发报告；同名未归档时拒绝", async () => {
    const main = await mainSession()

    on("等我", "等到了")
    expect(await spawn(main, "waiter", "等我", { wait: true })).toMatchObject({
      name: "waiter",
      state: "idle",
      text: "等到了",
    })
    expect(notes(await branch(main))).toEqual([])
    await expect(spawn(main, "waiter", "再来")).rejects.toThrow(/already exists/)
  })

  it("once + schema 返回结构化结果并自动归档，归档后可重名；没调用 reply 算失败且不归档", async () => {
    const main = await mainSession()
    const schema = {
      type: "object",
      properties: { count: { type: "number" } },
      required: ["count"],
    }

    on("数一数", () =>
      fauxAssistantMessage([fauxToolCall("reply", { count: "三" })], { stopReason: "toolUse" }),
    )
    on("count", () =>
      fauxAssistantMessage([fauxToolCall("reply", { count: 3 })], { stopReason: "toolUse" }),
    )
    const answer = await spawn(main, "counter", "数一数", { once: true, schema, tools: [] })

    expect(answer).toMatchObject({ state: "idle", result: { count: 3 } })
    expect([...answer.tools].sort()).toEqual([
      "reply",
      "subagent_answer",
      "subagent_list",
      "subagent_send",
    ])
    expect(await list(main)).toEqual([])
    expect(await list(main, true)).toMatchObject([{ name: "counter", archived: true }])

    on("再数", "三个")
    expect(await spawn(main, "counter", "再数", { once: true, schema })).toMatchObject({
      state: "failed",
      error: expect.stringContaining("reply"),
    })
    expect(await list(main)).toMatchObject([{ name: "counter", state: "failed" }])
    expect(await reconnectedInfo(answer.name)).toContainEqual(
      expect.objectContaining({ outcome: "failed", error: expect.stringContaining("reply") }),
    )
    await expect(spawn(main, "bad", "x", { schema })).rejects.toThrow(/wait or once/)
  })

  it("tools 白名单之外的工具调用不到，套娃工具点名也不给，拼错的工具名报错且不留会话", async () => {
    const main = await mainSession()

    on("越权试试", () =>
      fauxAssistantMessage([fauxToolCall("write", { path: "x.txt", content: "x" })], {
        stopReason: "toolUse",
      }),
    )
    on("write", "写不了")
    const answer = await spawn(main, "reader", "越权试试", {
      wait: true,
      tools: ["read", "ls", "subagent_spawn", "subagent_stop"],
    })

    expect([...answer.tools].sort()).toEqual([
      "ls",
      "read",
      "subagent_answer",
      "subagent_list",
      "subagent_send",
    ])
    const results = (await branch(answer.sessionId)).flatMap((entry) =>
      entry.type === "message" && entry.message.role === "toolResult" ? [entry.message] : [],
    )
    expect(results).toMatchObject([{ toolName: "write", isError: true }])

    await expect(spawn(main, "typo", "x", { tools: ["raed"] })).rejects.toThrow(/raed/)
    expect((await list(main, true)).map((item) => item.name)).toEqual(["reader"])
  })

  it("一轮里并发扇出多个 once，各拿各的结果并全部归档", async () => {
    const main = await mainSession()
    const names = ["一", "二", "三", "四", "五", "六", "七"]

    for (const name of names) on(`扫描${name}`, `${name}号结果`)
    const answers = await Promise.all(
      names.map((name) => spawn(main, name, `扫描${name}`, { once: true, tools: ["read"] })),
    )

    expect(answers.map((item) => item.text)).toEqual(names.map((name) => `${name}号结果`))
    expect(await list(main)).toEqual([])
    expect(await list(main, true)).toHaveLength(names.length)
    expect(notes(await branch(main))).toEqual([])
  })

  it("会话释放后重开，工具白名单与结论仍在", async () => {
    const main = await mainSession()

    on("只读", "读完了")
    const { sessionId, tools } = await spawn(main, "ro", "只读", { wait: true, tools: ["read"] })
    await (
      gateway as unknown as { protocol: { evictSession(id: string): Promise<void> } }
    ).protocol.evictSession(sessionId)
    expect(service.liveSession(sessionId)).toBeUndefined()
    expect(
      await done<"subagent.answer">({ op: "subagent.answer", sessionId: main, name: "ro" }),
    ).toMatchObject({ state: "idle", text: "读完了" })

    on("再读", "又读完了")
    await done<"subagent.send">({
      op: "subagent.send",
      sessionId: main,
      to: "ro",
      message: "再读",
      wait: true,
    })
    expect([...service.liveSession(sessionId)!.toolNames("active")].sort()).toEqual(
      [...tools].sort(),
    )
  })

  it("默认工具集也没有 spawn 和 stop，子代理直接调用会被拒绝", async () => {
    const main = await mainSession()

    on("看看工具", "看过了")
    const { sessionId, tools } = await spawn(main, "plain", "看看工具", { wait: true })

    expect(tools).toContain("subagent_send")
    expect(tools).not.toContain("subagent_spawn")
    expect(tools).not.toContain("subagent_stop")
    await expect(spawn(sessionId, "nested", "x")).rejects.toThrow(/main agent/)
    await expect(
      done<"subagent.stop">({ op: "subagent.stop", sessionId, name: "plain" }),
    ).rejects.toThrow(/main agent/)
  })

  it("模型找不到就报错，指定了就用指定的；目录要存在且在范围内", async () => {
    const main = await mainSession()

    await expect(spawn(main, "m", "x", { model: "faux/none" })).rejects.toThrow(/not available/)
    await expect(spawn(main, "m", "x", { cwd: "missing" })).rejects.toThrow(/Not a directory/)
    await expect(spawn(main, "m", "x", { cwd: "../outside" })).rejects.toThrow(/outside/)
    expect(await list(main, true)).toEqual([])

    on("换模型", "好")
    const answer = await spawn(main, "m", "换模型", { model: "faux-2", cwd: "sub", wait: true })
    expect(answer.model).toBe("faux/faux-2")
    expect(service.liveSession(answer.sessionId)!.cwd).toBe(`${service.liveSession(main)!.cwd}/sub`)
    expect((await list(main))[0]!.model).toBe("faux/faux-2")
  })
})

describe("生命周期", () => {
  it("主会话 Stop 不停子代理；等待中的主会话被停后，结果改为报告送达", async () => {
    const main = await mainSession()
    const work = gate()

    on("派并等", () =>
      fauxAssistantMessage(
        [fauxToolCall("subagent_spawn", { name: "slow", task: "慢慢做", wait: true })],
        { stopReason: "toolUse" },
      ),
    )
    on("慢慢做", work.reply("慢工出细活"))
    on('name="slow" state="idle"', "拿到了")
    const prompt = request({ command: "prompt", sessionId: main, message: "派并等" })

    await work.running
    await request({ command: "abort", sessionId: main })
    await prompt
    expect(await list(main)).toMatchObject([{ name: "slow", state: "working" }])
    work.open()
    await reported(main, 1)
    expect(notes(await branch(main))[0]).toContain("慢工出细活")
  })

  it("用户在子会话里 Stop：只向主会话报告一次；再次打开发消息不触发新报告", async () => {
    const main = await mainSession()
    const work = gate()

    on("长任务", work.reply("不会用到"))
    const { sessionId } = await spawn(main, "worker", "长任务")
    await work.running
    on('name="worker" state="stopped"', "知道停了")
    await request({ command: "attach_session", sessionId })
    await request({ command: "abort", sessionId })
    await reported(main, 1)
    expect(notes(await branch(main))[0]).toContain("The user stopped this subagent.")
    expect(await list(main)).toMatchObject([{ state: "stopped" }])

    on("我来接手", "听你的")
    await request({ command: "prompt", sessionId, message: "我来接手" })
    await idle(sessionId)
    await idle(main)
    expect(notes(await branch(main))).toHaveLength(1)
    expect(await list(main)).toMatchObject([{ state: "idle" }])
  })

  it("subagent.stop 中止并归档且不发报告；主会话 send 恢复归档，用户发消息也恢复", async () => {
    const main = await mainSession()
    const work = gate()

    on("先干着", work.reply("不会用到"))
    const { sessionId } = await spawn(main, "helper", "先干着")
    await work.running
    expect(
      await done<"subagent.stop">({
        op: "subagent.stop",
        sessionId: main,
        name: "helper",
        archive: true,
      }),
    ).toMatchObject({ state: "stopped", archived: true })
    expect(await list(main)).toEqual([])
    await idle(sessionId)
    expect(notes(await branch(main))).toEqual([])

    on("回来继续", "继续了")
    expect(
      await done<"subagent.send">({
        op: "subagent.send",
        sessionId: main,
        to: "helper",
        message: "回来继续",
        wait: true,
      }),
    ).toMatchObject({ state: "idle", text: "继续了" })
    expect(await list(main)).toMatchObject([{ name: "helper", archived: false }])

    await done<"subagent.stop">({
      op: "subagent.stop",
      sessionId: main,
      name: "helper",
      archive: true,
    })
    on("用户插话", "在")
    await request({ command: "attach_session", sessionId })
    await request({ command: "prompt", sessionId, message: "用户插话" })
    expect(await list(main)).toMatchObject([{ name: "helper", archived: false }])
  })

  it("失败带原因报告给主会话，answer 随时可读且不等待", async () => {
    const main = await mainSession()

    on("会出错", () => fauxAssistantMessage([], { stopReason: "error", errorMessage: "bad input" }))
    on('name="broken" state="failed"', "看到失败")
    await spawn(main, "broken", "会出错")
    await reported(main, 1)
    expect(notes(await branch(main))[0]).toContain("bad input")
    expect(
      await done<"subagent.answer">({ op: "subagent.answer", sessionId: main, name: "broken" }),
    ).toMatchObject({ state: "failed", error: "bad input" })
    const listed = (await service.sessionMetadata()).find(
      (item) => item.subagentInfo?.name === "broken",
    )
    expect(listed?.subagentInfo).toMatchObject({ outcome: "failed", error: "bad input" })
  })

  it("子代理可给主会话和兄弟发消息；归档的兄弟拒收，回复送回发信人", async () => {
    const main = await mainSession()

    on("甲就位", "甲好了")
    on("乙就位", "乙好了")
    const a = await spawn(main, "甲", "甲就位", { wait: true })
    const b = await spawn(main, "乙", "乙就位", { wait: true })
    const send = (sessionId: string, to: string, message: string) =>
      done<"subagent.send">({ op: "subagent.send", sessionId, to, message })

    on("有个问题", "主会话答复")
    await send(a.sessionId, "main", "有个问题")
    await reported(main, 1)

    on("帮我看看", "乙看完了")
    on("乙看完了", "甲收到乙的回复")
    on("甲收到乙的回复", "主会话收到甲的最终报告")
    await send(a.sessionId, "乙", "帮我看看")
    await reported(main, 2)
    expect(notes(await branch(b.sessionId))[0]).toContain('name="甲" state="working"')
    expect(notes(await branch(a.sessionId))[0]).toContain('name="乙" state="idle"')

    await done<"subagent.stop">({
      op: "subagent.stop",
      sessionId: main,
      name: "乙",
      archive: true,
    })
    await expect(send(a.sessionId, "乙", "还在吗")).rejects.toThrow(/archived/)
    await expect(send(a.sessionId, "甲", "自言自语")).rejects.toThrow(/yourself/)
    await expect(send(main, "丙", "谁")).rejects.toThrow(/No subagent named/)
  })

  it("主会话忙时报告排在本轮之后送达，不丢", async () => {
    const main = await mainSession()
    const work = gate()

    on("主会话忙着", work.reply("忙完了"))
    const prompt = request({ command: "prompt", sessionId: main, message: "主会话忙着" })
    await work.running
    on("快活儿", "一下就好")
    const { sessionId } = await spawn(main, "quick", "快活儿")
    await idle(sessionId)
    await vi.waitFor(() => expect(service.liveSession(main)!.hasQueuedMessages()).toBe(true))
    expect(notes(await branch(main))).toEqual([])
    on('name="quick" state="idle"', "看到了")
    work.open()
    await prompt
    await reported(main, 1)
  })

  it("子代理运行中经 subagent_updated 广播 thinkingLevel 与 progress，结束后清掉 progress", async () => {
    const main = await mainSession()
    const hold = gate()

    on("先读文件再停", () =>
      fauxAssistantMessage([fauxToolCall("read", { path: "README.md" })], {
        stopReason: "toolUse",
      }),
    )
    on("README", hold.reply("读完了"))
    on('name="reader" state="idle"', "收到")
    events.length = 0

    const spawned = await spawn(main, "reader", "先读文件再停", { tools: ["read"] })

    await hold.running
    await vi.waitFor(() => {
      const hit = events.find(
        (event) =>
          event.type === "subagent_updated" &&
          event.session.id === spawned.sessionId &&
          event.session.subagentInfo?.progress !== undefined,
      )

      expect(hit?.type === "subagent_updated" && hit.session.subagentInfo).toMatchObject({
        model: modelRef,
        thinkingLevel: expect.any(String),
        progress: {
          steps: [expect.objectContaining({ tool: "read", target: "README.md" })],
        },
      })
    })

    hold.open()
    await reported(main, 1)
    await vi.waitFor(() => {
      const latest = events
        .filter(
          (event): event is Extract<ServerEvent, { type: "subagent_updated" }> =>
            event.type === "subagent_updated" && event.session.id === spawned.sessionId,
        )
        .at(-1)

      expect(latest?.session.subagentInfo?.progress).toBeUndefined()
      expect(latest?.session.subagentInfo?.thinkingLevel).toEqual(expect.any(String))
    })
  })
})
