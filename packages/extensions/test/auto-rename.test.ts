import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { ExtensionAPI, ExtensionContext } from "@earendil-works/pi-coding-agent"
import { SIDECHAT_ENTRY } from "@piggy/protocol"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { loadAutoRenameConfig } from "../src/auto-rename/config.ts"
import autoRename, { cleanTitle, collectSnippet } from "../src/auto-rename/index.ts"

let root: string
let agentDir: string
let cwd: string
const previousAgentDir = process.env.PI_CODING_AGENT_DIR

beforeEach(async () => {
  root = await mkdtemp(join(tmpdir(), "piggy-auto-rename-"))
  agentDir = join(root, "agent")
  cwd = join(root, "work")
  process.env.PI_CODING_AGENT_DIR = agentDir
  await mkdir(agentDir, { recursive: true })
  await mkdir(join(cwd, ".pi"), { recursive: true })
})

afterEach(async () => {
  if (previousAgentDir === undefined) delete process.env.PI_CODING_AGENT_DIR
  else process.env.PI_CODING_AGENT_DIR = previousAgentDir
  await rm(root, { recursive: true, force: true, maxRetries: 5 })
})

function createHarness(options: {
  initialName?: string
  replyText?: string
  branch?: Array<Record<string, unknown>>
  models?: Array<{ provider: string; id: string; reasoning?: boolean }>
}) {
  const handlers = new Map<string, Array<(event: unknown, ctx: ExtensionContext) => unknown>>()
  const commands = new Map<
    string,
    { handler: (args: string, ctx: ExtensionContext) => Promise<void> }
  >()
  let sessionName = options.initialName
  const streamSimple = vi.fn(
    (_model: unknown, _context: unknown, _opts?: { signal?: AbortSignal }) => ({
      result: async () => ({
        role: "assistant",
        stopReason: "stop",
        content: [{ type: "text", text: options.replyText ?? "修复登录超时问题" }],
      }),
    }),
  )

  const pi = {
    on(event: string, handler: (event: unknown, ctx: ExtensionContext) => unknown) {
      const list = handlers.get(event) ?? []
      list.push(handler)
      handlers.set(event, list)
      return () => {}
    },
    registerCommand(
      name: string,
      opts: { handler: (args: string, ctx: ExtensionContext) => Promise<void> },
    ) {
      commands.set(name, opts)
    },
    getSessionName: () => sessionName,
    setSessionName: (name: string) => {
      sessionName = name
    },
  } as unknown as ExtensionAPI

  const ctx = {
    cwd,
    hasUI: true,
    ui: { notify: vi.fn() },
    model: { provider: "openai", id: "gpt-4o-mini" },
    modelRegistry: {
      find: (provider: string, id: string) =>
        options.models?.find((m) => m.provider === provider && m.id === id),
      hasConfiguredAuth: () => true,
      streamSimple,
    },
    sessionManager: {
      getBranch: () => options.branch ?? [],
    },
  } as unknown as ExtensionContext

  autoRename(pi)

  return {
    ctx,
    streamSimple,
    getName: () => sessionName,
    setName: (name: string) => {
      sessionName = name
    },
    async emit(event: string, payload: unknown) {
      for (const fn of handlers.get(event) ?? []) await fn(payload, ctx)
      await new Promise((resolve) => setTimeout(resolve, 10))
    },
    async runCommand(name: string, args = "") {
      await commands.get(name)?.handler(args, ctx)
    },
  }
}

describe("auto-rename", () => {
  it("清洗模型返回的引号与标点", () => {
    expect(cleanTitle("「修复会话重命名」\n第二行忽略")).toBe("修复会话重命名")
    expect(cleanTitle('"Title: Fix login timeout."')).toBe("Fix login timeout")
    expect(cleanTitle("标题：重构扩展设置页。")).toBe("重构扩展设置页")
  })

  it("按默认 -> 全局 -> 项目合并配置", async () => {
    await writeFile(
      join(agentDir, "extension-settings.json"),
      JSON.stringify({ "auto-rename": { timing: "on_first_message", language: "zh" } }),
    )
    await writeFile(
      join(cwd, ".pi", "extension-settings.json"),
      JSON.stringify({ "auto-rename": { model: "anthropic/claude-haiku-4-5" } }),
    )

    expect(loadAutoRenameConfig(cwd, agentDir)).toEqual({
      timing: "on_first_message",
      model: "anthropic/claude-haiku-4-5",
      thinking: "low",
      language: "zh",
    })
  })

  it("默认在首轮 agent_settled 后命名且不覆盖已有名字", async () => {
    const h = createHarness({
      branch: [
        { type: "message", message: { role: "user", content: "登录总是超时怎么查" } },
        {
          type: "message",
          message: { role: "assistant", content: [{ type: "text", text: "先看网关日志" }] },
        },
      ],
    })

    await h.emit("agent_settled", { aborted: false })
    expect(h.getName()).toBe("修复登录超时问题")
    expect(h.streamSimple).toHaveBeenCalledTimes(1)

    h.setName("手动标题")
    await h.emit("agent_settled", { aborted: false })
    expect(h.getName()).toBe("手动标题")
  })

  it("打开只有首轮且未命名的会话时补起标题", async () => {
    const firstTurn = [
      { type: "message", message: { role: "user", content: "登录总是超时怎么查" } },
      {
        type: "message",
        message: { role: "assistant", content: [{ type: "text", text: "先看网关日志" }] },
      },
    ]
    const h = createHarness({ branch: firstTurn })

    await h.emit("session_start", { reason: "resume" })
    expect(h.getName()).toBe("修复登录超时问题")

    const pending = createHarness({ branch: firstTurn.slice(0, 1) })
    await pending.emit("session_start", { reason: "resume" })
    expect(pending.streamSimple).not.toHaveBeenCalled()

    const named = createHarness({ branch: firstTurn, initialName: "手动标题" })
    await named.emit("session_start", { reason: "resume" })
    expect(named.streamSimple).not.toHaveBeenCalled()
  })

  it("命名模型留空时沿用默认模型并按思考强度请求", async () => {
    await writeFile(
      join(agentDir, "settings.json"),
      JSON.stringify({ defaultProvider: "deepseek", defaultModel: "v4-flash" }),
    )
    const fast = { provider: "deepseek", id: "v4-flash", reasoning: true }
    const h = createHarness({
      models: [fast],
      branch: [
        { type: "message", message: { role: "user", content: "登录总是超时怎么查" } },
        {
          type: "message",
          message: { role: "assistant", content: [{ type: "text", text: "先看网关日志" }] },
        },
      ],
    })

    await h.emit("agent_settled", { aborted: false })
    expect(h.streamSimple).toHaveBeenCalledWith(
      fast,
      expect.anything(),
      expect.objectContaining({ reasoning: "low" }),
    )
  })

  it("思考强度关闭时不向推理模型启用推理", async () => {
    await writeFile(
      join(cwd, ".pi", "extension-settings.json"),
      JSON.stringify({ "auto-rename": { thinking: "off" } }),
    )
    const fast = { provider: "deepseek", id: "v4-flash", reasoning: true }
    const h = createHarness({
      models: [fast],
      branch: [
        { type: "message", message: { role: "user", content: "登录总是超时怎么查" } },
        {
          type: "message",
          message: { role: "assistant", content: [{ type: "text", text: "先看网关日志" }] },
        },
      ],
    })

    await h.emit("agent_settled", { aborted: false })
    const opts = h.streamSimple.mock.calls[0]?.[2] as unknown as Record<string, unknown>
    expect(opts.reasoning).toBeUndefined()
    expect(opts.maxTokens).toBe(64)
  })

  it("配置 on_first_message 时在首条用户消息结束立即命名", async () => {
    await writeFile(
      join(cwd, ".pi", "extension-settings.json"),
      JSON.stringify({ "auto-rename": { timing: "on_first_message" } }),
    )
    const h = createHarness({
      replyText: "排查构建缓存问题",
      branch: [{ type: "message", message: { role: "user", content: "帮我排查构建缓存失效" } }],
    })

    await h.emit("message_end", { message: { role: "user", content: "帮我排查构建缓存失效" } })
    expect(h.getName()).toBe("排查构建缓存问题")
    expect(h.streamSimple).toHaveBeenCalledTimes(1)
  })

  it("/auto-rename 支持手动覆盖或显式命名", async () => {
    const h = createHarness({
      initialName: "旧名字",
      replyText: "新生成标题",
      branch: [{ type: "message", message: { role: "user", content: "重构设置页" } }],
    })

    await h.runCommand("auto-rename")
    expect(h.getName()).toBe("新生成标题")

    await h.runCommand("auto-rename", "自定义名称")
    expect(h.getName()).toBe("自定义名称")
  })

  it("侧聊只按 SIDECHAT_ENTRY 之后的对话命名，不把父会话历史拿来起名", async () => {
    const branch: Array<Record<string, unknown>> = [
      { type: "message", message: { role: "user", content: "父会话首句" } },
      {
        type: "message",
        message: { role: "assistant", content: [{ type: "text", text: "父答" }] },
      },
      {
        type: "custom",
        customType: SIDECHAT_ENTRY,
        data: { sessionId: "s1", parentSessionId: "p1" },
      },
    ]
    const h = createHarness({ replyText: "核对分栏动效", branch })

    await h.emit("session_start", {})
    expect(h.streamSimple).not.toHaveBeenCalled()
    expect(h.getName()).toBeUndefined()

    branch.push(
      { type: "message", message: { role: "user", content: "核对分栏动效" } },
      {
        type: "message",
        message: { role: "assistant", content: [{ type: "text", text: "好的" }] },
      },
    )
    const { userCount, snippet } = collectSnippet(h.ctx, { includeAssistant: true })
    expect(userCount).toBe(1)
    expect(snippet).toContain("核对分栏动效")
    expect(snippet).not.toContain("父会话首句")

    await h.emit("agent_settled", { aborted: false })
    expect(h.getName()).toBe("核对分栏动效")
  })
})
