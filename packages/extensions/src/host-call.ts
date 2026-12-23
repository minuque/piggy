import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  type HostCall,
  type HostCallEnvelope,
  type HostCallOutcome,
  type HostCallResultFor,
} from "@piggy/protocol/source"

const TIMEOUT_MS = 30_000
const NO_ANSWER_GRACE_MS = 2_000

export async function callHost<Op extends HostCall["op"]>(
  events: ExtensionAPI["events"],
  call: Extract<HostCall, { op: Op }>,
  {
    label,
    unavailable,
    signal,
    waitMs = 0,
  }: { label: string; unavailable: string; signal?: AbortSignal | undefined; waitMs?: number },
): Promise<HostCallResultFor<Op>> {
  signal?.throwIfAborted()
  let resolve!: (outcome: HostCallOutcome) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<HostCallOutcome>((onResolve, onReject) => {
    resolve = onResolve
    reject = onReject
  })
  const timeoutMs = TIMEOUT_MS + waitMs
  const onAbort = () => reject(signal?.reason)
  const timer = setTimeout(
    () => resolve({ ok: false, error: { code: "unavailable", message: unavailable } }),
    timeoutMs + NO_ANSWER_GRACE_MS,
  )

  timer.unref()
  signal?.addEventListener("abort", onAbort, { once: true })

  try {
    events.emit(HOST_CALL_CHANNEL, {
      call,
      timeoutMs,
      respond: resolve,
    } satisfies HostCallEnvelope)
    const outcome = (await promise) as HostCallOutcome<Op>

    if (!outcome.ok) {
      const { code, message } = outcome.error
      throw new Error(`${label} ${code}: ${code === "unavailable" ? unavailable : message}`)
    }
    return outcome.result
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener("abort", onAbort)
  }
}
