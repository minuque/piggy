import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import {
  GATEWAY_CALL_CHANNEL,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallFor,
  type GatewayCallOutcome,
  type GatewayCallResultFor,
} from "@piggy/protocol/source"

const TIMEOUT_MS = 30_000
const NO_ANSWER_GRACE_MS = 1_000

export async function callGateway<Op extends GatewayCall["op"]>(
  events: ExtensionAPI["events"],
  call: GatewayCallFor<Op>,
  signal?: AbortSignal,
  timeoutMs: number | null = TIMEOUT_MS,
): Promise<GatewayCallResultFor<Op>> {
  signal?.throwIfAborted()
  let resolve!: (outcome: GatewayCallOutcome) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<GatewayCallOutcome>((onResolve, onReject) => {
    resolve = onResolve
    reject = onReject
  })
  const onAbort = () => reject(signal?.reason)
  const timer =
    timeoutMs === null
      ? undefined
      : setTimeout(
          () => reject(new Error(`The piggy gateway did not answer ${call.op}`)),
          timeoutMs + NO_ANSWER_GRACE_MS,
        )

  timer?.unref()
  signal?.addEventListener("abort", onAbort, { once: true })

  try {
    events.emit(GATEWAY_CALL_CHANNEL, {
      call,
      timeoutMs,
      ...(signal ? { signal } : {}),
      respond: resolve,
    } satisfies GatewayCallEnvelope)
    const outcome = (await promise) as GatewayCallOutcome<Op>

    if (!outcome.ok) throw new Error(outcome.error.message)
    return outcome.result
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener("abort", onAbort)
  }
}
