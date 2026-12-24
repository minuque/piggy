import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { matchesWorkingTree, pushedCommits } from "./pre-push.mjs"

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

describe("matchesWorkingTree", () => {
  it("只有提交就是 HEAD 且工作区干净才算一致", () => {
    assert.equal(matchesWorkingTree({ commit: A, head: A, status: "" }), true)
    assert.equal(matchesWorkingTree({ commit: A, head: A, status: " M a.go" }), false)
    assert.equal(matchesWorkingTree({ commit: A, head: B, status: "" }), false)
  })
})
