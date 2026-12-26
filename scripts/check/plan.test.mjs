import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { listSteps, planSteps } from "./plan.mjs"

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
const manifest = {
  version: "1.0.0",
  scripts: { check: "old" },
  "lint-staged": { "*.go": "old" },
  devDependencies: { vitest: "1.0.0" },
}
const plan = (changed = {}, rootManifest = manifest) =>
  planSteps({
    tree: JSON.stringify([changed, rootManifest]),
    packages,
    rootManifest,
    oid: (path) => changed[path] ?? "same",
  })

const rank = (stage) => ["static", "typecheck", "test"].indexOf(stage)

function rerun(changed, rootManifest) {
  const before = new Set(plan().steps.map((step) => step.key))

  return plan(changed, rootManifest)
    .steps.filter((step) => !before.has(step.key) && /^(?:test|typecheck):@/.test(step.name))
    .map((step) => step.name)
}

describe("planSteps", () => {
  it("改扩展会重跑间接依赖它的网关，不碰无关的包", () => {
    assert.deepEqual(rerun({ "packages/extensions": "new" }), [
      "typecheck:@piggy/extensions",
      "typecheck:@piggy/gateway",
      "test:@piggy/extensions",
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

  it("根 package.json 只改任务脚本时包结果、安装和构建照用，整仓检查重跑", () => {
    for (const change of [{ scripts: { check: "new" } }, { "lint-staged": {} }]) {
      const changed = plan({}, { ...manifest, ...change })

      assert.deepEqual(rerun({}, { ...manifest, ...change }), [])
      assert.equal(changed.installKey, plan().installKey)
      assert.equal(changed.buildKey, plan().buildKey)
      assert.notEqual(changed.steps[0].key, plan().steps[0].key)
    }
  })

  it("根 package.json 的其他字段变了全部重跑", () => {
    const changes = [
      { version: "2.0.0" },
      { devDependencies: { vitest: "2.0.0" } },
      { overrides: { vite: "1.0.0" } },
    ]

    for (const change of changes) {
      const changed = plan({}, { ...manifest, ...change })

      assert.equal(rerun({}, { ...manifest, ...change }).length, 9)
      assert.notEqual(changed.installKey, plan().installKey)
      assert.notEqual(changed.buildKey, plan().buildKey)
    }
  })

  it("扩展构建脚本变了，扩展和依赖它的网关重跑", () => {
    const changed = { "scripts/build-extensions.mjs": "new" }

    assert.deepEqual(rerun(changed), [
      "typecheck:@piggy/extensions",
      "typecheck:@piggy/gateway",
      "test:@piggy/extensions",
      "test:@piggy/gateway",
    ])
    assert.notEqual(plan(changed).buildKey, plan().buildKey)
  })
})

describe("listSteps", () => {
  it("测试按依赖顺序排，未登记的包按字母排最后，画板测试归脚本测试", () => {
    const names = ["zeta", "gateway", "board-ui", "desktop", "alpha", "extensions"]
    const steps = listSteps([...names, "environment", "protocol"].map((name) => pkg(name)))

    assert.deepEqual(
      steps.filter((step) => step.stage === "test").map((step) => step.pkg),
      ["protocol", "environment", "extensions", "desktop", "gateway", "alpha", "zeta"].map(
        (name) => `@piggy/${name}`,
      ),
    )
  })

  it("先整仓检查，再类型检查，最后测试", () => {
    const stages = listSteps(packages).map((step) => step.stage)

    assert.deepEqual([...new Set(stages)], ["static", "typecheck", "test"])
    assert.deepEqual(
      stages,
      stages.toSorted((a, b) => rank(a) - rank(b)),
    )
  })
})
