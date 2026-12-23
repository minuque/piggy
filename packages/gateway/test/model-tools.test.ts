import { mkdir, mkdtemp, readdir, readFile, rm, truncate, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { dirname, join } from "node:path"
import { createEventBus, ModelRuntime } from "@earendil-works/pi-coding-agent"
import {
  createProvider,
  type AssistantImages,
  type ClassifierResult,
  type ImagesContext,
  type ImagesOptions,
} from "@earendil-works/pi-ai"
import { fauxAssistantMessage, fauxToolCall } from "@earendil-works/pi-ai/providers/faux"
import {
  MODEL_READ_TOOLS,
  MODEL_TOOL_IMAGE_MAX_BYTES,
  MODEL_TOOLS,
  type ClassifyAnswer,
  type ClassifyQuestion,
  type GatewayCall,
  type GatewayCallFor,
} from "@piggy/protocol"
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest"

import { GatewayBroker } from "../src/server/gateway-broker.js"
import { modelToolCalls } from "../src/server/model-tools.js"
import { startFauxGateway, type FauxGateway } from "./faux-gateway.js"

const PNG =
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGNgYGD4DwABBAEAX+XDSwAAAABJRU5ErkJggg=="
const png = { type: "image" as const, data: PNG, mimeType: "image/png" }
const cost = { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 }

const QUESTIONS: Record<string, ClassifyQuestion> = {
  kind: { type: "choice", instructions: "哪一类", criteria: { bug: "坏了", idea: "想法" } },
  urgency: { type: "score", instructions: "多急", criteria: ["不急", "一般", "很急"] },
  spam: { type: "bool", instructions: "是不是垃圾", criteria: { true: "是", false: "不是" } },
}
const ANSWERS: Record<string, ClassifyAnswer> = {
  kind: { type: "choice", choice: "bug", probabilities: { bug: 0.9, idea: 0.1 }, confidence: 0.8 },
  urgency: { type: "score", score: 1.7, confidence: 0.6 },
  spam: { type: "bool", probability: 0.02 },
}

function studio(id: string, signedIn: boolean) {
  const base = { provider: id, baseUrl: "http://127.0.0.1:1", cost }
  const generateImages = vi.fn(
    async (
      _model: unknown,
      _context: ImagesContext,
      _options?: ImagesOptions,
    ): Promise<AssistantImages> => ({
      api: "fake-image",
      provider: id,
      model: "painter",
      output: [{ type: "text", text: "画好了" }, png, png],
      stopReason: "stop",
      timestamp: 1,
    }),
  )
  const classify = vi.fn(async (_model: unknown, _context: unknown): Promise<ClassifierResult> => ({
    api: "fake-classify",
    provider: id,
    model: "judge",
    answers: ANSWERS,
    stopReason: "stop",
    timestamp: 1,
  }))
  const provider = createProvider({
    id,
    name: `${id} 工作室`,
    auth: { apiKey: { name: id, resolve: async () => (signedIn ? { auth: {} } : undefined) } },
    models: [
      {
        ...base,
        type: "image",
        id: "painter",
        name: "Painter Pro",
        api: "fake-image",
        input: ["text", "image"],
        output: ["text", "image"],
      },
      {
        ...base,
        type: "image",
        id: "sketch",
        name: "Sketch",
        api: "fake-image",
        input: ["text"],
        output: ["image"],
      },
      {
        ...base,
        type: "classifier",
        id: "judge",
        name: "Judge",
        api: "fake-classify",
        input: ["text"],
        contextWindow: 1000,
      },
      {
        ...base,
        type: "classifier",
        id: "judge-vision",
        name: "Judge Vision",
        api: "fake-classify",
        input: ["text", "image"],
        contextWindow: 1000,
      },
    ],
    images: { "fake-image": { generateImages } },
    classifiers: { "fake-classify": { classify } },
  })

  return { provider, generateImages, classify }
}

describe("模型工具调用", () => {
  let root: string
  let broker: GatewayBroker
  let acme: ReturnType<typeof studio>
  const draw = {
    op: "model_tools.generate_images",
    sessionId: "s-1",
    provider: "acme",
    model: "painter",
    prompt: "灯塔",
  } as const
  const judge = {
    op: "model_tools.classify",
    sessionId: "s-1",
    provider: "acme",
    model: "judge",
    state: { text: "按钮坏了" },
    questions: QUESTIONS,
  } as const
  const call = async <Op extends GatewayCall["op"]>(request: GatewayCallFor<Op>) => {
    const outcome = await broker.invoke<Op>(request)
    if (!outcome.ok) throw Object.assign(new Error(outcome.error.message), outcome.error)
    return outcome.result
  }

  beforeEach(async () => {
    root = await mkdtemp(join(tmpdir(), "piggy-model-tools-"))
    const runtime = await ModelRuntime.create({
      allowModelNetwork: false,
      authPath: join(root, "auth.json"),
      modelsPath: join(root, "models.json"),
    })

    acme = studio("acme", true)
    runtime.registerNativeProvider(acme.provider)
    runtime.registerNativeProvider(studio("locked", false).provider)
    broker = new GatewayBroker(
      createEventBus(),
      modelToolCalls({
        runtime: async () => runtime,
        isLive: (id) => id === "s-1",
        imagesDir: join(root, "generated-images"),
      }),
    )
  })
  afterEach(async () => {
    broker.close()
    await rm(root, { recursive: true, force: true, maxRetries: 5 })
  })

  it("按服务商分组列出已登录的模型，query 每个词都要命中", async () => {
    const list = async (type: "image" | "classifier", query?: string) =>
      (
        await call<"model_tools.list">({
          op: "model_tools.list",
          sessionId: "s-1",
          type,
          ...(query === undefined ? {} : { query }),
        })
      ).providers.filter((item) => item.provider === "acme" || item.provider === "locked")

    expect(await list("image")).toEqual([
      {
        provider: "acme",
        providerName: "acme 工作室",
        models: [
          {
            id: "painter",
            name: "Painter Pro",
            input: ["text", "image"],
            output: ["text", "image"],
          },
          { id: "sketch", name: "Sketch", input: ["text"], output: ["image"] },
        ],
      },
    ])
    expect((await list("classifier"))[0]!.models[0]).toEqual({
      id: "judge",
      name: "Judge",
      input: ["text"],
    })
    expect((await list("image", " 工作室  PAINT "))[0]!.models.map((item) => item.id)).toEqual([
      "painter",
    ])
    expect(await list("image", "acme missing")).toEqual([])
    await expect(list("chat" as never)).rejects.toMatchObject({ code: "invalid_request" })
  })

  it("每张图存成新文件，重名不覆盖；参数与参考图原样交给服务商", async () => {
    const reference = join(root, "ref.png")

    await writeFile(reference, Buffer.from(PNG, "base64"))
    const request = {
      ...draw,
      name: "../封面.png",
      referenceImages: [reference],
      aspectRatio: "16:9",
      size: "2K",
    }
    const first = await call<"model_tools.generate_images">(request)
    const second = await call<"model_tools.generate_images">(request)
    const paths = [...first.images, ...second.images].map((item) => item.path)

    expect(first).toMatchObject({
      provider: "acme",
      model: "painter",
      stopReason: "stop",
      text: "画好了",
    })
    expect(new Set(paths).size).toBe(4)
    for (const path of paths) {
      expect(dirname(path)).toBe(join(root, "generated-images", "s-1"))
      expect(path).toMatch(/封面-[0-9a-f]{8}\.png$/)
      expect((await readFile(path)).toString("base64")).toBe(PNG)
    }
    expect(first.images[0]).toMatchObject({
      mimeType: "image/png",
      width: 1,
      height: 1,
      block: { type: "image", mimeType: "image/png" },
    })
    const [, context, options] = acme.generateImages.mock.calls[0]!

    expect(context).toEqual({ input: [{ type: "text", text: "灯塔" }, png] })
    expect(options).toMatchObject({ aspectRatio: "16:9", size: "2K" })
    expect(options?.signal).toBeInstanceOf(AbortSignal)
  })

  it("服务商报错原样带回，已生成的图照样落盘；解码不了的图没有预览", async () => {
    acme.generateImages.mockResolvedValueOnce({
      api: "fake-image",
      provider: "acme",
      model: "painter",
      output: [{ type: "image", data: "AAAA", mimeType: "image/png" }],
      stopReason: "error",
      errorMessage: "429 rate limited",
      timestamp: 1,
    })
    const result = await call<"model_tools.generate_images">(draw)

    expect(result).toMatchObject({ stopReason: "error", errorMessage: "429 rate limited" })
    expect(result.images).toEqual([{ path: expect.any(String), mimeType: "image/png" }])
    expect(await readdir(join(root, "generated-images", "s-1"))).toHaveLength(1)
  })

  it("参考图必须是存在的、大小合适的本机图片，且模型要收图", async () => {
    const text = join(root, "note.png")
    const big = join(root, "big.png")

    await writeFile(text, "不是图片")
    await writeFile(big, Buffer.from(PNG, "base64"))
    await truncate(big, MODEL_TOOL_IMAGE_MAX_BYTES + 1)
    await mkdir(join(root, "dir.png"))
    for (const [referenceImages, message] of [
      [["ref.png"], /absolute/],
      [[join(root, "missing.png")], /not found/],
      [[join(root, "dir.png")], /not found/],
      [[text], /Not a supported image/],
      [[big], /larger than 20 MB/],
      [Array.from({ length: 9 }, () => text), /At most 8/],
    ] as const)
      await expect(
        call<"model_tools.generate_images">({ ...draw, referenceImages: [...referenceImages] }),
      ).rejects.toMatchObject({ code: "invalid_request", message: expect.stringMatching(message) })
    await writeFile(text, Buffer.from(PNG, "base64"))
    await expect(
      call<"model_tools.generate_images">({ ...draw, model: "sketch", referenceImages: [text] }),
    ).rejects.toMatchObject({ code: "invalid_request", message: /reference images/ })
    expect(acme.generateImages).not.toHaveBeenCalled()
  })

  it("不存在的模型、没登录的服务商、不在场的会话都报清楚", async () => {
    for (const [patch, code] of [
      [{ model: "nope" }, "not_found"],
      [{ model: "judge" }, "not_found"],
      [{ provider: "locked" }, "invalid_request"],
      [{ sessionId: "../../x" }, "not_found"],
      [{ prompt: " " }, "invalid_request"],
    ] as const)
      await expect(
        call<"model_tools.generate_images">({ ...draw, ...patch }),
      ).rejects.toMatchObject({ code })
    await expect(
      call<"model_tools.classify">({ ...judge, provider: "locked" }),
    ).rejects.toMatchObject({ code: "invalid_request", message: /credentials/ })
    expect(await readdir(root)).not.toContain("generated-images")
  })

  it("三种问题的答案原样返回；不收图的分类器传图报错，收图的能拿到图", async () => {
    const image = join(root, "shot.png")

    await writeFile(image, Buffer.from(PNG, "base64"))
    expect(await call<"model_tools.classify">(judge)).toEqual({
      op: "model_tools.classify",
      provider: "acme",
      model: "judge",
      stopReason: "stop",
      answers: ANSWERS,
    })
    expect(acme.classify.mock.calls[0]![1]).toEqual({ state: judge.state, questions: QUESTIONS })
    await expect(call<"model_tools.classify">({ ...judge, images: [image] })).rejects.toMatchObject(
      { code: "invalid_request", message: /does not accept images/ },
    )
    await call<"model_tools.classify">({ ...judge, model: "judge-vision", images: [image] })
    expect(acme.classify.mock.calls[1]![1]).toMatchObject({ images: [png] })
  })

  it("写错的问题在请求前就拒绝", async () => {
    const ask = (question: unknown) =>
      call<"model_tools.classify">({ ...judge, questions: { q: question } as never })

    for (const question of [
      undefined,
      { type: "bool", criteria: { true: "是", false: "否" } },
      { type: "other", instructions: "?", criteria: {} },
      { type: "choice", instructions: "?", criteria: { a: "只有一个" } },
      { type: "score", instructions: "?", criteria: { low: "a", high: "b" } },
      { type: "bool", instructions: "?", criteria: { true: "是" } },
    ])
      await expect(ask(question)).rejects.toMatchObject({ code: "invalid_request" })
    await expect(call<"model_tools.classify">({ ...judge, questions: {} })).rejects.toMatchObject({
      code: "invalid_request",
    })
    await expect(
      call<"model_tools.classify">({ ...judge, state: [] as never }),
    ).rejects.toMatchObject({ code: "invalid_request" })
    expect(acme.classify).not.toHaveBeenCalled()
  })
})

describe("会话里的模型工具", () => {
  let gw: FauxGateway

  beforeAll(async () => {
    gw = await startFauxGateway("model-tools")
    ;(await gw.service.modelRuntime()).registerNativeProvider(studio("acme", true).provider)
  })
  afterAll(() => gw.stop())

  it("只读会话能列模型和分类，不能生图", async () => {
    const names = (id: string) =>
      gw.service
        .liveSession(id)!
        .toolNames("active")
        .filter((name) => (MODEL_TOOLS as readonly string[]).includes(name))
        .sort()
    const writable = await gw.session()
    const readonly = await gw.session({ workspace: { access: "readonly" } })

    expect(names(writable.id)).toEqual([...MODEL_TOOLS].sort())
    expect(names(readonly.id)).toEqual([...MODEL_READ_TOOLS].sort())
  })

  it("模型生图后能直接看到图，会话文件的 details 只有路径与类型", async () => {
    const session = await gw.session()
    let seen: unknown

    gw.on("画一张", () =>
      fauxAssistantMessage(
        fauxToolCall("generate_images", { provider: "acme", model: "painter", prompt: "灯塔" }),
        { stopReason: "toolUse" },
      ),
    )
    gw.on("Saved images:", (context) => {
      seen = context.messages.at(-1)
      return fauxAssistantMessage("画完了")
    })
    await gw.request({ command: "prompt", sessionId: session.id, message: "画一张" })
    await vi.waitFor(() => expect(seen).toBeDefined(), 10_000)
    const { content, details } = seen as {
      content: { type: string }[]
      details: { subject: { images: { path: string }[] } }
    }

    expect(content.map((part) => part.type)).toEqual(["text", "image", "image"])
    expect(JSON.stringify(details)).not.toContain(PNG.slice(0, 20))
    expect(details.subject.images).toHaveLength(2)
    expect(details.subject.images[0]!.path).toContain(
      join(gw.root, "home", "generated-images", session.id),
    )
    await vi.waitFor(() => expect(gw.leftovers()).toEqual({ unexpected: [], unused: [] }))
  })
})
