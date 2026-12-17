import { formatSkillsForPrompt, SessionManager, type Skill } from "@earendil-works/pi-coding-agent"
import { describe, expect, it } from "vitest"
import type { ContextBucket, ContextUsageEstimate } from "@piggy/protocol"
import { estimateContextUsage } from "../src/domains/session/index.js"

function previewText(usage: ContextUsageEstimate, bucket: ContextBucket) {
  return (usage.preview?.items ?? [])
    .filter((item) => item.bucket === bucket)
    .map((item) => item.content)
    .join("\n\n")
}

function previewLabels(usage: ContextUsageEstimate, bucket: ContextBucket) {
  return (usage.preview?.items ?? [])
    .filter((item) => item.bucket === bucket)
    .map((item) => `${item.kind}:${item.label ?? ""}`)
}

function source(overrides: Record<string, unknown> = {}) {
  return {
    systemPrompt: "s".repeat(400),
    model: { contextWindow: 1000, provider: "p", id: "m" },
    settingsManager: {
      getCompactionSettings: () => ({ enabled: true, reserveTokens: 100 }),
    },
    getContextUsage: () => ({ tokens: 300, contextWindow: 1000, percent: 30 }),
    getActiveToolNames: () => ["read"],
    getAllTools: () => [{ name: "read", description: "Read a file", parameters: {} }],
    sessionManager: {
      buildSessionProjection: () => ({
        messages: [{ role: "user" as const, content: "m".repeat(80), timestamp: 1 }],
      }),
      getBranch: () => [],
    },
    ...overrides,
  }
}

describe("estimateContextUsage", () => {
  it("以 Pi 总占用等比校准各分类，分类之和等于总占用，剩余归入空闲", () => {
    const usage = estimateContextUsage(source())
    const { idle, ...usedSegments } = usage.segments

    expect(usage.used).toBe(300)
    expect(usage.window).toBe(1000)
    expect(Object.values(usedSegments).reduce((sum: number, value) => sum + Number(value), 0)).toBe(
      300,
    )
    expect(idle).toBe(700)
    expect(usage.segments.systemPrompt).toBeGreaterThan(0)
    expect(usage.segments.tools).toBeGreaterThan(0)
    expect(usage.segments.conversation).toBeGreaterThan(0)
    expect(usage.segments.skills).toBe(0)
    expect(usage.segments.toolResults).toBe(0)
    expect(usage.segments.summary).toBe(0)
    expect(usage.tokens).toBeUndefined()
    expect(usage.reserveTokens).toBe(100)
    expect(usage.autoCompact).toBe(true)
    expect(usage.lastCompaction).toBeUndefined()
    expect("other" in usage.segments).toBe(false)
  })

  it("系统提示词预览不含记忆与技能，它们各自单列", () => {
    const memory = "a".repeat(80)
    const skill = {
      name: "grill-me",
      description: "Grill the user relentlessly",
      filePath: "/skills/grill-me/SKILL.md",
      baseDir: "/skills/grill-me",
      sourceInfo: { source: "user" },
      disableModelInvocation: false,
    } as Skill
    const skills = formatSkillsForPrompt([skill]).trim()
    const usage = estimateContextUsage(
      source({
        systemPrompt: [
          "You are a coding assistant.",
          `<project_context>\nProject-specific instructions and guidelines:\n\n<project_instructions path="AGENTS.md">\n${memory}\n</project_instructions>\n</project_context>`,
          `<skills>\n${skills}\n</skills>`,
          "<cwd>/repo</cwd>",
        ].join("\n\n"),
        getContextUsage: () => undefined,
      }),
      true,
    )

    expect(previewText(usage, "systemPrompt")).toBe(
      "You are a coding assistant.\n\n<cwd>/repo</cwd>",
    )
    expect(usage.segments.memory).toBeGreaterThan(20)
    expect(previewLabels(usage, "memory")).toEqual(["section:project_context", "file:AGENTS.md"])
    expect(previewLabels(usage, "skills")).toEqual(["section:skills", "skill:grill-me"])
    expect(usage.segments.skills).toBeGreaterThan(0)
    expect(usage.segments.systemPrompt).toBeGreaterThan(0)
  })

  it("估算偏低时各分类按同一比例放大，不另立差额分类", () => {
    const low = estimateContextUsage(
      source({ getContextUsage: () => ({ tokens: 300, contextWindow: 1000, percent: 30 }) }),
    )
    const exact = estimateContextUsage(source({ getContextUsage: () => undefined }))
    const ratio = low.used / exact.used

    expect(ratio).toBeGreaterThan(1)
    expect(low.segments.systemPrompt).toBeCloseTo(exact.segments.systemPrompt * ratio, -1)
    expect(low.segments.conversation).toBeCloseTo(exact.segments.conversation * ratio, -1)
  })

  it("压缩摘要单列为摘要分类，并带出当前分支最后一次压缩", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [
              { role: "compactionSummary", summary: "x".repeat(400), tokensBefore: 9000 },
              { role: "user", content: "m".repeat(40) },
            ],
          }),
          getBranch: () => [
            {
              type: "compaction",
              summary: "old",
              tokensBefore: 5000,
              timestamp: "2026-12-01T00:00:00Z",
            },
            {
              type: "compaction",
              summary: "x".repeat(400),
              tokensBefore: 9000,
              timestamp: "2026-12-13T08:00:00Z",
            },
          ],
        },
      }),
      true,
    )

    expect(usage.segments.summary).toBe(100)
    expect(usage.segments.conversation).toBe(10)
    expect(usage.lastCompaction).toEqual({ tokensBefore: 9000 })
    expect(previewLabels(usage, "summary")).toEqual(["summary:compaction"])
  })

  it("最近响应取当前分支最后一条有用量的 assistant，首字按 timestamp 查询", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({ messages: [] }),
          getBranch: () => [
            {
              type: "message",
              message: {
                role: "assistant",
                timestamp: 1000,
                durationMs: 9800.4,
                usage: { input: 2100, output: 724, cacheRead: 158000, cacheWrite: 4900 },
              },
            },
            {
              type: "message",
              message: {
                role: "assistant",
                timestamp: 2000,
                usage: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 },
              },
            },
            { type: "message", message: { role: "user", content: "hi" } },
          ],
        },
      }),
      undefined,
      (timestamp) => (timestamp === 1000 ? 1240 : undefined),
    )

    expect(usage.lastResponse).toEqual({
      input: 2100,
      output: 724,
      cacheRead: 158000,
      cacheWrite: 4900,
      durationMs: 9800,
      ttftMs: 1240,
    })
  })

  it("压缩之后已有新消息时不再带出最近一次压缩", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({ messages: [] }),
          getBranch: () => [
            { type: "compaction", summary: "x", tokensBefore: 9000 },
            { type: "message", message: { role: "user", content: "hi" } },
          ],
        },
      }),
    )

    expect(usage.lastCompaction).toBeUndefined()
  })

  it("自动压缩关闭时不预留，预留与开关取当前模型生效的压缩设置", () => {
    const seen: unknown[] = []
    const usage = estimateContextUsage(
      source({
        settingsManager: {
          getCompactionSettings: (model?: unknown) => {
            seen.push(model)
            return { enabled: false, reserveTokens: 65536 }
          },
        },
      }),
    )

    expect(seen[0]).toMatchObject({ provider: "p", id: "m" })
    expect(usage.reserveTokens).toBe(0)
    expect(usage.autoCompact).toBe(false)
  })

  it("会话累计用量取 Pi 的统计，负值与非法值归零，不混进上下文占用的分段", () => {
    const usage = estimateContextUsage(
      source({
        getSessionStats: () => ({
          tokens: { input: 120, output: 30, cacheRead: 800, cacheWrite: -4, total: 950 },
          cost: 0.0123,
        }),
      }),
    )

    expect(usage.tokens).toEqual({
      input: 120,
      output: 30,
      cacheRead: 800,
      cacheWrite: 0,
      total: 950,
      cost: 0.0123,
    })
    expect(usage.used).toBe(300)
  })

  it("没有会话统计来源时只省去累计用量", () => {
    const usage = estimateContextUsage(source({ getSessionStats: () => undefined }))

    expect(usage.tokens).toBeUndefined()
    expect(usage.used).toBe(300)
  })

  it("声明给模型的 MCP 工具单列一类，不算进工具定义；按需加载的不占用，但计数并在预览里列出", () => {
    const docs = { name: "mcp__docs" }
    const tools = [
      { name: "read", description: "Read a file", parameters: {} },
      { name: "mcp__docs__search", description: "Search docs", parameters: {}, namespace: docs },
      {
        name: "mcp__docs__fetch",
        description: "Fetch a doc",
        parameters: {},
        exposure: "deferred",
        namespace: docs,
      },
      { name: "mcp__docs__secret", description: "", parameters: {}, exposure: "hidden" },
    ]
    const builtinOnly = estimateContextUsage(
      source({ getAllTools: () => tools, getContextUsage: () => undefined }),
    )
    const usage = estimateContextUsage(
      source({
        getAllTools: () => tools,
        getContextUsage: () => undefined,
        getActiveToolNames: () => ["read", "mcp__docs__search"],
      }),
      true,
    )

    expect(builtinOnly.segments.mcpTools).toBe(0)
    expect(usage.segments.tools).toBe(builtinOnly.segments.tools)
    expect(usage.segments.mcpTools).toBeGreaterThan(0)
    expect(usage.mcpToolCount).toBe(2)
    expect(previewLabels(usage, "mcpTools")).toEqual([
      "tool:mcp__docs__search",
      "onDemand:mcp__docs",
    ])
    expect(previewText(usage, "mcpTools")).toContain("- mcp__docs__fetch")
    expect(previewText(usage, "mcpTools")).not.toContain("Fetch a doc")
    expect(previewText(usage, "mcpTools")).not.toContain("mcp__docs__secret")
  })

  it("MCP 调用与结果统一归入对话与工具结果，MCP 分类只统计工具定义与按需清单，并提取调用参数摘要", () => {
    const call = (id: string, name: string, args: Record<string, unknown>) => ({
      role: "assistant",
      content: [{ type: "toolCall", id, name, arguments: args }],
    })
    const result = (id: string, name: string, text: string) => ({
      role: "toolResult",
      toolCallId: id,
      toolName: name,
      content: [{ type: "text", text }],
    })
    const entries = [
      call("a", "mcp__docs__search", { query: "TooltipBase" }),
      result("a", "mcp__docs__search", "r".repeat(400)),
      call("b", "read", { path: "packages/gateway/src/domains/session/context-usage.ts" }),
      result("b", "read", "x".repeat(200)),
    ]
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({ messages: entries }),
          getBranch: () => [],
        },
      }),
      true,
    )

    expect(usage.segments.mcpTools).toBe(0)
    expect(usage.segments.toolResults).toBeGreaterThan(100)
    expect(previewLabels(usage, "mcpTools")).toEqual([])
    expect(previewLabels(usage, "toolResults")).toEqual([
      "toolResult:mcp__docs__search",
      "toolResult:read",
    ])
    const results = usage.preview?.items.filter((item) => item.kind === "toolResult") ?? []
    expect(results[0]?.subtitle).toBe("TooltipBase")
    expect(results[1]?.subtitle).toBe("packages/gateway/src/domains/session/context-usage.ts")
  })

  it("为系统提示词、记忆、技能和工具标出真实来源并统计 counts", () => {
    const usage = estimateContextUsage(
      source({
        systemPrompt: [
          "Core system prompt",
          `<project_context>\n<project_instructions path="/repo/AGENTS.md">\nrules\n</project_instructions>\n</project_context>`,
          `<skills>\n<skill>\n<name>review</name>\n<description>Review diff</description>\n<location>/repo/.agents/skills/review/SKILL.md</location>\n</skill>\n</skills>`,
        ].join("\n\n"),
        getContextUsage: () => undefined,
        getActiveToolNames: () => ["read", "custom_tool", "mcp__docs__search"],
        getAllTools: () => [
          {
            name: "read",
            description: "Read file contents",
            parameters: {},
            sourceInfo: {
              path: "builtin:read",
              source: "builtin",
              scope: "user",
              origin: "top-level",
            },
          },
          {
            name: "custom_tool",
            description: "Run custom check",
            parameters: {},
            sourceInfo: {
              path: "/home/user/.pi/agent/extensions/custom.ts",
              source: "local",
              scope: "user",
              origin: "top-level",
            },
          },
          {
            name: "mcp__docs__search",
            description: "Search docs",
            parameters: {},
            namespace: { name: "mcp__docs" },
          },
          {
            name: "mcp__docs__fetch",
            description: "Fetch docs",
            parameters: {},
            exposure: "deferred",
            namespace: { name: "mcp__docs" },
          },
        ],
        sessionManager: {
          buildSessionProjection: () => ({ messages: [{ role: "user", content: "hello" }] }),
          getBranch: () => [],
          getCwd: () => "/repo",
        },
      }),
      true,
    )

    const byLabel = (label: string) => usage.preview?.items.find((item) => item.label === label)
    expect(byLabel("read")?.source).toBe("builtin")
    expect(byLabel("read")?.subtitle).toBe("Read file contents")
    expect(byLabel("custom_tool")?.source).toBe("user")
    expect(byLabel("/repo/AGENTS.md")?.source).toBe("project")
    expect(byLabel("review")?.source).toBe("project")
    expect(byLabel("review")?.subtitle).toBe("Review diff")
    expect(usage.counts).toEqual({
      systemPrompt: 1,
      memory: 1,
      skills: 1,
      tools: 2,
      mcpActive: 1,
      mcpOnDemand: 1,
      messages: 1,
    })
  })

  it("Pi 内置系统段落和 inline 内置扩展工具统一标为 builtin", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        getActiveToolNames: () => ["codemode"],
        getAllTools: () => [
          {
            name: "codemode",
            description: "Run JS sandbox",
            parameters: {},
            sourceInfo: {
              path: "<inline:codemode>",
              source: "inline",
              scope: "temporary",
              origin: "top-level",
            },
          },
        ],
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [
              {
                role: "system",
                content: "",
                sections: {
                  preamble: "base",
                  tools: "<tools>\n- read\n</tools>",
                  rules: "<rules>\n- concise\n</rules>",
                  docs: "<docs>\n- readme\n</docs>",
                  model: "<model>\nClaude\n</model>",
                  cwd: "<cwd>\n/repo\n</cwd>",
                  codemode: "<codemode>\nscript\n</codemode>",
                },
                timestamp: 0,
              },
            ],
          }),
          getBranch: () => [],
        },
      }),
      true,
    )

    const items = usage.preview?.items ?? []
    for (const name of ["preamble", "tools", "rules", "docs", "model", "cwd", "codemode"]) {
      const found = items.filter((item) => item.label === name)
      expect(found.length).toBeGreaterThan(0)
      expect(found.every((item) => item.source === "builtin")).toBe(true)
    }
  })

  it("历史未加载扩展工具与 MCP 名称回退来源准确，分桶预览合计与 segments 严格一致", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => ({ tokens: 1003, contextWindow: 100_000, percent: 1.003 }),
        getActiveToolNames: () => [],
        getAllTools: () => [],
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [
              {
                role: "system",
                content: "",
                sections: {
                  preamble: "base system prompt",
                  tools: "tools section body",
                  rules: "rules section body",
                },
                toolsAdded: [
                  { name: "terminal_open", description: "Open terminal", parameters: {} },
                  {
                    name: "mcp__magpie__publish_artifact",
                    description: "Publish HTML",
                    parameters: {},
                  },
                ],
                timestamp: 0,
              },
              {
                role: "assistant",
                content: [
                  {
                    type: "toolCall",
                    id: "c1",
                    name: "fetch_content",
                    arguments: {
                      urls: ["https://example.com/a", "https://example.com/b"],
                      mode: "readable",
                    },
                  },
                  {
                    type: "toolCall",
                    id: "c2",
                    name: "ask_user_question",
                    arguments: { questions: [{ question: "Choose option?" }] },
                  },
                  {
                    type: "toolCall",
                    id: "c3",
                    name: "grep",
                    arguments: { path: "apps/desktop", pattern: "ScrollTrack" },
                  },
                ],
              },
              {
                role: "toolResult",
                toolCallId: "c1",
                toolName: "fetch_content",
                content: [{ type: "text", text: "ok" }],
              },
              {
                role: "toolResult",
                toolCallId: "c2",
                toolName: "ask_user_question",
                content: [{ type: "text", text: "A" }],
              },
              {
                role: "toolResult",
                toolCallId: "c3",
                toolName: "grep",
                content: [{ type: "text", text: "hit" }],
              },
            ],
          }),
          getBranch: () => [],
        },
      }),
      true,
    )

    const items = usage.preview?.items ?? []
    expect(items.find((i) => i.label === "terminal_open")?.source).toBe("extension")
    expect(items.find((i) => i.label === "mcp__magpie__publish_artifact")?.sourceDetail).toBe(
      "MCP: magpie",
    )
    expect(
      items.find((i) => i.kind === "toolResult" && i.label === "fetch_content")?.subtitle,
    ).toBe("https://example.com/a (+1)")
    expect(
      items.find((i) => i.kind === "toolResult" && i.label === "ask_user_question")?.subtitle,
    ).toBe("Choose option?")
    expect(items.find((i) => i.kind === "toolResult" && i.label === "grep")?.subtitle).toBe(
      "ScrollTrack",
    )

    const sumBucket = (bucket: string) =>
      items.filter((i) => i.bucket === bucket).reduce((s, i) => s + i.tokens, 0)
    expect(sumBucket("systemPrompt")).toBe(usage.segments.systemPrompt)
    expect(sumBucket("tools")).toBe(usage.segments.tools)
    expect(sumBucket("mcpTools")).toBe(usage.segments.mcpTools)
    expect(sumBucket("conversation")).toBe(usage.segments.conversation)
    expect(sumBucket("toolResults")).toBe(usage.segments.toolResults)
    expect(items.reduce((s, i) => s + i.tokens, 0)).toBe(usage.used)
  })

  it("sessionStats 统计全会话轮次、步数与平均出字速度，历史无 TTFT 时直接用 durationMs", () => {
    const branch = [
      { type: "message", id: "u1", message: { role: "user", content: "hi" } },
      {
        type: "message",
        id: "a1",
        message: {
          role: "assistant",
          timestamp: 1000,
          durationMs: 2000,
          usage: { input: 500, output: 100, cacheRead: 0, cacheWrite: 0 },
        },
      },
      {
        type: "message",
        id: "a2",
        message: {
          role: "assistant",
          timestamp: 2000,
          durationMs: 3000,
          usage: { input: 100, output: 200, cacheRead: 900, cacheWrite: 0 },
        },
      },
      {
        type: "message",
        id: "a3",
        message: {
          role: "assistant",
          stopReason: "aborted",
          timestamp: 3000,
          durationMs: 5000,
          usage: { input: 100, output: 50, cacheRead: 0, cacheWrite: 0 },
        },
      },
      { type: "message", id: "u2", message: { role: "user", content: "next" } },
    ]
    const historyUsage = estimateContextUsage(
      source({
        sessionManager: {
          buildSessionProjection: () => ({ messages: [] }),
          getBranch: () => branch,
        },
      }),
    )
    expect(historyUsage.sessionStats).toEqual({ turns: 2, steps: 2, tps: 60 })

    const liveUsage = estimateContextUsage(
      source({
        sessionManager: {
          buildSessionProjection: () => ({ messages: [] }),
          getBranch: () => branch,
        },
      }),
      false,
      (ts) => (ts === 2000 ? 1000 : undefined),
    )
    expect(liveUsage.sessionStats).toEqual({ turns: 2, steps: 2, tps: 75 })
    expect(liveUsage.lastResponse?.ttftMs).toBe(1000)
  })

  it("系统提示词与工具取会话里的系统消息，按替换后的当前版本计一次，不算进消息", () => {
    const memory = `<project_context>\n${"a".repeat(400)}\n</project_context>`
    const tool = (name: string, description: string) => ({ name, description, parameters: {} })
    const usage = estimateContextUsage(
      source({
        systemPrompt: "live ".repeat(800),
        getContextUsage: () => undefined,
        getActiveToolNames: () => ["read", "write"],
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [
              {
                role: "system",
                content: "",
                sections: { preamble: "p".repeat(400), project_context: memory },
                toolsAdded: [tool("read", "r".repeat(400)), tool("list_mcp_resources", "l")],
                timestamp: 0,
              },
              { role: "user", content: "m".repeat(40), timestamp: 1 },
              {
                role: "system",
                content: "",
                sections: { preamble: "q".repeat(40) },
                toolsRemoved: [tool("read", "")],
                toolsAdded: [tool("read", "r".repeat(40))],
                timestamp: 2,
              },
            ],
          }),
          getBranch: () => [],
        },
      }),
      true,
    )

    expect(previewText(usage, "systemPrompt")).toBe("q".repeat(40))
    expect(usage.segments.systemPrompt).toBe(10)
    expect(usage.segments.memory).toBeGreaterThan(100)
    expect(usage.segments.conversation).toBe(10)
    expect(usage.segments.tools).toBeLessThan(30)
    expect(usage.segments.mcpTools).toBeGreaterThan(0)
  })

  it("排除在上下文外的命令输出不计数也不预览", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [
              {
                role: "bashExecution",
                command: "ls",
                output: "o".repeat(400),
                excludeFromContext: true,
              },
            ],
          }),
          getBranch: () => [],
        },
      }),
      true,
    )

    expect(usage.segments.toolResults).toBe(0)
    expect(previewText(usage, "toolResults")).not.toContain("o".repeat(400))
  })

  it("总占用远小于估算时按最大余数分配，分类之和仍等于总占用且不出现负数", () => {
    const toolResult = (id: string, name: string) => ({
      role: "toolResult",
      toolCallId: id,
      toolName: name,
      content: [{ type: "text", text: "hi" }],
    })
    const usage = estimateContextUsage(
      source({
        systemPrompt: "",
        getContextUsage: () => ({ tokens: 1, contextWindow: 1000, percent: null }),
        getActiveToolNames: () => [],
        getAllTools: () => [],
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [toolResult("a", "read"), toolResult("b", "mcp__docs")],
          }),
          getBranch: () => [],
        },
      }),
    )
    const { idle, ...usedSegments } = usage.segments

    expect(usage.used).toBe(1)
    expect(usage.segments.toolResults).toBe(1)
    expect(usage.segments.mcpTools).toBe(0)
    expect(Object.values(usedSegments).every((value) => Number(value) >= 0)).toBe(true)
    expect(usage.segments.conversation).toBe(0)
    expect(Object.values(usedSegments).reduce((sum: number, value) => sum + Number(value), 0)).toBe(
      usage.used,
    )
    expect(idle).toBe(999)
  })

  describe("按实际用量逐段分摊", () => {
    const assistant = (usage: { input: number; output: number }, content: unknown[] = []) => ({
      role: "assistant",
      provider: "p",
      model: "m",
      stopReason: "stop",
      content,
      usage: { ...usage, cacheRead: 0, cacheWrite: 0 },
    })
    const messages = [
      { role: "user", content: "hi" },
      assistant({ input: 1000, output: 30 }),
      {
        role: "toolResult",
        toolCallId: "t",
        toolName: "read",
        content: [{ type: "text", text: "r" }],
      },
      assistant({ input: 1600, output: 20 }, [{ type: "text", text: "done" }]),
    ]
    const run = (branch: unknown[]) =>
      estimateContextUsage(
        source({
          getContextUsage: () => ({ tokens: 1620, contextWindow: 10000, percent: 16.2 }),
          sessionManager: {
            buildSessionProjection: () => ({ messages }),
            getBranch: () => branch,
          },
        }),
      )

    it("两次响应之间的输入增量整段归给其间新增的内容，与字符估算无关", () => {
      const usage = run([])

      expect(usage.segments.toolResults).toBe(600)
      expect(usage.segments.conversation).toBeGreaterThanOrEqual(20)
      const { idle, ...used } = usage.segments
      expect(Object.values(used).reduce((sum, value) => sum + value, 0)).toBe(1620)
      expect(idle).toBe(8380)
    })

    it("预览逐条给出模型读到的原文与分摊后的 token 数，独占一段的条目标为实测", () => {
      const usage = estimateContextUsage(
        source({
          getContextUsage: () => ({ tokens: 1620, contextWindow: 10000, percent: 16.2 }),
          sessionManager: { buildSessionProjection: () => ({ messages }), getBranch: () => [] },
        }),
        true,
      )
      const items = usage.preview?.items ?? []
      const result = items.find((item) => item.kind === "toolResult")

      expect(result).toMatchObject({ content: "r", tokens: 600, exact: true, label: "read" })
      expect(usage.preview?.requests.map((r) => r.measured)).toEqual([true, true, true, false])
      expect(items.reduce((sum, item) => sum + item.tokens, 0)).toBeCloseTo(1620, -1)
    })

    it("压缩或上下文编辑之后，之前的用量不再作为锚点", () => {
      expect(run([{ type: "compaction", id: "c" }]).segments.toolResults).not.toBe(600)
    })
  })

  it("模型不支持图片时图片按占位文字计，支持时按图片计", () => {
    const withImage = (input: string[]) =>
      estimateContextUsage(
        source({
          model: { contextWindow: 100000, provider: "p", id: "m", input },
          getContextUsage: () => undefined,
          sessionManager: {
            buildSessionProjection: () => ({
              messages: [
                {
                  role: "toolResult",
                  toolCallId: "t",
                  toolName: "read",
                  content: [{ type: "image", data: "x".repeat(40000), mimeType: "image/png" }],
                },
              ],
            }),
            getBranch: () => [],
          },
        }),
      ).segments.toolResults

    expect(withImage(["text", "image"])).toBe(1200)
    expect(withImage(["text"])).toBeLessThan(20)
  })

  it("其他模型产生的思考不会发给当前模型，不计数也不预览", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [
              {
                role: "assistant",
                provider: "other",
                model: "x",
                content: [
                  { type: "thinking", thinking: "t".repeat(400) },
                  { type: "text", text: "ok" },
                ],
              },
            ],
          }),
          getBranch: () => [],
        },
      }),
      true,
    )

    expect(usage.segments.conversation).toBe(1)
    expect(previewText(usage, "conversation")).not.toContain("t".repeat(400))
  })

  it("中日韩文字按单字估算，不按四个字符一个 token", () => {
    const usage = estimateContextUsage(
      source({
        systemPrompt: "",
        getActiveToolNames: () => [],
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [{ role: "user", content: "中".repeat(100) }],
          }),
          getBranch: () => [],
        },
      }),
    )

    expect(usage.segments.conversation).toBe(60)
  })

  it("单条内容过长时截去尾部并给出省略的字符数", () => {
    const usage = estimateContextUsage(
      source({
        getContextUsage: () => undefined,
        sessionManager: {
          buildSessionProjection: () => ({
            messages: [{ role: "user", content: "m".repeat(20_500) }],
          }),
          getBranch: () => [],
        },
      }),
      true,
    )
    const item = usage.preview?.items.find((entry) => entry.kind === "user")

    expect(item?.content).toHaveLength(20_000)
    expect(item?.omitted).toBe(500)
  })

  describe("与上一次实际发出的请求对比", () => {
    const reply = (text: string, input: number) =>
      ({
        role: "assistant",
        provider: "p",
        model: "m",
        api: "openai-completions",
        stopReason: "stop",
        content: [{ type: "text", text }],
        usage: { input, output: 10, cacheRead: 0, cacheWrite: 0, totalTokens: input + 10 },
        timestamp: Date.now(),
      }) as never
    const session = () => {
      const sm = SessionManager.inMemory("/repo")
      const first = sm.appendMessage({ role: "user", content: "a".repeat(4000), timestamp: 1 })
      sm.appendMessage(reply("one", 1100))
      const kept = sm.appendMessage({ role: "user", content: "keep", timestamp: 2 })
      sm.appendMessage(reply("two", 1200))
      return { sm, first, kept }
    }
    const estimate = (sm: SessionManager) =>
      estimateContextUsage(
        source({
          systemPrompt: "",
          getActiveToolNames: () => [],
          getContextUsage: () => undefined,
          sessionManager: sm,
        }),
        true,
      )

    it("正常追加对话时不给出对比", () => {
      const usage = estimate(session().sm)

      expect(usage.previous).toBeUndefined()
      expect(usage.preview?.removed).toBeUndefined()
      expect(usage.preview?.items.some((item) => item.change)).toBe(false)
    })

    it("压缩后给出压缩前的实测用量，列出移除的条目与新增的摘要", () => {
      const { sm, kept } = session()
      sm.appendCompaction("summary of earlier work", kept, 1210)
      const usage = estimate(sm)

      expect(usage.previous).toMatchObject({ used: 1210, reasons: ["compaction"] })
      expect(usage.previous!.delta.conversation).toBeLessThan(-1000)
      expect(usage.previous!.delta.summary).toBeGreaterThan(0)
      expect(usage.previous!.delta.tools).toBe(0)
      expect(usage.preview?.removed?.map((item) => item.content)).toEqual(["a".repeat(4000), "one"])
      expect(usage.preview?.items.find((item) => item.kind === "summary")?.change).toBe("added")
      expect(usage.preview?.items.find((item) => item.content === "keep")?.change).toBeUndefined()
    })

    it("上下文编辑后给出改动前后的原文", () => {
      const { sm, first } = session()
      sm.appendContextEdit(first, { content: "short" })
      const usage = estimate(sm)
      const edited = usage.preview?.items.find((item) => item.content === "short")

      expect(usage.previous?.reasons).toEqual(["edit"])
      expect(edited).toMatchObject({ change: "changed", before: "a".repeat(4000) })
      expect(usage.preview?.removed).toEqual([])
    })
  })
})
