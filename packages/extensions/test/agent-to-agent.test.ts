import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  A2A_TOOLS,
  GATEWAY_CALL_CHANNEL,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallOutcome,
} from "@piggy/protocol"
import { describe, expect, it } from "vitest"

import agentToAgent from "../src/agent-to-agent/index.ts"

type ToolResult = { content: { text: string }[]; details: Record<string, unknown> }

type Schema = { properties: Record<string, Record<string, unknown>>; required: string[] }

const target = { sessionId: "s-2", title: "后端", running: true }

const ok = (result: Record<string, unknown>) => (call: GatewayCall) =>
  ({ ok: true, result: { op: call.op, ...result } }) as unknown as GatewayCallOutcome

function harness(respond: (call: GatewayCall) => GatewayCallOutcome) {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const calls: GatewayCall[] = []

  agentToAgent({
    events,
    registerTool: (tool: ToolDefinition) => tools.set(tool.name, tool),
  } as unknown as ExtensionAPI)
  events.on(GATEWAY_CALL_CHANNEL, (data) => {
    const envelope = data as GatewayCallEnvelope

    calls.push(envelope.call)
    envelope.respond(respond(envelope.call))
  })
  return {
    tools,
    calls,
    schema: (name: string) => tools.get(name)!.parameters as unknown as Schema,
    run: async (name: string, params: Record<string, unknown> = {}) =>
      (await tools.get(name)!.execute("call-1", params as never, undefined, undefined, {
        sessionManager: { getSessionId: () => "s-1" },
      } as never)) as ToolResult,
  }
}

describe("跨会话工具", () => {
  it("注册 5 个工具，必填参数与取值范围明确，提示词说明只能回一次且不轮询", () => {
    const h = harness(ok({}))

    expect([...h.tools.keys()]).toEqual([...A2A_TOOLS])
    expect(h.schema("a2a_list").required).toEqual([])
    expect(h.schema("a2a_send").required).toEqual(["session", "message"])
    expect(h.schema("a2a_answer").required).toEqual(["session"])
    expect(h.schema("a2a_answer").properties.entries).toMatchObject({ minimum: 1, maximum: 20 })
    expect(h.schema("a2a_stop").required).toEqual(["session"])
    expect(h.schema("a2a_inbox").properties.inbox!.enum).toEqual(["open", "replies"])
    const guidelines = h.tools.get("a2a_send")!.promptGuidelines!.join("\n")
    expect(guidelines).toMatch(/not from the user/)
    expect(guidelines).toMatch(/one reply per message/)
    expect(guidelines).toMatch(/Never sleep or poll/)
  })

  it("send 带幂等 requestId 与调用方会话，区分主动消息和回信", async () => {
    const h = harness(ok({ ...target, as: "message" }))
    const sent = await h.run("a2a_send", { session: "s-2", message: "看下接口", steer: true })

    expect(h.calls[0]).toEqual({
      op: "a2a.send",
      sessionId: "s-1",
      targetSessionId: "s-2",
      message: "看下接口",
      steer: true,
      requestId: "a2a:s-1:call-1",
    })
    expect(sent.content[0]!.text).toMatch(/do not wait or poll/)
    expect(sent.details).toEqual({ subject: { ...target, as: "message" } })

    const reply = await harness(ok({ ...target, as: "reply" })).run("a2a_send", {
      session: "s-2",
      message: "好了",
    })
    expect(reply.content[0]!.text).toBe("Replied to 后端.")
  })

  it("list 给出每个会话的状态与权限，subject 只留数量", async () => {
    const peer = { ...target, cwd: "g:/x", inbox: "replies", may: "reply" }
    const listed = await harness(ok({ sessions: [peer], more: true })).run("a2a_list")

    expect(listed.content[0]!.text).toBe(
      "s-2 · 后端 · running · inbox replies · may reply · g:/x\nOlder sessions are not listed.",
    )
    expect(listed.details).toEqual({ subject: { count: 1 }, sessions: [peer] })
    const none = await harness(ok({ sessions: [], more: false })).run("a2a_list")
    expect(none.content[0]!.text).toBe("No other session can be reached.")
  })

  it("answer、stop、inbox 的 subject 都是精简摘要，不带正文", async () => {
    const h = harness(ok({ ...target, answers: [{ text: "做完了", at: 0 }] }))
    const answer = await h.run("a2a_answer", { session: "s-2", entries: 3 })
    expect(h.calls[0]).toMatchObject({ op: "a2a.answer", targetSessionId: "s-2", entries: 3 })
    expect(answer.content[0]!.text).toBe("后端 · running\n\n[1970-01-01T00:00:00.000Z]\n做完了")
    expect(answer.details).toEqual({ subject: { ...target, count: 1 } })

    const stop = await harness(
      ok({ sessionId: "s-2", title: "后端", stopped: true, withdrawn: 2 }),
    ).run("a2a_stop", { session: "s-2" })
    expect(stop.content[0]!.text).toBe("Stopped 后端. Withdrew 2 queued messages.")
    expect(stop.details).toEqual({
      subject: { sessionId: "s-2", title: "后端", stopped: true, withdrawn: 2 },
    })

    const inbox = harness(ok({ sessionId: "s-1", inbox: "open" }))
    expect((await inbox.run("a2a_inbox")).details).toEqual({ subject: { inbox: "open" } })
    expect(inbox.calls[0]).toEqual({ op: "a2a.inbox", sessionId: "s-1" })
  })

  it.each([
    ["a2a_list", {}],
    ["a2a_send", { session: "s-2", message: "x" }],
    ["a2a_answer", { session: "s-2" }],
    ["a2a_stop", { session: "s-2" }],
    ["a2a_inbox", { inbox: "open" }],
  ])("%s 被网关拒绝时原样报错", async (name, params) => {
    const message = "Only a main session can reach other sessions"
    const h = harness(() => ({ ok: false, error: { code: "invalid_request", message } }))

    await expect(h.run(name, params)).rejects.toThrow(message)
  })
})
