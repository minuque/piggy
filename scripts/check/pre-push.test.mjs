import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { pushedCommits, verifyCommits } from "./pre-push.mjs"

const A = "a".repeat(40)
const B = "b".repeat(40)
const NONE = "0".repeat(40)

describe("pushedCommits", () => {
  it("取每个引用要推送的提交，去重并忽略删除分支", () => {
    const input = [
      `refs/heads/main ${A} refs/heads/main ${B}`,
      `refs/heads/copy ${A} refs/heads/copy ${NONE}`,
      `(delete) ${NONE} refs/heads/old ${B}`,
      "",
    ].join("\n")

    assert.deepEqual(pushedCommits(input), [A])
  })

  it("没有要推送的引用时返回空", () => {
    assert.deepEqual(pushedCommits(""), [])
  })
})

describe("verifyCommits", () => {
  it("前一个提交没过就不再校验后面的", async () => {
    const exitCode = process.exitCode
    const seen = []

    try {
      await verifyCommits(["甲", "乙", "丙"], async (commit) => {
        seen.push(commit)
        if (commit === "乙") process.exitCode = 1
      })
    } finally {
      process.exitCode = exitCode
    }
    assert.deepEqual(seen, ["甲", "乙"])
  })

  it("校验抛错时停下并把错误交给调用方", async () => {
    const seen = []

    await assert.rejects(
      verifyCommits(["甲", "乙"], async (commit) => {
        seen.push(commit)
        throw new Error("坏了")
      }),
      /坏了/,
    )
    assert.deepEqual(seen, ["甲"])
  })
})
