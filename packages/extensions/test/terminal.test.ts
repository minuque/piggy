import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  HOST_EVENT_CHANNEL,
  type HostCallEnvelope,
  type HostEvent,
  type TerminalSummary,
} from "@piggy/protocol/source"
import { describe, expect, it } from "vitest"

import { createTerminalExtension } from "../src/terminal/index.ts"

function harness(sessionId = "sess-1", cwd = "/repo") {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const handlers = new Map<string, Array<(...args: unknown[]) => unknown>>()
  const sent: Array<{ message: unknown; options: unknown }> = []
  const api = {
    events,
    registerTool(tool: ToolDefinition) {
      tools.set(tool.name, tool)
    },
    on(name: string, fn: (...args: unknown[]) => unknown) {
      const list = handlers.get(name) ?? []
      list.push(fn)
      handlers.set(name, list)
    },
    sendMessage(message: unknown, options: unknown) {
      sent.push({ message, options })
    },
  } as unknown as ExtensionAPI
  const ctx = {
    cwd,
    sessionManager: { getSessionId: () => sessionId },
  }

  createTerminalExtension()(api)
  for (const fn of handlers.get("session_start") ?? []) fn({}, ctx)

  const callTool = async (name: string, params: Record<string, unknown> = {}) => {
    const tool = tools.get(name)

    if (!tool) throw new Error(`missing tool ${name}`)
    return tool.execute(
      "call-1",
      params as never,
      undefined as never,
      undefined as never,
      ctx as never,
    )
  }

  return { events, tools, sent, callTool, handlers, ctx }
}

describe("terminal extension", () => {
  it("通过 HOST_CALL_CHANNEL 调用桌面宿主并格式化输出", async () => {
    const h = harness()
    const summary: TerminalSummary = {
      id: "term-1",
      sessionId: "sess-1",
      title: "dev",
      cwd: "/repo",
      status: "running",
      command: "pnpm dev",
      byAgent: true,
      ports: [5173],
    }
    const calls: HostCallEnvelope["call"][] = []

    h.events.on(HOST_CALL_CHANNEL, (data) => {
      const env = data as HostCallEnvelope
      calls.push(env.call)

      if (env.call.op === "terminal.open") {
        env.respond({ ok: true, result: { op: "terminal.open", terminal: summary } })
      } else if (env.call.op === "terminal.read") {
        env.respond({
          ok: true,
          result: { op: "terminal.read", terminal: summary, output: "ready on :5173" },
        })
      } else if (env.call.op === "terminal.list") {
        env.respond({ ok: true, result: { op: "terminal.list", terminals: [summary] } })
      }
    })

    const opened = await h.callTool("terminal_open", { command: "pnpm dev", title: "dev" })
    expect(opened.content[0]).toMatchObject({ type: "text" })
    expect((opened.content[0] as { text: string }).text).toContain("term-1 (dev): running")
    expect((opened.content[0] as { text: string }).text).toContain(":5173")

    const listed = await h.callTool("terminal_list")
    expect((listed.content[0] as { text: string }).text).toContain("cmd=pnpm dev")

    const read = await h.callTool("terminal_read", { terminalId: "term-1", lines: 20 })
    expect((read.content[0] as { text: string }).text).toContain("ready on :5173")
    expect(calls.map((c) => c.op)).toEqual(["terminal.open", "terminal.list", "terminal.read"])
  })

  it("Agent 打开的终端非零退出时唤醒会话，正常退出和用户终端不打断", () => {
    const h = harness("sess-1")
    const emit = (event: HostEvent) => h.events.emit(HOST_EVENT_CHANNEL, event)

    emit({
      type: "terminal_exited",
      sessionId: "sess-1",
      terminalId: "term-1",
      title: "test",
      exitCode: 0,
      byAgent: true,
      tail: "ok",
    })
    emit({
      type: "terminal_exited",
      sessionId: "sess-1",
      terminalId: "term-2",
      title: "shell",
      exitCode: 1,
      byAgent: false,
      tail: "err",
    })
    emit({
      type: "terminal_exited",
      sessionId: "sess-other",
      terminalId: "term-3",
      title: "other",
      exitCode: 2,
      byAgent: true,
      tail: "err",
    })
    expect(h.sent).toHaveLength(0)

    emit({
      type: "terminal_exited",
      sessionId: "sess-1",
      terminalId: "term-4",
      title: "vite",
      exitCode: 1,
      byAgent: true,
      tail: "EADDRINUSE",
    })
    expect(h.sent).toHaveLength(1)
    expect(h.sent[0]).toMatchObject({
      options: { triggerTurn: true, deliverAs: "followUp" },
    })
  })
})
