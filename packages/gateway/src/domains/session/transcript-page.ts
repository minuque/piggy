import type {
  AssistantTranscriptItem,
  JsonValue,
  SessionTranscriptPage,
  ToolTranscriptItem,
  TranscriptItem,
  TranscriptProgress,
} from "@piggy/protocol"

export const LIGHT_TOOL_TEXT = 4_000
export const LIGHT_TOOL_INPUT_TEXT = 16_000
export const LIGHT_IMAGE_INLINE_MAX = 2_048
export const LIVE_TOOL_TEXT = 16_000

const FULL_INPUT_TOOLS = new Set(["edit", "write"])
const TRANSCRIPT_IMAGE_PATH = "/api/v1/platform/transcript/image"

export function transcriptImageUrl(sessionId: string, itemId: string, index: number): string {
  return `${TRANSCRIPT_IMAGE_PATH}?sessionId=${encodeURIComponent(sessionId)}&itemId=${encodeURIComponent(itemId)}&index=${index}`
}

function isInlineImage(data: string): boolean {
  return (
    data.length > LIGHT_IMAGE_INLINE_MAX &&
    !data.startsWith(`${TRANSCRIPT_IMAGE_PATH}?`) &&
    !data.startsWith("http://") &&
    !data.startsWith("https://")
  )
}

function rewriteMediaImages<T extends { type: "text" | "image" }>(
  content: readonly T[],
  sessionId: string,
  itemId: string,
): { content: T[]; changed: boolean } {
  let changed = false
  const next = content.map((part, index) => {
    if (part.type !== "image" || !("data" in part) || typeof part.data !== "string") return part

    if (!isInlineImage(part.data)) return part
    changed = true
    return { ...part, data: transcriptImageUrl(sessionId, itemId, index) }
  })
  return { content: changed ? next : (content as T[]), changed }
}

function truncateToolInput(
  toolName: string,
  input: JsonValue,
): { value: JsonValue; truncated: boolean } {
  if (FULL_INPUT_TOOLS.has(toolName.trim().toLowerCase())) return { value: input, truncated: false }

  if (typeof input === "string") {
    return input.length > LIGHT_TOOL_INPUT_TEXT
      ? { value: input.slice(0, LIGHT_TOOL_INPUT_TEXT), truncated: true }
      : { value: input, truncated: false }
  }

  if (typeof input !== "object" || input === null || Array.isArray(input))
    return { value: input, truncated: false }
  let truncated = false
  let next: Record<string, JsonValue> | undefined

  for (const [key, field] of Object.entries(input)) {
    if (typeof field !== "string" || field.length <= LIGHT_TOOL_INPUT_TEXT) continue
    next ??= { ...input }
    next[key] = field.slice(0, LIGHT_TOOL_INPUT_TEXT)
    truncated = true
  }

  return { value: next ?? input, truncated }
}

export function lightTranscriptImages(item: TranscriptItem, sessionId: string): TranscriptItem {
  if (item.role === "user") {
    const media = rewriteMediaImages(item.content, sessionId, item.id)
    return media.changed ? { ...item, content: media.content } : item
  }

  if (item.role === "tool") {
    const media = rewriteMediaImages(item.content, sessionId, item.id)
    return media.changed ? { ...item, content: media.content } : item
  }

  if (item.role === "system" && item.event.kind === "extension_message") {
    const media = rewriteMediaImages(item.event.content, sessionId, item.id)
    return media.changed ? { ...item, event: { ...item.event, content: media.content } } : item
  }

  return item
}

function lightAssistantItem(item: AssistantTranscriptItem): AssistantTranscriptItem {
  let changed = false
  const content = item.content.map((part) => {
    if (part.type !== "toolCall") return part
    const trimmed = truncateToolInput(part.toolName, part.input)

    if (!trimmed.truncated) return part
    changed = true
    return { ...part, input: trimmed.value }
  })
  return changed ? { ...item, content } : item
}

function lightToolItem(
  item: ToolTranscriptItem,
  options: { sessionId?: string | undefined; dropInput?: boolean; forceTruncated?: boolean },
): ToolTranscriptItem {
  let truncated = Boolean(item.truncated || options.forceTruncated)
  let changed = truncated !== Boolean(item.truncated)
  let input = item.input

  if (options.dropInput) {
    if (
      typeof input !== "object" ||
      input === null ||
      Array.isArray(input) ||
      Object.keys(input).length > 0
    ) {
      input = {}
      changed = true
    }
  } else {
    const trimmed = truncateToolInput(item.toolName, input)

    if (trimmed.truncated) {
      input = trimmed.value
      truncated = true
      changed = true
    }
  }

  const content = item.content.map((part, index) => {
    if (part.type === "text" && part.text.length > LIGHT_TOOL_TEXT) {
      truncated = true
      changed = true
      return { ...part, text: part.text.slice(0, LIGHT_TOOL_TEXT) }
    }

    if (part.type === "image" && options.sessionId && isInlineImage(part.data)) {
      changed = true
      return { ...part, data: transcriptImageUrl(options.sessionId, item.id, index) }
    }

    return part
  })

  if (!changed) return item
  return { ...item, input, content, ...(truncated ? { truncated: true } : {}) }
}

export function lightTranscript(
  items: readonly TranscriptItem[],
  options: {
    sessionId?: string | undefined
    describedToolCalls?: ReadonlyMap<string, boolean>
  } = {},
): TranscriptItem[] {
  const described = options.describedToolCalls ?? describedToolCalls(items)
  return items.map((item) => {
    if (item.role === "assistant") return lightAssistantItem(item)

    if (item.role === "tool") {
      return lightToolItem(item, {
        sessionId: options.sessionId,
        dropInput: described.has(item.toolCallId),
        forceTruncated: described.get(item.toolCallId) === true,
      })
    }

    return options.sessionId ? lightTranscriptImages(item, options.sessionId) : item
  })
}

export function describedToolCalls(
  items: readonly TranscriptItem[],
  from = 0,
  to = items.length,
): Map<string, boolean> {
  const calls = new Map<string, boolean>()
  const missing = new Set<string>()

  for (let index = to - 1; index >= 0 && (index >= from || missing.size > 0); index -= 1) {
    const item = items[index]!

    if (item.role === "tool" && index >= from && !calls.has(item.toolCallId))
      missing.add(item.toolCallId)
    if (item.role !== "assistant") continue

    for (const part of item.content) {
      if (part.type !== "toolCall") continue
      missing.delete(part.toolCallId)
      calls.set(
        part.toolCallId,
        calls.get(part.toolCallId) === true ||
          truncateToolInput(part.toolName, part.input).truncated,
      )
    }
  }

  return calls
}

export function lightLiveProgress(
  progress: TranscriptProgress,
  sessionId: string,
): TranscriptProgress {
  if (progress.type === "item_finished" && progress.item.role === "tool") {
    return {
      ...progress,
      item: lightToolItem(progress.item, { sessionId }) as Extract<
        ToolTranscriptItem,
        { status: "complete" | "error" }
      >,
    }
  }

  if (progress.type === "item_updated" && progress.item.role === "tool") {
    let changed = false
    const content = progress.item.content.map((part) => {
      if (part.type !== "text" || part.text.length <= LIVE_TOOL_TEXT) return part
      changed = true
      return { ...part, text: part.text.slice(-LIVE_TOOL_TEXT) }
    })
    return changed ? { ...progress, item: { ...progress.item, content } } : progress
  }

  return progress
}

type TranscriptPageMeta = Omit<
  Extract<SessionTranscriptPage, { items: unknown }>,
  "items" | "hasMore" | "start"
>

export type TranscriptCursor = {
  known?: string | undefined
  after?: string | undefined
  before?: string | undefined
}

export const OPENING_WINDOW = { turns: 10, items: 200 }
export const OLDER_WINDOW = { turns: 20, items: 400 }

export interface PageRange {
  part: "items" | "append" | "prepend"
  from: number
  to: number
}

export function pageRange(items: readonly TranscriptItem[], cursor: TranscriptCursor): PageRange {
  const before = cursor.before ? anchorIndex(items, cursor.before, 0) : undefined

  if (before !== undefined)
    return { part: "prepend", from: windowStart(items, before, OLDER_WINDOW), to: before }
  const after = cursor.after ? anchorIndex(items, cursor.after, 1) : undefined
  const to = items.length

  if (after !== undefined) return { part: "append", from: after, to }
  return { part: "items", from: windowStart(items, to, OPENING_WINDOW), to }
}

export function rangePage(
  items: readonly TranscriptItem[],
  { part, from, to }: PageRange,
  sessionId: string,
  meta: TranscriptPageMeta,
  loaded: readonly TranscriptItem[] = items.slice(from, to),
): SessionTranscriptPage {
  const light = lightTranscript(loaded, {
    sessionId,
    describedToolCalls: describedToolCalls(items, from, to),
  })

  if (part === "append") return { append: light, hasMore: false, ...meta }
  const start = { start: from, hasMore: from > 0 }
  return part === "prepend"
    ? { prepend: light, ...start, ...meta }
    : { items: light, ...start, ...meta }
}

export function transcriptPage(
  items: readonly TranscriptItem[],
  cursor: TranscriptCursor,
  sessionId: string,
  meta: TranscriptPageMeta,
): SessionTranscriptPage {
  return rangePage(items, pageRange(items, cursor), sessionId, meta)
}

function windowStart(
  items: readonly TranscriptItem[],
  end: number,
  limit: { turns: number; items: number },
): number {
  let turns = 0
  let start = end

  for (let i = end - 1; i > 0; i--) {
    if (items[i]?.role !== "user") continue

    if (turns > 0 && end - i > limit.items) return start
    turns += 1
    start = i

    if (turns >= limit.turns) return start
  }

  return turns > 0 && end > limit.items ? start : 0
}

function anchorIndex(
  items: readonly TranscriptItem[],
  anchor: string,
  shift: 0 | 1,
): number | undefined {
  const split = anchor.indexOf(":")
  const index = Number(anchor.slice(0, split))

  if (split < 1 || !Number.isInteger(index) || index < shift || index > items.length - 1 + shift)
    return undefined
  return items[index - shift]?.id === anchor.slice(split + 1) ? index : undefined
}
