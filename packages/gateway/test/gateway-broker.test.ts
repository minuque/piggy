import { createEventBus } from "@earendil-works/pi-coding-agent"
import {
  GATEWAY_CALL_CHANNEL,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallOutcome,
} from "@piggy/protocol"
import { afterEach, describe, expect, it, vi } from "vitest"
import { SessionBusyError, SessionNotFoundError } from "../src/core/runtime-types.js"
import { GatewayBroker, type GatewayHandlers } from "../src/server/gateway-broker.js"

const search: GatewayCall = { op: "context.search", sessionId: "s", query: "x" }

function setup(handlers: GatewayHandlers = {}) {
  const events = createEventBus()
  const broker = new GatewayBroker(events, handlers)
  const call = (value: GatewayCall, timeoutMs?: number) =>
    new Promise<GatewayCallOutcome>((respond) => {
      events.emit(GATEWAY_CALL_CHANNEL, {
        call: value,
        ...(timeoutMs === undefined ? {} : { timeoutMs }),
        respond,
      } satisfies GatewayCallEnvelope)
    })
  return { broker, events, call }
}

afterEach(() => vi.restoreAllMocks())

describe("GatewayBroker", () => {
  it("没有桌面连接也能经 pi.events 调到处理函数并拿回结果", async () => {
    const { call } = setup({
      "context.search": ({ query }) => ({
        op: "context.search",
        hits: [{ entryId: query, role: "user", snippet: "", timestamp: "" }],
        more: false,
      }),
    })

    expect(await call(search)).toMatchObject({ ok: true, result: { hits: [{ entryId: "x" }] } })
  })

  it("未注册的 op 与缺少 sessionId 返回明确错误，重复注册抛错", async () => {
    const handler = vi.fn(() => ({ op: "context.search" as const, hits: [], more: false }))
    const { broker, call } = setup({ "context.search": handler })

    expect(await call({ op: "context.handoff", sessionId: "s", summary: "x" })).toMatchObject({
      ok: false,
      error: { code: "unsupported" },
    })
    expect(await call({ ...search, sessionId: "" })).toMatchObject({
      error: { code: "invalid_request" },
    })
    expect(handler).not.toHaveBeenCalled()
    expect(() => broker.register({ "context.search": handler })).toThrow(/already registered/)
  })

  it("网关错误保留错误码与说明，未知异常不外泄细节", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {})
    const errors = [new SessionNotFoundError("gone"), new SessionBusyError(), new Error("secret")]
    const { call } = setup({
      "context.search": () => {
        throw errors.shift()!
      },
    })

    expect(await call(search)).toEqual({ ok: false, error: { code: "not_found", message: "gone" } })
    expect(await call(search)).toMatchObject({ error: { code: "unavailable" } })
    expect(await call(search)).toEqual({
      ok: false,
      error: { code: "internal_error", message: "Gateway call failed" },
    })
  })

  it("处理超时返回 timeout；关闭时未完成与之后的调用都返回 unavailable", async () => {
    const { broker, call } = setup({ "context.search": () => new Promise(() => {}) })

    expect(await call(search, 100)).toMatchObject({ error: { code: "timeout" } })
    const waiting = call(search)
    await Promise.resolve()
    broker.close()
    expect(await waiting).toMatchObject({ error: { code: "unavailable" } })
    expect(await broker.invoke(search as never)).toMatchObject({ error: { code: "unavailable" } })
  })

  it("timeoutMs 为 null 时不限时；调用方中止后立即返回，并把信号交给处理函数", async () => {
    let handlerSignal: AbortSignal | undefined
    const { broker } = setup({
      "context.search": (_call, signal) => {
        handlerSignal = signal
        return new Promise(() => {})
      },
    })
    const stop = new AbortController()
    const waiting = broker.invoke<"context.search">(search as never, null, stop.signal)

    await vi.waitFor(() => expect(handlerSignal).toBeDefined())
    expect(handlerSignal!.aborted).toBe(false)
    stop.abort()
    expect(await waiting).toMatchObject({ ok: false, error: { code: "unavailable" } })
    expect(handlerSignal!.aborted).toBe(true)
  })
})
