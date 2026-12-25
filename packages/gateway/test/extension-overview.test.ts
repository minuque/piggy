import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import { readExtensionDetail } from "../src/domains/extensions/extension-detail.js"
import { readExtensionOverview } from "../src/domains/extensions/extension-overview.js"
import type { ExtensionSource } from "../src/domains/extensions/extension-types.js"

describe("extension overview", () => {
  let dir: string

  beforeEach(async () => {
    dir = await mkdtemp(join(tmpdir(), "piggy-overview-"))
  })

  afterEach(async () => {
    await rm(dir, { recursive: true, force: true })
  })

  it("解析完整 flow 交互、沙盒、架构图与要点，并按语言切换和回退", async () => {
    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        summary: { zh: "中文摘要", en: "English summary" },
        interactive: {
          kind: "flow",
          nodes: [
            {
              id: "user",
              col: 0,
              row: 0,
              title: { zh: "用户", en: "User" },
              subtitle: "输入请求",
              badge: { zh: "入口", en: "Entry" },
              tone: "accent",
              detail: { zh: "发起任务", en: "Starts task" },
            },
            {
              id: "agent",
              col: 1,
              row: 0,
              title: { zh: "代理" },
              tone: "cyan",
              detail: { en: "Runs tools" },
            },
          ],
          edges: [
            {
              from: "user",
              to: "agent",
              label: { zh: "派发", en: "Dispatch" },
              tone: "success",
              dashed: true,
            },
          ],
          steps: [
            {
              id: "s1",
              label: { zh: "步骤一", en: "Step 1" },
              title: { zh: "启动", en: "Start" },
              description: { zh: "建立上下文", en: "Prepare context" },
              activeNodes: ["user", "agent"],
              activeEdges: [0],
              preview: {
                kind: "chat",
                header: { zh: "对话预览", en: "Chat preview" },
                badge: "LIVE",
                badgeTone: "warning",
                lines: [
                  {
                    text: { zh: "你好", en: "Hello" },
                    meta: "user",
                    tone: "neutral",
                    selected: true,
                  },
                  { text: "ok", tone: "danger" },
                ],
                actionHint: { zh: "继续", en: "Continue" },
              },
            },
          ],
          sandbox: {
            kind: "choice",
            prompt: { zh: "选一个策略", en: "Pick a mode" },
            header: { zh: "试一试", en: "Try it" },
            allowCustom: true,
            customPlaceholder: { zh: "自定义输入", en: "Custom input" },
            options: [
              {
                id: "fast",
                label: { zh: "快速", en: "Fast" },
                description: { zh: "低延迟", en: "Low latency" },
                resultTitle: { zh: "已切换", en: "Switched" },
                resultText: { zh: "使用快速模式", en: "Using fast mode" },
                resultTone: "success",
                previewLines: [{ text: "mode=fast", tone: "cyan" }],
              },
            ],
          },
        },
        architecture: {
          title: { zh: "调用链路", en: "Call graph" },
          caption: { zh: "端到端流程", en: "End to end" },
          mermaid: "flowchart LR\n  A-->B",
        },
        highlights: [
          {
            kicker: { zh: "亮点", en: "KEY" },
            title: { zh: "零配置", en: "Zero config" },
            description: { zh: "开箱即用", en: "Ready out of the box" },
          },
        ],
      }),
    )

    const zh = await readExtensionOverview(dir, "zh-CN")
    expect(zh).toEqual({
      summary: "中文摘要",
      interactive: {
        kind: "flow",
        nodes: [
          {
            id: "user",
            col: 0,
            row: 0,
            title: "用户",
            subtitle: "输入请求",
            badge: "入口",
            tone: "accent",
            detail: "发起任务",
          },
          {
            id: "agent",
            col: 1,
            row: 0,
            title: "代理",
            tone: "cyan",
            detail: "Runs tools",
          },
        ],
        edges: [
          {
            from: "user",
            to: "agent",
            label: "派发",
            tone: "success",
            dashed: true,
          },
        ],
        steps: [
          {
            id: "s1",
            label: "步骤一",
            title: "启动",
            description: "建立上下文",
            activeNodes: ["user", "agent"],
            activeEdges: [0],
            preview: {
              kind: "chat",
              header: "对话预览",
              badge: "LIVE",
              badgeTone: "warning",
              lines: [
                { text: "你好", meta: "user", tone: "neutral", selected: true },
                { text: "ok", tone: "danger" },
              ],
              actionHint: "继续",
            },
          },
        ],
        sandbox: {
          kind: "choice",
          prompt: "选一个策略",
          header: "试一试",
          allowCustom: true,
          customPlaceholder: "自定义输入",
          options: [
            {
              id: "fast",
              label: "快速",
              description: "低延迟",
              resultTitle: "已切换",
              resultText: "使用快速模式",
              resultTone: "success",
              previewLines: [{ text: "mode=fast", tone: "cyan" }],
            },
          ],
        },
      },
      architecture: {
        title: "调用链路",
        caption: "端到端流程",
        mermaid: "flowchart LR\n  A-->B",
      },
      highlights: [
        {
          kicker: "亮点",
          title: "零配置",
          description: "开箱即用",
        },
      ],
    })

    const en = await readExtensionOverview(dir, "en-US")
    expect(en?.summary).toBe("English summary")
    expect(en?.interactive?.nodes?.[0]?.title).toBe("User")
    expect(en?.interactive?.nodes?.[0]?.subtitle).toBe("输入请求")
    expect(en?.interactive?.nodes?.[1]?.title).toBe("代理")
    expect(en?.interactive?.nodes?.[1]?.detail).toBe("Runs tools")
    expect(en?.interactive?.steps[0]?.preview?.actionHint).toBe("Continue")
    expect(en?.interactive?.sandbox?.options[0]?.resultText).toBe("Using fast mode")
    expect(en?.architecture?.title).toBe("Call graph")
    expect(en?.highlights?.[0]?.title).toBe("Zero config")
  })

  it("解析 walkthrough 与 actions 沙盒及全部 preview 类型", async () => {
    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        interactive: {
          kind: "walkthrough",
          steps: [
            {
              id: "b",
              label: "Board",
              title: "Board",
              description: "d",
              preview: { kind: "board", header: "B", lines: [{ text: "rect" }] },
            },
            {
              id: "d",
              label: "Doc",
              title: "Doc",
              description: "d",
              preview: { kind: "doc", header: "D", lines: [{ text: "line" }] },
            },
            {
              id: "t",
              label: "Term",
              title: "Term",
              description: "d",
              preview: { kind: "terminal", header: "T", lines: [{ text: "$ ls" }] },
            },
          ],
          sandbox: {
            kind: "actions",
            prompt: "Run",
            options: [{ id: "run", label: "Go", resultTitle: "Done", resultText: "OK" }],
          },
        },
      }),
    )

    const overview = await readExtensionOverview(dir, "en")
    expect(overview?.interactive?.kind).toBe("walkthrough")
    expect(overview?.interactive?.steps.map((step) => step.preview?.kind)).toEqual([
      "board",
      "doc",
      "terminal",
    ])
    expect(overview?.interactive?.sandbox?.kind).toBe("actions")
  })

  it("过滤非法枚举、非法字段和空节点，合法字段仍保留", async () => {
    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        summary: "  保留摘要  ",
        interactive: {
          kind: "flow",
          nodes: [
            { id: "ok", col: 0, row: 1, title: "OK", tone: "bogus", detail: "good" },
            { id: "bad", col: "0", row: 1, title: "Bad", detail: "bad" },
          ],
          edges: [
            { from: "ok", to: "ok", tone: "invalid", dashed: "yes" },
            { from: "", to: "ok" },
          ],
          steps: [
            {
              id: "s1",
              label: "L",
              title: "T",
              description: "D",
              activeNodes: ["ok", "", 123],
              activeEdges: [0, -1, 1.5, "0"],
              preview: { kind: "unknown", header: "H", lines: [] },
            },
            {},
          ],
          sandbox: {
            kind: "actions",
            prompt: "empty",
            options: [{ id: "only-id" }],
          },
        },
        architecture: { title: "missing mermaid" },
        highlights: [
          { kicker: "K", title: "T", description: "D" },
          { kicker: "K", title: "Missing desc" },
        ],
      }),
    )

    const overview = await readExtensionOverview(dir, "zh-CN")
    expect(overview).toEqual({
      summary: "保留摘要",
      interactive: {
        kind: "flow",
        nodes: [{ id: "ok", col: 0, row: 1, title: "OK", detail: "good" }],
        edges: [{ from: "ok", to: "ok" }],
        steps: [
          {
            id: "s1",
            label: "L",
            title: "T",
            description: "D",
            activeNodes: ["ok"],
            activeEdges: [0],
          },
        ],
      },
      highlights: [{ kicker: "K", title: "T", description: "D" }],
    })
  })

  it("非法 interactive/sandbox 枚举时忽略对应块", async () => {
    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        summary: "ok",
        interactive: {
          kind: "invalid",
          steps: [{ id: "s1", label: "L", title: "T", description: "D" }],
        },
      }),
    )
    expect(await readExtensionOverview(dir, "zh")).toEqual({ summary: "ok" })

    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        interactive: {
          kind: "walkthrough",
          steps: [{ id: "s1", label: "L", title: "T", description: "D" }],
          sandbox: {
            kind: "invalid",
            prompt: "p",
            options: [{ id: "o", label: "l", resultTitle: "rt", resultText: "rx" }],
          },
        },
      }),
    )
    const parsed = await readExtensionOverview(dir, "zh")
    expect(parsed?.interactive?.sandbox).toBeUndefined()
  })

  it("文件缺失、JSON 损坏、非对象或空内容时安全返回 undefined", async () => {
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(join(dir, "overview.json"), "{broken")
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(join(dir, "overview.json"), "[]")
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(join(dir, "overview.json"), "null")
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        summary: "   ",
        interactive: { kind: "flow", steps: [] },
        architecture: { mermaid: "" },
        highlights: [{}],
      }),
    )
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()
  })

  it("readExtensionDetail 在目录扩展中返回 overview，单文件扩展不读取", async () => {
    const extDir = join(dir, "demo")
    await mkdir(extDir, { recursive: true })
    await writeFile(join(extDir, "README.md"), "# Demo\n\nIntro\n")
    await writeFile(
      join(extDir, "overview.json"),
      JSON.stringify({
        summary: { zh: "概览", en: "Overview" },
        architecture: { mermaid: "graph TD\n  A-->B" },
      }),
    )

    const dirSource: ExtensionSource = {
      root: extDir,
      single: false,
      view: {
        path: join(extDir, "index.ts"),
        name: "demo",
        source: "local",
        origin: "piggy",
        enabled: true,
      },
    }
    const detailZh = await readExtensionDetail(dirSource, "zh-CN", undefined)
    expect(detailZh.overview).toEqual({
      summary: "概览",
      architecture: { mermaid: "graph TD\n  A-->B" },
    })

    const detailEn = await readExtensionDetail(dirSource, "en", undefined)
    expect(detailEn.overview?.summary).toBe("Overview")

    const singleSource: ExtensionSource = { ...dirSource, single: true }
    const singleDetail = await readExtensionDetail(singleSource, "zh-CN", undefined)
    expect(singleDetail.overview).toBeUndefined()
  })
})
