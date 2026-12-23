import { GatewayError } from "../core/runtime-types.js"

const TTL_MS = 10 * 60 * 1_000
const MAX_SETTLED = 256
const MAX_ID_CHARS = 128

export class RequestLedger {
  private readonly running = new Map<string, Promise<void>>()
  private readonly settled = new Map<string, number>()

  constructor(
    private readonly limits: { ttlMs: number; maxSettled: number } = {
      ttlMs: TTL_MS,
      maxSettled: MAX_SETTLED,
    },
  ) {}

  run(
    sessionId: string,
    requestId: string | undefined,
    operation: () => Promise<void>,
  ): Promise<void> {
    if (requestId === undefined) return operation()

    if (typeof requestId !== "string" || !requestId || requestId.length > MAX_ID_CHARS)
      throw new GatewayError(
        "invalid_request",
        `requestId must have 1 to ${MAX_ID_CHARS} characters`,
      )
    const key = JSON.stringify([sessionId, requestId])
    const current = this.running.get(key)

    if (current) return current
    this.prune()

    if (this.settled.has(key)) return Promise.resolve()
    const run = this.track(key, operation)

    this.running.set(key, run)
    return run
  }

  private async track(key: string, operation: () => Promise<void>): Promise<void> {
    await Promise.resolve()

    try {
      await operation()
      this.settled.set(key, Date.now() + this.limits.ttlMs)
      this.prune()
    } finally {
      this.running.delete(key)
    }
  }

  private prune(): void {
    const now = Date.now()

    for (const [key, expiresAt] of this.settled) {
      if (expiresAt > now && this.settled.size <= this.limits.maxSettled) break
      this.settled.delete(key)
    }
  }
}
