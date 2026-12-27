import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  GATEWAY_CALL_CHANNEL,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallOutcome,
} from "@piggy/protocol"
import { describe, expect, it } from "vitest"

import agentToAgent from "../src/agent-to-agent/index.ts"

type ToolResult = { content: { text: string }[]; details: Record<string, unknown> }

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
    run: async (name: string, params: Record<string, unknown> = {}) =>
      (await tools.get(name)!.execute("call-1", params as never, undefined, undefined, {
        sessionManager: { getSessionId: () => "s-1" },
      } as never)) as ToolResult,
  }
}

describe("跨会话工具", () => {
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
