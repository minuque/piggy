import {
  getCurrentSystemMessage,
  getCurrentTools,
  getSystemMessageText,
} from "@earendil-works/pi-ai"
import type {
  ContextBucket,
  ContextCompactionView,
  ContextItemKind,
  ContextPreviewItem,
  ContextResponseView,
  ContextUsageEstimate,
  ContextUsagePreview,
  ContextUsageTokens,
} from "@piggy/protocol"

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
type Segments = Omit<ContextUsageEstimate["segments"], "idle">

type Item = {
  bucket: ContextBucket
  kind: ContextItemKind
  label?: string | undefined
  weight: number
  content: () => string
}

const WIDE_CHARS = /[\u1100-\u11ff\u2e80-\u9fff\uac00-\ud7af\uf900-\ufaff\uff00-\uffef]/g
const WIDE_CHAR_TOKENS = 0.6
const IMAGE_TOKENS = 1200
const IMAGE_PLACEHOLDER = "(image omitted: model does not support images)"
const ITEM_MAX_CHARS = 20_000

function estimateText(value: unknown): number {
  if (!value) return 0
  const text = typeof value === "string" ? value : JSON.stringify(value)
  const wide = text.match(WIDE_CHARS)?.length ?? 0
  return Math.ceil((text.length - wide) / 4 + wide * WIDE_CHAR_TOKENS)
}

type Block = { type?: string; text?: string; mimeType?: string }

function contentBlocks(content: unknown): Block[] {
  if (Array.isArray(content)) return content as Block[]
  return typeof content === "string" && content ? [{ type: "text", text: content }] : []
}

function estimateContent(content: unknown, images: boolean): number {
  let tokens = 0

  for (const block of contentBlocks(content)) {
    if (block.type !== "image") tokens += estimateText(block.text)
    else tokens += images ? IMAGE_TOKENS : estimateText(IMAGE_PLACEHOLDER)
  }

  return tokens
}

function contentText(content: unknown, images: boolean): string {
  return contentBlocks(content)
    .map((block) =>
      block.type !== "image"
        ? (block.text ?? "")
        : images
          ? `[image ${block.mimeType ?? ""}]`.replace(" ]", "]")
          : IMAGE_PLACEHOLDER,
    )
    .join("\n")
}

function json(value: unknown): string {
  return JSON.stringify(value, null, 2) ?? ""
}

function textItem(
  bucket: ContextBucket,
  kind: ContextItemKind,
  label: string | undefined,
  text: string,
): Item {
  return { bucket, kind, label, weight: estimateText(text), content: () => text }
}

const MEMORY_BLOCK = /<project_context>\n[\s\S]*?\n<\/project_context>/g
const MEMORY_FILE = /<project_instructions path="([^"]*)">\n[\s\S]*?\n<\/project_instructions>/g
const SKILLS_BLOCK = /<skills>\n[\s\S]*?\n<\/skills>/g
const SKILL_ENTRY = /<skill>[\s\S]*?<\/skill>/g

function splitBlock(
  block: string,
  entry: RegExp,
  bucket: ContextBucket,
  kind: ContextItemKind,
  wrapper: string,
  labelOf: (match: RegExpMatchArray) => string | undefined,
): Item[] {
  const items = [...block.matchAll(entry)].map((match) =>
    textItem(bucket, kind, labelOf(match), match[0]),
  )
  const rest = block
    .replace(entry, "")
    .replace(/\n{3,}/g, "\n\n")
    .trim()
  return rest ? [textItem(bucket, "section", wrapper, rest), ...items] : items
}

function promptItems(parts: Array<{ name: string; text: string }>): Item[] {
  const items: Item[] = []

  for (const { name, text } of parts) {
    for (const block of text.match(MEMORY_BLOCK) ?? []) {
      items.push(
        ...splitBlock(block, MEMORY_FILE, "memory", "file", "project_context", (m) => m[1]),
      )
    }

    for (const block of text.match(SKILLS_BLOCK) ?? []) {
      items.push(
        ...splitBlock(
          block,
          SKILL_ENTRY,
          "skills",
          "skill",
          "skills",
          (m) => /<name>([^<]*)<\/name>/.exec(m[0])?.[1],
        ),
      )
    }

    const rest = text
      .replace(MEMORY_BLOCK, "")
      .replace(SKILLS_BLOCK, "")
      .replace(/\n{3,}/g, "\n\n")
      .trim()

    if (rest) items.push(textItem("systemPrompt", "section", name, rest))
  }

  return items
}

function promptParts(
  source: ContextUsageSource,
  transcript: Transcript,
): Array<{ name: string; text: string }> {
  const system = getCurrentSystemMessage(transcript)

  if (!system) return [{ name: "prompt", text: source.systemPrompt }]
  const parts = Object.entries(system.sections ?? {}).flatMap(([name, text]) =>
    typeof text === "string" ? [{ name, text }] : [],
  )
  const base = getSystemMessageText({ ...system, sections: {} })
  return base ? [{ name: "prompt", text: base }, ...parts] : parts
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

function toolItems(declared: ToolDeclaration[]): Item[] {
  return declared.map((tool) => {
    const definition = {
      name: tool.name,
      description: tool.description,
      parameters: tool.parameters,
    }
    return {
      bucket: isMcpToolName(tool.name) ? "mcpTools" : "tools",
      kind: "tool",
      label: tool.name,
      weight: estimateText(definition),
      content: () => json(definition),
    }
  })
}

function onDemandMcp(
  source: ContextUsageSource,
  declared: ToolDeclaration[],
): { count: number; items: Item[] } {
  const active = new Set(declared.map((tool) => tool.name))
  const groups = new Map<string, { description?: string | undefined; names: string[] }>()
  let count = 0

  for (const tool of source.getAllTools()) {
    if (!isMcpToolName(tool.name) || tool.exposure === "hidden") continue
    count += 1

    if (active.has(tool.name)) continue
    const key = tool.namespace?.name ?? tool.name
    const group = groups.get(key) ?? { description: tool.namespace?.description, names: [] }
    group.names.push(tool.name)
    groups.set(key, group)
  }

  const items = [...groups].map(([name, group]): Item => ({
    bucket: "mcpTools",
    kind: "onDemand",
    label: name,
    weight: 0,
    content: () =>
      [group.description, group.names.map((tool) => `- ${tool}`).join("\n")]
        .filter(Boolean)
        .join("\n\n"),
  }))
  return { count, items }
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

type AssistantBlock = {
  type?: string
  id?: string
  name?: unknown
  arguments?: unknown
  text?: string
  thinking?: string
}

function messageItems(messages: unknown[], model: ModelRef | undefined): Item[][] {
  const mcpCallIds = mcpScriptCallIds(messages)
  const images = model?.input?.includes("image") ?? true

  return messages.map((raw): Item[] => {
    const message = raw as ContextMessage

    switch (message.role) {
      case "system":
        return []
      case "assistant": {
        if (!Array.isArray(message.content)) return []
        const keepsThinking =
          !model || (message.provider === model.provider && message.model === model.id)
        return (message.content as AssistantBlock[]).flatMap((block): Item[] => {
          if (block.type === "toolCall") {
            const mcp =
              isMcpToolName(block.name) || (block.id !== undefined && mcpCallIds.has(block.id))
            return [
              {
                bucket: mcp ? "mcpTools" : "conversation",
                kind: "toolCall",
                label: String(block.name),
                weight: estimateText(block.name) + estimateText(block.arguments),
                content: () => json(block.arguments),
              },
            ]
          }

          if (block.type === "text" && block.text) {
            return [textItem("conversation", "assistant", undefined, block.text)]
          }

          if (block.type === "thinking" && block.thinking && keepsThinking) {
            return [textItem("conversation", "thinking", undefined, block.thinking)]
          }

          return []
        })
      }
      case "toolResult": {
        const mcp =
          isMcpToolName(message.toolName) ||
          (message.toolCallId !== undefined && mcpCallIds.has(message.toolCallId))
        return [
          {
            bucket: mcp ? "mcpTools" : "toolResults",
            kind: "toolResult",
            label: message.toolName,
            weight: estimateContent(message.content, images),
            content: () => contentText(message.content, images),
          },
        ]
      }
      case "bashExecution": {
        if (message.excludeFromContext) return []
        const command = String(message.command ?? "")
        const output = String(message.output ?? "")
        return [
          {
            bucket: "toolResults",
            kind: "command",
            label: command,
            weight: estimateText(command) + estimateText(output),
            content: () => `$ ${command}\n\n${output}`,
          },
        ]
      }
      case "compactionSummary":
      case "branchSummary":
        return [
          textItem(
            "summary",
            "summary",
            message.role === "compactionSummary" ? "compaction" : "branch",
            String(message.summary ?? ""),
          ),
        ]
      case "user":
        return [
          {
            bucket: "conversation",
            kind: "user",
            weight: estimateContent(message.content, images),
            content: () => contentText(message.content, images),
          },
        ]
      default:
        return [
          {
            bucket: "conversation",
            kind: "custom",
            label: message.role === "custom" ? message.customType : message.role,
            weight: estimateContent(message.content, images),
            content: () => contentText(message.content, images),
          },
        ]
    }
  })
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

type Group = { items: Item[]; target?: number | undefined }

function weightOf(items: Item[]): number {
  return items.reduce((sum, item) => sum + item.weight, 0)
}

function requestGroups(
  fixed: Item[],
  byMessage: Item[][],
  anchors: Anchor[],
  used: number,
): Group[] {
  const first = anchors[0]
  const last = anchors.at(-1)

  if (!first || !last) return [{ items: [...fixed, ...byMessage.flat()] }]
  const groups: Group[] = [
    { items: [...fixed, ...byMessage.slice(0, first.index).flat()], target: first.prompt },
  ]

  for (let i = 1; i < anchors.length; i++) {
    const from = anchors[i - 1]!
    const to = anchors[i]!
    const delta = to.prompt - from.prompt
    groups.push({
      items: byMessage.slice(from.index, to.index).flat(),
      target: delta > 0 ? delta : undefined,
    })
  }

  groups.push({ items: byMessage[last.index] ?? [], target: last.output })
  groups.push({
    items: byMessage.slice(last.index + 1).flat(),
    target: Math.max(0, used - last.prompt - last.output) || undefined,
  })
  return groups
}

type Allocated = Item & { tokens: number; request: number; exact: boolean }

function allocate(groups: Group[]): {
  items: Allocated[]
  requests: ContextUsagePreview["requests"]
} {
  const items: Allocated[] = []
  const requests: ContextUsagePreview["requests"] = []

  groups.forEach(({ items: group, target }, request) => {
    const raw = weightOf(group)
    const measured = target !== undefined
    const scale = measured && raw > 0 ? target / raw : 1
    const weighted = group.filter((item) => item.weight > 0).length
    requests.push({ tokens: Math.round(measured ? target : raw), measured })

    for (const item of group) {
      items.push({
        ...item,
        tokens: item.weight * scale,
        request,
        exact: measured && weighted === 1 && item.weight > 0,
      })
    }

    if (measured && raw === 0 && target > 0) {
      items.push({
        bucket: "conversation",
        kind: "unattributed",
        weight: 0,
        content: () => "",
        tokens: target,
        request,
        exact: true,
      })
    }
  })

  return { items, requests }
}

function segmentsOf(items: Allocated[]): Segments {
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

  for (const item of items) out[item.bucket] += item.tokens
  return out
}

function previewOf(
  items: Allocated[],
  requests: ContextUsagePreview["requests"],
  scale: number,
): ContextUsagePreview {
  return {
    requests,
    items: items.map((item): ContextPreviewItem => {
      const text = item.content()
      return {
        bucket: item.bucket,
        kind: item.kind,
        ...(item.label ? { label: item.label } : {}),
        tokens: Math.round(item.tokens * scale),
        ...(item.exact ? { exact: true as const } : {}),
        request: item.request,
        content: text.length > ITEM_MAX_CHARS ? text.slice(0, ITEM_MAX_CHARS) : text,
        ...(text.length > ITEM_MAX_CHARS ? { omitted: text.length - ITEM_MAX_CHARS } : {}),
      }
    }),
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
  preview?: boolean,
  firstTokenMs?: (timestamp: number) => number | undefined,
): ContextUsageEstimate {
  const projection = source.sessionManager.buildSessionProjection()
  const messages = projection.messages
  const transcript = messages as Transcript
  const declared = declaredTools(source, transcript)
  const mcp = onDemandMcp(source, declared)
  const fixed = [
    ...promptItems(promptParts(source, transcript)),
    ...toolItems(declared),
    ...mcp.items,
  ]
  const byMessage = messageItems(messages, source.model)
  const branch = source.sessionManager.getBranch()
  const known = weightOf([...fixed, ...byMessage.flat()])
  const reported = source.getContextUsage()
  const window = Math.max(0, reported?.contextWindow ?? source.model?.contextWindow ?? 0)
  const used = resolveUsedTokens(reported, known, window)
  const allocated = allocate(
    requestGroups(fixed, byMessage, usageAnchors(projection, branch), used),
  )
  const raw = segmentsOf(allocated.items)
  const total = Object.values(raw).reduce((sum, value) => sum + value, 0)
  const compaction = source.settingsManager.getCompactionSettings(source.model)
  const compacted = lastCompaction(branch)
  const response = lastResponse(branch, firstTokenMs)
  const tokens = sessionTokens(source)
  return {
    used,
    window,
    reserveTokens: Math.max(0, Math.round(compaction.reserveTokens)),
    autoCompact: compaction.enabled,
    ...(compacted ? { lastCompaction: compacted } : {}),
    ...(response ? { lastResponse: response } : {}),
    mcpToolCount: mcp.count,
    ...(tokens ? { tokens } : {}),
    segments: { ...calibrate(raw, used), idle: Math.max(0, window - used) },
    ...(preview
      ? { preview: previewOf(allocated.items, allocated.requests, total > 0 ? used / total : 1) }
      : {}),
  }
}
