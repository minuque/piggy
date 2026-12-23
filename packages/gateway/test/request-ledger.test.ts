import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { RequestLedger } from "../src/server/request-ledger.js"

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

const work = () => vi.fn(async () => {})

describe("RequestLedger", () => {
  it("同一请求执行中与完成后重发都只执行一次", async () => {
    let finish = () => {}
    const operation = vi.fn(() => new Promise<void>((resolve) => (finish = resolve)))
    const ledger = new RequestLedger()
    const first = ledger.run("s", "r", operation)
    const second = ledger.run("s", "r", operation)

    await vi.advanceTimersByTimeAsync(0)
    finish()
    await Promise.all([first, second])
    await ledger.run("s", "r", operation)
    expect(operation).toHaveBeenCalledTimes(1)
  })

  it("requestId 不同、会话不同或没带 requestId 都正常执行", async () => {
    const operation = work()
    const ledger = new RequestLedger()

    await ledger.run("s", "a", operation)
    await ledger.run("s", "b", operation)
    await ledger.run("t", "a", operation)
    await ledger.run("s", undefined, operation)
    await ledger.run("s", undefined, operation)
    expect(operation).toHaveBeenCalledTimes(5)
  })

  it("失败时并发重发拿到同一错误，之后同一 requestId 可以重试", async () => {
    const operation = vi.fn(async () => {})
    operation.mockRejectedValueOnce(new Error("busy"))
    const ledger = new RequestLedger()
    const results = await Promise.allSettled([
      ledger.run("s", "r", operation),
      ledger.run("s", "r", operation),
    ])

    expect(results.map((result) => result.status)).toEqual(["rejected", "rejected"])
    await ledger.run("s", "r", operation)
    expect(operation).toHaveBeenCalledTimes(2)
  })

  it("完成记录过期或超过上限后淘汰，执行中的不受影响", async () => {
    const operation = work()
    const ledger = new RequestLedger({ ttlMs: 1_000, maxSettled: 2 })
    let finish = () => {}
    const slow = vi.fn(() => new Promise<void>((resolve) => (finish = resolve)))
    const running = ledger.run("s", "slow", slow)

    for (const id of ["a", "b", "c"]) await ledger.run("s", id, operation)
    await ledger.run("s", "c", operation)
    expect(operation).toHaveBeenCalledTimes(3)
    await ledger.run("s", "a", operation)
    expect(operation).toHaveBeenCalledTimes(4)

    await vi.advanceTimersByTimeAsync(1_001)
    await ledger.run("s", "a", operation)
    expect(operation).toHaveBeenCalledTimes(5)

    const again = ledger.run("s", "slow", slow)
    finish()
    await Promise.all([running, again])
    expect(slow).toHaveBeenCalledTimes(1)
  })

  it("空的或过长的 requestId 拒绝", () => {
    const ledger = new RequestLedger()

    expect(() => ledger.run("s", "", work())).toThrow(/requestId/)
    expect(() => ledger.run("s", "x".repeat(129), work())).toThrow(/requestId/)
  })
})
