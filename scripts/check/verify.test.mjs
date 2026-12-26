import assert from "node:assert/strict"
import { mkdtempSync, rmSync, writeFileSync } from "node:fs"
import { constants, getPriority, tmpdir } from "node:os"
import { join } from "node:path"
import { after, describe, it } from "node:test"

import { createLedger, runMode, runPhases, runPool, stagePhases, withLock } from "./verify.mjs"

const temp = mkdtempSync(join(tmpdir(), "piggy-verify-test-"))

after(() => rmSync(temp, { recursive: true, force: true }))

describe("createLedger", () => {
  it("只认记过的内容，过期的清掉", () => {
    const ledger = createLedger(join(temp, "ledger"))

    ledger.add("a")
    assert.equal(ledger.has("a"), true)
    assert.equal(ledger.has("b"), false)
    ledger.prune(Date.now() + 15 * 24 * 60 * 60 * 1000)
    assert.equal(ledger.has("a"), false)
  })
})

describe("withLock", () => {
  it("同一时间只有一个在跑，出错也会放开", async () => {
    const file = join(temp, "busy.lock")
    const order = []
    const first = withLock(file, async () => {
      order.push("甲开始")
      await new Promise((done) => setTimeout(done, 50))
      order.push("甲结束")
      throw new Error("失败")
    })
    const second = withLock(file, async () => order.push("乙"))

    await assert.rejects(first, /失败/)
    await second
    assert.deepEqual(order, ["甲开始", "甲结束", "乙"])
  })

  it("持有者已经退出时接管", async () => {
    const file = join(temp, "stale.lock")

    writeFileSync(file, "999999999")
    assert.equal(await withLock(file, async () => "接管"), "接管")
  })
})

const step = (name, stage) => ({ name, args: [name], stage })
const execFailing =
  (...failing) =>
  async ([name]) => ({ code: failing.includes(name) ? 1 : 0, out: `${name} 输出`, ms: 1 })
const names = (results) => results.map((result) => result.name)

describe("runPool", () => {
  it("失败后不再派发，已在跑的照常结束并记账，没跑的单独列出", async () => {
    const passed = []
    const { promise, resolve: release } = Promise.withResolvers()
    const outcome = await runPool([step("慢"), step("坏"), step("丙"), step("丁")], ".", {
      limit: 2,
      onPass: ({ name }) => passed.push(name),
      onResult: ({ name }) => name === "坏" && release(),
      exec: async ([name]) => {
        if (name === "慢") await promise
        return { code: name === "坏" ? 1 : 0, out: "", ms: 1 }
      },
    })

    assert.deepEqual(names(outcome.results), ["慢", "坏"])
    assert.deepEqual(outcome.skipped, ["丙", "丁"])
    assert.deepEqual(passed, ["慢"])
  })
})

describe("runPhases", () => {
  const steps = [
    step("格式", "static"),
    step("类型甲", "typecheck"),
    step("类型乙", "typecheck"),
    step("测试", "test"),
  ]

  it("前一段失败时后面各段都不跑", async () => {
    const outcome = await runPhases(stagePhases(steps), ".", { exec: execFailing("格式") })

    assert.deepEqual(names(outcome.results), ["格式"])
    assert.deepEqual(outcome.skipped, ["类型甲", "类型乙", "测试"])
  })

  it("全跑模式下每段有失败也跑完", async () => {
    const outcome = await runPhases(stagePhases(steps), ".", {
      failFast: false,
      exec: execFailing("格式", "类型甲"),
    })

    assert.deepEqual(names(outcome.results), names(steps))
    assert.deepEqual(outcome.skipped, [])
  })

  it("安装或构建失败时全跑模式也停下，并保留完整输出", async () => {
    const [checks, ...rest] = stagePhases(steps)
    const build = { steps: [step("build")], required: true }
    const outcome = await runPhases([checks, build, ...rest], ".", {
      failFast: false,
      exec: execFailing("build"),
    })

    assert.deepEqual(names(outcome.results), ["格式", "build"])
    assert.equal(outcome.results[1].out, "build 输出")
    assert.deepEqual(outcome.skipped, ["类型甲", "类型乙", "测试"])
  })

  it("隔离目录只传给测试段", async () => {
    const seen = {}
    const phases = stagePhases(steps, { env: { A: "1" }, testEnv: { PIGGY_HOME: "home" } })

    await runPhases(phases, ".", {
      exec: async ([name], _cwd, env) => {
        seen[name] = env
        return { code: 0, out: "", ms: 1 }
      },
    })
    assert.deepEqual(seen["格式"], { A: "1" })
    assert.deepEqual(seen["类型甲"], { A: "1" })
    assert.deepEqual(seen["测试"], { A: "1", PIGGY_HOME: "home" })
  })

  it(
    "本机 Windows 检查段降优先级，跑测试前恢复",
    {
      skip: process.platform !== "win32" || Boolean(process.env.CI),
    },
    async () => {
      const original = getPriority()
      const seen = {}

      await runPhases(stagePhases(steps), ".", {
        exec: async ([name]) => {
          seen[name] = getPriority()
          return { code: 0, out: "", ms: 1 }
        },
      })
      assert.equal(seen["格式"], constants.priority.PRIORITY_BELOW_NORMAL)
      assert.equal(seen["测试"], original)
      assert.equal(getPriority(), original)
    },
  )
})

describe("runMode", () => {
  it("CI 等同于全跑加完整输出，本机按参数来", () => {
    assert.deepEqual(runMode([], { CI: "true" }), { all: true, verbose: true })
    assert.deepEqual(runMode([], { CI: "1" }), { all: true, verbose: true })
    assert.deepEqual(runMode([], { CI: "false" }), { all: false, verbose: false })
    assert.deepEqual(runMode([], { CI: "0" }), { all: false, verbose: false })
    assert.deepEqual(runMode([], {}), { all: false, verbose: false })
    assert.deepEqual(runMode(["--touched", "--all"], {}), { all: true, verbose: false })
    assert.deepEqual(runMode(["--verbose"], {}), { all: false, verbose: true })
  })
})
