import { mkdtemp, rm, truncate, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import {
  ASK_WITH_UI_TOOL,
  GENUI_LIMITS,
  GENUI_REPLY_CHANNEL,
  RENDER_UI_TOOL,
  type GenuiDetails,
  type GenuiMediaElement,
} from "@piggy/protocol/source"
import { afterAll, beforeAll, describe, expect, it } from "vitest"

import { named, type MediaComponent } from "../src/genui/component.ts"
import genui, { registerGenui } from "../src/genui/index.ts"
import { COMPONENTS, createRegistry } from "../src/genui/registry.ts"

type Result = { content: { type: string; text?: string }[]; details: GenuiDetails }
type Tool = {
  name: string
  description: string
  executionMode?: string
  parameters: { properties: { elements: { items: { anyOf: ElementSchema[] } } } }
  prepareArguments(args: unknown): unknown
  execute(
    id: string,
    params: unknown,
    signal?: AbortSignal,
    onUpdate?: (partial: Result) => void,
  ): Promise<Result>
}
type ElementSchema = {
  properties: Record<string, { enum?: string[] }>
  required: string[]
}

let root: string
let png: string

beforeAll(async () => {
  root = await mkdtemp(join(tmpdir(), "piggy-genui-"))
  png = join(root, "shot.dat")
  await writeFile(
    png,
    Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), Buffer.alloc(8)]),
  )
})

afterAll(() => rm(root, { recursive: true, force: true, maxRetries: 5 }))

function setup(register: (pi: never) => void = genui) {
  const tools: Tool[] = []
  const listeners = new Set<(data: unknown) => void>()
  const events = {
    on: (channel: string, fn: (data: unknown) => void) => {
      expect(channel).toBe(GENUI_REPLY_CHANNEL)
      listeners.add(fn)
      return () => listeners.delete(fn)
    },
  }
  register({ registerTool: (tool: Tool) => tools.push(tool), events } as never)
  const tool = (name: string) => tools.find((item) => item.name === name)!
  const call = async (
    name: string,
    params: unknown,
    signal?: AbortSignal,
    onUpdate?: (partial: Result) => void,
  ) => tool(name).execute("call-1", tool(name).prepareArguments(params), signal, onUpdate)

  return {
    tool,
    listeners,
    reply: (data: unknown) => {
      for (const fn of [...listeners]) fn(data)
    },
    render: (elements: unknown[]) => call(RENDER_UI_TOOL, { elements }),
    ask: (params: unknown, signal?: AbortSignal) => {
      let publish: (partial: Result) => void
      const published = new Promise<Result>((resolve) => (publish = resolve))
      return {
        published,
        result: call(ASK_WITH_UI_TOOL, params, signal, (partial) => publish(partial)),
      }
    },
  }
}

const chart = {
  type: "chart",
  kind: "bar",
  alt: "延迟",
  labels: ["a", "b", "c"],
  series: [
    { name: "p50", values: [1, 2, null] },
    { name: "p99", values: [3, 4.5, 6] },
  ],
}
const pie = (values: (number | null)[], more = 0) => ({
  type: "chart",
  kind: "pie",
  labels: values.map((_, index) => `l${index}`),
  series: Array.from({ length: 1 + more }, () => ({ name: "s", values })),
})
const text = (id?: string) => ({ type: "text", text: "说明", ...(id ? { id } : {}) })
const options = [{ label: "甲" }, { label: "乙", description: "第二个" }]
const table = (rows: unknown[][]) => ({
  type: "table",
  columns: [{ label: "名" }, { label: "值", align: "end" }],
  rows,
})

describe("render_ui", () => {
  it("归一化所有展示组件：补 id、填 mimeType、空的可选字段当没写，结果每个元素一行", async () => {
    const { render } = setup()
    const { content, details } = await render([
      { ...text(), alt: null },
      { type: "stat", label: "P99", value: "128 ms", delta: null, tone: "success" },
      { ...table([["x", 1]]), id: "t" },
      chart,
      {
        type: "image",
        id: "img",
        alt: "截图",
        source: { kind: "file", path: png, mimeType: "x/y" },
      },
      { type: "row", children: ["t", "img"] },
      {
        type: "tabs",
        tabs: [
          { label: "一", children: ["g"] },
          { label: "二", children: ["z"] },
        ],
      },
      { type: "group", id: "g", title: "组", children: ["y"] },
      text("y"),
      text("z"),
    ])

    expect(details.outcome).toBeUndefined()
    expect(details.genui.version).toBe(1)
    expect(details.genui.elements.map(({ id }) => id)).toEqual(
      "e0 e1 t e3 img e5 e6 g y z".split(" "),
    )
    expect(details.genui.elements[0]).toEqual({ id: "e0", type: "text", text: "说明" })
    expect(details.genui.elements[1]).not.toHaveProperty("delta")
    expect(details.genui.elements[4]).toEqual({
      id: "img",
      type: "image",
      alt: "截图",
      source: { kind: "file", path: png, mimeType: "image/png" },
    })
    const lines = content[0]!.text!.split("\n")

    expect(lines).toHaveLength(12)
    expect(lines).toContain('- bar chart "延迟": 3 labels × 2 series')
    expect(lines).toContain("- table: 2 columns × 1 row")
    expect(lines.at(-1)).toMatch(/Do not repeat/)
  })

  it.each<[string, unknown[], RegExp]>([
    [
      "未知组件",
      [{ type: "video", id: "v" }],
      /"v": type "video" is not a known component; use text/,
    ],
    ["输入组件", [{ type: "input", label: "名字" }], /"e0": type .*use ask_with_ui instead/],
    ["未知字段", [{ ...text("a"), colour: "red" }], /"a" \(text\): colour is not a known field/],
    ["缺必填", [{ type: "stat", id: "s", label: "x" }], /"s" \(stat\): value is required/],
    ["类型不对", [{ type: "stat", label: "x", value: 5 }], /value must be a string, got 5/],
    ["非法枚举", [{ type: "stat", label: "x", value: "5", tone: "red" }], /tone must be one of/],
    ["重复 id", [text("a"), text("a")], /id "a" is used more than once/],
    [
      "未知引用",
      [{ type: "row", id: "r", children: ["no"] }],
      /"r" \(row\): children refers to "no"/,
    ],
    [
      "多父引用",
      [text("a"), { type: "row", children: ["a"] }, { type: "group", children: ["a"] }],
      /"e2" \(group\): children refers to "a", which is already inside "e1"/,
    ],
    [
      "循环",
      [
        text(),
        { type: "row", id: "x", children: ["y"] },
        { type: "row", id: "y", children: ["x"] },
      ],
      /"x" \(row\): children form a loop/,
    ],
    [
      "嵌套过深",
      [
        ...["a", "b", "c", "d"].map((id, index) => ({
          type: "group",
          id,
          children: ["bcde"[index]!],
        })),
        text("e"),
      ],
      /"e" \(text\): depth is 5, over the nesting limit of 4/,
    ],
    [
      "元素过多",
      Array.from({ length: GENUI_LIMITS.elements + 1 }, () => text()),
      /elements must have 1-40 items, got 41/,
    ],
    ["单元格数不符", [table([["x", 1], ["y"]])], /rows\[1\] has 1 cell but there are 2 columns/],
    ["单元格非有限数", [table([["x", Infinity]])], /rows\[0\]\[1\] must be .*finite number/],
    ["行数超限", [table(Array.from({ length: 201 }, () => ["x", 1]))], /rows must have 0-200/],
    [
      "值数不符",
      [{ ...chart, series: [{ name: "s", values: [1] }] }],
      /"e0" \(chart\): series\[0\]\.values has 1 value but there are 3 labels/,
    ],
    [
      "图表非有限数",
      [{ ...chart, series: [{ name: "s", values: [1, NaN, 2] }] }],
      /series\[0\]\.values\[1\] must be a finite number or null/,
    ],
    ["饼图多系列", [pie([1, 2], 1)], /series must have exactly 1 item for a pie/],
    ["饼图片数", [pie(Array(9).fill(1))], /labels must have at most 8/],
    ["饼图负值", [pie([1, -1])], /values\[1\] must be zero or more/],
    ["饼图全零", [pie([0, 0])], /add up to more than zero/],
    [
      "标签页太少",
      [text("a"), { type: "tabs", tabs: [{ label: "一", children: ["a"] }] }],
      /tabs must have 2-6 items/,
    ],
    ["总量超限", [{ type: "text", text: "字".repeat(30_000) }], /over the 65536 byte limit/],
  ])("%s：报错写明元素、字段和原因", async (_name, elements, message) => {
    await expect(setup().render(elements)).rejects.toThrow(message)
  })

  it("媒体文件逐项校验：缺 alt、来源不支持、相对路径、不存在、目录、内容不符、过大", async () => {
    const { render } = setup()
    const fake = join(root, "fake.png")
    const huge = join(root, "huge.png")
    const image = (source: unknown, alt: string | undefined = "图") =>
      render([{ type: "image", id: "i", source, ...(alt ? { alt } : {}) }])

    await writeFile(fake, "not an image")
    await writeFile(huge, "")
    await truncate(huge, GENUI_LIMITS.imageBytes + 1)
    await expect(image({ kind: "file", path: png }, "")).rejects.toThrow(
      /"i" \(image\): alt is req/,
    )
    await expect(image({ kind: "url", path: png })).rejects.toThrow(
      /source\.kind must be one of file/,
    )
    await expect(image({ kind: "file", path: "a.png" })).rejects.toThrow(
      /source\.path must be an abs/,
    )
    await expect(image({ kind: "file", path: join(root, "no.png") })).rejects.toThrow(/ENOENT/)
    await expect(image({ kind: "file", path: root })).rejects.toThrow(/not a regular file/)
    await expect(image({ kind: "file", path: fake })).rejects.toThrow(/none of image\/png/)
    await expect(image({ kind: "file", path: huge })).rejects.toThrow(
      /over the 20971520 byte limit/,
    )
  })
})

const form = {
  question: "用哪个方案？",
  submitLabel: "确定",
  elements: [
    chart,
    { type: "choice", id: "plan", label: "方案", options },
    { type: "choice", id: "extra", label: "附加", options, multiple: true, required: false },
    { type: "input", id: "note", label: "备注" },
    { type: "input", id: "name", label: "名字" },
  ],
}

describe("ask_with_ui", () => {
  it("先发布界面再等待；提交的值对照界面清洗，没填的标明", async () => {
    const { ask, reply, listeners, tool } = setup()
    const { published, result } = ask(form)
    const partial = await published

    expect(tool(ASK_WITH_UI_TOOL).executionMode).toBe("sequential")
    expect(partial.details).toEqual({
      genui: expect.objectContaining({ question: form.question, submitLabel: "确定" }),
    })
    expect(
      partial.details.genui.elements.slice(1).map((item) => "required" in item && item.required),
    ).toEqual([true, false, false, false])
    reply({ toolCallId: "other", outcome: { status: "declined" } })
    reply({
      toolCallId: "call-1",
      outcome: {
        status: "submitted",
        values: {
          plan: { kind: "choice", selected: ["没有", "乙", "甲"] },
          extra: { kind: "choice", selected: ["甲", "甲", "乙", 3] },
          note: { kind: "choice", selected: ["甲"] },
          name: { kind: "text", text: "小猪" },
          ghost: { kind: "text", text: "x" },
          e0: { kind: "text", text: "x" },
        },
      },
    })
    const { content, details } = await result

    expect(details).toEqual({
      genui: partial.details.genui,
      outcome: {
        status: "submitted",
        values: {
          plan: { kind: "choice", selected: ["乙"] },
          extra: { kind: "choice", selected: ["甲", "乙"] },
          name: { kind: "text", text: "小猪" },
        },
      },
    })
    expect(content).toEqual([
      { type: "text", text: "方案: 乙\n附加: 甲, 乙\n备注: (not answered)\n名字: 小猪" },
    ])
    expect(listeners.size).toBe(0)
  })

  it("跳过与打字回复各有说明，回复带上图片", async () => {
    const image = { type: "image", data: "aGk=", mimeType: "image/png" }
    const answer = async (event: object) => {
      const { ask, reply, listeners } = setup()
      const { published, result } = ask(form)
      await published
      reply({ toolCallId: "call-1", ...event })
      const done = await result
      expect(listeners.size).toBe(0)
      return done
    }
    const declined = await answer({ outcome: { status: "declined" } })
    const replied = await answer({
      outcome: { status: "replied", text: "先别做" },
      images: [image],
    })

    expect(declined.details.outcome).toEqual({ status: "declined" })
    expect(declined.content[0]!.text).toMatch(/skipped .*do not treat this as approval/)
    expect(replied.details.outcome).toEqual({ status: "replied", text: "先别做" })
    expect(replied.content[0]!.text).toMatch(/did not submit the form[\s\S]*\n\n先别做$/)
    expect(replied.content[1]).toEqual(image)
  })

  it("中止以 interrupted 结束并保留界面，监听全部清掉；开始前已中止也一样", async () => {
    for (const early of [false, true]) {
      const { ask, listeners } = setup()
      const controller = new AbortController()

      if (early) controller.abort()
      const { published, result } = ask(form, controller.signal)

      if (!early) {
        await published
        expect(listeners.size).toBe(1)
        controller.abort()
      }
      const { content, details } = await result

      expect(details.outcome).toEqual({ status: "interrupted" })
      expect(details.genui.question).toBe(form.question)
      expect(content[0]!.text).toMatch(/interrupted .*do not treat this as approval/)
      expect(listeners.size).toBe(0)
    }
  })

  it.each<[string, object, RegExp]>([
    [
      "没有输入组件",
      { question: "？", elements: [text()] },
      /at least one input component: choice, inp/,
    ],
    ["没有问题", { elements: form.elements }, /question is required/],
    [
      "选项太少",
      { question: "？", elements: [{ type: "choice", label: "a", options: [{ label: "甲" }] }] },
      /"e0" \(choice\): options must have 2-8 items, got 1/,
    ],
    [
      "选项重名",
      {
        question: "？",
        elements: [{ type: "choice", label: "a", options: [{ label: "甲" }, { label: "甲" }] }],
      },
      /options\[1\]\.label "甲" is used by more than one option/,
    ],
  ])("%s：报错且不留监听", async (_name, params, message) => {
    const { ask, listeners } = setup()

    await expect(ask(params).result).rejects.toThrow(message)
    expect(listeners.size).toBe(0)
  })
})

describe("扩展组件", () => {
  it("新组件只需注册定义，就进入 schema、组件清单、媒体校验和摘要", async () => {
    type Video = GenuiMediaElement & { type: "video"; loop?: boolean }
    const video: MediaComponent<Video> = {
      type: "video",
      category: "media",
      description: "Local MP4 video",
      media: {
        types: { "video/mp4": (head) => head.toString("latin1", 4, 8) === "ftyp" },
        maxBytes: 32,
      },
      properties: { loop: { type: "boolean" } },
      required: [],
      normalize: (raw) => (raw.loop === true ? { loop: true } : {}),
      summary: ({ alt }) => named("video", alt),
    }
    const { tool, render } = setup((pi) =>
      registerGenui(pi, createRegistry([...COMPONENTS, video])),
    )
    const mp4 = join(root, "clip.mp4")

    await writeFile(mp4, Buffer.from("\0\0\0\x18ftypisom", "latin1"))
    for (const name of [RENDER_UI_TOOL, ASK_WITH_UI_TOOL]) {
      const { description, parameters } = tool(name)
      const schema = parameters.properties.elements.items.anyOf.at(-1)!

      expect(schema.properties.type!.enum).toEqual(["video"])
      expect(Object.keys(schema.properties)).toEqual(["type", "id", "alt", "loop", "source"])
      expect(schema.required).toEqual(["type", "alt", "source"])
      expect(description).toContain("- video (media): Local MP4 video")
    }
    const element = { type: "video", alt: "演示", loop: true, source: { kind: "file", path: mp4 } }
    const { content, details } = await render([element])

    expect(details.genui.elements).toEqual([
      { ...element, id: "e0", source: { ...element.source, mimeType: "video/mp4" } },
    ])
    expect(content[0]!.text).toContain('- video "演示"')
    await expect(render([{ ...element, source: { kind: "file", path: png } }])).rejects.toThrow(
      /"e0" \(video\): source\.path is not a supported file: its content is none of video\/mp4/,
    )
    await expect(render([{ ...element, alt: undefined }])).rejects.toThrow(/alt is required/)
  })
})
