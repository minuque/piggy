import type { EventBus } from "@earendil-works/pi-coding-agent"
import {
  GATEWAY_CALL_CHANNEL,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallError,
  type GatewayCallErrorCode,
  type GatewayCallFor,
  type GatewayCallOutcome,
  type GatewayCallResultFor,
} from "@piggy/protocol"
import { GatewayError } from "../core/runtime-types.js"

export type GatewayHandlers = {
  [Op in GatewayCall["op"]]?: (
    call: GatewayCallFor<Op>,
    signal: AbortSignal,
  ) => GatewayCallResultFor<Op> | Promise<GatewayCallResultFor<Op>>
}

type AnyHandler = (
  call: GatewayCall,
  signal: AbortSignal,
) => GatewayCallResultFor<GatewayCall["op"]> | Promise<GatewayCallResultFor<GatewayCall["op"]>>

const DEFAULT_TIMEOUT_MS = 30_000
const MIN_TIMEOUT_MS = 100
const MAX_TIMEOUT_MS = 10 * 60 * 1_000
const CLOSED: GatewayCallError = { code: "unavailable", message: "Gateway broker is closed" }

function toCallError(error: unknown): GatewayCallError {
  if (!(error instanceof GatewayError)) {
    console.error("gateway call failed:", error)
    return { code: "internal_error", message: "Gateway call failed" }
  }

  const code: GatewayCallErrorCode =
    error.code === "not_found" || error.code === "invalid_request"
      ? error.code
      : error.code === "internal_error"
        ? "internal_error"
        : "unavailable"
  return { code, message: error.message }
}

export class GatewayBroker {
  private readonly handlers = new Map<string, AnyHandler>()
  private readonly pending = new Set<(outcome: GatewayCallOutcome) => void>()
  private readonly unsubscribe: () => void
  private closed = false

  constructor(events: EventBus, handlers: GatewayHandlers = {}) {
    this.register(handlers)
    this.unsubscribe = events.on(GATEWAY_CALL_CHANNEL, (data) => {
      const envelope = data as GatewayCallEnvelope | undefined

      if (!envelope?.call || typeof envelope.respond !== "function") return
      void this.invoke(envelope.call, envelope.timeoutMs, envelope.signal)
        .then((outcome) => envelope.respond(outcome))
        .catch((error: unknown) => console.error("gateway call response failed:", error))
    })
  }

  register(handlers: GatewayHandlers): void {
    for (const [op, handler] of Object.entries(handlers)) {
      if (this.handlers.has(op)) throw new Error(`Gateway call ${op} is already registered`)
      this.handlers.set(op, handler as AnyHandler)
    }
  }

  invoke<Op extends GatewayCall["op"]>(
    call: GatewayCallFor<Op>,
    timeoutMs?: number | null,
    signal?: AbortSignal,
  ): Promise<GatewayCallOutcome<Op>>
  async invoke(
    call: GatewayCall,
    timeoutMs?: number | null,
    signal?: AbortSignal,
  ): Promise<GatewayCallOutcome> {
    if (this.closed) return { ok: false, error: CLOSED }
    const handler = this.handlers.get(call.op)

    if (!handler)
      return {
        ok: false,
        error: { code: "unsupported", message: `Gateway does not support ${String(call.op)}` },
      }

    if (typeof call.sessionId !== "string" || !call.sessionId)
      return { ok: false, error: { code: "invalid_request", message: "sessionId is required" } }

    const budget = Number.isFinite(timeoutMs) ? timeoutMs! : DEFAULT_TIMEOUT_MS

    return new Promise<GatewayCallOutcome>((resolve) => {
      const cancel = new AbortController()
      const fail = (code: GatewayCallErrorCode, reason: string) =>
        settle({ ok: false, error: { code, message: `Gateway call ${call.op} ${reason}` } })
      const onAbort = () => fail("unavailable", "was aborted")
      const settle = (outcome: GatewayCallOutcome) => {
        if (!this.pending.delete(settle)) return
        clearTimeout(timer)
        signal?.removeEventListener("abort", onAbort)
        resolve(outcome)
        cancel.abort()
      }
      const timer =
        timeoutMs === null
          ? undefined
          : setTimeout(
              () => fail("timeout", "timed out"),
              Math.min(MAX_TIMEOUT_MS, Math.max(MIN_TIMEOUT_MS, budget)),
            )

      timer?.unref()
      this.pending.add(settle)
      signal?.addEventListener("abort", onAbort, { once: true })
      if (signal?.aborted) return onAbort()
      void Promise.resolve()
        .then(() => handler(call, cancel.signal))
        .then(
          (result) => settle({ ok: true, result }),
          (error: unknown) => settle({ ok: false, error: toCallError(error) }),
        )
    })
  }

  close(): void {
    this.closed = true
    this.unsubscribe()

    for (const settle of [...this.pending]) settle({ ok: false, error: CLOSED })
  }
}
