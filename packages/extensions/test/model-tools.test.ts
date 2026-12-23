import { readFile } from "node:fs/promises"
import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  GATEWAY_CALL_CHANNEL,
  MODEL_READ_TOOLS,
  MODEL_TOOLS,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallOutcome,
} from "@piggy/protocol"
import { describe, expect, it } from "vitest"

import modelTools from "../src/model-tools/index.ts"

type ToolResult = {
  content: { type: string; text?: string; data?: string }[]
  details: Record<string, unknown>
}

function harness(result: Record<string, unknown> = {}) {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const envelopes: GatewayCallEnvelope[] = []

  events.on(GATEWAY_CALL_CHANNEL, (data) => {
    const envelope = data as GatewayCallEnvelope

    envelopes.push(envelope)
    envelope.respond({
      ok: true,
      result: { op: envelope.call.op, ...result },
    } as unknown as GatewayCallOutcome)
  })
  modelTools({
    events,
    registerTool: (tool: ToolDefinition) => tools.set(tool.name, tool),
  } as unknown as ExtensionAPI)
  return {
    tools,
    envelopes,
    calls: (): GatewayCall[] => envelopes.map((item) => item.call),
    run: async (name: string, params: Record<string, unknown>) =>
      (await tools.get(name)!.execute("call-1", params as never, undefined, undefined, {
        sessionManager: { getSessionId: () => "s-1" },
      } as never)) as ToolResult,
  }
}

describe("模型工具扩展", () => {
  it("注册三个工具；只读名单不含生图", () => {
    expect([...harness().tools.keys()]).toEqual([...MODEL_TOOLS])
    expect([...MODEL_READ_TOOLS]).toEqual(["model_list", "classify"])
  })

  it("列模型转发类型与 query，按服务商分组输出；没有时说明原因", async () => {
    const h = harness({
      providers: [
        {
          provider: "acme",
          providerName: "Acme",
          models: [
            { id: "painter", name: "Painter", input: ["text", "image"], output: ["image"] },
            { id: "sketch", name: "Sketch", input: ["text"], output: ["image"] },
          ],
        },
      ],
    })
    const listed = await h.run("model_list", { type: "image", query: "acme" })

    expect(h.calls()).toEqual([
      { op: "model_tools.list", sessionId: "s-1", type: "image", query: "acme" },
    ])
    expect(listed.content[0]!.text).toBe(
      "acme (Acme)\n- painter · Painter · input: text, image · output: image\n- sketch · Sketch · input: text · output: image",
    )
    expect(listed.details).toEqual({ subject: { type: "image", query: "acme", count: 2 } })
    const none = harness({ providers: [] })

    expect((await none.run("model_list", { type: "classifier" })).content[0]!.text).toMatch(
      /sign in/,
    )
    expect(
      (await none.run("model_list", { type: "classifier", query: "x" })).content[0]!.text,
    ).toBe("No classifier models match.")
  })

  it("生图回传图片块，details 不含 base64；预览缺失时说明", async () => {
    const block = { type: "image", data: "QkFTRTY0", mimeType: "image/png" }
    const h = harness({
      provider: "acme",
      model: "painter",
      stopReason: "stop",
      text: "画好了",
      images: [
        { path: "/g/a.png", mimeType: "image/png", width: 640, height: 360, block },
        { path: "/g/b.png", mimeType: "image/png" },
      ],
    })
    const params = {
      provider: "acme",
      model: "painter",
      prompt: "灯塔",
      referenceImages: ["/ref.png"],
      aspectRatio: "16:9",
      size: "2K",
      name: "cover",
    }
    const made = await h.run("generate_images", params)

    expect(h.calls()).toEqual([{ ...params, op: "model_tools.generate_images", sessionId: "s-1" }])
    expect(h.envelopes[0]!.timeoutMs).toBe(600_000)
    expect(made.content).toEqual([
      {
        type: "text",
        text: "stopReason: stop\nSaved images:\n- /g/a.png · image/png · 640x360\n- /g/b.png · image/png · preview unavailable\n\n画好了",
      },
      block,
    ])
    expect(made.details).toEqual({
      subject: {
        provider: "acme",
        model: "painter",
        stopReason: "stop",
        images: [
          { path: "/g/a.png", mimeType: "image/png" },
          { path: "/g/b.png", mimeType: "image/png" },
        ],
      },
    })
    expect(JSON.stringify(made.details)).not.toContain(block.data)
  })

  it("服务商报错写进结果，不抛错", async () => {
    const h = harness({
      provider: "acme",
      model: "painter",
      stopReason: "error",
      errorMessage: "429",
      images: [],
    })
    const failed = await h.run("generate_images", {
      provider: "acme",
      model: "painter",
      prompt: "x",
    })

    expect(failed.content).toEqual([
      { type: "text", text: "stopReason: error\nerrorMessage: 429\nNo images." },
    ])
    expect(failed.details).toMatchObject({ subject: { stopReason: "error", errorMessage: "429" } })
  })

  it("分类转发状态、图片与问题，返回结构化答案", async () => {
    const answers = { spam: { type: "bool", probability: 0.02 } }
    const h = harness({ provider: "acme", model: "judge", stopReason: "stop", answers })
    const params = {
      provider: "acme",
      model: "judge",
      state: { text: "你好" },
      images: ["/a.png"],
      questions: {
        spam: { type: "bool", instructions: "垃圾？", criteria: { true: "是", false: "否" } },
      },
    }
    const judged = await h.run("classify", params)
    const [head, ...json] = judged.content[0]!.text!.split("\n")

    expect(h.calls()).toEqual([{ ...params, op: "model_tools.classify", sessionId: "s-1" }])
    expect(head).toBe("stopReason: stop")
    expect(JSON.parse(json.join("\n"))).toEqual(answers)
    expect(judged.details).toEqual({
      subject: { provider: "acme", model: "judge", stopReason: "stop", count: 1 },
    })
  })

  it("说明文档与示意图符合扩展规范", async () => {
    const read = (name: string) =>
      readFile(new URL(`../src/model-tools/${name}`, import.meta.url), "utf8")

    for (const name of ["README.md", "README.en.md"])
      expect(await read(name)).toMatch(/^# .+\n\n.+\n\n!\[[^\]]+\]\(\.\/diagram\.svg\)/)
    const svg = await read("diagram.svg")

    expect(svg).toContain('viewBox="0 0 560 180"')
    expect(svg).not.toMatch(/<script|<style|https?:\/\/(?!www\.w3\.org)/)
  })
})
