import {
  getCurrentSystemMessage,
  getCurrentTools,
  getSystemMessageText,
} from "@earendil-works/pi-ai"
import { buildSessionProjection } from "@earendil-works/pi-coding-agent"
import type {
  ContextBucket,
  ContextChangeReason,
  ContextCompactionView,
  ContextItemKind,
  ContextItemSourceKind,
  ContextPreviewItem,
  ContextResponseView,
  ContextUsageCounts,
  ContextUsageEstimate,
  ContextUsagePreview,
  ContextUsageTokens,
} from "@piggy/protocol"
import {
  classifyMemoryMeta,
  classifySectionSource,
  classifySkillMeta,
  classifySourceInfo,
  contentText,
  estimateContent,
  estimateText,
  firstLineSummary,
  summarizeToolArgs,
  type ResolvedSource,
  type SourceMeta,
} from "./context-meta.js"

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
    sourceInfo?: SourceMeta
  }>
  resourceLoader?: {
    getSkills?(): {
      skills: Array<{
        name: string
        description?: string
        filePath?: string
        sourceInfo?: SourceMeta
      }>
    }
    getExtensions?(): {
      extensions: Array<{
        path?: string
        resolvedPath?: string
        sourceInfo?: SourceMeta
      }>
    }
  }
  settingsManager: {
    getCompactionSettings(model?: { provider: string; id: string }): {
      enabled: boolean
      reserveTokens: number
    }
  }
  sessionManager: {
    buildSessionProjection(): Projection
    getBranch(): unknown[]
    getEntries?(): unknown[]
    getCwd?(): string
  }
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
  key?: string
  bucket: ContextBucket
  kind: ContextItemKind
  label?: string | undefined
  subtitle?: string | undefined
  source?: ContextItemSourceKind | undefined
  sourceDetail?: string | undefined
  weight: number
  content: () => string
}

const ITEM_MAX_CHARS = 20_000

function json(value: unknown): string {
  return JSON.stringify(value, null, 2) ?? ""
}

type ItemMeta = ResolvedSource & { subtitle?: string | undefined }

function textItem(
  bucket: ContextBucket,
  kind: ContextItemKind,
  label: string | undefined,
  text: string,
  meta?: ItemMeta,
): Item {
  return {
    bucket,
    kind,
    label,
    ...(meta?.subtitle ? { subtitle: meta.subtitle } : {}),
    ...(meta?.source ? { source: meta.source } : {}),
    ...(meta?.sourceDetail ? { sourceDetail: meta.sourceDetail } : {}),
    weight: estimateText(text),
    content: () => text,
  }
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
  metaOf?: (match: RegExpMatchArray, label: string | undefined) => ItemMeta,
): Item[] {
  const items = [...block.matchAll(entry)].map((match) => {
    const label = labelOf(match)
    return textItem(bucket, kind, label, match[0], metaOf?.(match, label))
  })
  const rest = block
    .replace(entry, "")
    .replace(/\n{3,}/g, "\n\n")
    .trim()
  return rest
    ? [textItem(bucket, "section", wrapper, rest, { source: "builtin" }), ...items]
    : items
}

function promptItems(
  source: ContextUsageSource,
  parts: Array<{ name: string; text: string }>,
): Item[] {
  const items: Item[] = []
  const cwd = source.sessionManager.getCwd?.()
  const loadedSkills = source.resourceLoader?.getSkills?.().skills ?? []
  const loadedExtensions = source.resourceLoader?.getExtensions?.().extensions ?? []

  for (const { name, text } of parts) {
    for (const block of text.match(MEMORY_BLOCK) ?? []) {
      items.push(
        ...splitBlock(
          block,
          MEMORY_FILE,
          "memory",
          "file",
          "project_context",
          (m) => m[1],
          (_, label) => classifyMemoryMeta(label, cwd),
        ),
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
          (m, label) => classifySkillMeta(label, m[0], loadedSkills, cwd),
        ),
      )
    }

    const rest = text
      .replace(MEMORY_BLOCK, "")
      .replace(SKILLS_BLOCK, "")
      .replace(/\n{3,}/g, "\n\n")
      .trim()

    if (rest) {
      items.push(
        textItem(
          "systemPrompt",
          "section",
          name,
          rest,
          classifySectionSource(name, loadedExtensions, cwd),
        ),
      )
    }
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

function toolItems(source: ContextUsageSource, declared: ToolDeclaration[]): Item[] {
  const cwd = source.sessionManager.getCwd?.()
  const registry = new Map(source.getAllTools().map((tool) => [tool.name, tool]))
  return declared.map((tool) => {
    const definition = {
      name: tool.name,
      description: tool.description,
      parameters: tool.parameters,
    }
    const mcp = isMcpToolName(tool.name)
    const registered = registry.get(tool.name)
    const resolved: ResolvedSource = mcp
      ? {
          sourceDetail: registered?.namespace?.name
            ? `MCP: ${registered.namespace.name}`
            : undefined,
        }
      : classifySourceInfo(registered?.sourceInfo, cwd)
    const subtitle = firstLineSummary(tool.description, 72)
    return {
      bucket: mcp ? "mcpTools" : "tools",
      kind: "tool",
      label: tool.name,
      ...(subtitle ? { subtitle } : {}),
      ...(resolved.source ? { source: resolved.source } : {}),
      ...(resolved.sourceDetail ? { sourceDetail: resolved.sourceDetail } : {}),
      weight: estimateText(definition),
      content: () => json(definition),
    }
  })
}

function onDemandMcp(
  source: ContextUsageSource,
  declared: ToolDeclaration[],
): { count: number; activeCount: number; onDemandCount: number; items: Item[] } {
  const active = new Set(declared.map((tool) => tool.name))
  const groups = new Map<string, { description?: string | undefined; names: string[] }>()
  let count = 0
  let activeCount = 0
  let onDemandCount = 0

  for (const tool of source.getAllTools()) {
    if (!isMcpToolName(tool.name) || tool.exposure === "hidden") continue
    count += 1

    if (active.has(tool.name)) {
      activeCount += 1
      continue
    }
    onDemandCount += 1
    const key = tool.namespace?.name ?? tool.name
    const group = groups.get(key) ?? { description: tool.namespace?.description, names: [] }
    group.names.push(tool.name)
    groups.set(key, group)
  }

  const items = [...groups].map(([name, group]): Item => ({
    bucket: "mcpTools",
    kind: "onDemand",
    label: name,
    sourceDetail: `MCP: ${name}`,
    weight: 0,
    content: () =>
      [group.description, group.names.map((tool) => `- ${tool}`).join("\n")]
        .filter(Boolean)
        .join("\n\n"),
  }))
  return { count, activeCount, onDemandCount, items }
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
  const images = model?.input?.includes("image") ?? true
  const callSummaries = new Map<string, string>()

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
            const subtitle = summarizeToolArgs(block.arguments)
            if (block.id && subtitle) callSummaries.set(block.id, subtitle)
            return [
              {
                bucket: "conversation",
                kind: "toolCall",
                label: String(block.name),
                ...(subtitle ? { subtitle } : {}),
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
        const subtitle = message.toolCallId ? callSummaries.get(message.toolCallId) : undefined
        return [
          {
            bucket: "toolResults",
            kind: "toolResult",
            label: message.toolName,
            ...(subtitle ? { subtitle } : {}),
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

function usageTotal(usage: NonNullable<ContextMessage["usage"]>): number {
  return (
    usage.totalTokens ||
    (usage.input ?? 0) + (usage.output ?? 0) + (usage.cacheRead ?? 0) + (usage.cacheWrite ?? 0)
  )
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
    const total = usageTotal(usage)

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

function keyItems(fixed: Item[], byMessage: Item[][], projection: Projection): void {
  const seen = new Map<string, number>()

  for (const item of fixed) {
    const base = `${item.bucket}:${item.kind}:${item.label ?? ""}`
    const n = seen.get(base) ?? 0
    seen.set(base, n + 1)
    item.key = n ? `${base}#${n}` : base
  }

  const messageKeys = new Map<unknown, string>()

  for (const entry of projection.entries ?? []) {
    entry.messages.forEach((message, index) => {
      messageKeys.set(message, `${entry.sourceEntry.id}:${index}`)
    })
  }

  byMessage.forEach((items, index) => {
    const base = messageKeys.get(projection.messages[index]) ?? `#${index}`
    items.forEach((item, n) => {
      item.key = `${base}:${n}`
    })
  })
}

type Snapshot = {
  items: Allocated[]
  requests: ContextUsagePreview["requests"]
  raw: Segments
  used: number
  mcpCount: number
  counts: ContextUsageCounts
}

function countItems(
  items: Allocated[],
  mcpActive: number,
  mcpOnDemand: number,
): ContextUsageCounts {
  const counts: ContextUsageCounts = {
    systemPrompt: 0,
    memory: 0,
    skills: 0,
    tools: 0,
    mcpActive,
    mcpOnDemand,
    messages: 0,
  }
  for (const item of items) {
    if (item.bucket === "systemPrompt") counts.systemPrompt += 1
    else if (item.bucket === "memory" && item.kind === "file") counts.memory += 1
    else if (item.bucket === "skills" && item.kind === "skill") counts.skills += 1
    else if (item.bucket === "tools") counts.tools += 1
    else if (
      item.bucket === "conversation" ||
      item.bucket === "toolResults" ||
      item.bucket === "summary"
    ) {
      if (item.kind !== "unattributed") counts.messages += 1
    }
  }
  return counts
}

function snapshot(
  source: ContextUsageSource,
  projection: Projection,
  branch: unknown[],
  usedOf: (known: number) => number,
): Snapshot {
  const transcript = projection.messages as Transcript
  const declared = declaredTools(source, transcript)
  const mcp = onDemandMcp(source, declared)
  const fixed = [
    ...promptItems(source, promptParts(source, transcript)),
    ...toolItems(source, declared),
    ...mcp.items,
  ]
  const byMessage = messageItems(projection.messages, source.model)
  keyItems(fixed, byMessage, projection)
  const used = usedOf(weightOf([...fixed, ...byMessage.flat()]))
  const allocated = allocate(
    requestGroups(fixed, byMessage, usageAnchors(projection, branch), used),
  )
  const activeMcpDeclared = declared.filter((tool) => isMcpToolName(tool.name)).length
  return {
    ...allocated,
    raw: segmentsOf(allocated.items),
    used,
    mcpCount: Math.max(mcp.count, activeMcpDeclared),
    counts: countItems(
      allocated.items,
      Math.max(mcp.activeCount, activeMcpDeclared),
      mcp.onDemandCount,
    ),
  }
}

type Baseline = { id: string; index: number; total: number; reasons: ContextChangeReason[] }

function baseline(branch: unknown[]): Baseline | undefined {
  for (let index = branch.length - 1; index >= 0; index--) {
    const entry = branch[index] as { id?: string; type?: string; message?: ContextMessage }
    const message = entry.message

    if (
      entry.type !== "message" ||
      !entry.id ||
      message?.role !== "assistant" ||
      !message.usage ||
      message.stopReason === "aborted" ||
      message.stopReason === "error" ||
      !(usageTotal(message.usage) > 0)
    ) {
      continue
    }

    const reasons = new Set<ContextChangeReason>()

    for (const raw of branch.slice(index + 1)) {
      const later = raw as { type?: string; message?: { role?: string } }

      if (later.type === "compaction") reasons.add("compaction")
      else if (later.type === "context_edit") reasons.add("edit")
      else if (later.type === "message" && later.message?.role === "system") reasons.add("system")
    }

    return reasons.size
      ? { id: entry.id, index, total: usageTotal(message.usage), reasons: [...reasons] }
      : undefined
  }

  return undefined
}

function scaleOf(snap: Snapshot): number {
  const total = Object.values(snap.raw).reduce((sum, value) => sum + value, 0)
  return total > 0 ? snap.used / total : 1
}

function clip(text: string): { content: string; omitted?: number } {
  return text.length > ITEM_MAX_CHARS
    ? { content: text.slice(0, ITEM_MAX_CHARS), omitted: text.length - ITEM_MAX_CHARS }
    : { content: text }
}

function itemView(item: Allocated, text: string, scale: number): ContextPreviewItem {
  return {
    bucket: item.bucket,
    kind: item.kind,
    ...(item.label ? { label: item.label } : {}),
    ...(item.subtitle ? { subtitle: item.subtitle } : {}),
    ...(item.source ? { source: item.source } : {}),
    ...(item.sourceDetail ? { sourceDetail: item.sourceDetail } : {}),
    tokens: Math.round(item.tokens * scale),
    ...(item.exact ? { exact: true as const } : {}),
    request: item.request,
    ...clip(text),
  }
}

type Diff = {
  changes: Map<string, { change: "added" | "changed"; before?: string }>
  removed: Allocated[]
  delta: Segments
}

function emptySegments(): Segments {
  return {
    systemPrompt: 0,
    memory: 0,
    skills: 0,
    tools: 0,
    mcpTools: 0,
    toolResults: 0,
    summary: 0,
    conversation: 0,
  }
}

function diffSnapshots(now: Snapshot, before: Snapshot): Diff {
  const nowScale = scaleOf(now)
  const beforeScale = scaleOf(before)
  const previous = new Map(before.items.map((item) => [item.key, item]))
  const current = new Set(now.items.map((item) => item.key))
  const changes: Diff["changes"] = new Map()
  const delta = emptySegments()

  for (const item of now.items) {
    const old = previous.get(item.key)

    if (!old) {
      changes.set(item.key!, { change: "added" })
      delta[item.bucket] += item.tokens * nowScale
      continue
    }

    const oldText = old.content()

    if (oldText === item.content()) continue
    changes.set(item.key!, { change: "changed", before: clip(oldText).content })
    delta[item.bucket] += item.tokens * nowScale
    delta[old.bucket] -= old.tokens * beforeScale
  }

  const removed = before.items.filter((item) => !current.has(item.key))

  for (const item of removed) delta[item.bucket] -= item.tokens * beforeScale

  for (const key of Object.keys(delta) as Array<keyof Segments>) {
    delta[key] = Math.round(delta[key])
  }

  return { changes, removed, delta }
}

function previewOf(
  now: Snapshot,
  before: Snapshot | undefined,
  diff: Diff | undefined,
): ContextUsagePreview {
  const scale = scaleOf(now)
  const items = now.items.map((item) => {
    const view = itemView(item, item.content(), scale)
    const change = diff?.changes.get(item.key!)
    return change ? { ...view, ...change } : view
  })

  if (!before || !diff) return { requests: now.requests, items }
  const beforeScale = scaleOf(before)
  return {
    requests: now.requests,
    items,
    removed: diff.removed.map((item) => itemView(item, item.content(), beforeScale)),
  }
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
  const branch = source.sessionManager.getBranch()
  const reported = source.getContextUsage()
  const window = Math.max(0, reported?.contextWindow ?? source.model?.contextWindow ?? 0)
  const now = snapshot(source, projection, branch, (known) =>
    resolveUsedTokens(reported, known, window),
  )
  const base = baseline(branch)
  const entries = base && source.sessionManager.getEntries?.()
  const before =
    base && entries
      ? snapshot(
          source,
          buildSessionProjection(entries as Parameters<typeof buildSessionProjection>[0], base.id),
          branch.slice(0, base.index + 1),
          () => base.total,
        )
      : undefined
  const diff = before && diffSnapshots(now, before)
  const used = now.used
  const compaction = source.settingsManager.getCompactionSettings(source.model)
  const compacted = lastCompaction(branch)
  const response = lastResponse(branch, firstTokenMs)
  const tokens = sessionTokens(source)
  return {
    used,
    window,
    reserveTokens: compaction.enabled ? Math.max(0, Math.round(compaction.reserveTokens)) : 0,
    autoCompact: compaction.enabled,
    ...(compacted ? { lastCompaction: compacted } : {}),
    ...(response ? { lastResponse: response } : {}),
    mcpToolCount: now.mcpCount,
    counts: now.counts,
    ...(tokens ? { tokens } : {}),
    segments: { ...calibrate(now.raw, used), idle: Math.max(0, window - used) },
    ...(base && before && diff
      ? { previous: { used: before.used, delta: diff.delta, reasons: base.reasons } }
      : {}),
    ...(preview ? { preview: previewOf(now, before, diff) } : {}),
  }
}
