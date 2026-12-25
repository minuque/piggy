import { SUBAGENT_ENTRY, type UsageOutcome } from "@piggy/protocol"
import { localDateKey } from "./date-keys.js"
import { computeEventCost } from "./pricing.js"
import type { PricingCatalog, ScannedFileRow, SessionActivityRow, UsageEventRow } from "./types.js"

const FIRST_MESSAGE_MAX_CHARS = 256
const UNKNOWN_PROVIDER = "unknown"
const UNKNOWN_MODEL = "tools/summaries"
const NEEDLE_USAGE = Buffer.from('"usage"')
const NEEDLE_TOOL_RESULT = Buffer.from('"toolResult"')

function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value)
}

function nonNegativeInt(value: unknown): number {
  return typeof value === "number" && Number.isFinite(value) ? Math.max(0, Math.round(value)) : 0
}

function positiveFinite(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) && value > 0 ? value : null
}

function nonNegativeFinite(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) && value >= 0 ? value : null
}

function resolveTimestampMs(
  entry: Record<string, unknown>,
  message?: Record<string, unknown>,
): number | undefined {
  if (typeof message?.timestamp === "number" && Number.isFinite(message.timestamp)) {
    return Math.round(message.timestamp)
  }

  if (typeof entry.timestamp === "number" && Number.isFinite(entry.timestamp)) {
    return Math.round(entry.timestamp)
  }

  if (typeof entry.timestamp === "string") {
    const parsed = Date.parse(entry.timestamp)

    if (!Number.isNaN(parsed)) return Math.round(parsed)
  }

  return undefined
}

function resolveOutcome(
  message?: Record<string, unknown>,
  entry?: Record<string, unknown>,
): UsageOutcome {
  const stopReason =
    typeof message?.stopReason === "string"
      ? message.stopReason
      : typeof entry?.stopReason === "string"
        ? entry.stopReason
        : undefined

  if (stopReason === "aborted") return "canceled"
  if (stopReason === "error") return "failed"
  return "answered"
}

function extractUserText(content: unknown): string | undefined {
  let raw = ""

  if (typeof content === "string") {
    raw = content
  } else if (Array.isArray(content)) {
    raw = content
      .filter(
        (block): block is { type: "text"; text: string } =>
          isRecord(block) && block.type === "text" && typeof block.text === "string",
      )
      .map((block) => block.text)
      .join(" ")
  }

  const trimmed = raw.replace(/\s+/g, " ").trim()

  if (!trimmed) return undefined
  return trimmed.length > FIRST_MESSAGE_MAX_CHARS
    ? trimmed.slice(0, FIRST_MESSAGE_MAX_CHARS)
    : trimmed
}

function hasUsageFields(usage: unknown): usage is Record<string, unknown> {
  if (!isRecord(usage)) return false
  return (
    typeof usage.input === "number" ||
    typeof usage.output === "number" ||
    typeof usage.cacheRead === "number" ||
    typeof usage.cacheWrite === "number" ||
    typeof usage.totalTokens === "number" ||
    isRecord(usage.cost)
  )
}

function extractDurationMs(
  entry: Record<string, unknown>,
  message?: Record<string, unknown>,
): number | null {
  const direct =
    positiveFinite(message?.durationMs) ??
    positiveFinite(message?.duration_ms) ??
    positiveFinite(entry.durationMs) ??
    positiveFinite(entry.duration_ms)

  if (direct !== null) return Math.round(direct)

  const start = nonNegativeFinite(message?.timestamp) ?? nonNegativeFinite(entry.timestamp)
  const end = nonNegativeFinite(message?.completedAt) ?? nonNegativeFinite(entry.completedAt)

  if (start !== null && end !== null && end > start) return Math.round(end - start)
  return null
}

function extractTtftMs(
  entry: Record<string, unknown>,
  message?: Record<string, unknown>,
): number | null {
  const value =
    nonNegativeFinite(message?.ttftMs) ??
    nonNegativeFinite(message?.ttft_ms) ??
    nonNegativeFinite(entry.ttftMs) ??
    nonNegativeFinite(entry.ttft_ms)
  return value !== null ? Math.round(value) : null
}

function extractUsageEvent(
  state: ScannedFileRow,
  entry: Record<string, unknown>,
  lineOffset: number,
  entryKind: string,
  usage: Record<string, unknown>,
  catalog: PricingCatalog,
  message?: Record<string, unknown>,
  fallbackModel?: { provider: string | null; model: string | null },
): UsageEventRow | undefined {
  const tsMs = resolveTimestampMs(entry, message)

  if (tsMs === undefined) return undefined

  const entryId = typeof entry.id === "string" && entry.id.length > 0 ? entry.id : undefined
  const providerRaw =
    (typeof message?.provider === "string" && message.provider) ||
    (typeof entry.provider === "string" && entry.provider) ||
    fallbackModel?.provider ||
    ""
  const modelRaw =
    (typeof message?.model === "string" && message.model) ||
    (typeof entry.model === "string" && entry.model) ||
    fallbackModel?.model ||
    ""
  const provider = providerRaw || UNKNOWN_PROVIDER
  const model = modelRaw || UNKNOWN_MODEL

  const inputTokens = nonNegativeInt(usage.input)
  const outputTokens = nonNegativeInt(usage.output)
  const cacheRead = nonNegativeInt(usage.cacheRead)
  const cacheWrite = nonNegativeInt(usage.cacheWrite)
  const cacheWrite1h = nonNegativeInt(
    usage.cacheWrite1h ?? usage.cache_write_1h ?? usage.cacheCreation1h ?? usage.cache_creation_1h,
  )
  const reasoningTokens = nonNegativeInt(usage.reasoning)
  const cacheKnown = typeof usage.cacheRead === "number" || typeof usage.cacheWrite === "number"
  const rawCostUsd = isRecord(usage.cost) ? positiveFinite(usage.cost.total) : null
  const cost = computeEventCost(
    { provider, model, inputTokens, outputTokens, cacheRead, cacheWrite, cacheWrite1h, rawCostUsd },
    catalog,
  )
  const dedupKey = entryId ? `entry:${entryId}` : `${state.sessionId}:${lineOffset}:${entryKind}`

  return {
    dedupKey,
    filePath: state.path,
    sessionId: state.sessionId,
    rootSessionId: state.sessionId,
    isSubagent: state.isSubagent,
    entryKind,
    tsMs,
    dateLocal: localDateKey(tsMs),
    projectCwd: state.projectCwd,
    provider,
    model,
    outcome: resolveOutcome(message, entry),
    inputTokens,
    outputTokens,
    cacheRead,
    cacheWrite,
    cacheWrite1h,
    reasoningTokens,
    cacheKnown,
    durationMs: extractDurationMs(entry, message),
    ttftMs: extractTtftMs(entry, message),
    rawCostUsd,
    billedMicroUsd: cost.billedMicroUsd,
    equivMicroUsd: cost.equivMicroUsd,
    costSource: cost.costSource,
  }
}

function makeActivity(
  state: ScannedFileRow,
  entry: Record<string, unknown>,
  lineOffset: number,
  kind: string,
  tsMs: number,
): SessionActivityRow {
  const entryId = typeof entry.id === "string" && entry.id.length > 0 ? entry.id : undefined
  const dedupKey = entryId ? `act:${entryId}` : `act:${state.sessionId}:${lineOffset}:${kind}`
  return {
    dedupKey,
    filePath: state.path,
    sessionId: state.sessionId,
    rootSessionId: state.sessionId,
    isSubagent: state.isSubagent,
    dateLocal: localDateKey(tsMs),
    tsMs,
    kind,
  }
}

function processLine(
  state: ScannedFileRow,
  line: string,
  lineOffset: number,
  catalog: PricingCatalog,
  events: UsageEventRow[],
  activities: SessionActivityRow[],
): void {
  if (!line.trim()) return

  let parsed: unknown

  try {
    parsed = JSON.parse(line)
  } catch {
    return
  }

  if (!isRecord(parsed)) return

  const type = typeof parsed.type === "string" ? parsed.type : ""

  if (type === "session") {
    if (typeof parsed.id === "string" && parsed.id) state.sessionId = parsed.id
    if (typeof parsed.cwd === "string") state.projectCwd = parsed.cwd
    if (typeof parsed.parentSession === "string" && parsed.parentSession) {
      state.parentSessionPath = parsed.parentSession
      state.isSubagent = true
    }
    return
  }

  if (type === "session_info") {
    if (typeof parsed.name === "string") {
      const trimmed = parsed.name.trim()
      state.sessionName = trimmed || null
    }
    return
  }

  if (type === "model_change") {
    if (typeof parsed.provider === "string" && parsed.provider) state.lastProvider = parsed.provider
    if (typeof parsed.modelId === "string" && parsed.modelId) state.lastModel = parsed.modelId
    return
  }

  if (type === "custom" && parsed.customType === SUBAGENT_ENTRY) {
    state.isSubagent = true
    return
  }

  if (type === "message" && isRecord(parsed.message)) {
    const message = parsed.message
    const role = typeof message.role === "string" ? message.role : ""
    const tsMs = resolveTimestampMs(parsed, message)

    if (role === "user") {
      if (!state.firstMessage) {
        const text = extractUserText(message.content)
        if (text) state.firstMessage = text
      }
      if (tsMs !== undefined) activities.push(makeActivity(state, parsed, lineOffset, "user", tsMs))
      return
    }

    if (role === "assistant") {
      if (tsMs !== undefined)
        activities.push(makeActivity(state, parsed, lineOffset, "assistant", tsMs))
      if (hasUsageFields(message.usage)) {
        const event = extractUsageEvent(
          state,
          parsed,
          lineOffset,
          "assistant",
          message.usage,
          catalog,
          message,
          { provider: state.lastProvider, model: state.lastModel },
        )
        if (event) events.push(event)
      }
      return
    }

    if (role === "toolResult") {
      if (tsMs !== undefined)
        activities.push(makeActivity(state, parsed, lineOffset, "toolResult", tsMs))
      if (hasUsageFields(message.usage)) {
        const event = extractUsageEvent(
          state,
          parsed,
          lineOffset,
          "toolResult",
          message.usage,
          catalog,
          message,
        )
        if (event) events.push(event)
      }
      return
    }

    return
  }

  if (type === "compaction" || type === "branch_summary") {
    const tsMs = resolveTimestampMs(parsed)
    if (tsMs !== undefined) activities.push(makeActivity(state, parsed, lineOffset, type, tsMs))
    if (hasUsageFields(parsed.usage)) {
      const event = extractUsageEvent(state, parsed, lineOffset, type, parsed.usage, catalog)
      if (event) events.push(event)
    }
    return
  }

  if (type === "usage") {
    const usage = hasUsageFields(parsed.usage)
      ? parsed.usage
      : hasUsageFields(parsed)
        ? parsed
        : undefined
    if (!usage) return
    const tsMs = resolveTimestampMs(parsed)
    if (tsMs !== undefined) activities.push(makeActivity(state, parsed, lineOffset, "usage", tsMs))
    const event = extractUsageEvent(state, parsed, lineOffset, "usage", usage, catalog)
    if (event) events.push(event)
  }
}

function extractFastTimestampFromEdges(head: string, tail: string): number | undefined {
  for (const snippet of [tail, head]) {
    const numMatch = /"timestamp"\s*:\s*(\d{10,16})/.exec(snippet)
    if (numMatch?.[1]) {
      const parsed = Number(numMatch[1])
      if (Number.isFinite(parsed) && parsed > 0) return Math.round(parsed)
    }
  }
  const isoMatch = /"timestamp"\s*:\s*"([^"]{10,40})"/.exec(head)
  if (isoMatch?.[1]) {
    const parsed = Date.parse(isoMatch[1])
    if (!Number.isNaN(parsed)) return Math.round(parsed)
  }
  return undefined
}

function extractFastIdFromHead(head: string): string | undefined {
  const match = /"id"\s*:\s*"([^"]{1,128})"/.exec(head)
  return match?.[1]
}

function readToolResultEdges(
  state: ScannedFileRow,
  headBuf: Buffer,
  tailBuf: Buffer,
  lineOffset: number,
  activities: SessionActivityRow[],
): void {
  const head = headBuf.toString("utf8")
  const tsMs = extractFastTimestampFromEdges(head, tailBuf.toString("utf8"))
  if (tsMs === undefined) return
  const id = extractFastIdFromHead(head)
  activities.push(makeActivity(state, { id }, lineOffset, "toolResult", tsMs))
}

export function readSessionLine(
  state: ScannedFileRow,
  lineBuf: Buffer,
  lineOffset: number,
  catalog: PricingCatalog,
  events: UsageEventRow[],
  activities: SessionActivityRow[],
): void {
  if (lineBuf.length === 0) return
  if (
    lineBuf.length > 4096 &&
    lineBuf.includes(NEEDLE_TOOL_RESULT) &&
    !lineBuf.includes(NEEDLE_USAGE)
  ) {
    readToolResultEdges(
      state,
      lineBuf.subarray(0, 512),
      lineBuf.subarray(-512),
      lineOffset,
      activities,
    )
    return
  }
  processLine(state, lineBuf.toString("utf8"), lineOffset, catalog, events, activities)
}

export function readOversizedLine(
  state: ScannedFileRow,
  head: Buffer,
  tail: Buffer,
  lineOffset: number,
  activities: SessionActivityRow[],
): void {
  if (head.includes(NEEDLE_TOOL_RESULT))
    readToolResultEdges(state, head, tail, lineOffset, activities)
}
