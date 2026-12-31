import { randomUUID } from "node:crypto"
import type { EventBus } from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  HOST_EVENT_CHANNEL,
  hostCallCapability,
  type HostCall,
  type HostCallEnvelope,
  type HostCallOutcome,
  type HostCapability,
  type HostError,
  type HostEvent,
  type ServerMessage,
} from "@piggy/protocol"

export interface HostConnection {
  readonly sessionIds: Set<string>
  readonly closed: boolean
  readonly ready: boolean
  send(message: ServerMessage): void
}

interface PendingHostCall {
  connection: HostConnection
  timer: ReturnType<typeof setTimeout>
  resolve(outcome: HostCallOutcome): void
}

const DEFAULT_TIMEOUT_MS = 30_000
const WAIT_TIMEOUT_GRACE_MS = 5_000
const MAX_TIMEOUT_MS = 10 * 60 * 1_000

const WAITING_OPS = new Set<HostCall["op"]>([
  "terminal.open",
  "terminal.send",
  "terminal.read",
  "browser.wait",
  "browser.act",
])

function isCapability(value: unknown): value is HostCapability {
  return value === "terminal" || value === "browser" || value === "board" || value === "svg"
}

export class HostBroker {
  private readonly hosts = new Map<HostConnection, Set<HostCapability>>()
  private readonly pending = new Map<string, PendingHostCall>()
  private unsubscribeBus: (() => void) | undefined
  private closed = false

  constructor(private readonly events?: EventBus) {
    if (events) {
      this.unsubscribeBus = events.on(HOST_CALL_CHANNEL, (data) => {
        const envelope = data as HostCallEnvelope

        if (!envelope || typeof envelope.respond !== "function" || !envelope.call) return
        void this.invoke(envelope.call, envelope.timeoutMs).then((outcome) => {
          envelope.respond(outcome)
        })
      })
    }
  }

  register(connection: HostConnection, capabilities: readonly unknown[] | undefined): void {
    const valid = new Set<HostCapability>()

    for (const item of capabilities ?? []) if (isCapability(item)) valid.add(item)

    if (valid.size === 0) {
      this.hosts.delete(connection)
      return
    }

    this.hosts.delete(connection)
    this.hosts.set(connection, valid)
  }

  unregister(connection: HostConnection): void {
    this.hosts.delete(connection)
    this.failConnection(connection, {
      code: "unavailable",
      message: "Desktop host disconnected",
    })
  }

  hasCapability(capability: HostCapability): boolean {
    for (const [connection, caps] of this.hosts)
      if (!connection.closed && connection.ready && caps.has(capability)) return true
    return false
  }

  resolveResponse(
    connection: HostConnection,
    message:
      | { id: string; ok: true; result: Extract<HostCallOutcome, { ok: true }>["result"] }
      | { id: string; ok: false; error: HostError },
  ): void {
    const entry = this.pending.get(message.id)

    if (!entry || entry.connection !== connection) return
    clearTimeout(entry.timer)
    this.pending.delete(message.id)
    entry.resolve(
      message.ok ? { ok: true, result: message.result } : { ok: false, error: message.error },
    )
  }

  handleEvent(event: HostEvent): void {
    if (this.closed) return
    this.events?.emit(HOST_EVENT_CHANNEL, event)
  }

  invoke(call: HostCall, timeoutMs?: number): Promise<HostCallOutcome> {
    if (this.closed) {
      return Promise.resolve({
        ok: false,
        error: { code: "unavailable", message: "Gateway host broker is closed" },
      })
    }

    const capability = hostCallCapability(call)
    const target = this.pickHost(capability, call.sessionId)

    if (!target) {
      return Promise.resolve({
        ok: false,
        error: {
          code: "unavailable",
          message: `No desktop host with ${capability} capability is connected`,
        },
      })
    }

    const waitBudget =
      WAITING_OPS.has(call.op) &&
      "timeoutMs" in call &&
      typeof call.timeoutMs === "number" &&
      call.timeoutMs > 0
        ? call.timeoutMs + WAIT_TIMEOUT_GRACE_MS
        : DEFAULT_TIMEOUT_MS
    const effectiveTimeout = Math.min(Math.max(timeoutMs ?? waitBudget, 1_000), MAX_TIMEOUT_MS)
    const id = `host-${randomUUID()}`

    return new Promise<HostCallOutcome>((resolve) => {
      const timer = setTimeout(() => {
        if (!this.pending.delete(id)) return
        resolve({
          ok: false,
          error: { code: "timeout", message: `Host call ${call.op} timed out` },
        })
      }, effectiveTimeout)

      timer.unref()
      this.pending.set(id, { connection: target, timer, resolve })
      target.send({ type: "host_request", id, call })
    })
  }

  close(): void {
    this.closed = true
    this.unsubscribeBus?.()
    this.unsubscribeBus = undefined
    this.hosts.clear()

    for (const [id, entry] of this.pending) {
      clearTimeout(entry.timer)
      this.pending.delete(id)
      entry.resolve({
        ok: false,
        error: { code: "unavailable", message: "Gateway host broker closed" },
      })
    }
  }

  private pickHost(capability: HostCapability, sessionId: string): HostConnection | undefined {
    let fallback: HostConnection | undefined

    for (const [connection, caps] of this.hosts) {
      if (connection.closed || !connection.ready || !caps.has(capability)) continue

      if (connection.sessionIds.has(sessionId)) return connection
      fallback = connection
    }

    return fallback
  }

  private failConnection(connection: HostConnection, error: HostError): void {
    for (const [id, entry] of this.pending) {
      if (entry.connection !== connection) continue
      clearTimeout(entry.timer)
      this.pending.delete(id)
      entry.resolve({ ok: false, error })
    }
  }
}
