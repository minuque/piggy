import assert from "node:assert/strict"
import { mkdtempSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { after, describe, it } from "node:test"

import { createLedger, withLock } from "./verify.mjs"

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
