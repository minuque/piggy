import { afterEach, describe, expect, it, vi } from "vitest"
import { extractToolTarget, RunProgressTracker } from "../src/server/run-progress.js"

afterEach(() => {
  vi.useRealTimers()
})

describe("extractToolTarget", () => {
  it("优先提取文件路径、命令首行与查询词", () => {
    expect(extractToolTarget({ file_path: "src/a.ts", content: "ignored" })).toBe("src/a.ts")
    expect(extractToolTarget({ filePath: "src/b.ts", query: "ignored" })).toBe("src/b.ts")
    expect(extractToolTarget({ path: "src/c.ts" })).toBe("src/c.ts")
    expect(extractToolTarget({ command: "\n  git status\necho hi" })).toBe("git status")
    expect(extractToolTarget({ query: "hello world" })).toBe("hello world")
    expect(extractToolTarget({ paths: ["first.ts", "second.ts"] })).toBe("first.ts")
    expect(extractToolTarget({ custom: "fallback" })).toBe("fallback")
    expect(extractToolTarget({})).toBeUndefined()
    expect(extractToolTarget(null)).toBeUndefined()
  })

  it("截断到 200 字", () => {
    const long = "a".repeat(250)
    expect(extractToolTarget({ path: long })).toHaveLength(200)
    expect(extractToolTarget({ path: long })).toBe("a".repeat(200))
  })
})

describe("RunProgressTracker", () => {
  it("最多保留最近 5 条步骤", () => {
    vi.useFakeTimers()
    const emits: string[] = []
    const tracker = new RunProgressTracker((id) => emits.push(id))

    for (let i = 1; i <= 8; i += 1) {
      tracker.record("s1", { tool: "read", target: `f${i}.ts`, at: i })
    }

    expect(tracker.get("s1")?.steps.map((s) => s.target)).toEqual([
      "f4.ts",
      "f5.ts",
      "f6.ts",
      "f7.ts",
      "f8.ts",
    ])
    expect(emits).toEqual(["s1"])
    vi.advanceTimersByTime(500)
    expect(emits).toEqual(["s1", "s1"])
    tracker.clearAll()
  })

  it("500ms 内合并广播，重复且无变化不发", () => {
    vi.useFakeTimers()
    const emits: Array<{ id: string; last?: string | undefined }> = []
    const tracker = new RunProgressTracker((id) => {
      emits.push({ id, last: tracker.get(id)?.steps.at(-1)?.target })
    })

    tracker.record("s1", { tool: "read", target: "a.ts", at: 1 })
    tracker.record("s1", { tool: "read", target: "a.ts", at: 2 })
    expect(emits).toEqual([{ id: "s1", last: "a.ts" }])

    vi.advanceTimersByTime(100)
    tracker.record("s1", { tool: "read", target: "b.ts", at: 3 })
    vi.advanceTimersByTime(100)
    tracker.record("s1", { tool: "grep", target: "foo", at: 4 })
    expect(emits).toHaveLength(1)

    vi.advanceTimersByTime(299)
    expect(emits).toHaveLength(1)
    vi.advanceTimersByTime(1)
    expect(emits).toEqual([
      { id: "s1", last: "a.ts" },
      { id: "s1", last: "foo" },
    ])

    vi.advanceTimersByTime(1000)
    expect(emits).toHaveLength(2)
    tracker.clearAll()
  })

  it("clear 清掉内存并取消待发定时器", () => {
    vi.useFakeTimers()
    const emits: string[] = []
    const tracker = new RunProgressTracker((id) => emits.push(id))

    tracker.record("s1", { tool: "read", target: "a.ts", at: 1 })
    tracker.record("s1", { tool: "read", target: "b.ts", at: 2 })
    tracker.clear("s1")

    expect(tracker.get("s1")).toBeUndefined()
    vi.advanceTimersByTime(1000)
    expect(emits).toEqual(["s1"])
  })
})
