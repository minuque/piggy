import {
  getCurrentSystemMessage,
  getCurrentTools,
  getSystemMessageText,
} from "@earendil-works/pi-ai"
import { estimateTokens } from "@earendil-works/pi-coding-agent"
import type {
  ContextCompactionView,
  ContextResponseView,
  ContextPreviewKey,
  ContextUsageEstimate,
  ContextUsagePreview,
  ContextUsageTokens,
} from "@piggy/protocol"

export const CONTEXT_PREVIEW_KEYS = [
  "systemPrompt",
  "memory",
  "skills",
  "tools",
  "mcpTools",
  "toolResults",
  "summary",
  "conversation",
] as const satisfies readonly ContextPreviewKey[]
const PREVIEW_META: Record<ContextPreviewKey, { title: string; empty: string }> = {
  systemPrompt: { title: "系统提示词", empty: "无系统提示词。" },
  memory: { title: "记忆", empty: "当前上下文没有记忆文件。" },
  skills: { title: "技能", empty: "当前上下文没有技能。" },
  tools: { title: "工具定义", empty: "没有启用的工具定义。" },
  mcpTools: { title: "MCP 工具", empty: "没有注册的 MCP 工具。" },
  toolResults: { title: "工具结果", empty: "当前上下文没有工具结果。" },
  summary: { title: "摘要", empty: "当前上下文没有压缩摘要。" },
  conversation: { title: "消息", empty: "没有消息。" },
}

interface ContextUsageSource {
  systemPrompt: string
  model: { contextWindow?: number; provider: string; id: string } | undefined
  getContextUsage():
    | { tokens: number | null; contextWindow: number; percent: number | null }
    | undefined
  getSessionStats?(): { tokens: Omit<ContextUsageTokens, "cost">; cost: number } | undefined
  getActiveToolNames(): string[]
  getAllTools(): Array<{
    name: string
    description: string
    parameters: unknown
    exposure?: string
    namespace?: { name: string; description?: string }
  }>
  settingsManager: {
    getCompactionSettings(model?: { provider: string; id: string }): {
      enabled: boolean
      reserveTokens: number
    }
  }
  sessionManager: { buildSessionProjection(): { messages: unknown[] }; getBranch(): unknown[] }
}

type Transcript = Parameters<typeof getCurrentTools>[0]
type ToolDeclaration = { name: string; description: string; parameters: unknown }

export function isContextPreviewKey(value: string | null): value is ContextPreviewKey {
  return CONTEXT_PREVIEW_KEYS.includes(value as ContextPreviewKey)
}

function estimateText(value: unknown): number {
  if (!value) return 0
  const text = typeof value === "string" ? value : JSON.stringify(value)
  return Math.max(0, Math.ceil(text.length / 4))
}

function previewValue(value: unknown): string {
  if (typeof value === "string") return value

  if (value == null) return ""
  return `\`\`\`json\n${JSON.stringify(value, null, 2)}\n\`\`\``
}

function countMessage(message: object): number {
  try {
    const tokens = estimateTokens(message as Parameters<typeof estimateTokens>[0])
    return Number.isFinite(tokens) ? Math.max(0, tokens) : 0
  } catch {
    return estimateText(message)
  }
}

const PREVIEW_MAX_CHARS = 120_000

function finishPreview(key: ContextPreviewKey, chunks: string[]): ContextUsagePreview {
  let total = 0
  const kept: string[] = []

  for (const chunk of chunks) {
    if (total >= PREVIEW_MAX_CHARS) break
    kept.push(chunk)
    total += chunk.length + 2
  }

  let content = kept.join("\n\n") || PREVIEW_META[key].empty

  if (chunks.length > kept.length || content.length > PREVIEW_MAX_CHARS) {
    content = `${content.slice(0, PREVIEW_MAX_CHARS)}\n\n…（后续已截断）`
  }

  return {
    key,
    title: PREVIEW_META[key].title,
    content,
  }
}

const MEMORY_BLOCK = /<project_context>\n[\s\S]*?\n<\/project_context>/g
const SKILLS_BLOCK = /<skills>\n[\s\S]*?\n<\/skills>/g

function splitPrompt(prompt: string): { rest: string; memory: string[]; skills: string[] } {
  return {
    rest: prompt
      .replace(MEMORY_BLOCK, "")
      .replace(SKILLS_BLOCK, "")
      .replace(/\n{3,}/g, "\n\n")
      .trim(),
    memory: prompt.match(MEMORY_BLOCK) ?? [],
    skills: prompt.match(SKILLS_BLOCK) ?? [],
  }
}

const MCP_TOOL_PREFIX = "mcp__"
const MCP_RESOURCE_TOOLS = new Set([
  "list_mcp_resources",
  "list_mcp_resource_templates",
  "read_mcp_resource",
])

function isMcpToolName(name: unknown): boolean {
  return (
    typeof name === "string" && (name.startsWith(MCP_TOOL_PREFIX) || MCP_RESOURCE_TOOLS.has(name))
  )
}

function declaredTools(source: ContextUsageSource, messages: Transcript): ToolDeclaration[] {
  if (getCurrentSystemMessage(messages)) return getCurrentTools(messages)
  const active = new Set(source.getActiveToolNames())
  return source.getAllTools().filter((tool) => active.has(tool.name))
}

function collectTools(
  declared: ToolDeclaration[],
  preview: boolean,
  mcp: boolean,
): { tokens: number; chunks: string[] } {
  let tokens = 0
  const chunks: string[] = []

  for (const tool of declared) {
    if (isMcpToolName(tool.name) !== mcp) continue

    const definition = {
      name: tool.name,
      description: tool.description,
      parameters: tool.parameters,
    }

    tokens += estimateText(definition)

    if (preview) chunks.push(`## 定义：${tool.name}\n\n${previewValue(definition)}`)
  }

  return { tokens, chunks }
}

function collectOnDemandMcp(
  source: ContextUsageSource,
  declared: ToolDeclaration[],
  preview: boolean,
): { count: number; chunks: string[] } {
  const active = new Set(declared.map((tool) => tool.name))
  const groups = new Map<string, { description?: string | undefined; lines: string[] }>()
  let count = 0

  for (const tool of source.getAllTools()) {
    if (!isMcpToolName(tool.name) || tool.exposure === "hidden") continue
    count += 1

    if (!preview || active.has(tool.name)) continue

    const key = tool.namespace?.name ?? tool.name
    const group = groups.get(key) ?? { description: tool.namespace?.description, lines: [] }
    group.lines.push(`- \`${tool.name}\``)
    groups.set(key, group)
  }

  const chunks = [...groups].map(
    ([name, group]) =>
      `## 按需加载：${name}\n\n${group.description ? `${group.description}\n\n` : ""}${group.lines.join("\n")}`,
  )
  return { count, chunks }
}

type ContextMessage = {
  role?: string
  content?: unknown
  summary?: unknown
  toolName?: string
  toolCallId?: string
  customType?: string
  command?: unknown
  output?: unknown
  excludeFromContext?: boolean
  details?: unknown
}

function walkMessages(
  messages: unknown[],
  preview: ContextPreviewKey | undefined,
): {
  toolResults: number
  summary: number
  conversation: number
  mcpCalls: number
  toolChunks: string[]
  summaryChunks: string[]
  contextChunks: string[]
  mcpChunks: string[]
} {
  let toolResults = 0
  let summary = 0
  let conversation = 0
  let mcpCalls = 0
  const toolChunks: string[] = []
  const summaryChunks: string[] = []
  const contextChunks: string[] = []
  const mcpChunks: string[] = []
  const wantTools = preview === "toolResults"
  const wantSummary = preview === "summary"
  const wantContext = preview === "conversation"
  const wantMcp = preview === "mcpTools"
  const mcpCallIds = mcpScriptCallIds(messages)

  for (const raw of messages) {
    const message = raw as ContextMessage

    if (message.role === "system") continue

    if (message.role === "assistant" && Array.isArray(message.content)) {
      for (const block of message.content as Array<{
        type?: string
        id?: string
        name?: unknown
        arguments?: unknown
        text?: string
        thinking?: string
      }>) {
        if (
          block.type === "toolCall" &&
          (isMcpToolName(block.name) || (block.id !== undefined && mcpCallIds.has(block.id)))
        ) {
          mcpCalls += estimateText(block.name) + estimateText(block.arguments)

          if (wantMcp) {
            mcpChunks.push(`## 调用：${String(block.name)}\n\n${previewValue(block.arguments)}`)
          }
        } else if (block.type === "toolCall") {
          conversation += estimateText(block.name) + estimateText(block.arguments)

          if (wantContext) {
            contextChunks.push(
              `## 助手工具调用：${String(block.name)}\n\n${previewValue(block.arguments)}`,
            )
          }
        } else if (block.type === "text") {
          conversation += estimateText(block.text)

          if (wantContext && block.text) contextChunks.push(`## 助手\n\n${block.text}`)
        } else if (block.type === "thinking") {
          conversation += estimateText(block.thinking)

          if (wantContext && block.thinking) {
            contextChunks.push(`## 助手思考\n\n${block.thinking}`)
          }
        }
      }
    } else if (
      message.role === "toolResult" &&
      ((message.toolCallId && mcpCallIds.has(message.toolCallId)) ||
        isMcpToolName(message.toolName))
    ) {
      mcpCalls += countMessage(message)

      if (wantMcp) {
        mcpChunks.push(`## 结果：${message.toolName}\n\n${previewValue(message.content)}`)
      }
    } else if (message.role === "toolResult") {
      toolResults += countMessage(message)

      if (wantTools) {
        toolChunks.push(`## 结果：${message.toolName}\n\n${previewValue(message.content)}`)
      }
    } else if (message.role === "bashExecution") {
      if (message.excludeFromContext) continue
      toolResults += countMessage(message)

      if (wantTools) {
        toolChunks.push(
          `## 命令\n\n${previewValue(message.command)}\n\n输出：\n\n${previewValue(message.output)}`,
        )
      }
    } else if (message.role === "branchSummary" || message.role === "compactionSummary") {
      summary += countMessage(message)

      if (wantSummary) {
        const title = message.role === "compactionSummary" ? "压缩" : "分支摘要"
        summaryChunks.push(`## ${title}\n\n${previewValue(message.summary)}`)
      }
    } else if (message.role === "custom") {
      conversation += countMessage(message)

      if (wantContext) {
        contextChunks.push(`## 自定义：${message.customType}\n\n${previewValue(message.content)}`)
      }
    } else {
      conversation += countMessage(message)

      if (wantContext) {
        contextChunks.push(
          `## ${message.role === "user" ? "用户" : message.role}\n\n${previewValue(message.content)}`,
        )
      }
    }
  }

  return {
    toolResults,
    summary,
    conversation,
    mcpCalls,
    toolChunks,
    summaryChunks,
    contextChunks,
    mcpChunks,
  }
}

function mcpScriptCallIds(messages: unknown[]): Set<string> {
  const ids = new Set<string>()

  for (const raw of messages) {
    const message = raw as ContextMessage

    if (message.role !== "toolResult" || !message.toolCallId) continue
    const calls = (message.details as { calls?: Array<{ name?: unknown }> } | undefined)?.calls

    if (calls?.some((call) => isMcpToolName(call.name))) {
      ids.add(message.toolCallId)
    }
  }

  return ids
}

type Segments = Omit<ContextUsageEstimate["segments"], "idle">

function calibrate(raw: Segments, used: number): Segments {
  const keys = Object.keys(raw) as Array<keyof Segments>
  const known = keys.reduce((sum, key) => sum + raw[key], 0)

  if (known === 0) return { ...raw, conversation: used }
  const scaled = keys.map((key) => ({ key, exact: (raw[key] / known) * used }))
  const out = Object.fromEntries(
    scaled.map(({ key, exact }) => [key, Math.floor(exact)]),
  ) as Segments
  let rest = used - keys.reduce((sum, key) => sum + out[key], 0)

  for (const { key } of [...scaled].sort(
    (a, b) => b.exact - Math.floor(b.exact) - (a.exact - Math.floor(a.exact)),
  )) {
    if (rest <= 0) break
    out[key] += 1
    rest -= 1
  }

  return out
}

function lastCompaction(entries: unknown[]): ContextCompactionView | undefined {
  for (let i = entries.length - 1; i >= 0; i--) {
    const entry = entries[i] as { type?: string; tokensBefore?: number }

    if (entry.type === "message" || entry.type === "custom_message") return undefined
    if (entry.type !== "compaction") continue
    return { tokensBefore: Math.max(0, Math.round(entry.tokensBefore ?? 0)) }
  }

  return undefined
}

type ResponseEntry = {
  type?: string
  message?: {
    role?: string
    timestamp?: number
    durationMs?: number
    usage?: { input?: number; output?: number; cacheRead?: number; cacheWrite?: number }
  }
}

function lastResponse(
  entries: unknown[],
  firstTokenMs?: (timestamp: number) => number | undefined,
): ContextResponseView | undefined {
  const count = (value: number | undefined) =>
    Number.isFinite(value) ? Math.max(0, Math.round(value as number)) : 0

  for (let i = entries.length - 1; i >= 0; i--) {
    const { type, message } = entries[i] as ResponseEntry

    if (type !== "message" || message?.role !== "assistant" || !message.usage) continue
    const { usage, timestamp, durationMs } = message
    const view: ContextResponseView = {
      input: count(usage.input),
      output: count(usage.output),
      cacheRead: count(usage.cacheRead),
      cacheWrite: count(usage.cacheWrite),
    }

    if (view.input + view.output + view.cacheRead + view.cacheWrite === 0) continue
    const ttft = typeof timestamp === "number" ? firstTokenMs?.(timestamp) : undefined

    if (Number.isFinite(durationMs)) view.durationMs = count(durationMs)

    if (ttft !== undefined) view.ttftMs = count(ttft)
    return view
  }

  return undefined
}

function sessionTokens(source: ContextUsageSource): ContextUsageTokens | undefined {
  const stats = source.getSessionStats?.()

  if (!stats) return undefined
  const { tokens } = stats
  const count = (value: number) => (Number.isFinite(value) ? Math.max(0, Math.round(value)) : 0)
  return {
    input: count(tokens.input),
    output: count(tokens.output),
    cacheRead: count(tokens.cacheRead),
    cacheWrite: count(tokens.cacheWrite),
    total: count(tokens.total),
    cost: Number.isFinite(stats.cost) ? Math.max(0, stats.cost) : 0,
  }
}

export function resolveUsedTokens(
  usage: { tokens: number | null; percent: number | null } | undefined,
  estimated: number,
  contextWindow: number,
): number {
  const reported = usage?.tokens
  const fromPercent =
    usage?.percent !== null && usage?.percent !== undefined && contextWindow > 0
      ? Math.round((usage.percent / 100) * contextWindow)
      : undefined
  let resolved = reported ?? fromPercent ?? estimated

  if (reported !== null && reported !== undefined && fromPercent !== undefined) {
    const tolerance = Math.max(32, Math.round(contextWindow * 0.001))

    if (Math.abs(reported - fromPercent) > tolerance) resolved = fromPercent
  }

  if (estimated > 0 && resolved < estimated * 0.25) resolved = estimated
  return Math.max(0, Math.round(resolved))
}

export function estimateContextUsage(
  source: ContextUsageSource,
  previewKey?: ContextPreviewKey,
  firstTokenMs?: (timestamp: number) => number | undefined,
): ContextUsageEstimate {
  const messages = source.sessionManager.buildSessionProjection().messages
  const transcript = messages as Transcript
  const system = getCurrentSystemMessage(transcript)
  const prompt = splitPrompt(system ? getSystemMessageText(system) : source.systemPrompt)
  const declared = declaredTools(source, transcript)
  const tools = collectTools(declared, previewKey === "tools", false)
  const mcpTools = collectTools(declared, previewKey === "mcpTools", true)
  const onDemandMcp = collectOnDemandMcp(source, declared, previewKey === "mcpTools")
  const walked = walkMessages(messages, previewKey)
  const raw: Segments = {
    systemPrompt: estimateText(prompt.rest),
    memory: prompt.memory.reduce((sum, chunk) => sum + estimateText(chunk), 0),
    skills: prompt.skills.reduce((sum, chunk) => sum + estimateText(chunk), 0),
    tools: tools.tokens,
    mcpTools: mcpTools.tokens + walked.mcpCalls,
    toolResults: walked.toolResults,
    summary: walked.summary,
    conversation: walked.conversation,
  }
  const known = Object.values(raw).reduce((sum, value) => sum + value, 0)
  const reported = source.getContextUsage()
  const window = Math.max(0, reported?.contextWindow ?? source.model?.contextWindow ?? 0)
  const used = resolveUsedTokens(reported, known, window)
  const compaction = source.settingsManager.getCompactionSettings(source.model)
  const branch = source.sessionManager.getBranch()
  const compacted = lastCompaction(branch)
  const response = lastResponse(branch, firstTokenMs)
  const tokens = sessionTokens(source)
  const estimate: ContextUsageEstimate = {
    used,
    window,
    reserveTokens: Math.max(0, Math.round(compaction.reserveTokens)),
    autoCompact: compaction.enabled,
    ...(compacted ? { lastCompaction: compacted } : {}),
    ...(response ? { lastResponse: response } : {}),
    mcpToolCount: onDemandMcp.count,
    ...(tokens ? { tokens } : {}),
    segments: { ...calibrate(raw, used), idle: Math.max(0, window - used) },
  }

  if (!previewKey) return estimate

  const preview =
    previewKey === "systemPrompt"
      ? finishPreview("systemPrompt", prompt.rest ? [prompt.rest] : [])
      : previewKey === "memory"
        ? finishPreview("memory", prompt.memory)
        : previewKey === "skills"
          ? finishPreview("skills", prompt.skills)
          : previewKey === "tools"
            ? finishPreview("tools", tools.chunks)
            : previewKey === "mcpTools"
              ? finishPreview("mcpTools", [
                  ...mcpTools.chunks,
                  ...walked.mcpChunks,
                  ...onDemandMcp.chunks,
                ])
              : previewKey === "toolResults"
                ? finishPreview("toolResults", walked.toolChunks)
                : previewKey === "summary"
                  ? finishPreview("summary", walked.summaryChunks)
                  : finishPreview("conversation", walked.contextChunks)
  return { ...estimate, preview }
}
