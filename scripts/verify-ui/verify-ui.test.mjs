import assert from "node:assert/strict"
import { mkdtempSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { describe, it } from "node:test"
import vm from "node:vm"

import { clickPoint, findByText } from "./app.mjs"
import { changeLabel, diffPixels, renderReviewHtml } from "./review-html.mjs"
import {
  appArgs,
  baselineMatchesHead,
  captureKey,
  expandTargets,
  parseOptions,
  pngSize,
  supportedFeatures,
  wantedFeatures,
} from "./verify-ui.mjs"

const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
)
const ALL = ["width", "height", "scale", "freeze-time", "no-state", "headless"]

function reviewData(html) {
  return JSON.parse(html.match(/id="review-data">(.*?)<\/script>/s)[1])
}

describe("parseOptions", () => {
  it("默认拍 full 的深浅两张", () => {
    const options = parseOptions([])
    assert.deepEqual(options.scenarios, ["full"])
    assert.deepEqual(options.themes, ["light", "dark"])
    assert.deepEqual([options.width, options.height, options.scale], [1440, 900, 2])
    assert.equal(options.review, false)
  })

  it("场景可逗号分隔也可重复，并去重", () => {
    const options = parseOptions(["--", "--scenario", "full,home", "--scenario=empty,home"])
    assert.deepEqual(options.scenarios, ["full", "home", "empty"])
  })

  it("交互步骤保持命令行里的先后顺序", () => {
    const { steps } = parseOptions(["--wait-text", "a", "--press", "b", "--wait-text", "c"])
    assert.deepEqual(steps, [
      { action: "wait-text", value: "a" },
      { action: "press", value: "b" },
      { action: "wait-text", value: "c" },
    ])
  })

  it("多个尺寸可逗号分隔也可重复，并去重", () => {
    const { sizes } = parseOptions(["--size", "1200x800,800x560", "--size", "800x560"])
    assert.deepEqual(sizes, [
      { width: 1200, height: 800 },
      { width: 800, height: 560 },
    ])
  })

  it("单尺寸沿用场景名，多尺寸每组单独成条", () => {
    const [only] = expandTargets(parseOptions([]))
    assert.deepEqual([only.id, only.suffix], ["full", ""])
    const targets = expandTargets(
      parseOptions(["--scenario", "full,home", "--size", "1200x800,800x560"]),
    )
    assert.deepEqual(
      targets.map(({ id }) => id),
      ["full@1200x800", "full@800x560", "home@1200x800", "home@800x560"],
    )
    assert.equal(targets[1].suffix, " (800×560)")
    assert.deepEqual([targets[1].options.width, targets[1].options.height], [800, 560])
  })

  it("--diff 一定生成 review", () => assert.equal(parseOptions(["--diff"]).review, true))

  it("拒绝无效取值和冲突的模式", () => {
    assert.throws(() => parseOptions(["--size", "1200"]), /1440x900/)
    assert.throws(() => parseOptions(["--size", "0x800"]), /1440x900/)
    assert.throws(() => parseOptions(["--size", "1200x800,"]), /1440x900/)
    assert.throws(() => parseOptions(["--keep-open", "--size", "1200x800,800x560"]), /一个尺寸/)
    assert.throws(() => parseOptions(["--scale", "5"]), /scale/)
    assert.throws(() => parseOptions(["--themes", "light,blue"]), /blue/)
    assert.throws(() => parseOptions(["--update", "later"]), /later/)
    assert.throws(() => parseOptions(["--scenario", ""]), /不能为空/)
    assert.throws(() => parseOptions(["--base", "HEAD~1"]), /--diff/)
    assert.throws(() => parseOptions(["--baseline", "--diff"]), /只能选一个/)
    assert.throws(() => parseOptions(["--keep-open", "--scenario", "full,home"]), /一个场景/)
    assert.throws(() => parseOptions(["--unknown"]))
  })
})

describe("captureKey", () => {
  const key = (argv, features = ALL) => captureKey(parseOptions(argv), "full", features, "win32")

  it("同样的画面条件得到同一个 key，与主题、模式和参数顺序无关", () => {
    assert.equal(key(["--baseline"]), key(["--diff", "--themes", "dark"]))
    assert.equal(key([]), key([], [...ALL].reverse()))
    assert.equal(key([]), key(["--update", "none"]))
  })

  it("影响画面的条件变了 key 就变", () => {
    const keys = [
      key([]),
      key(["--size", "1000x800"]),
      key(["--scale", "1"]),
      key(["--session", "s-rich"]),
      key(["--update", "available"]),
      key(["--press", "a"]),
      key(["--click-text", "a"]),
      key(["--press", "a", "--press", "b"]),
      key(["--press", "b", "--press", "a"]),
      key([], ["width"]),
      key([], wantedFeatures({ visible: true })),
      captureKey(parseOptions([]), "home", ALL, "win32"),
      captureKey(parseOptions([]), "full", ALL, "darwin"),
    ]
    assert.equal(new Set(keys).size, keys.length)
  })
})

describe("designlab 参数", () => {
  it("旧提交没有的 flag 不传", () => {
    const options = parseOptions(["--session", "s-rich"])
    assert.deepEqual(supportedFeatures('flag.IntVar(&w, "width", 0, "")'), ["width"])
    assert.deepEqual(appArgs(options, "full", "dark", []), [
      "-scenario",
      "full",
      "-theme",
      "dark",
      "-session",
      "s-rich",
    ])
    assert.ok(appArgs(options, "full", "dark", ALL).includes("-freeze-time"))
  })

  it("默认离屏，--visible 和 --keep-open 开真实窗口", () => {
    const args = (argv) => {
      const options = parseOptions(argv)
      return appArgs(options, "full", "light", wantedFeatures(options))
    }
    assert.ok(args([]).includes("-headless"))
    assert.ok(!args(["--visible"]).includes("-headless"))
    assert.ok(!args(["--keep-open"]).includes("-headless"))
  })

  it("按文字找元素时完全匹配优先，跳过屏幕外的", () => {
    const bounds = { width: 10, height: 10 }
    const nodes = [
      { id: "1", label: "设置", bounds, states: ["offscreen"] },
      { id: "2", label: "打开设置", bounds },
      { id: "3", label: "设置", bounds },
    ]
    assert.equal(findByText(nodes, "设置").id, "3")
    assert.equal(findByText(nodes, "打开").id, "2")
    assert.equal(findByText(nodes, "没有"), undefined)
  })

  it("放大截图时点击坐标跟着换算，否则会点到别的元素", () => {
    const bounds = { x: 100, y: 40, width: 20, height: 10 }
    assert.deepEqual(clickPoint(bounds, 1), { x: 110, y: 45 })
    assert.deepEqual(clickPoint(bounds, 2), { x: 220, y: 90 })
  })

  it("读出 PNG 尺寸", () => assert.deepEqual(pngSize(PNG), { width: 1, height: 1 }))

  it("HEAD 前进后旧 baseline 不再命中", () => {
    assert.equal(baselineMatchesHead({ head: "abc123" }, "abc123"), true)
    assert.equal(baselineMatchesHead({ head: "abc123" }, "def456"), false)
    assert.equal(baselineMatchesHead({}, "def456"), false)
  })
})

describe("renderReviewHtml", () => {
  const src = `data:image/png;base64,${PNG.toString("base64")}`
  const single = { items: [{ id: "a", title: "A", after: { dark: src } }] }

  it("有 Before 时把相对和绝对路径都嵌成 data URI", () => {
    const dir = mkdtempSync(join(tmpdir(), "verify-ui-"))
    try {
      writeFileSync(join(dir, "a.png"), PNG)
      const shots = { light: "a.png", dark: join(dir, "a.png") }
      const html = renderReviewHtml(
        { title: "T", items: [{ id: "a", title: "A", before: shots, after: shots }] },
        { baseDir: dir },
      )
      assert.deepEqual(reviewData(html).items[0].before, { light: src, dark: src })
      assert.deepEqual(reviewData(html).items[0].after, { light: src, dark: src })
    } finally {
      rmSync(dir, { recursive: true, force: true })
    }
  })

  it("纯 After 单主题时没有 Before 数据", () => {
    const [item] = reviewData(renderReviewHtml(single)).items
    assert.deepEqual(item.before, {})
    assert.deepEqual(Object.keys(item.after), ["dark"])
  })

  it("页面不引用外部资源，脚本能解析", () => {
    const html = renderReviewHtml(single)
    assert.doesNotMatch(html, /<link|<script[^>]+src=|@import|url\(|https?:/)
    const script = html.match(/<script>(.*?)<\/script>/s)[1]
    assert.doesNotThrow(() => new vm.Script(script))
  })

  it("Diff 忽略抗锯齿噪声，半透明染红真实变化并保留原图细节", () => {
    const before = Uint8ClampedArray.of(100, 100, 100, 255, 0, 0, 0, 255, 0, 0, 0, 255)
    const after = Uint8ClampedArray.of(106, 100, 100, 255, 7, 0, 0, 255, 240, 240, 240, 255)
    const { output, ratio } = diffPixels(before, after, false)
    assert.equal(ratio, 2 / 3)
    assert.equal(output[0], output[1])
    assert.ok(output[4] > output[5] && output[4] < 255)
    assert.ok(output[8] > output[4] && output[9] > output[5])
    assert.equal(diffPixels(after, after, true).ratio, 0)
  })

  it("变化率不会把极小变化说成无变化", () => {
    assert.deepEqual([0, 0.00001, 0.014, 1].map(changeLabel), ["无变化", "<0.1%", "1.4%", "100.0%"])
  })

  it("四种对比方式、Shift+Tab 轮回切换和批注锚点都在页面里，不含计数和冗余图钉按钮", () => {
    const html = renderReviewHtml(single)
    for (const mode of ["side", "slider", "flip", "diff"])
      assert.ok(html.includes(`data-mode="${mode}"`))
    assert.match(html, /!event\.shiftKey \|\| event\.key !== "Tab"/)
    assert.doesNotMatch(html, /id="tally"|id="pin"/)
    assert.match(html, /dataset\.commentTarget/)
    assert.equal(html.match(/ data-uncommentable>/g).length, 3)
  })

  it("标题里的标记不会变成 HTML", () => {
    const title = "</script><script>alert(1)</script>"
    const html = renderReviewHtml({ title, items: [{ ...single.items[0], title }] })
    assert.equal(html.match(/<script/g).length, 2)
    assert.equal(reviewData(html).items[0].title, title)
  })

  it("拒绝空清单、重复 id 和缺 after 的条目", () => {
    const [item] = single.items
    assert.throws(() => renderReviewHtml({ items: [] }), /不能为空/)
    assert.throws(() => renderReviewHtml({ items: [item, item] }), /重复/)
    assert.throws(() => renderReviewHtml({ items: [{ id: "b", after: {} }] }), /after/)
  })
})
