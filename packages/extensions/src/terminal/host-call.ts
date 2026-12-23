import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  type HostCall,
  type HostCallEnvelope,
  type HostCallOutcome,
  type HostCallResultFor,
  type HostError,
} from "@piggy/protocol/source"

const TIMEOUT_MS = 30_000
const NO_ANSWER_GRACE_MS = 2_000

type TerminalCall = Extract<HostCall, { op: `terminal.${string}` }>

const UNAVAILABLE: HostError = {
  code: "unavailable",
  message: "The piggy desktop window is not connected. Use bash for one-shot commands meanwhile",
}

function toError(error: HostError): Error {
  const { code, message } = error.code === "unavailable" ? UNAVAILABLE : error
  return new Error(`Terminal ${code}: ${message}`)
}

export async function callTerminal<Op extends TerminalCall["op"]>(
  events: ExtensionAPI["events"],
  call: Extract<TerminalCall, { op: Op }>,
  signal?: AbortSignal,
): Promise<HostCallResultFor<Op>> {
  signal?.throwIfAborted()
  let resolve!: (outcome: HostCallOutcome) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<HostCallOutcome>((onResolve, onReject) => {
    resolve = onResolve
    reject = onReject
  })
  const waitMs = "timeoutMs" in call ? (call.timeoutMs ?? 0) : 0
  const timeoutMs = TIMEOUT_MS + waitMs
  const onAbort = () => reject(signal?.reason)
  const timer = setTimeout(
    () => resolve({ ok: false, error: UNAVAILABLE }),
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

    if (!outcome.ok) throw toError(outcome.error)
    return outcome.result
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener("abort", onAbort)
  }
}
