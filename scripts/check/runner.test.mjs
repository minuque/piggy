import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { reportResults, splitCommandArgs, statusLine } from "./runner.mjs"

describe("splitCommandArgs", () => {
  it("文件少时保持一条命令", () => {
    assert.deepEqual(splitCommandArgs(["exec", "oxfmt"], ["a.ts", "b.ts"], 100), [
      ["exec", "oxfmt", "a.ts", "b.ts"],
    ])
  })

  it("超过长度上限时拆成多条，文件不重不漏且顺序不变", () => {
    const files = ["apps/web/src/alpha.ts", "apps/web/src/beta.ts", "apps/web/src/gamma.ts"]
    const chunks = splitCommandArgs(["exec", "eslint"], files, 40)

    assert.ok(chunks.length > 1)
    assert.deepEqual(
      chunks.flatMap((chunk) => chunk.slice(2)),
      files,
    )

    for (const chunk of chunks) assert.ok(chunk.join(" ").length <= 40)
  })

  it("单个文件超长也保留在自己的命令里", () => {
    const chunks = splitCommandArgs(["exec"], ["x".repeat(50)], 10)

    assert.deepEqual(chunks, [["exec", "x".repeat(50)]])
  })
})

describe("reportResults", () => {
  const passed = { name: "格式", code: 0, out: "很长的正文", ms: 1200 }
  const failed = { name: "测试", code: 1, out: "✖ 坏了\n", ms: 3000 }
  const capture = (t, results, summary) => {
    const lines = []
    const exitCode = process.exitCode

    t.mock.method(console, "log", (line) => lines.push(line))
    t.mock.method(console, "error", (line) => lines.push(line))
    try {
      reportResults("check", results, summary)
      return { text: lines.join("\n"), exitCode: process.exitCode }
    } finally {
      process.exitCode = exitCode
    }
  }

  it("默认只展开失败的步骤，并列出未运行的和总耗时", (t) => {
    const { text, exitCode } = capture(t, [passed, failed], { skipped: ["甲", "乙"], ms: 12_300 })

    assert.doesNotMatch(text, /很长的正文/)
    assert.match(text, /✖ 坏了/)
    assert.match(text, /未运行: 甲, 乙\ncheck failed: 测试 \(12\.3s\)$/)
    assert.equal(exitCode, 1)
  })

  it("完整输出时通过的步骤也展开", (t) => {
    const { text } = capture(t, [passed], { verbose: true, ms: 4200 })

    assert.match(text, /很长的正文/)
    assert.match(text, /check passed \(4\.2s\)$/)
  })

  it("状态行带结果和耗时", () => {
    assert.equal(statusLine(passed), "✓ 格式 (1.2s)")
    assert.equal(statusLine(failed), "✗ 测试 (3.0s)")
  })
})
