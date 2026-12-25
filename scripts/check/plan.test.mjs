import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { planSteps } from "./plan.mjs"

const pkg = (name, dependencies = [], scripts = { typecheck: "tsc", test: "vitest" }) => ({
  name: `@piggy/${name}`,
  dir: `packages/${name}`,
  scripts,
  dependencies: Object.fromEntries(dependencies.map((item) => [`@piggy/${item}`, "workspace:*"])),
})
const packages = [
  pkg("protocol"),
  pkg("extensions", ["protocol"]),
  pkg("gateway", ["extensions"]),
  pkg("desktop"),
  pkg("web", [], { typecheck: "tsc" }),
]
const plan = (changed = {}) =>
  planSteps({ tree: JSON.stringify(changed), packages, oid: (path) => changed[path] ?? "same" })

function rerun(changed) {
  const before = new Set(plan().steps.map((step) => step.key))

  return plan(changed)
    .steps.filter((step) => !before.has(step.key) && /^(?:test|typecheck):@/.test(step.name))
    .map((step) => step.name)
}

describe("planSteps", () => {
  it("改扩展会重跑间接依赖它的网关，不碰无关的包", () => {
    assert.deepEqual(rerun({ "packages/extensions": "new" }), [
      "typecheck:@piggy/extensions",
      "test:@piggy/extensions",
      "typecheck:@piggy/gateway",
      "test:@piggy/gateway",
    ])
    assert.deepEqual(rerun({ "packages/desktop": "new" }), [
      "typecheck:@piggy/desktop",
      "test:@piggy/desktop",
    ])
  })

  it("锁文件变了全部重跑；只改文档时包的结果照用，整仓检查重跑", () => {
    assert.equal(rerun({ "pnpm-lock.yaml": "new" }).length, 9)
    assert.deepEqual(rerun({ docs: "new" }), [])
    const old = new Set(plan().steps.map((step) => step.key))

    assert.ok(
      plan({ docs: "new" }).steps.some((step) => step.name === "repo-rules" && !old.has(step.key)),
    )
  })

  it("协议变了要重新构建扩展，网关变了不用", () => {
    assert.notEqual(plan({ "packages/protocol": "new" }).buildKey, plan().buildKey)
    assert.equal(plan({ "packages/gateway": "new" }).buildKey, plan().buildKey)
    assert.equal(plan({ "packages/protocol": "new" }).installKey, plan().installKey)
  })
})
