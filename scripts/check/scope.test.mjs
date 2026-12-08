import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { classifyTouched } from "./scope.mjs"

describe("classifyTouched", () => {
  it("只映射脏文件所属包", () => {
    const scope = classifyTouched(["packages/extensions/src/ask/index.ts"])
    assert.deepEqual(scope.packages, ["@piggy/extensions"])
    assert.equal(scope.escalate, false)
    assert.deepEqual(scope.lintFiles, ["packages/extensions/src/ask/index.ts"])
  })

  it("根配置改动升级全量 check", () => {
    assert.equal(classifyTouched([".oxlintrc.json"]).escalate, true)
    assert.equal(classifyTouched(["scripts/check/lint-ignores.mjs"]).escalate, true)
    assert.equal(classifyTouched([".oxfmtrc.json"]).escalate, true)
    assert.equal(classifyTouched(["package.json"]).escalate, true)
  })

  it("删除的包内路径仍映射到所属包", () => {
    const scope = classifyTouched(["packages/extensions/src/gone.ts"])
    assert.deepEqual(scope.packages, ["@piggy/extensions"])
    assert.deepEqual(scope.lintFiles, ["packages/extensions/src/gone.ts"])
    assert.deepEqual(scope.formatFiles, ["packages/extensions/src/gone.ts"])
  })

  it("scripts 目录改动单独标记，不映射到包", () => {
    const scope = classifyTouched(["scripts/check/scope.mjs"])
    assert.equal(scope.scripts, true)
    assert.deepEqual(scope.packages, [])
  })

  it("改上游包连带检查依赖它的包", () => {
    assert.deepEqual(classifyTouched(["packages/gateway/src/index.ts"]).packages, [
      "@piggy/gateway",
      "@piggy/desktop",
    ])
    assert.deepEqual(classifyTouched(["packages/protocol/src/wire.ts"]).packages, [
      "@piggy/protocol",
      "@piggy/gateway",
      "@piggy/desktop",
    ])
  })
})
