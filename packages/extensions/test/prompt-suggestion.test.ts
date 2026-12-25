import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import {
  createEventBus,
  type ExtensionAPI,
  type ExtensionContext,
} from "@earendil-works/pi-coding-agent"
import { SUGGESTION_CHANNEL, type SuggestionRequest } from "@piggy/protocol/source"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import promptSuggestion from "../src/prompt-suggestion/index.ts"
import { cleanSuggestion, recentTurn } from "../src/prompt-suggestion/prompt.ts"

const MAIN = { provider: "faux", id: "main", reasoning: true }
const SMALL = { provider: "faux", id: "small" }
const previousAgentDir = process.env.PI_CODING_AGENT_DIR
let root: string

beforeEach(async () => {
  root = await mkdtemp(join(tmpdir(), "piggy-suggestion-"))
  process.env.PI_CODING_AGENT_DIR = join(root, "agent")
  await mkdir(join(root, "agent"), { recursive: true })
})

afterEach(async () => {
  if (previousAgentDir === undefined) delete process.env.PI_CODING_AGENT_DIR
  else process.env.PI_CODING_AGENT_DIR = previousAgentDir
  await rm(root, { recursive: true, force: true, maxRetries: 5 })
})

const usage = (cacheRead: number) => ({
  input: 10,
  output: 5,
  cacheRead,
  cacheWrite: 0,
  totalTokens: 15 + cacheRead,
  cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
})

const user = (text: string) => ({ role: "user", content: text, timestamp: 1 })
const assistant = (text: string, cacheRead = 0) => ({
  role: "assistant",
  provider: "faux",
  model: "main",
  stopReason: "stop",
  usage: usage(cacheRead),
  content: [{ type: "text", text }],
})
const entries = (...messages: object[]) =>
  messages.map((message, index) => ({ type: "message", id: `e${index}`, message }))

interface Sent {
  systemPrompt?: string
  messages: { role: string; content: unknown }[]
}

async function harness(options: { cacheRead?: number; hits?: number; reply?: string } = {}) {
  const handlers = new Map<string, (event: unknown, ctx: ExtensionContext) => unknown>()
  const events = createEventBus()
  const appendUsage = vi.fn()
  const streamSimple = vi.fn(
    (_model: unknown, _context: Sent, _options: Record<string, unknown>) => ({
      result: async () => ({
        ...assistant(options.reply ?? "跑一遍测试", options.hits ?? 0),
      }),
    }),
  )
  const ctx = {
    cwd: root,
    model: MAIN,
    modelRegistry: {
      find: (_provider: string, id: string) => (id === "small" ? SMALL : undefined),
      hasConfiguredAuth: () => true,
      streamSimple,
    },
    sessionManager: {
      getSessionId: () => "s1",
      getBranch: () => entries(user("修登录"), assistant("修好了", options.cacheRead)),
    },
  } as unknown as ExtensionContext

  promptSuggestion({
    events,
    appendUsage,
    getThinkingLevel: () => "high",
    on: (name: string, handler: (event: unknown, ctx: ExtensionContext) => unknown) =>
      void handlers.set(name, handler),
  } as unknown as ExtensionAPI)
  const emit = async (name: string, event: object = {}) => handlers.get(name)?.(event, ctx)
  await emit("session_start")
  return {
    streamSimple,
    appendUsage,
    emit,
    sendTurn: () =>
      emit("context_with_system", {
        messages: [{ role: "system", content: "系统提示", timestamp: 0 }, user("修登录")],
      }),
    ask: (sessionId = "s1", signal = new AbortController().signal) =>
      new Promise<string | undefined>((resolve) => {
        events.emit(SUGGESTION_CHANNEL, {
          sessionId,
          signal,
          respond: resolve,
        } satisfies SuggestionRequest)
        setTimeout(() => resolve(undefined), 100)
      }),
  }
}

describe("prompt-suggestion", () => {
  it("清洗回复：去成对引号，丢弃 NONE、纯标点和超长内容", () => {
    expect(cleanSuggestion("「跑一遍测试」\n多余")).toBe("跑一遍测试")
    expect(cleanSuggestion("「修复」后提交")).toBe("「修复」后提交")
    expect(cleanSuggestion("NONE.")).toBeUndefined()
    expect(cleanSuggestion("—")).toBeUndefined()
    expect(cleanSuggestion("长".repeat(301))).toBeUndefined()
  })

  it("最近一轮带前几条用户消息，长回复留结尾", () => {
    const text = recentTurn(
      entries(
        user("第一条"),
        assistant("好"),
        user("第二条"),
        assistant(`开头${"x".repeat(3000)}结尾`),
      ) as never,
    )!

    expect(text).toContain("- 第一条")
    expect(text).toContain("Last user message:\n第二条")
    expect(text).toContain("结尾")
    expect(text).not.toContain("开头")
  })

  it("上一轮命中缓存时重发完整上下文，并记录用量", async () => {
    const h = await harness({ cacheRead: 5000, hits: 5000 })
    await h.sendTurn()

    expect(await h.ask()).toBe("跑一遍测试")
    const [model, context, options] = h.streamSimple.mock.calls[0]!
    expect(model).toBe(MAIN)
    expect(context.messages.map((message) => message.role)).toEqual([
      "system",
      "user",
      "assistant",
      "user",
    ])
    expect(options).toMatchObject({ sessionId: "s1", reasoning: "high", disableContinuation: true })
    expect(h.appendUsage).toHaveBeenCalledWith(
      expect.objectContaining({ kind: "prompt_suggestion", provider: "faux", model: "main" }),
    )
  })

  it("重发后没命中缓存，之后只带最近一轮", async () => {
    const h = await harness({ cacheRead: 5000, hits: 0 })
    await h.sendTurn()
    await h.ask()
    await h.sendTurn()
    await h.ask()

    expect(h.streamSimple.mock.calls[0]![1].messages).toHaveLength(4)
    expect(h.streamSimple.mock.calls[1]![1].messages).toHaveLength(1)
  })

  it("上一轮没有缓存时只带最近一轮", async () => {
    const h = await harness()
    await h.sendTurn()
    await h.ask()

    expect(h.streamSimple.mock.calls[0]![1].messages).toHaveLength(1)
  })

  it("指定别的模型时用该模型，只带最近一轮", async () => {
    await writeFile(
      join(root, "agent", "extension-settings.json"),
      JSON.stringify({ "prompt-suggestion": { model: "faux/small" } }),
    )
    const h = await harness({ cacheRead: 5000 })
    await h.sendTurn()
    await h.ask()

    expect(h.streamSimple.mock.calls[0]![0]).toBe(SMALL)
    expect(h.streamSimple.mock.calls[0]![1].messages).toHaveLength(1)
  })

  it("禁止发送图片时不重发原上下文", async () => {
    await writeFile(
      join(root, "agent", "settings.json"),
      JSON.stringify({ images: { blockImages: true } }),
    )
    const h = await harness({ cacheRead: 5000 })
    await h.sendTurn()
    await h.ask()

    expect(h.streamSimple.mock.calls[0]![1].messages).toHaveLength(1)
  })

  it("别的会话的请求不理会，取消后不记用量，关闭后不再响应", async () => {
    const h = await harness()

    expect(await h.ask("s2")).toBeUndefined()
    expect(h.streamSimple).not.toHaveBeenCalled()
    expect(await h.ask("s1", AbortSignal.abort())).toBe("")
    expect(h.appendUsage).not.toHaveBeenCalled()
    h.streamSimple.mockClear()
    await h.emit("session_shutdown")
    expect(await h.ask()).toBeUndefined()
    expect(h.streamSimple).not.toHaveBeenCalled()
  })
})
