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

import subagent from "../src/subagent/index.ts"

type ToolResult = { content: { text: string }[]; details: Record<string, unknown> }

type Schema = { properties: Record<string, Record<string, unknown>>; required: string[] }

const answer = {
  name: "scout",
  sessionId: "sub-1",
  state: "idle" as const,
  text: "三处死代码",
}

const ok = (result: Record<string, unknown>) => (call: GatewayCall) =>
  ({ ok: true, result: { op: call.op, ...result } }) as unknown as GatewayCallOutcome

function harness(
  respond: (call: GatewayCall) => GatewayCallOutcome | undefined,
  sessionId = "main-1",
) {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const envelopes: GatewayCallEnvelope[] = []

  subagent({
    events,
    registerTool: (tool: ToolDefinition) => tools.set(tool.name, tool),
  } as unknown as ExtensionAPI)
  events.on(GATEWAY_CALL_CHANNEL, (data) => {
    const envelope = data as GatewayCallEnvelope
    const outcome = respond(envelope.call)

    envelopes.push(envelope)
    if (outcome) envelope.respond(outcome)
  })
  return {
    tools,
    envelopes,
    schema: (name: string) => tools.get(name)!.parameters as unknown as Schema,
    run: async (name: string, params: Record<string, unknown> = {}, signal?: AbortSignal) =>
      (await tools.get(name)!.execute("call", params as never, signal, undefined, {
        sessionManager: { getSessionId: () => sessionId },
      } as never)) as ToolResult,
  }
}

describe("子代理工具", () => {
  it("注册 5 个工具，参数必填项明确，提示词引导不轮询与最小权限扇出", () => {
    const h = harness(ok({}))

    expect([...h.tools.keys()]).toEqual([
      "subagent_spawn",
      "subagent_send",
      "subagent_answer",
      "subagent_stop",
      "subagent_list",
    ])
    expect(h.schema("subagent_spawn").required).toEqual(["name", "task"])
    expect(h.schema("subagent_spawn").properties.context!.enum).toEqual(["fresh", "fork"])
    expect(h.schema("subagent_send").required).toEqual(["to", "message"])
    expect(h.schema("subagent_answer").required).toEqual(["name"])
    expect(h.schema("subagent_stop").required).toEqual(["name"])
    expect(h.schema("subagent_list").required).toEqual([])
    const guidelines = h.tools.get("subagent_spawn")!.promptGuidelines!.join("\n")
    expect(guidelines).toMatch(/Never sleep, poll/)
    expect(guidelines).toMatch(/once: true/)
  })

  it("异步派发带上全部参数与调用方会话，结果说明会自动回报", async () => {
    const h = harness(
      ok({ ...answer, text: undefined, state: "working", model: "p/m", tools: ["read"] }),
    )
    const params = {
      name: "scout",
      task: "找死代码",
      context: "fork",
      model: "p/m",
      cwd: "web",
      tools: ["read"],
    }
    const result = await h.run("subagent_spawn", params)

    expect(h.envelopes[0]!.call).toEqual({ op: "subagent.spawn", sessionId: "main-1", ...params })
    expect(h.envelopes[0]!.timeoutMs).toBeGreaterThan(0)
    expect(result.content[0]!.text).toMatch(/do not wait or poll/)
    expect(result.content[0]!.text).toContain("Tools: read")
    expect(result.details).toEqual({
      subject: { name: "scout", sessionId: "sub-1", state: "working", model: "p/m" },
    })
  })

  it.each([{ wait: true }, { once: true }])("%o 不限时等待并直接返回答案", async (mode) => {
    const h = harness(ok({ ...answer, result: { items: [1] }, model: "p/m", tools: [] }))
    const result = await h.run("subagent_spawn", { name: "scout", task: "x", ...mode })

    expect(h.envelopes[0]!.timeoutMs).toBeNull()
    expect(result.content[0]!.text).toContain('"items"')
    expect(result.details).toMatchObject({ subject: { state: "idle" }, result: { items: [1] } })
  })

  it("等待中被中止：工具立刻结束，中止信号传给网关", async () => {
    const h = harness(() => undefined)
    const stop = new AbortController()
    const pending = h.run("subagent_spawn", { name: "scout", task: "x", wait: true }, stop.signal)

    stop.abort(new Error("stopped"))
    await expect(pending).rejects.toThrow("stopped")
    expect(h.envelopes[0]!.signal!.aborted).toBe(true)
  })

  it("子代理发给 main，主会话发给子代理，说明各不相同", async () => {
    const child = harness(ok({ name: "main", sessionId: "main-1", state: "working" }), "sub-1")
    const up = await child.run("subagent_send", { to: "main", message: "有个问题" })

    expect(child.envelopes[0]!.call).toMatchObject({ sessionId: "sub-1", to: "main" })
    expect(up.content[0]!.text).toBe("Sent to the main agent.")

    const main = harness(ok({ ...answer }))
    const down = await main.run("subagent_send", { to: "scout", message: "继续", wait: true })
    expect(main.envelopes[0]!.timeoutMs).toBeNull()
    expect(down.content[0]!.text).toContain("三处死代码")
    expect(down.details).toEqual({
      subject: { name: "scout", sessionId: "sub-1", state: "idle" },
    })
  })

  it("answer 带失败原因，stop 带归档状态，list 只在 subject 里给数量", async () => {
    const failed = harness(ok({ ...answer, text: undefined, state: "failed", error: "bad key" }))
    expect((await failed.run("subagent_answer", { name: "scout" })).content[0]!.text).toBe(
      "scout · failed\nError: bad key",
    )

    const stopped = harness(ok({ name: "scout", sessionId: "s", state: "stopped", archived: true }))
    const stop = await stopped.run("subagent_stop", { name: "scout", archive: true })
    expect(stopped.envelopes[0]!.call).toMatchObject({ op: "subagent.stop", archive: true })
    expect(stop.details).toEqual({
      subject: { name: "scout", sessionId: "s", state: "stopped", archived: true },
    })

    const item = { name: "scout", sessionId: "s", state: "idle", model: "p/m", archived: false }
    const listed = await harness(ok({ subagents: [item] })).run("subagent_list")
    expect(listed.content[0]!.text).toBe("scout · idle · p/m")
    expect(listed.details).toEqual({ subject: { count: 1 }, subagents: [item] })
    const none = await harness(ok({ subagents: [] })).run("subagent_list", { archived: true })
    expect(none.content[0]!.text).toBe("No subagents in this session.")
  })

  it.each(["subagent_spawn", "subagent_stop"])(
    "子代理调用 %s 被网关拒绝时原样报错",
    async (name) => {
      const message = "Only the main agent can start or stop subagents"
      const h = harness(() => ({ ok: false, error: { code: "invalid_request", message } }), "sub-1")

      await expect(h.run(name, { name: "nested", task: "x" })).rejects.toThrow(message)
    },
  )
})
