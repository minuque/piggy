import type { ExtensionUiRequest } from "@piggy/protocol"
import { afterEach, describe, expect, it, vi } from "vitest"

import { attributeStack, ExtensionUiBridge } from "../src/domains/session/index.js"
import { toExtensionMessage } from "../src/domains/session/index.js"
import { parsePiggyUiCard } from "../src/domains/session/index.js"

function setup(attribute?: (stack: string) => string | undefined) {
  const sent: ExtensionUiRequest[] = []
  const changes = { count: 0 }
  const bridge = new ExtensionUiBridge(
    (request) => sent.push(request),
    () => (changes.count += 1),
    attribute,
  )
  return { bridge, sent, changes, ui: bridge.context }
}

afterEach(() => {
  vi.useRealTimers()
})

describe("扩展 UI 状态进会话快照", () => {
  it("状态、标题、工作提示、widget 汇总成快照，不重复发旧 UI 事件，清空后快照消失", () => {
    const { bridge, ui, sent, changes } = setup()

    expect(bridge.snapshot()).toBeUndefined()
    ui.setStatus("deploy", "构建中")
    ui.setTitle("发布")
    ui.setWorkingMessage("等待镜像")
    ui.setWidget("steps", ["拉代码", "构建"], { placement: "belowEditor" })

    expect(sent).toEqual([])
    expect(bridge.snapshot()).toEqual({
      title: "发布",
      workingMessage: "等待镜像",
      statuses: { deploy: "构建中" },
      widgets: [{ key: "steps", lines: ["拉代码", "构建"], placement: "belowEditor" }],
      dialogs: [],
    })
    expect(changes.count).toBe(4)

    ui.setStatus("deploy", undefined)
    ui.setWidget("steps", undefined)
    ui.setWorkingMessage()
    ui.setTitle("")
    expect(bridge.snapshot()).toBeUndefined()
  })

  it("去掉 ANSI 与控制字符，状态限长，widget 最多五行", () => {
    const { bridge, ui } = setup()

    ui.setStatus("color", `\u001b[31m红\u001b[0m\r\n字${"x".repeat(300)}`)
    ui.setWidget("long", ["\u001b[1m一\u001b[22m", "二\n三", "四", "五", "六", "七"])
    const snapshot = bridge.snapshot()!

    expect(snapshot.statuses.color!.startsWith("红 字x")).toBe(true)
    expect(snapshot.statuses.color).toHaveLength(200)
    expect(snapshot.statuses.color!.endsWith("…")).toBe(true)
    expect(snapshot.widgets[0]!.lines).toEqual(["一", "二", "三", "四", "…"])
  })

  it("theme 恒定可用且只回原文", () => {
    const { ui } = setup()

    expect(ui.theme.fg("accent", "a")).toBe("a")
    expect(ui.theme.bg("selectedBg", "b")).toBe("b")
    expect(ui.theme.bold(ui.theme.italic("c"))).toBe("c")
    expect(ui.theme.style("d", { fg: "error", bold: true })).toBe("d")
    expect(ui.theme.getThinkingBorderColor("high")("e")).toBe("e")
  })

  it("setEditorText 替换、pasteToEditor 插入", () => {
    const { ui, sent } = setup()

    ui.setEditorText("全文")
    ui.pasteToEditor("片段")
    expect(sent.map((request) => request.method === "set_editor_text" && request.mode)).toEqual([
      "replace",
      "insert",
    ])
  })
})

describe("对话框挂起与清除都通知快照", () => {
  it("超时后从快照移除并通知，回答回落默认值", async () => {
    vi.useFakeTimers()
    const { bridge, ui, changes } = setup()
    const answer = ui.confirm("继续？", "将覆盖文件", { timeout: 1000 })

    expect(bridge.snapshot()?.dialogs).toHaveLength(1)
    expect(changes.count).toBe(1)
    await vi.advanceTimersByTimeAsync(1000)

    await expect(answer).resolves.toBe(false)
    expect(bridge.snapshot()).toBeUndefined()
    expect(changes.count).toBe(2)
  })

  it("中止信号与 cancelAll 同样清掉挂起对话框", async () => {
    const { bridge, ui, changes } = setup()
    const controller = new AbortController()
    const aborted = ui.select("选一个", ["a", "b"], { signal: controller.signal })
    const cancelled = ui.input("名字")

    controller.abort()
    await expect(aborted).resolves.toBeUndefined()
    expect(bridge.dialogs()).toHaveLength(1)

    bridge.cancelAll()
    await expect(cancelled).resolves.toBeUndefined()
    expect(bridge.snapshot()).toBeUndefined()
    expect(changes.count).toBe(4)
  })

  it("reset 清空状态、挂起对话框与诊断", async () => {
    const { bridge, ui } = setup()
    ui.setStatus("k", "v")
    const pending = ui.editor("写点什么")
    ui.setFooter(() => ({ render: () => [], invalidate: () => {} }))

    bridge.reset()
    await expect(pending).resolves.toBeUndefined()
    expect(bridge.snapshot()).toBeUndefined()
    expect(bridge.diagnostics()).toEqual([])
  })
})

describe("终端专属 API 安全空转并记诊断", () => {
  it("custom、组件 widget、页脚、页头、编辑器组件按扩展累计次数", async () => {
    const { bridge, ui } = setup((stack) =>
      stack.includes("extension-ui.test") ? "/ext/a.ts" : undefined,
    )
    const component = () => ({ render: () => [], invalidate: () => {} })

    await expect(ui.custom(component)).resolves.toBeUndefined()
    await ui.custom(component)
    ui.setWidget("tui", component)
    ui.setFooter(component)
    ui.setHeader(component)
    ui.setEditorComponent(() => ({
      ...component(),
      getText: () => "",
      setText: () => {},
      handleInput: () => {},
    }))
    ui.setFooter(undefined)

    expect(
      bridge.diagnostics().map(({ extension, api, count }) => [extension, api, count]),
    ).toEqual([
      ["/ext/a.ts", "custom", 2],
      ["/ext/a.ts", "setWidget", 1],
      ["/ext/a.ts", "setFooter", 1],
      ["/ext/a.ts", "setHeader", 1],
      ["/ext/a.ts", "setEditorComponent", 1],
    ])
    expect(bridge.snapshot()).toBeUndefined()
    expect(bridge.diagnostics().every((item) => item.note.length > 0)).toBe(true)
  })

  it("调用栈按扩展文件或扩展目录归属", () => {
    const stack = [
      "Error",
      "    at record (file:///G:/app/gateway/extension-ui.js:1:1)",
      "    at handler (file:///G:/home/.piggy/extensions/demo/lib/run.ts:3:5)",
    ].join("\n")

    expect(
      attributeStack(stack, ["G:\\home\\.piggy\\extensions\\demo\\index.ts", "G:\\home\\other.ts"]),
    ).toBe("G:\\home\\.piggy\\extensions\\demo\\index.ts")
    expect(attributeStack(stack, ["G:\\home\\other.ts"])).toBeUndefined()
  })
})

describe("details.piggyUi 受控卡片协议校验", () => {
  it("解析受控卡片并剥离 ANSI", () => {
    expect(
      parsePiggyUiCard({
        piggyUi: {
          version: 1,
          kind: "notice_card",
          title: "\u001b[1m缓存偏高\u001b[0m",
          body: "当前 4.2 GB",
          tone: "warning",
        },
      }),
    ).toMatchObject({ kind: "notice_card", title: "缓存偏高" })
  })

  it("非法版本、未知形状或空项安全回落普通文本消息", () => {
    expect(
      parsePiggyUiCard({ piggyUi: { version: 2, kind: "notice_card", title: "a", body: "b" } }),
    ).toBeUndefined()
    expect(
      parsePiggyUiCard({ piggyUi: { version: 1, kind: "custom_html", title: "a" } }),
    ).toBeUndefined()
    expect(
      parsePiggyUiCard({ piggyUi: { version: 1, kind: "kv_card", title: "a", items: [] } }),
    ).toBeUndefined()
    expect(
      parsePiggyUiCard({
        piggyUi: {
          version: 1,
          kind: "diff_summary",
          title: "a",
          files: [{ path: "x", add: -1, del: 0 }],
        },
      }),
    ).toBeUndefined()

    const fallback = toExtensionMessage("demo", "纯文本回落", {
      piggyUi: { version: 99, kind: "kv_card" },
    })
    expect(fallback).toEqual({
      kind: "extension_message",
      customType: "demo",
      content: [{ type: "text", text: "纯文本回落" }],
    })

    const withCard = toExtensionMessage("demo", "纯文本回落", {
      piggyUi: { version: 1, kind: "notice_card", title: "提示", body: "内容", tone: "info" },
    })
    expect(withCard.kind === "extension_message" && withCard.card?.kind).toBe("notice_card")
  })

  it("diff_summary 兼容仅 files、仅 artifacts、两者并存，并过滤非法项与截断超限", () => {
    const legacy = parsePiggyUiCard({
      piggyUi: {
        version: 1,
        kind: "diff_summary",
        title: "本轮改动",
        files: [{ path: "src/a.ts", add: 3, del: 1 }],
      },
    })
    expect(legacy).toEqual({
      version: 1,
      kind: "diff_summary",
      title: "本轮改动",
      files: [{ path: "src/a.ts", add: 3, del: 1 }],
    })

    const onlyArtifacts = parsePiggyUiCard({
      piggyUi: {
        version: 1,
        kind: "diff_summary",
        title: "本轮产物",
        files: [],
        artifacts: [
          { kind: "image", label: "\u001b[1mhero.png\u001b[0m", target: "out/hero.png" },
          { kind: "board", label: "会话画板", target: "s1" },
          { kind: "invalid", label: "忽略", target: "bad" },
          { kind: "file", label: "   ", target: "empty-label" },
          { kind: "file", label: "缺目标", target: "" },
        ],
      },
    })
    expect(onlyArtifacts).toEqual({
      version: 1,
      kind: "diff_summary",
      title: "本轮产物",
      files: [],
      artifacts: [
        { kind: "image", label: "hero.png", target: "out/hero.png" },
        { kind: "board", label: "会话画板", target: "s1" },
      ],
    })

    const both = parsePiggyUiCard({
      piggyUi: {
        version: 1,
        kind: "diff_summary",
        title: "本轮产物",
        files: [{ path: "a.ts", add: 2, del: 0 }],
        artifacts: [{ kind: "file", label: "flow.mmd", target: "docs/flow.mmd" }],
        detail: "摘要详情",
      },
    })
    expect(both).toEqual({
      version: 1,
      kind: "diff_summary",
      title: "本轮产物",
      files: [{ path: "a.ts", add: 2, del: 0 }],
      artifacts: [{ kind: "file", label: "flow.mmd", target: "docs/flow.mmd" }],
      detail: "摘要详情",
    })

    const oversized = parsePiggyUiCard({
      piggyUi: {
        version: 1,
        kind: "diff_summary",
        title: "本轮产物",
        files: [],
        artifacts: Array.from({ length: 35 }, (_, i) => ({
          kind: "image",
          label: `img-${i}.png`,
          target: `out/img-${i}.png`,
        })),
      },
    })
    expect(oversized?.kind === "diff_summary" && oversized.artifacts).toHaveLength(30)

    expect(
      parsePiggyUiCard({
        piggyUi: {
          version: 1,
          kind: "diff_summary",
          title: "空产物",
          files: [],
          artifacts: [{ kind: "unknown", label: "x", target: "y" }],
        },
      }),
    ).toBeUndefined()
  })
})
