import {
  getCurrentSystemMessage,
  getCurrentTools,
  getSystemMessageText,
} from "@earendil-works/pi-ai"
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
  model: ModelRef | undefined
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
  sessionManager: { buildSessionProjection(): Projection; getBranch(): unknown[] }
}

type ModelRef = { contextWindow?: number; provider: string; id: string; input?: string[] }

type Projection = {
  messages: unknown[]
  entries?: Array<{ sourceEntry: { id: string }; messages: unknown[] }>
}

type Transcript = Parameters<typeof getCurrentTools>[0]
type ToolDeclaration = { name: string; description: string; parameters: unknown }

export function isContextPreviewKey(value: string | null): value is ContextPreviewKey {
  return CONTEXT_PREVIEW_KEYS.includes(value as ContextPreviewKey)
}

const WIDE_CHARS = /[\u1100-\u11ff\u2e80-\u9fff\uac00-\ud7af\uf900-\ufaff\uff00-\uffef]/g
const WIDE_CHAR_TOKENS = 0.6
const IMAGE_TOKENS = 1200
const IMAGE_PLACEHOLDER = "(image omitted: model does not support images)"

function estimateText(value: unknown): number {
  if (!value) return 0
  const text = typeof value === "string" ? value : JSON.stringify(value)
  const wide = text.match(WIDE_CHARS)?.length ?? 0
  return Math.ceil((text.length - wide) / 4 + wide * WIDE_CHAR_TOKENS)
}

function estimateContent(content: unknown, images: boolean): number {
  if (!Array.isArray(content)) return estimateText(content)
  let tokens = 0

  for (const block of content as Array<{ type?: string; text?: string }>) {
    if (block.type !== "image") tokens += estimateText(block.text)
    else tokens += images ? IMAGE_TOKENS : estimateText(IMAGE_PLACEHOLDER)
  }

  return tokens
}

function previewValue(value: unknown): string {
  if (typeof value === "string") return value

  if (value == null) return ""
  return `\`\`\`json\n${JSON.stringify(value, null, 2)}\n\`\`\``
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
  provider?: string
  model?: string
  stopReason?: string
  usage?: {
    input?: number
    output?: number
    cacheRead?: number
    cacheWrite?: number
    totalTokens?: number
  }
}

type Bucket = keyof Segments
type Weights = Partial<Record<Bucket, number>>

function weightTotal(group: Weights[]): number {
  return group.reduce(
    (sum, w) => sum + Object.values(w).reduce((a, tokens) => a + (tokens ?? 0), 0),
    0,
  )
}

function addWeight(weights: Weights, key: Bucket, tokens: number) {
  if (tokens > 0) weights[key] = (weights[key] ?? 0) + tokens
}

function walkMessages(
  messages: unknown[],
  preview: ContextPreviewKey | undefined,
  model: ModelRef | undefined,
): {
  weights: Weights[]
  toolChunks: string[]
  summaryChunks: string[]
  contextChunks: string[]
  mcpChunks: string[]
} {
  const weights: Weights[] = []
  const toolChunks: string[] = []
  const summaryChunks: string[] = []
  const contextChunks: string[] = []
  const mcpChunks: string[] = []
  const wantTools = preview === "toolResults"
  const wantSummary = preview === "summary"
  const wantContext = preview === "conversation"
  const wantMcp = preview === "mcpTools"
  const mcpCallIds = mcpScriptCallIds(messages)
  const images = model?.input?.includes("image") ?? true

  for (const raw of messages) {
    const message = raw as ContextMessage
    const w: Weights = {}
    weights.push(w)

    if (message.role === "system") continue

    if (message.role === "assistant" && Array.isArray(message.content)) {
      const keepsThinking =
        !model || (message.provider === model.provider && message.model === model.id)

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
          addWeight(w, "mcpTools", estimateText(block.name) + estimateText(block.arguments))

          if (wantMcp) {
            mcpChunks.push(`## 调用：${String(block.name)}\n\n${previewValue(block.arguments)}`)
          }
        } else if (block.type === "toolCall") {
          addWeight(w, "conversation", estimateText(block.name) + estimateText(block.arguments))

          if (wantContext) {
            contextChunks.push(
              `## 助手工具调用：${String(block.name)}\n\n${previewValue(block.arguments)}`,
            )
          }
        } else if (block.type === "text") {
          addWeight(w, "conversation", estimateText(block.text))

          if (wantContext && block.text) contextChunks.push(`## 助手\n\n${block.text}`)
        } else if (block.type === "thinking" && keepsThinking) {
          addWeight(w, "conversation", estimateText(block.thinking))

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
      addWeight(w, "mcpTools", estimateContent(message.content, images))

      if (wantMcp) {
        mcpChunks.push(`## 结果：${message.toolName}\n\n${previewValue(message.content)}`)
      }
    } else if (message.role === "toolResult") {
      addWeight(w, "toolResults", estimateContent(message.content, images))

      if (wantTools) {
        toolChunks.push(`## 结果：${message.toolName}\n\n${previewValue(message.content)}`)
      }
    } else if (message.role === "bashExecution") {
      if (message.excludeFromContext) continue
      addWeight(w, "toolResults", estimateText(message.command) + estimateText(message.output))

      if (wantTools) {
        toolChunks.push(
          `## 命令\n\n${previewValue(message.command)}\n\n输出：\n\n${previewValue(message.output)}`,
        )
      }
    } else if (message.role === "branchSummary" || message.role === "compactionSummary") {
      addWeight(w, "summary", estimateText(message.summary))

      if (wantSummary) {
        const title = message.role === "compactionSummary" ? "压缩" : "分支摘要"
        summaryChunks.push(`## ${title}\n\n${previewValue(message.summary)}`)
      }
    } else if (message.role === "custom") {
      addWeight(w, "conversation", estimateContent(message.content, images))

      if (wantContext) {
        contextChunks.push(`## 自定义：${message.customType}\n\n${previewValue(message.content)}`)
      }
    } else {
      addWeight(w, "conversation", estimateContent(message.content, images))

      if (wantContext) {
        contextChunks.push(
          `## ${message.role === "user" ? "用户" : message.role}\n\n${previewValue(message.content)}`,
        )
      }
    }
  }

  return { weights, toolChunks, summaryChunks, contextChunks, mcpChunks }
}

type Anchor = { index: number; prompt: number; output: number }

function usageAnchors(projection: Projection, branch: unknown[]): Anchor[] {
  const sourceIds = new Map<unknown, string>()

  for (const entry of projection.entries ?? []) {
    for (const message of entry.messages) sourceIds.set(message, entry.sourceEntry.id)
  }

  let reset = -1

  branch.forEach((raw, index) => {
    const type = (raw as { type?: string }).type

    if (type === "context_edit" || type === "compaction") reset = index
  })
  const fresh = new Set(branch.slice(reset + 1).map((raw) => (raw as { id?: string }).id))
  const found: Array<Anchor & { key: string }> = []

  projection.messages.forEach((raw, index) => {
    const { role, stopReason, usage, provider, model } = raw as ContextMessage

    if (role !== "assistant" || !usage || stopReason === "aborted" || stopReason === "error") return
    const output = Math.max(0, usage.output ?? 0)
    const total =
      usage.totalTokens ||
      (usage.input ?? 0) + output + (usage.cacheRead ?? 0) + (usage.cacheWrite ?? 0)

    if (!(total > 0) || (reset >= 0 && !fresh.has(sourceIds.get(raw)))) return
    found.push({ index, prompt: Math.max(0, total - output), output, key: `${provider}/${model}` })
  })

  const key = found.at(-1)?.key
  let start = found.length

  while (start > 0 && found[start - 1]!.key === key) start -= 1
  return found.slice(start)
}

function allocate(fixed: Weights, weights: Weights[], anchors: Anchor[], used: number): Segments {
  const out: Segments = {
    systemPrompt: 0,
    memory: 0,
    skills: 0,
    tools: 0,
    mcpTools: 0,
    toolResults: 0,
    summary: 0,
    conversation: 0,
  }
  const put = (group: Weights[], target?: number) => {
    const raw = weightTotal(group)

    if (raw === 0) {
      out.conversation += target ?? 0
      return
    }
    const scale = target === undefined ? 1 : target / raw

    for (const w of group) {
      for (const [key, tokens] of Object.entries(w) as Array<[Bucket, number]>) {
        out[key] += tokens * scale
      }
    }
  }
  const first = anchors[0]
  const last = anchors.at(-1)

  if (!first || !last) {
    put([fixed, ...weights])
    return out
  }

  put([fixed, ...weights.slice(0, first.index)], first.prompt)

  for (let i = 1; i < anchors.length; i++) {
    const from = anchors[i - 1]!
    const to = anchors[i]!
    const delta = to.prompt - from.prompt
    put(weights.slice(from.index, to.index), delta > 0 ? delta : undefined)
  }

  put([weights[last.index] ?? {}], last.output)
  put(weights.slice(last.index + 1), Math.max(0, used - last.prompt - last.output) || undefined)
  return out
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
  const projection = source.sessionManager.buildSessionProjection()
  const messages = projection.messages
  const transcript = messages as Transcript
  const system = getCurrentSystemMessage(transcript)
  const prompt = splitPrompt(system ? getSystemMessageText(system) : source.systemPrompt)
  const declared = declaredTools(source, transcript)
  const tools = collectTools(declared, previewKey === "tools", false)
  const mcpTools = collectTools(declared, previewKey === "mcpTools", true)
  const onDemandMcp = collectOnDemandMcp(source, declared, previewKey === "mcpTools")
  const walked = walkMessages(messages, previewKey, source.model)
  const branch = source.sessionManager.getBranch()
  const fixed: Weights = {
    systemPrompt: estimateText(prompt.rest),
    memory: prompt.memory.reduce((sum, chunk) => sum + estimateText(chunk), 0),
    skills: prompt.skills.reduce((sum, chunk) => sum + estimateText(chunk), 0),
    tools: tools.tokens,
    mcpTools: mcpTools.tokens,
  }
  const known = weightTotal([fixed, ...walked.weights])
  const reported = source.getContextUsage()
  const window = Math.max(0, reported?.contextWindow ?? source.model?.contextWindow ?? 0)
  const used = resolveUsedTokens(reported, known, window)
  const raw = allocate(fixed, walked.weights, usageAnchors(projection, branch), used)
  const compaction = source.settingsManager.getCompactionSettings(source.model)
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
