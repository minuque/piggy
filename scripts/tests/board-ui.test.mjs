import assert from "node:assert/strict"
import { readdir, readFile } from "node:fs/promises"
import { join } from "node:path"
import { describe, it } from "node:test"

import { outDir, SOURCE_HASH_FILE, sourceHash } from "../../apps/board-ui/build.mjs"
import { mergeElements } from "../../apps/board-ui/src/merge.ts"

const item = (id, version = 1, versionNonce = version) => ({ id, version, versionNonce })
const baseOf = (...items) => new Map(items.map((entry) => [entry.id, entry]))
const print = (items) => items.map((entry) => `${entry.id}${entry.version}`)

describe("画板前端产物", () => {
  it("和源码一致；不一致时跑 pnpm --filter @piggy/board-ui build", async () => {
    assert.equal(
      (await readFile(join(outDir, SOURCE_HASH_FILE), "utf8")).trim(),
      await sourceHash(),
    )
  })

  it("不含远程字体地址，CSP 只放行本地", async () => {
    const names = await readdir(outDir, { recursive: true })

    for (const name of names.filter((entry) => /\.(?:js|css|html)$/.test(entry)))
      assert.doesNotMatch(await readFile(join(outDir, name), "utf8"), /esm\.sh|unpkg\.com/, name)
    assert.doesNotMatch(await readFile(join(outDir, "index.html"), "utf8"), /https?:/)
  })
})

describe("mergeElements", () => {
  it("两边各改各的都保留", () => {
    const merged = mergeElements(
      baseOf(item("a"), item("b")),
      [item("a", 2), item("b"), item("mine")],
      [item("a"), item("b", 3), item("theirs")],
    )

    assert.deepEqual(print(merged), ["a2", "b3", "theirs1", "mine1"])
  })

  it("一边删掉、另一边没动就删；另一边改过就留", () => {
    const base = baseOf(item("a"), item("b"))

    assert.deepEqual(print(mergeElements(base, [item("a")], [item("a"), item("b")])), ["a1"])
    assert.deepEqual(print(mergeElements(base, [item("a"), item("b")], [item("a")])), ["a1"])
    assert.deepEqual(print(mergeElements(base, [item("a"), item("b", 2)], [item("a")])), [
      "a1",
      "b2",
    ])
    assert.deepEqual(print(mergeElements(base, [item("a")], [item("a"), item("b", 2)])), [
      "a1",
      "b2",
    ])
  })

  it("同一个元素两边都改，留版本大的", () => {
    const base = baseOf(item("a"))

    assert.deepEqual(print(mergeElements(base, [item("a", 5)], [item("a", 3)])), ["a5"])
    assert.deepEqual(print(mergeElements(base, [item("a", 2)], [item("a", 3)])), ["a3"])
  })
})
