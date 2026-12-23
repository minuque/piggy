import { resolve } from "node:path"
import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  HOST_EVENT_CHANNEL,
  type HostCall,
  type HostCallEnvelope,
  type HostCallOutcome,
  type HostEvent,
  type TerminalSummary,
} from "@piggy/protocol"
import { afterEach, describe, expect, it, vi } from "vitest"

import terminal from "../src/terminal/index.ts"

type ToolResult = { content: { text: string }[]; details: Record<string, unknown> }

const CWD = resolve("/repo")

const dev: TerminalSummary = {
  id: "term-a-1",
  sessionId: "sess-1",
  title: "dev server",
  cwd: CWD,
  status: "running",
  command: "npm run dev",
  byAgent: true,
  ports: [5173],
}

const failed: TerminalSummary = { ...dev, status: "exited", exitCode: 1, ports: [] }

const exited = (event: Partial<HostEvent> = {}) =>
  ({
    type: "terminal_exited",
    sessionId: "sess-1",
    terminalId: dev.id,
    title: dev.title,
    exitCode: 1,
    byAgent: true,
    tail: "EADDRINUSE",
    ...event,
  }) as HostEvent

function harness(respond?: (call: HostCall) => HostCallOutcome | Promise<HostCallOutcome>) {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const handlers = new Map<string, ((event: unknown, ctx: unknown) => unknown)[]>()
  const calls: HostCall[] = []
  const envelopes: HostCallEnvelope[] = []
  const sendMessage = vi.fn()
  const ctx = { cwd: CWD, sessionManager: { getSessionId: () => "sess-1" } }

  terminal({
    events,
    sendMessage,
    registerTool: (tool: ToolDefinition) => tools.set(tool.name, tool),
    on: (name: string, handler: (event: unknown, ctx: unknown) => unknown) =>
      handlers.set(name, [...(handlers.get(name) ?? []), handler]),
  } as unknown as ExtensionAPI)

  if (respond)
    events.on(HOST_CALL_CHANNEL, async (data) => {
      const envelope = data as HostCallEnvelope
      calls.push(envelope.call)
      envelopes.push(envelope)
      envelope.respond(await respond(envelope.call))
    })

  const emit = (name: string) => {
    for (const handler of handlers.get(name) ?? []) handler({}, ctx)
  }

  emit("session_start")
  return {
    tools,
    calls,
    envelopes,
    sendMessage,
    emit,
    host: (event: HostEvent) => events.emit(HOST_EVENT_CHANNEL, event),
    run: async (name: string, params: Record<string, unknown> = {}, signal?: AbortSignal) =>
      (await tools
        .get(name)!
        .execute("call", params as never, signal, undefined, ctx as never)) as ToolResult,
  }
}

const answer =
  (summary: TerminalSummary, output = "ready on :5173", waited = "quiet", skipped = 0) =>
  (call: HostCall) =>
    ({
      ok: true,
      result: { op: call.op, terminal: summary, output, skipped, waited },
    }) as HostCallOutcome

afterEach(() => {
  vi.useRealTimers()
})

describe("终端工具", () => {
  it("注册 6 个工具，提示词区分 bash 与终端", () => {
    const { tools } = harness()

    expect([...tools.keys()]).toEqual([
      "terminal_open",
      "terminal_send",
      "terminal_read",
      "terminal_capture",
      "terminal_list",
      "terminal_close",
    ])
    expect(tools.get("terminal_open")!.promptGuidelines!.join("\n")).toMatch(/Use bash for/)
  })

  it("terminal_open 默认后台打开，相对 cwd 按会话目录解析，等待参数换算并封顶", async () => {
    const h = harness(answer(dev, "ready on :5173", "match"))
    const result = await h.run("terminal_open", {
      command: " npm run dev ",
      cwd: "web",
      match: "ready",
      ignoreCase: true,
      timeout: 600,
    })

    expect(h.calls[0]).toEqual({
      op: "terminal.open",
      sessionId: "sess-1",
      cwd: resolve(CWD, "web"),
      command: "npm run dev",
      reveal: false,
      match: "ready",
      ignoreCase: true,
      timeoutMs: 120_000,
    })
    expect(h.envelopes[0]!.timeoutMs).toBeGreaterThan(120_000)
    expect(result.content[0]!.text).toBe(
      'term-a-1 "dev server" · running · listening on :5173\nready on :5173',
    )
    expect(result.details).toEqual({
      subject: {
        terminalId: dev.id,
        title: "dev server",
        command: "npm run dev",
        status: "running",
        ports: [5173],
        waited: "match",
      },
    })
  })

  it("terminal_send 透传按键、文本与等待，空输入不打扰宿主", async () => {
    const h = harness(answer(dev, "", "timeout"))
    const result = await h.run("terminal_send", {
      terminalId: dev.id,
      text: "npm test",
      keys: ["Enter", "C-c"],
      wait: "exit",
      timeout: 0.5,
    })
    await h.run("terminal_send", { terminalId: dev.id, text: "y", enter: true })

    expect(h.calls).toEqual([
      {
        op: "terminal.send",
        sessionId: "sess-1",
        terminalId: dev.id,
        keys: ["Enter", "C-c"],
        data: "npm test",
        wait: "exit",
        timeoutMs: 500,
      },
      { op: "terminal.send", sessionId: "sess-1", terminalId: dev.id, data: "y", enter: true },
    ])
    expect(result.content[0]!.text).toContain("wait timed out\n(no new output)")
    await expect(h.run("terminal_send", { terminalId: dev.id, keys: [] })).rejects.toThrow(
      /Nothing to send/,
    )
    expect(h.calls).toHaveLength(2)
  })

  it("terminal_send 把未知键名的报错原样交给模型，描述里写明文字走 text", async () => {
    const h = harness(() => ({
      ok: false,
      error: { code: "invalid_request", message: 'Unknown key "npm test"' },
    }))
    const { description, parameters } = h.tools.get("terminal_send")!

    await expect(
      h.run("terminal_send", { terminalId: dev.id, keys: ["npm test"] }),
    ).rejects.toThrow(/Unknown key "npm test"/)
    expect(description).toMatch(/Any other name is an error, never typed as text/)
    expect(Object.keys((parameters as { properties: object }).properties)).toEqual(
      expect.arrayContaining(["text", "keys", "enter"]),
    )
  })

  it("terminal_read 说明被截掉的字符数，terminal_capture 带 scrollback", async () => {
    const h = harness(answer(dev, "tail", "none", 42))
    const read = await h.run("terminal_read", { terminalId: dev.id })
    await h.run("terminal_capture", { terminalId: dev.id, scrollback: 0 })

    expect(read.content[0]!.text).toContain("[42 earlier characters skipped]\ntail")
    expect(h.calls).toEqual([
      { op: "terminal.read", sessionId: "sess-1", terminalId: dev.id },
      { op: "terminal.capture", sessionId: "sess-1", terminalId: dev.id, scrollback: 0 },
    ])
  })

  it("terminal_list 与 terminal_close 返回精简摘要", async () => {
    const h = harness((call) =>
      call.op === "terminal.list"
        ? { ok: true, result: { op: call.op, terminals: [dev, { ...failed, byAgent: false }] } }
        : { ok: true, result: { op: "terminal.close", closed: true, terminal: dev } },
    )
    const list = await h.run("terminal_list")
    const closed = await h.run("terminal_close", { terminalId: dev.id })

    expect(list.content[0]!.text).toContain("opened by you")
    expect(list.content[0]!.text).toContain("exited with code 1 · opened by the user")
    expect(list.details).toMatchObject({ subject: { count: 2 } })
    expect(closed.content[0]!.text).toBe("Closed term-a-1.")
    expect(closed.details).toMatchObject({ subject: { title: "dev server", status: "closed" } })
  })

  it("必填与取值范围写进参数 schema", () => {
    const { tools } = harness()
    const schema = (name: string) =>
      tools.get(name)!.parameters as unknown as {
        required: string[]
        properties: Record<string, Record<string, unknown>>
      }

    for (const name of ["terminal_send", "terminal_read", "terminal_capture", "terminal_close"])
      expect(schema(name).required).toEqual(["terminalId"])
    expect(schema("terminal_open").properties["timeout"]).toMatchObject({ maximum: 120 })
    expect(schema("terminal_open").properties["wait"]!["enum"]).toEqual(["quiet", "exit", "none"])
    expect(schema("terminal_capture").properties["scrollback"]).toMatchObject({ maximum: 400 })
  })
})

describe("宿主不可用", () => {
  it("桌面未连接时报错并指回 bash，其余错误原样带出", async () => {
    const offline = harness(() => ({
      ok: false,
      error: { code: "unavailable", message: "No desktop host" },
    }))
    const missing = harness(() => ({
      ok: false,
      error: { code: "not_found", message: "Terminal not found: term-x" },
    }))

    await expect(offline.run("terminal_list")).rejects.toThrow(/not connected\. Use bash/)
    await expect(missing.run("terminal_read", { terminalId: "term-x" })).rejects.toThrow(
      "Terminal not_found: Terminal not found: term-x",
    )
  })

  it("没有宿主应答时按时放弃，中止时立即放弃", async () => {
    vi.useFakeTimers()
    const h = harness()
    const pending = expect(h.run("terminal_list")).rejects.toThrow(/not connected/)
    await vi.advanceTimersByTimeAsync(32_000)
    await pending

    const abort = new AbortController()
    const aborted = expect(h.run("terminal_list", {}, abort.signal)).rejects.toThrow("stop")
    abort.abort(new Error("stop"))
    await aborted
  })
})

describe("异常退出唤醒", () => {
  it("只对本会话、模型打开且非零退出的终端发 followUp", () => {
    const h = harness()

    h.host(exited({ exitCode: 0 }))
    h.host(exited({ byAgent: false }))
    h.host(exited({ sessionId: "sess-2" }))
    expect(h.sendMessage).not.toHaveBeenCalled()

    h.host(exited())
    expect(h.sendMessage).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({
        content: expect.stringContaining("exited with code 1.\nLast output:\nEADDRINUSE"),
        details: {
          subject: { terminalId: dev.id, title: "dev server", status: "exited", exitCode: 1 },
        },
      }),
      { triggerTurn: true, deliverAs: "followUp" },
    )
  })

  it("工具结果已经带回的退出不再重复提醒，其他终端的照常提醒", async () => {
    const before = harness((call) => {
      before.host(exited())
      before.host(exited({ terminalId: "term-a-2" }))
      return answer(failed, "EADDRINUSE", "exit")(call)
    })
    await before.run("terminal_read", { terminalId: dev.id, wait: "exit" })
    expect(before.sendMessage).toHaveBeenCalledOnce()
    expect(before.sendMessage.mock.calls[0]![0].details.subject.terminalId).toBe("term-a-2")

    const after = harness(answer(failed, "EADDRINUSE", "exit"))
    await after.run("terminal_read", { terminalId: dev.id, wait: "exit" })
    after.host(exited())
    expect(after.sendMessage).not.toHaveBeenCalled()
  })

  it("session_shutdown 后不再监听", () => {
    const h = harness()

    h.emit("session_shutdown")
    h.host(exited())
    expect(h.sendMessage).not.toHaveBeenCalled()
  })
})
