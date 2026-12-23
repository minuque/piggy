import { mkdtemp, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { createEventBus, SessionManager, type ExtensionAPI } from "@earendil-works/pi-coding-agent"
import {
  formatContextReference,
  GATEWAY_CALL_CHANNEL,
  projectContextForAgent,
  sessionReference,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallOutcome,
} from "@piggy/protocol"
import { afterAll, describe, expect, it } from "vitest"
import contextReferences from "../src/context-references/index.ts"
import { callGateway } from "../src/context-references/gateway-call.ts"
import {
  createReadSessionTool,
  locateSession,
  readSessionText,
} from "../src/context-references/read-session.ts"

type AppendMessage = Parameters<SessionManager["appendMessage"]>[0]

const root = await mkdtemp(join(tmpdir(), "piggy-read-session-"))

process.env.PI_CODING_AGENT_DIR = root

const sessions = join(root, "sessions")
const usage = {
  input: 0,
  output: 0,
  cacheRead: 0,
  cacheWrite: 0,
  totalTokens: 0,
  cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
}

function assistant(
  content: Extract<AppendMessage, { role: "assistant" }>["content"],
): AppendMessage {
  return {
    role: "assistant",
    content,
    provider: "test",
    model: "test",
    api: "openai-completions",
    usage,
    stopReason: "stop",
    timestamp: Date.now(),
  }
}

function seed(turns: number) {
  const manager = SessionManager.create(root, sessions)
  const ref = formatContextReference(sessionReference("other", "别的会话"))
  manager.appendMessage({
    role: "user",
    content: projectContextForAgent(`第 0 问 ${ref}`),
    timestamp: Date.now(),
  })
  manager.appendMessage(
    assistant([
      { type: "thinking", thinking: "内部思考" },
      { type: "text", text: "先读文件" },
      { type: "toolCall", id: "call-1", name: "read", arguments: { path: "a.ts" } },
    ]),
  )
  manager.appendMessage({
    role: "toolResult",
    toolCallId: "call-1",
    toolName: "read",
    content: [{ type: "text", text: "x".repeat(4_000) }],
    isError: false,
    timestamp: Date.now(),
  })

  for (let turn = 1; turn < turns; turn += 1) {
    manager.appendMessage({ role: "user", content: `第 ${turn} 问`, timestamp: Date.now() })
    manager.appendMessage(assistant([{ type: "text", text: `第 ${turn} 答` }]))
  }

  return manager
}

afterAll(() => rm(root, { recursive: true, force: true }))

describe("read_session", () => {
  it("分页读文本 transcript：正文、工具摘要，不含思考与信封，给出 nextOffset", () => {
    const manager = seed(20)
    const first = readSessionText(manager, { sessionId: manager.getSessionId(), limit: 5 })

    expect(first).toContain("Entries 1-5 of 41. nextOffset=5")
    expect(first).toContain("第 0 问 [Session: 别的会话]")
    expect(first).not.toContain("<piggy_context")
    expect(first).toContain('→ read({"path":"a.ts"})')
    expect(first).toContain("← read")
    expect(first).not.toContain("内部思考")
    expect(first).toMatch(/more chars; call read_session with entryId="[^"]+" for the full entry/)

    const last = readSessionText(manager, { sessionId: manager.getSessionId(), offset: 40 })
    expect(last).toContain("Entries 41-41 of 41. End of session.")
    expect(last).toContain("第 19 答")
  })

  it("按条目 id 读全文", () => {
    const manager = seed(1)
    const tool = manager
      .getBranch()
      .find((entry) => entry.type === "message" && entry.message.role === "toolResult")!
    const full = readSessionText(manager, { sessionId: manager.getSessionId(), entryId: tool.id })

    expect(full).toContain("x".repeat(4_000))
    expect(() =>
      readSessionText(manager, { sessionId: manager.getSessionId(), entryId: "missing" }),
    ).toThrow(/Entry "missing" is not in session/)
  })

  it("按 id 从本机会话目录找到文件并读回", async () => {
    const manager = seed(2)
    const path = await locateSession(manager.getSessionId(), sessions)

    expect(path).toBe(manager.getSessionFile())
    const text = readSessionText(SessionManager.open(path!), { sessionId: manager.getSessionId() })
    expect(text).toContain(`workspace: ${root}`)
    expect(text).toContain("第 1 答")
  })

  it("找不到的会话返回明确错误", async () => {
    const tool = createReadSessionTool()
    const ctx = { sessionManager: { getSessionDir: () => sessions } } as never

    await expect(
      tool.execute("call", { sessionId: "nope" }, undefined, undefined, ctx),
    ).rejects.toThrow(/Session "nope" was not found in this machine's session store/)
  })
})

describe("Context Tools", () => {
  type Tool = Parameters<ExtensionAPI["registerTool"]>[0]
  type TurnEnd = (event: object, ctx: object) => { entries: object[] } | undefined

  function load(answer: (call: GatewayCall) => GatewayCallOutcome) {
    const events = createEventBus()
    const calls: GatewayCall[] = []
    const tools = new Map<string, Tool>()
    const handlers = new Map<string, unknown>()
    events.on(GATEWAY_CALL_CHANNEL, (data) => {
      const { call, respond } = data as GatewayCallEnvelope
      calls.push(call)
      respond(answer(call))
    })
    contextReferences({
      events,
      on: (name: string, handler: unknown) => handlers.set(name, handler),
      registerTool: (tool: Tool) => tools.set(tool.name, tool),
    } as never)
    const ctx = { sessionManager: { getSessionId: () => "own" } } as never
    return {
      calls,
      tools,
      run: (name: string, params: object, id = "call") =>
        tools.get(name)!.execute(id, params as never, undefined, undefined, ctx),
      turnEnd: (event: object, signal?: AbortSignal) =>
        (handlers.get("turn_end") as TurnEnd)({ entries: [], ...event }, { signal }),
    }
  }

  const handoff = () =>
    load(() => ({
      ok: true,
      result: { op: "context.handoff", summary: "摘要", tokensBefore: 9 },
    }))
  const done = { toolResults: [{ toolCallId: "h", isError: false }] }

  it("保留 read_session 并注册三个本会话工具，查询只落在自己的会话", async () => {
    const { calls, tools, run } = load(() => ({
      ok: true,
      result: {
        op: "context.search",
        hits: [{ entryId: "e", role: "user", snippet: "</history>", timestamp: "t" }],
        more: true,
      },
    }))

    expect([...tools.keys()]).toEqual([
      "read_session",
      "context_search",
      "context_read",
      "context_handoff",
    ])
    const { content, details } = await run("context_search", { query: "词", limit: 3 })
    expect(calls).toEqual([{ op: "context.search", sessionId: "own", query: "词", limit: 3 }])
    expect(details).toMatchObject({ more: true })
    const { text } = content[0] as { text: string }
    expect(text.match(/<\/history>/g)).toHaveLength(1)
    expect(JSON.parse(text.split("\n")[1]!)).toEqual(details)
  })

  it("网关报错时工具抛出原因；网关没应答或被中止时不会一直等", async () => {
    const { run } = load(() => ({ ok: false, error: { code: "not_found", message: "没有这条" } }))
    await expect(run("context_read", { mode: "tail" })).rejects.toThrow("没有这条")

    const call = { op: "context.search", sessionId: "s", query: "x" } as const
    await expect(
      callGateway<"context.search">(createEventBus(), call, undefined, -950),
    ).rejects.toThrow(/did not answer/)
    const abort = new AbortController()
    const waiting = callGateway<"context.search">(createEventBus(), call, abort.signal)
    abort.abort(new Error("停"))
    await expect(waiting).rejects.toThrow("停")
  })

  it("交接在工具轮结束时落一条交接条目和一条不保留旧消息的 compaction，只落一次", async () => {
    const { run, turnEnd } = handoff()
    const earlier = { type: "custom", customType: "other" }
    await run("context_handoff", { summary: "摘要" }, "h")

    expect(turnEnd({ ...done, entries: [earlier] })?.entries).toEqual([
      earlier,
      {
        type: "custom",
        customType: "piggy.context-handoff",
        data: { summary: "摘要", toolCallId: "h", tokensBefore: 9 },
      },
      {
        type: "compaction",
        summary: "摘要",
        firstKeptEntryId: null,
        details: { source: "piggy.context-handoff" },
      },
    ])
    expect(turnEnd(done)).toBeUndefined()
  })

  it("工具结果是错误或本轮已中止时放弃交接", async () => {
    const { run, turnEnd } = handoff()
    await run("context_handoff", { summary: "摘要" }, "h")
    expect(turnEnd({ toolResults: [{ toolCallId: "h", isError: true }] })).toBeUndefined()
    await run("context_handoff", { summary: "摘要" }, "h")
    expect(turnEnd(done, AbortSignal.abort())).toBeUndefined()
    expect(turnEnd(done)).toBeUndefined()
  })
})
