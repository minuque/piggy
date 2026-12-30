import assert from "node:assert/strict"
import { mkdtempSync, readFileSync, rmSync, utimesSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { describe, it } from "node:test"

import { clickPoint, findByText } from "./app.mjs"
import { encodeWsFrame, injectLiveBootstrap } from "./live-server.mjs"
import {
  appArgs,
  baselineMatchesHead,
  buildPlayCommand,
  captureKey,
  expandBatchPlan,
  expandTargets,
  isLabShellScenario,
  LAB_SHELL_PAGES,
  loadReviewRenderer,
  parseOptions,
  pngSize,
  pruneCurrentCache,
  resolveRendererPath,
  scenariosForChanges,
  supportedFeatures,
  wantedFeatures,
} from "./verify-ui.mjs"

const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
)
const ALL = [
  "width",
  "height",
  "scale",
  "freeze-time",
  "no-state",
  "headless",
  "bare",
  "part",
  "control",
]
const exe = process.platform === "win32" ? ".exe" : ""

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

  it("支持 --changed、--bare、--shell 和 --part", () => {
    assert.equal(parseOptions(["--changed"]).changed, true)
    assert.deepEqual(parseOptions(["--changed"]).scenarios, [])
    const partOpts = parseOptions(["--scenario", "tags", "--bare", "--part", " diff "])
    assert.equal(partOpts.bare, true)
    assert.equal(partOpts.part, "diff")
    assert.equal(parseOptions(["--scenario", "tags", "--shell"]).shell, true)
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

  it("组件页未显式传 --size 与 --shell 时默认走 -bare 且不强制 1440x900", () => {
    const [comp] = expandTargets(parseOptions(["--scenario", "buttons"]))
    assert.equal(comp.options.bare, true)
    assert.equal(comp.options.width, 0)
    assert.equal(comp.options.height, 0)
    assert.equal(comp.options.scale, 2)

    const [shellComp] = expandTargets(parseOptions(["--scenario", "buttons", "--shell"]))
    assert.equal(shellComp.options.bare, false)
    assert.equal(shellComp.options.width, 1440)
    assert.equal(shellComp.options.height, 900)

    const [sizedComp] = expandTargets(parseOptions(["--scenario", "buttons", "--size", "1200x800"]))
    assert.equal(sizedComp.options.bare, false)
    assert.equal(sizedComp.options.width, 1200)
    assert.equal(sizedComp.options.height, 800)

    const [full] = expandTargets(parseOptions(["--scenario", "full", "--bare"]))
    assert.equal(full.options.bare, false)
    assert.equal(full.options.width, 1440)
    assert.equal(full.options.height, 900)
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
    assert.throws(() => parseOptions(["--changed", "--scenario", "full"]), /--changed/)
    assert.throws(() => parseOptions(["--bare", "--shell"]), /--bare/)
    assert.throws(() => parseOptions(["--base", "HEAD~1"]), /--diff/)
    assert.throws(() => parseOptions(["--baseline", "--diff"]), /只能选一个/)
    assert.throws(() => parseOptions(["--keep-open", "--scenario", "full,home"]), /一个场景/)
    assert.throws(() => parseOptions(["--unknown"]))
  })
})

describe("captureKey", () => {
  const key = (argv, features = ALL) => {
    const [target] = expandTargets(parseOptions(argv))
    return captureKey(target.options, target.scenario, features, "win32")
  }

  it("同样的画面条件得到同一个 key，与主题、模式、参数顺序和 control 传输优化无关", () => {
    assert.equal(key(["--baseline"]), key(["--diff", "--themes", "dark"]))
    assert.equal(key([]), key([], [...ALL].reverse()))
    assert.equal(key([]), key(["--update", "none"]))
    assert.equal(
      key([]),
      key(
        [],
        ALL.filter((name) => name !== "control"),
      ),
    )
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
      key(["--scenario", "buttons"]),
      key(["--scenario", "buttons", "--shell"]),
      key(["--scenario", "buttons", "--part", "diff"]),
    ]
    assert.equal(new Set(keys).size, keys.length)
  })
})

describe("designlab 参数", () => {
  it("旧提交没有的 flag 不传，且 bare 降级回 1440x900", () => {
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

    const [comp] = expandTargets(parseOptions(["--scenario", "buttons", "--part", "diff"]))
    const downgraded = appArgs(comp.options, "buttons", "light", ["width", "height", "scale"])
    assert.ok(!downgraded.includes("-bare"))
    assert.ok(!downgraded.includes("-part"))
    assert.ok(downgraded.includes("-width") && downgraded.includes("1440"))
    assert.ok(downgraded.includes("-height") && downgraded.includes("900"))
  })

  it("LAB_SHELL_PAGES 与 shell.go 中的页面保持同步", () => {
    const shell = readFileSync(
      resolve(import.meta.dirname, "../../apps/desktop/cmd/designlab/shell.go"),
      "utf8",
    )
    const keys = [...shell.matchAll(/labPage\{key:\s*"([^"]+)"\s*,/g)].map((match) => match[1])
    assert.ok(keys.length > 0)
    for (const key of keys) assert.ok(LAB_SHELL_PAGES.has(key), `LAB_SHELL_PAGES 缺少 ${key}`)
    assert.equal(isLabShellScenario("full"), false)
    assert.equal(isLabShellScenario("onboarding-fresh"), false)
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

describe("scenariosForChanges", () => {
  it("按 nativeui 改动路径精准映射到场景并忽略测试文件", () => {
    assert.deepEqual(
      scenariosForChanges([
        "apps/desktop/nativeui/kit/buttons.go",
        "apps/desktop/nativeui/kit/buttons_test.go",
        "apps/desktop/nativeui/kit/badge.go",
        "apps/desktop/nativeui/kit/square_button.go",
        "apps/desktop/nativeui/kit/popover_list.go",
      ]),
      ["buttons", "tags", "icon-buttons", "popovers"],
    )
    assert.deepEqual(scenariosForChanges(["apps/desktop/nativeui/theme/palette.go"]), [
      "token-color",
      "buttons",
    ])
    assert.deepEqual(scenariosForChanges(["apps/desktop/nativeui/onboarding/view.go"]), [
      "onboarding-fresh",
    ])
    assert.deepEqual(scenariosForChanges(["apps/desktop/nativeui/composer/card.go"]), ["full"])
    assert.deepEqual(scenariosForChanges(["scripts/verify-ui/verify-ui.mjs", "README.md"]), [])
  })
})

describe("缓存清理与渲染器动态加载", () => {
  it("pruneCurrentCache 只保留最近 3 个当前工作区缓存文件", () => {
    const dir = mkdtempSync(join(tmpdir(), "verify-ui-cache-"))
    try {
      const files = ["a", "b", "c", "d", "e"].map((name, idx) => {
        const file = join(dir, `designlab-cur-${name}${exe}`)
        writeFileSync(file, name)
        const ts = new Date(1_700_000_000_000 + idx * 10_000)
        utimesSync(file, ts, ts)
        return file
      })
      const baseFile = join(dir, `designlab-base1234${exe}`)
      writeFileSync(baseFile, "base")
      const removed = pruneCurrentCache(dir, 3)
      assert.deepEqual(removed.sort(), [files[0], files[1]].sort())
    } finally {
      rmSync(dir, { recursive: true, force: true })
    }
  })

  it("优先加载 VERIFY_UI_RENDERER，缺失时不抛错", async () => {
    const dir = mkdtempSync(join(tmpdir(), "verify-ui-renderer-"))
    try {
      const custom = join(dir, "custom-renderer.mjs")
      writeFileSync(
        custom,
        "export function renderReviewHtml(manifest) { return `<title>${manifest.title}</title>` }\n",
      )
      assert.equal(resolveRendererPath({ VERIFY_UI_RENDERER: custom }), custom)
      const fn = await loadReviewRenderer({ VERIFY_UI_RENDERER: custom })
      assert.equal(typeof fn, "function")
      assert.equal(fn({ title: "OK" }), "<title>OK</title>")
    } finally {
      rmSync(dir, { recursive: true, force: true })
    }
  })

  it("支持 --with-notices 开关与 --batch 多状态清单展开", () => {
    const def = parseOptions(["--scenario", "full"])
    assert.equal(def.withNotices, false)
    assert.ok(wantedFeatures(def).includes("no-notices"))
    const withN = parseOptions(["--scenario", "full", "--with-notices"])
    assert.equal(withN.withNotices, true)
    assert.ok(!wantedFeatures(withN).includes("no-notices"))

    const batchOpts = parseOptions(["--batch", "plan.json"])
    assert.equal(batchOpts.review, true)
    assert.throws(() => parseOptions(["--batch", "plan.json", "--scenario", "full"]), /不能和/)

    const expanded = expandBatchPlan(
      {
        title: "工作台多状态",
        base: "HEAD~1",
        items: [
          {
            id: "files",
            title: "文件面板",
            diff: true,
            steps: [{ action: "press", value: "view-files" }],
          },
          {
            id: "narrow",
            title: "窄窗",
            sizes: ["960x760", "780x760"],
          },
        ],
      },
      batchOpts,
    )
    assert.equal(expanded.title, "工作台多状态")
    assert.equal(expanded.targets.length, 3)
    assert.equal(expanded.targets[0].options.diff, true)
    assert.equal(expanded.targets[0].options.base, "HEAD~1")
    assert.equal(expanded.targets[1].id, "narrow@960x760")
    assert.equal(expanded.targets[2].id, "narrow@780x760")
    assert.equal(expanded.targets[2].titleOverride, "窄窗 (780×760)")
  })

  it("支持扩展交互步骤、动效胶片条与 --play / --play --diff", () => {
    const stepOpts = parseOptions([
      "--scenario",
      "dialogs",
      "--hover",
      "普通确认",
      "--click-text",
      "普通确认",
      "--advance",
      "120",
      "--key",
      "Escape",
      "--scroll",
      "240",
      "--frames",
      "120,0,60,120",
    ])
    assert.deepEqual(stepOpts.steps, [
      { action: "hover", value: "普通确认" },
      { action: "click-text", value: "普通确认" },
      { action: "advance", value: "120" },
      { action: "key", value: "Escape" },
      { action: "scroll", value: "240" },
    ])
    assert.deepEqual(stepOpts.frames, [0, 60, 120])
    assert.ok(wantedFeatures(stepOpts).includes("render-steps"))

    const motionOpts = parseOptions(["--scenario", "buttons", "--motion"])
    assert.deepEqual(motionOpts.frames, [0, 60, 120, 200, 320])
    assert.throws(() => parseOptions(["--scenario", "full", "--motion"]), /designlab/)
    assert.throws(() => parseOptions(["--scenario", "buttons", "--motion", "--visible"]), /离屏/)

    const playDiff = parseOptions([
      "--scenario",
      "buttons",
      "--part",
      "主操作",
      "--play",
      "--diff",
      "--base",
      "HEAD~1",
    ])
    assert.equal(playDiff.play, true)
    assert.equal(playDiff.diff, true)
    assert.equal(playDiff.review, false)
    const playFeatures = wantedFeatures(playDiff)
    assert.ok(playFeatures.includes("play"))
    assert.ok(playFeatures.includes("title-prefix"))
    assert.ok(!playFeatures.includes("headless"))
    const args = appArgs(playDiff, "buttons", "light", playFeatures, {
      titlePrefix: "After",
      x: 32,
      y: 48,
    })
    assert.ok(args.includes("-play"))
    assert.ok(args.includes("-title-prefix") && args.includes("After"))
    assert.ok(args.includes("-x") && args.includes("32"))

    assert.ok(
      supportedFeatures(
        'flag.BoolVar(&labPlay, "play", false, "")',
        'Steps []renderStep `json:"steps,omitempty"` Frames []int `json:"frames,omitempty"`',
      ).includes("render-steps"),
    )
    assert.ok(
      !supportedFeatures('flag.BoolVar(&labPlay, "play", false, "")', "").includes("render-steps"),
    )

    const [target] = expandTargets(
      parseOptions(["--scenario", "buttons", "--part", "主操作", "--hover", "主操作", "--diff"]),
    )
    assert.equal(
      buildPlayCommand(target),
      "pnpm verify:ui --scenario buttons --part 主操作 --hover 主操作 --play --diff",
    )
    assert.notEqual(
      captureKey(parseOptions(["--scenario", "buttons"]), "buttons", ALL, "win32"),
      captureKey(motionOpts, "buttons", ALL, "win32"),
    )

    const liveOpts = parseOptions(["--scenario", "dialogs", "--diff", "--live", "--no-open"])
    assert.equal(liveOpts.live, true)
    assert.equal(liveOpts.noOpen, true)
    assert.equal(liveOpts.review, true)
    assert.ok(wantedFeatures(liveOpts).includes("live"))
    assert.throws(() => parseOptions(["--scenario", "dialogs", "--live", "--play"]), /--live/)
    assert.throws(() => parseOptions(["--scenario", "dialogs", "--live", "--baseline"]), /--live/)
    const injected = injectLiveBootstrap("<html><head></head><body></body></html>", {
      wsUrl: "ws://127.0.0.1:9999/ws?token=abc",
    })
    assert.ok(injected.includes("window.__VERIFY_UI_LIVE__"))
    assert.ok(injected.includes("ws://127.0.0.1:9999/ws?token=abc"))
    const smallFrame = encodeWsFrame(0x01, "hi")
    assert.equal(smallFrame[0], 0x81)
    assert.equal(smallFrame[1], 2)
    const bigFrame = encodeWsFrame(0x02, Buffer.alloc(70_000))
    assert.equal(bigFrame[0], 0x82)
    assert.equal(bigFrame[1], 127)
    assert.equal(Number(bigFrame.readBigUInt64BE(2)), 70_000)
  })
})
