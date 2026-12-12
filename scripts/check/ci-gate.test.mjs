import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { failedTests, latestSettledRun } from "./ci-gate.mjs"

describe("latestSettledRun", () => {
  it("跳过运行中与取消的运行，取最近一次有结论的", () => {
    const runs = [
      { status: "in_progress", conclusion: "" },
      { status: "completed", conclusion: "cancelled" },
      { status: "completed", conclusion: "failure", headSha: "b" },
      { status: "completed", conclusion: "success", headSha: "a" },
    ]

    assert.equal(latestSettledRun(runs)?.headSha, "b")
  })

  it("没有已完成的运行时返回空", () => {
    assert.equal(latestSettledRun([{ status: "queued", conclusion: "" }]), undefined)
  })
})

describe("failedTests", () => {
  it("从 go test、vitest 与 node --test 的失败日志里提取测试名并去重", () => {
    const log = [
      "check (windows-latest)\tRun pnpm check\t2026-12-08T13:33:04Z --- FAIL: TestUserMessage (0.09s)",
      "\x1b[41m\x1b[1m FAIL \x1b[22m\x1b[49m @piggy/gateway test/pi-locator.test.ts > locateLocalPi > prefers env",
      "--- FAIL: TestUserMessage (0.09s)",
      "✖ 超长时拆成多条 (1.2ms)",
    ].join("\n")

    assert.deepEqual(failedTests(log), [
      "TestUserMessage",
      "test/pi-locator.test.ts > locateLocalPi > prefers env",
      "超长时拆成多条",
    ])
  })
})
