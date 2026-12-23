import { GatewayError } from "../core/runtime-types.js"

const TTL_MS = 10 * 60 * 1_000
const MAX_SETTLED = 256
const MAX_ID_CHARS = 128

export interface RequestLedgerLimits {
  ttlMs: number
  maxSettled: number
  maxIdChars?: number
}

export class RequestLedger<T = void> {
  private readonly running = new Map<string, Promise<T>>()
  private readonly settled = new Map<string, { expiresAt: number; value: T }>()

  constructor(
    private readonly limits: RequestLedgerLimits = { ttlMs: TTL_MS, maxSettled: MAX_SETTLED },
  ) {}

  run(sessionId: string, requestId: string | undefined, operation: () => Promise<T>): Promise<T> {
    if (requestId === undefined) return operation()
    const maxIdChars = this.limits.maxIdChars ?? MAX_ID_CHARS

    if (typeof requestId !== "string" || !requestId || requestId.length > maxIdChars)
      throw new GatewayError("invalid_request", `requestId must have 1 to ${maxIdChars} characters`)
    const key = JSON.stringify([sessionId, requestId])
    const current = this.running.get(key)

    if (current) return current
    this.prune()
    const done = this.settled.get(key)

    if (done) return Promise.resolve(done.value)
    const run = this.track(key, operation)

    this.running.set(key, run)
    return run
  }

  private async track(key: string, operation: () => Promise<T>): Promise<T> {
    await Promise.resolve()

    try {
      const value = await operation()

      this.settled.set(key, { expiresAt: Date.now() + this.limits.ttlMs, value })
      this.prune()
      return value
    } finally {
      this.running.delete(key)
    }
  }

  private prune(): void {
    const now = Date.now()

    for (const [key, { expiresAt }] of this.settled) {
      if (expiresAt > now && this.settled.size <= this.limits.maxSettled) break
      this.settled.delete(key)
    }
  }
}
