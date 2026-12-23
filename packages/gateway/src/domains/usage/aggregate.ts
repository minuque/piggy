import { basename } from "node:path"
import {
  canonicalizeWorkspacePath,
  type UsageBucket,
  type UsageCostMode,
  type UsageCostSource,
  type UsageCurrency,
  type UsageFilterOption,
  type UsageGroupRow,
  type UsageHeatDay,
  type UsageModelPriceOverride,
  type UsageRange,
  type UsageSessionRow,
  type UsageSummaryResponse,
  type UsageTotals,
} from "@piggy/protocol"
import type { UsageDb } from "./db.js"
import { localDateKey } from "./scanner.js"
import type { ScannedFileRow, UsageEventRow } from "./types.js"

const ACTIVE_GAP_MS = 5 * 60 * 1000
const HEATMAP_DAYS = 84
const TOP_SESSIONS_LIMIT = 50
const VALID_RANGES = new Set<UsageRange>(["today", "7d", "30d", "90d", "all"])
const VALID_COST_MODES = new Set<UsageCostMode>(["dual", "actual", "calculate"])

function parseDateKey(dateKey: string): Date {
  const [y, m, d] = dateKey.split("-").map(Number)
  return new Date(y ?? 1970, (m ?? 1) - 1, d ?? 1)
}

function addDays(dateKey: string, delta: number): string {
  const date = parseDateKey(dateKey)
  date.setDate(date.getDate() + delta)
  return localDateKey(date.getTime())
}

function daysBetween(startKey: string, endKey: string): number {
  const start = parseDateKey(startKey)
  const end = parseDateKey(endKey)
  const utcStart = Date.UTC(start.getFullYear(), start.getMonth(), start.getDate())
  const utcEnd = Date.UTC(end.getFullYear(), end.getMonth(), end.getDate())
  return Math.round((utcEnd - utcStart) / 86_400_000)
}

function isoWeekKey(dateKey: string): string {
  const date = parseDateKey(dateKey)
  const utc = new Date(Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()))
  const day = utc.getUTCDay() || 7
  utc.setUTCDate(utc.getUTCDate() + 4 - day)
  const yearStart = new Date(Date.UTC(utc.getUTCFullYear(), 0, 1))
  const week = Math.ceil(((utc.getTime() - yearStart.getTime()) / 86_400_000 + 1) / 7)
  return `${utc.getUTCFullYear()}-W${String(week).padStart(2, "0")}`
}

export function parseUsageRange(raw: string | undefined): UsageRange {
  return raw && VALID_RANGES.has(raw as UsageRange) ? (raw as UsageRange) : "30d"
}

export function parseUsageCostMode(raw: string | undefined): UsageCostMode {
  return raw && VALID_COST_MODES.has(raw as UsageCostMode) ? (raw as UsageCostMode) : "dual"
}

function rangeStartDate(range: UsageRange, today: string): string | undefined {
  switch (range) {
    case "today":
      return today
    case "7d":
      return addDays(today, -6)
    case "30d":
      return addDays(today, -29)
    case "90d":
      return addDays(today, -89)
    case "all":
      return undefined
  }
}

function projectName(cwd: string): string {
  if (!cwd) return "Unknown"
  const normalized = cwd.replaceAll("\\", "/").replace(/\/+$/, "")
  const name = basename(normalized)
  return name || cwd
}

function canonicalProjectKey(cwd: string): string {
  const trimmed = cwd.trim()
  if (!trimmed) return ""
  return canonicalizeWorkspacePath(trimmed)
}

function preferDisplayPath(existing: string | undefined, candidate: string): string {
  const clean = candidate.trim().replace(/[\\/]+$/, "") || candidate.trim()
  if (!existing) return clean
  const score = (value: string) =>
    (value.includes("\\") || value.includes("/") ? 1 : 0) + (/[A-Z]/.test(value) ? 2 : 0)
  return score(clean) > score(existing) ? clean : existing
}

function eventTotalTokens(event: UsageEventRow): number {
  return event.inputTokens + event.outputTokens + event.cacheRead + event.cacheWrite
}

function eventBilled(event: UsageEventRow): number {
  return event.costSource === "actual" ? (event.billedMicroUsd ?? 0) : 0
}

function eventEquiv(event: UsageEventRow): number {
  return event.costSource === "subscription_equiv" ? (event.equivMicroUsd ?? 0) : 0
}

function eventTpsSample(event: UsageEventRow): number | undefined {
  if (event.outcome !== "answered") return undefined
  if (event.outputTokens < 100) return undefined
  if (event.durationMs === null || event.durationMs < 100) return undefined

  const decodeMs =
    event.ttftMs !== null && event.ttftMs > 0 && event.ttftMs < event.durationMs
      ? event.durationMs - event.ttftMs
      : event.durationMs

  if (decodeMs <= 0) return undefined
  const tps = event.outputTokens / (decodeMs / 1000)
  return Number.isFinite(tps) && tps > 0 && tps <= 10_000 ? tps : undefined
}

function medianOfSamples(samples: number[]): number | undefined {
  if (samples.length === 0) return undefined
  samples.sort((a, b) => a - b)
  const mid = Math.floor(samples.length / 2)
  const median = samples.length % 2 === 1 ? samples[mid]! : (samples[mid - 1]! + samples[mid]!) / 2
  return Math.round(median)
}

export function computeMedianTps(events: readonly UsageEventRow[]): number | undefined {
  const samples: number[] = []
  for (const event of events) {
    const sample = eventTpsSample(event)
    if (sample !== undefined) samples.push(sample)
  }
  return medianOfSamples(samples)
}

export function computeActiveSeconds(
  items: ReadonlyArray<{ rootSessionId: string; tsMs: number; isSubagent: boolean }>,
): number {
  const byRoot = new Map<string, number[]>()

  for (const item of items) {
    if (item.isSubagent) continue
    let list = byRoot.get(item.rootSessionId)

    if (!list) {
      list = []
      byRoot.set(item.rootSessionId, list)
    }

    list.push(item.tsMs)
  }

  let totalMs = 0

  for (const timestamps of byRoot.values()) {
    timestamps.sort((a, b) => a - b)
    for (let i = 1; i < timestamps.length; i += 1) {
      const delta = timestamps[i]! - timestamps[i - 1]!
      if (delta > 0 && delta < ACTIVE_GAP_MS) totalMs += delta
    }
  }

  return Math.round(totalMs / 1000)
}

function dominantCostSource(counts: Map<UsageCostSource, number>): UsageCostSource {
  let best: UsageCostSource = "unpriced"
  let bestScore = -1

  for (const [source, score] of counts) {
    if (score > bestScore) {
      best = source
      bestScore = score
    }
  }

  return best
}

function buildHeatmapFromMap(
  byDate: Map<string, { tokens: number; requests: number; billed: number; equiv: number }>,
  today: string,
): UsageHeatDay[] {
  const start = addDays(today, -(HEATMAP_DAYS - 1))
  let maxTokens = 0

  for (const cell of byDate.values()) {
    if (cell.tokens > maxTokens) maxTokens = cell.tokens
  }

  const days: UsageHeatDay[] = []

  for (let i = 0; i < HEATMAP_DAYS; i += 1) {
    const date = addDays(start, i)
    const cell = byDate.get(date)
    const tokens = cell?.tokens ?? 0
    const level: 0 | 1 | 2 | 3 | 4 =
      tokens === 0 || maxTokens === 0
        ? 0
        : (Math.min(4, Math.max(1, Math.ceil((tokens / maxTokens) * 4))) as 1 | 2 | 3 | 4)

    days.push({
      date,
      tokens,
      requests: cell?.requests ?? 0,
      billedMicroUsd: cell?.billed ?? 0,
      equivMicroUsd: cell?.equiv ?? 0,
      level,
    })
  }

  return days
}

function computeStreakFromDates(activeDates: ReadonlySet<string>, today: string): number {
  let cursor = activeDates.has(today) ? today : addDays(today, -1)

  if (!activeDates.has(cursor)) return 0
  let streak = 0

  while (activeDates.has(cursor)) {
    streak += 1
    cursor = addDays(cursor, -1)
  }

  return streak
}

function emptyBucket(key: string, label: string): UsageBucket {
  return {
    key,
    label,
    requests: 0,
    inputTokens: 0,
    outputTokens: 0,
    cacheReadTokens: 0,
    cacheWriteTokens: 0,
    reasoningTokens: 0,
    billedMicroUsd: 0,
    equivMicroUsd: 0,
  }
}

function pushEventToBucket(bucket: UsageBucket, event: UsageEventRow): void {
  bucket.requests += 1
  bucket.inputTokens += event.inputTokens
  bucket.outputTokens += event.outputTokens
  bucket.cacheReadTokens += event.cacheRead
  bucket.cacheWriteTokens += event.cacheWrite
  bucket.reasoningTokens += event.reasoningTokens
  bucket.billedMicroUsd += eventBilled(event)
  bucket.equivMicroUsd += eventEquiv(event)
}

function mergeBuckets(target: UsageBucket, src: UsageBucket): void {
  target.requests += src.requests
  target.inputTokens += src.inputTokens
  target.outputTokens += src.outputTokens
  target.cacheReadTokens += src.cacheReadTokens
  target.cacheWriteTokens += src.cacheWriteTokens
  target.reasoningTokens += src.reasoningTokens
  target.billedMicroUsd += src.billedMicroUsd
  target.equivMicroUsd += src.equivMicroUsd
}

class SeriesCollector {
  private readonly buckets = new Map<string, UsageBucket>()
  private firstDate: string | undefined
  private lastDate: string | undefined

  constructor(
    private readonly range: UsageRange,
    private readonly today: string,
  ) {
    if (range === "today") {
      for (let hour = 0; hour < 24; hour += 1) {
        const key = String(hour).padStart(2, "0")
        this.buckets.set(key, emptyBucket(key, `${key}h`))
      }
    } else if (range === "7d" || range === "30d" || range === "90d") {
      const start = rangeStartDate(range, today)!
      const count = daysBetween(start, today) + 1
      for (let i = 0; i < count; i += 1) {
        const date = addDays(start, i)
        this.buckets.set(date, emptyBucket(date, date.slice(5)))
      }
    }
  }

  add(event: UsageEventRow): void {
    if (this.range === "today") {
      const hour = String(new Date(event.tsMs).getHours()).padStart(2, "0")
      let bucket = this.buckets.get(hour)
      if (!bucket) {
        bucket = emptyBucket(hour, `${hour}h`)
        this.buckets.set(hour, bucket)
      }
      pushEventToBucket(bucket, event)
      return
    }

    const key = event.dateLocal
    if (!this.firstDate || key < this.firstDate) this.firstDate = key
    if (!this.lastDate || key > this.lastDate) this.lastDate = key

    let bucket = this.buckets.get(key)
    if (!bucket) {
      bucket = emptyBucket(key, key.slice(5))
      this.buckets.set(key, bucket)
    }
    pushEventToBucket(bucket, event)
  }

  finish(): { bucketUnit: "hour" | "day" | "week"; series: UsageBucket[] } {
    if (this.range === "today") {
      return { bucketUnit: "hour", series: [...this.buckets.values()] }
    }
    if (this.range === "7d" || this.range === "30d" || this.range === "90d") {
      return { bucketUnit: "day", series: [...this.buckets.values()] }
    }
    if (!this.firstDate) {
      return { bucketUnit: "day", series: [] }
    }
    const lastDate = this.lastDate && this.lastDate > this.today ? this.lastDate : this.today
    const span = daysBetween(this.firstDate, lastDate)

    if (span <= 90) {
      const out: UsageBucket[] = []
      for (let i = 0; i <= span; i += 1) {
        const date = addDays(this.firstDate, i)
        out.push(this.buckets.get(date) ?? emptyBucket(date, date.slice(5)))
      }
      return { bucketUnit: "day", series: out }
    }

    const weekly = new Map<string, UsageBucket>()
    for (let i = 0; i <= span; i += 1) {
      const date = addDays(this.firstDate, i)
      const week = isoWeekKey(date)
      let target = weekly.get(week)
      if (!target) {
        target = emptyBucket(week, week)
        weekly.set(week, target)
      }
      const daily = this.buckets.get(date)
      if (daily) mergeBuckets(target, daily)
    }
    return { bucketUnit: "week", series: [...weekly.values()] }
  }
}

interface GroupAccumulator {
  key: string
  label: string
  sublabel?: string
  provider?: string
  requests: number
  tpsSamples: number[]
  activeMs: number
  lastTsByRoot: Map<string, number>
  sessions: Set<string>
  costSources: Map<UsageCostSource, number>
  inputTokens: number
  outputTokens: number
  cacheReadTokens: number
  cacheWriteTokens: number
  reasoningTokens: number
  totalTokens: number
  cacheKnownPromptTokens: number
  cacheKnownReadTokens: number
  billedMicroUsd: number
  equivMicroUsd: number
}

function finalizeGroups(
  groups: Map<string, GroupAccumulator>,
  activeByGroup?: Map<string, number>,
): UsageGroupRow[] {
  const rows: UsageGroupRow[] = []

  for (const group of groups.values()) {
    const medianTps = medianOfSamples(group.tpsSamples)
    const costSource =
      group.costSources.size > 0 ? dominantCostSource(group.costSources) : undefined
    const activeSeconds = activeByGroup?.get(group.key) ?? Math.round(group.activeMs / 1000)

    rows.push({
      key: group.key,
      label: group.label,
      ...(group.sublabel !== undefined ? { sublabel: group.sublabel } : {}),
      ...(group.provider !== undefined ? { provider: group.provider } : {}),
      ...(costSource !== undefined ? { costSource } : {}),
      requests: group.requests,
      sessions: group.sessions.size,
      activeSeconds,
      inputTokens: group.inputTokens,
      outputTokens: group.outputTokens,
      cacheReadTokens: group.cacheReadTokens,
      cacheWriteTokens: group.cacheWriteTokens,
      reasoningTokens: group.reasoningTokens,
      totalTokens: group.totalTokens,
      cacheKnownPromptTokens: group.cacheKnownPromptTokens,
      cacheKnownReadTokens: group.cacheKnownReadTokens,
      billedMicroUsd: group.billedMicroUsd,
      equivMicroUsd: group.equivMicroUsd,
      ...(medianTps !== undefined ? { medianTps } : {}),
    })
  }

  rows.sort((a, b) => {
    const costDiff = b.billedMicroUsd + b.equivMicroUsd - (a.billedMicroUsd + a.equivMicroUsd)
    if (costDiff !== 0) return costDiff
    const tokenDiff = b.totalTokens - a.totalTokens
    if (tokenDiff !== 0) return tokenDiff
    return a.key.localeCompare(b.key)
  })
  return rows
}

function addEventToGroup(
  map: Map<string, GroupAccumulator>,
  key: string,
  meta: { label: string; sublabel?: string; provider?: string },
  event: UsageEventRow,
  tpsSample: number | undefined,
): void {
  let group = map.get(key)

  if (!group) {
    group = {
      key,
      label: meta.label,
      ...(meta.sublabel !== undefined ? { sublabel: meta.sublabel } : {}),
      ...(meta.provider !== undefined ? { provider: meta.provider } : {}),
      requests: 0,
      tpsSamples: [],
      activeMs: 0,
      lastTsByRoot: new Map(),
      sessions: new Set(),
      costSources: new Map(),
      inputTokens: 0,
      outputTokens: 0,
      cacheReadTokens: 0,
      cacheWriteTokens: 0,
      reasoningTokens: 0,
      totalTokens: 0,
      cacheKnownPromptTokens: 0,
      cacheKnownReadTokens: 0,
      billedMicroUsd: 0,
      equivMicroUsd: 0,
    }
    map.set(key, group)
  }

  group.requests += 1
  if (tpsSample !== undefined) group.tpsSamples.push(tpsSample)
  if (!event.isSubagent) {
    const prev = group.lastTsByRoot.get(event.rootSessionId)
    if (prev !== undefined) {
      const delta = event.tsMs - prev
      if (delta > 0 && delta < ACTIVE_GAP_MS) group.activeMs += delta
    }
    group.lastTsByRoot.set(event.rootSessionId, event.tsMs)
  }
  group.sessions.add(event.rootSessionId)
  group.costSources.set(event.costSource, (group.costSources.get(event.costSource) ?? 0) + 1)
  group.inputTokens += event.inputTokens
  group.outputTokens += event.outputTokens
  group.cacheReadTokens += event.cacheRead
  group.cacheWriteTokens += event.cacheWrite
  group.reasoningTokens += event.reasoningTokens
  group.totalTokens += eventTotalTokens(event)
  if (event.cacheKnown) {
    group.cacheKnownPromptTokens += event.inputTokens + event.cacheRead + event.cacheWrite
    group.cacheKnownReadTokens += event.cacheRead
  }
  group.billedMicroUsd += eventBilled(event)
  group.equivMicroUsd += eventEquiv(event)
}

interface SessionAccumulator {
  sessionId: string
  projectCwd: string
  requests: number
  subagentRequests: number
  inputTokens: number
  outputTokens: number
  cacheReadTokens: number
  cacheWriteTokens: number
  totalTokens: number
  billedMicroUsd: number
  equivMicroUsd: number
  lastActivityAt: number
  models: Map<
    string,
    { model: string; provider: string; tokens: number; cost: Map<UsageCostSource, number> }
  >
}

function finalizeTopSessions(
  sessions: Map<string, SessionAccumulator>,
  turnsByRoot: Map<string, number>,
  fileBySessionId: Map<string, ScannedFileRow>,
): UsageSessionRow[] {
  const rows: UsageSessionRow[] = []

  for (const session of sessions.values()) {
    const rootFile = fileBySessionId.get(session.sessionId)
    const rawTitle =
      rootFile?.sessionName || rootFile?.firstMessage || session.sessionId.slice(0, 8)
    const title = rawTitle.length > 64 ? `${rawTitle.slice(0, 64)}…` : rawTitle
    let primaryModel = "unknown"
    let primaryProvider = "unknown"
    let primaryCostSource: UsageCostSource = "unpriced"
    let bestTokens = -1

    for (const modelEntry of session.models.values()) {
      if (modelEntry.tokens > bestTokens) {
        bestTokens = modelEntry.tokens
        primaryModel = modelEntry.model
        primaryProvider = modelEntry.provider
        primaryCostSource = dominantCostSource(modelEntry.cost)
      }
    }

    rows.push({
      sessionId: session.sessionId,
      title,
      projectCwd: session.projectCwd,
      projectName: projectName(session.projectCwd),
      primaryModel,
      primaryProvider,
      costSource: primaryCostSource,
      turns: turnsByRoot.get(session.sessionId) ?? 0,
      requests: session.requests,
      subagentRequests: session.subagentRequests,
      inputTokens: session.inputTokens,
      outputTokens: session.outputTokens,
      cacheReadTokens: session.cacheReadTokens,
      cacheWriteTokens: session.cacheWriteTokens,
      totalTokens: session.totalTokens,
      billedMicroUsd: session.billedMicroUsd,
      equivMicroUsd: session.equivMicroUsd,
      lastActivityAt: session.lastActivityAt,
    })
  }

  rows.sort((a, b) => {
    const costDiff = b.billedMicroUsd + b.equivMicroUsd - (a.billedMicroUsd + a.equivMicroUsd)
    if (costDiff !== 0) return costDiff
    const tokenDiff = b.totalTokens - a.totalTokens
    if (tokenDiff !== 0) return tokenDiff
    return b.lastActivityAt - a.lastActivityAt
  })

  return rows.slice(0, TOP_SESSIONS_LIMIT)
}

interface StreamAggregateContext {
  files: readonly ScannedFileRow[]
  range: UsageRange
  costMode: UsageCostMode
  currency?: UsageCurrency | undefined
  cnyRate?: number | undefined
  priceOverrides?: Record<string, UsageModelPriceOverride> | undefined
  modelsDevUpdatedAt?: number | undefined
  project?: string | undefined
  provider?: string | undefined
  today: string
  baseStamp: string
  projectDisplayByKey: Map<string, string>
  projects: UsageFilterOption[]
  providers: UsageFilterOption[]
  heatmap: UsageHeatDay[]
  streakDays: number
  totalTurns: number
  turnsByRoot: Map<string, number>
  totalActiveSeconds: number
  projectActiveSeconds: Map<string, number>
  rangeEvents: Iterable<UsageEventRow>
}

function runStreamingAggregation(ctx: StreamAggregateContext): UsageSummaryResponse {
  const fileBySessionId = new Map<string, ScannedFileRow>()
  for (const file of ctx.files) {
    if (!fileBySessionId.has(file.sessionId) || !file.isSubagent) {
      fileBySessionId.set(file.sessionId, file)
    }
  }

  const activeDates = new Set<string>()
  const sessions = new Set<string>()
  const unpricedModels = new Set<string>()
  const overallTpsSamples: number[] = []
  let requests = 0
  let answered = 0
  let failed = 0
  let canceled = 0
  let inputTokens = 0
  let outputTokens = 0
  let cacheReadTokens = 0
  let cacheWriteTokens = 0
  let cacheWrite1hTokens = 0
  let reasoningTokens = 0
  let totalTokens = 0
  let cacheKnownPromptTokens = 0
  let cacheKnownReadTokens = 0
  let billedMicroUsd = 0
  let equivMicroUsd = 0
  let unpricedRequests = 0

  const byModelMap = new Map<string, GroupAccumulator>()
  const byProjectMap = new Map<string, GroupAccumulator>()
  const byProviderMap = new Map<string, GroupAccumulator>()
  const sessionMap = new Map<string, SessionAccumulator>()
  const seriesCollector = new SeriesCollector(ctx.range, ctx.today)

  for (const event of ctx.rangeEvents) {
    requests += 1
    activeDates.add(event.dateLocal)
    sessions.add(event.rootSessionId)

    if (event.outcome === "answered") answered += 1
    else if (event.outcome === "failed") failed += 1
    else canceled += 1

    const evTokens = eventTotalTokens(event)
    const evBilled = eventBilled(event)
    const evEquiv = eventEquiv(event)
    const tpsSample = eventTpsSample(event)
    if (tpsSample !== undefined) overallTpsSamples.push(tpsSample)

    inputTokens += event.inputTokens
    outputTokens += event.outputTokens
    cacheReadTokens += event.cacheRead
    cacheWriteTokens += event.cacheWrite
    cacheWrite1hTokens += event.cacheWrite1h
    reasoningTokens += event.reasoningTokens
    totalTokens += evTokens

    if (event.cacheKnown) {
      cacheKnownPromptTokens += event.inputTokens + event.cacheRead + event.cacheWrite
      cacheKnownReadTokens += event.cacheRead
    }

    billedMicroUsd += evBilled
    equivMicroUsd += evEquiv

    if (event.costSource === "unpriced") {
      unpricedRequests += 1
      unpricedModels.add(`${event.provider}/${event.model}`)
    }

    seriesCollector.add(event)

    addEventToGroup(
      byModelMap,
      `${event.provider}/${event.model}`,
      { label: event.model, sublabel: event.provider, provider: event.provider },
      event,
      tpsSample,
    )
    const projKey = canonicalProjectKey(event.projectCwd) || "unknown"
    const projDisplay =
      (projKey !== "unknown" ? ctx.projectDisplayByKey.get(projKey) : undefined) ?? event.projectCwd
    addEventToGroup(
      byProjectMap,
      projKey,
      {
        label: projectName(projDisplay),
        ...(projDisplay ? { sublabel: projDisplay } : {}),
      },
      event,
      tpsSample,
    )
    addEventToGroup(
      byProviderMap,
      event.provider,
      { label: event.provider, provider: event.provider },
      event,
      tpsSample,
    )

    let session = sessionMap.get(event.rootSessionId)
    if (!session) {
      const rootFile = fileBySessionId.get(event.rootSessionId)
      session = {
        sessionId: event.rootSessionId,
        projectCwd: rootFile?.projectCwd || event.projectCwd,
        requests: 0,
        subagentRequests: 0,
        inputTokens: 0,
        outputTokens: 0,
        cacheReadTokens: 0,
        cacheWriteTokens: 0,
        totalTokens: 0,
        billedMicroUsd: 0,
        equivMicroUsd: 0,
        lastActivityAt: event.tsMs,
        models: new Map(),
      }
      sessionMap.set(event.rootSessionId, session)
    }

    session.requests += 1
    if (event.isSubagent) session.subagentRequests += 1
    session.inputTokens += event.inputTokens
    session.outputTokens += event.outputTokens
    session.cacheReadTokens += event.cacheRead
    session.cacheWriteTokens += event.cacheWrite
    session.totalTokens += evTokens
    session.billedMicroUsd += evBilled
    session.equivMicroUsd += evEquiv
    if (event.tsMs > session.lastActivityAt) session.lastActivityAt = event.tsMs

    const modelKey = `${event.provider}/${event.model}`
    let modelEntry = session.models.get(modelKey)
    if (!modelEntry) {
      modelEntry = { model: event.model, provider: event.provider, tokens: 0, cost: new Map() }
      session.models.set(modelKey, modelEntry)
    }
    modelEntry.tokens += evTokens
    modelEntry.cost.set(event.costSource, (modelEntry.cost.get(event.costSource) ?? 0) + 1)
  }

  const medianTps = medianOfSamples(overallTpsSamples)
  const totals: UsageTotals = {
    requests,
    answered,
    failed,
    canceled,
    sessions: sessions.size,
    turns: ctx.totalTurns,
    activeSeconds: ctx.totalActiveSeconds,
    activeDays: activeDates.size,
    streakDays: ctx.streakDays,
    inputTokens,
    outputTokens,
    cacheReadTokens,
    cacheWriteTokens,
    cacheWrite1hTokens,
    reasoningTokens,
    totalTokens,
    cacheKnownPromptTokens,
    cacheKnownReadTokens,
    billedMicroUsd,
    equivMicroUsd,
    unpricedRequests,
    ...(medianTps !== undefined ? { medianTps } : {}),
  }

  const { bucketUnit, series } = seriesCollector.finish()
  const stamp = [
    ctx.baseStamp,
    ctx.today,
    ctx.range,
    ctx.costMode,
    ctx.project ?? "",
    ctx.provider ?? "",
  ].join("|")

  return {
    stamp,
    range: ctx.range,
    bucketUnit,
    costMode: ctx.costMode,
    currency: ctx.currency ?? "USD",
    cnyRate: ctx.cnyRate ?? 7.25,
    priceOverrides: ctx.priceOverrides ?? {},
    ...(ctx.modelsDevUpdatedAt !== undefined ? { modelsDevUpdatedAt: ctx.modelsDevUpdatedAt } : {}),
    totals,
    series,
    heatmap: ctx.heatmap,
    byModel: finalizeGroups(byModelMap),
    byProject: finalizeGroups(byProjectMap, ctx.projectActiveSeconds),
    byProvider: finalizeGroups(byProviderMap),
    topSessions: finalizeTopSessions(sessionMap, ctx.turnsByRoot, fileBySessionId),
    projects: ctx.projects,
    providers: ctx.providers,
    unpricedModels: [...unpricedModels].sort((a, b) => a.localeCompare(b)),
  }
}

export function aggregateUsageFromDb(input: {
  db: UsageDb
  files: readonly ScannedFileRow[]
  range: UsageRange
  costMode: UsageCostMode
  currency?: UsageCurrency | undefined
  cnyRate?: number | undefined
  priceOverrides?: Record<string, UsageModelPriceOverride> | undefined
  modelsDevUpdatedAt?: number | undefined
  project?: string | undefined
  provider?: string | undefined
  now?: Date | undefined
  baseStamp: string
}): UsageSummaryResponse {
  const now = input.now ?? new Date()
  const today = localDateKey(now.getTime())
  const startDate = rangeStartDate(input.range, today)
  const projectFilter = input.project?.trim() || undefined
  const projectFilterKey = projectFilter ? canonicalProjectKey(projectFilter) : undefined
  const providerFilter = input.provider?.trim() || undefined

  const distinct = input.db.listDistinctProjectsAndProviders()
  const projectDisplayByKey = new Map<string, string>()
  const rawCwdsByKey = new Map<string, string[]>()

  for (const rawCwd of distinct.projects) {
    const key = canonicalProjectKey(rawCwd)
    if (!key) continue
    projectDisplayByKey.set(key, preferDisplayPath(projectDisplayByKey.get(key), rawCwd))
    let list = rawCwdsByKey.get(key)
    if (!list) {
      list = []
      rawCwdsByKey.set(key, list)
    }
    list.push(rawCwd)
  }

  const projects: UsageFilterOption[] = [...projectDisplayByKey.entries()]
    .map(([, display]) => ({ value: display, label: projectName(display) }))
    .sort((a, b) => a.label.localeCompare(b.label) || a.value.localeCompare(b.value))
  const providers: UsageFilterOption[] = [...distinct.providers]
    .sort((a, b) => a.localeCompare(b))
    .map((provider) => ({ value: provider, label: provider }))

  const matchedProjectCwds = projectFilterKey
    ? (rawCwdsByKey.get(projectFilterKey) ?? [])
    : undefined
  const emptyProjectFilter = Boolean(projectFilterKey && matchedProjectCwds?.length === 0)
  const facetFilter = {
    provider: providerFilter,
    projectCwds: matchedProjectCwds,
  }

  const heatmapStart = addDays(today, -(HEATMAP_DAYS - 1))
  const heatmapMap = new Map<
    string,
    { tokens: number; requests: number; billed: number; equiv: number }
  >()
  if (!emptyProjectFilter) {
    for (const row of input.db.listHeatmapAggregates(heatmapStart, today, facetFilter)) {
      heatmapMap.set(row.dateLocal, {
        tokens: row.tokens,
        requests: row.requests,
        billed: row.billed,
        equiv: row.equiv,
      })
    }
  }
  const heatmap = buildHeatmapFromMap(heatmapMap, today)

  const streakDates = new Set<string>(
    emptyProjectFilter ? [] : input.db.listDistinctEventDates(facetFilter),
  )
  const streakDays = computeStreakFromDates(streakDates, today)

  const fileProjectKeyByPath = new Map<string, string>()
  for (const file of input.files) {
    fileProjectKeyByPath.set(file.path, canonicalProjectKey(file.projectCwd))
  }

  let totalTurns = 0
  const turnsByRoot = new Map<string, number>()
  let totalActiveMs = 0
  let prevTotalRoot = ""
  let prevTotalTs = 0
  const projectActiveMs = new Map<string, number>()
  const prevProjectTsByRoot = new Map<string, number>()

  for (const act of input.db.iterateActivityStats(startDate, startDate ? today : undefined)) {
    const projKey = fileProjectKeyByPath.get(act.filePath) || "unknown"
    if (projectFilterKey && projKey !== projectFilterKey) continue

    if (act.kind === "user") {
      totalTurns += 1
      turnsByRoot.set(act.rootSessionId, (turnsByRoot.get(act.rootSessionId) ?? 0) + 1)
    }

    if (!act.isSubagent) {
      if (act.rootSessionId === prevTotalRoot) {
        const delta = act.tsMs - prevTotalTs
        if (delta > 0 && delta < ACTIVE_GAP_MS) totalActiveMs += delta
      }
      prevTotalRoot = act.rootSessionId
      prevTotalTs = act.tsMs

      const projRootKey = `${projKey}\0${act.rootSessionId}`
      const prevProjTs = prevProjectTsByRoot.get(projRootKey)
      if (prevProjTs !== undefined) {
        const delta = act.tsMs - prevProjTs
        if (delta > 0 && delta < ACTIVE_GAP_MS) {
          projectActiveMs.set(projKey, (projectActiveMs.get(projKey) ?? 0) + delta)
        }
      }
      prevProjectTsByRoot.set(projRootKey, act.tsMs)
    }
  }

  const projectActiveSeconds = new Map<string, number>()
  for (const [key, ms] of projectActiveMs) {
    projectActiveSeconds.set(key, Math.round(ms / 1000))
  }

  const rangeEvents: Iterable<UsageEventRow> = emptyProjectFilter
    ? []
    : input.db.iterateEvents({
        startDate,
        endDate: startDate ? today : undefined,
        ...facetFilter,
      })

  return runStreamingAggregation({
    files: input.files,
    range: input.range,
    costMode: input.costMode,
    currency: input.currency,
    cnyRate: input.cnyRate,
    priceOverrides: input.priceOverrides,
    modelsDevUpdatedAt: input.modelsDevUpdatedAt,
    project: projectFilter,
    provider: providerFilter,
    today,
    baseStamp: input.baseStamp,
    projectDisplayByKey,
    projects,
    providers,
    heatmap,
    streakDays,
    totalTurns,
    turnsByRoot,
    totalActiveSeconds: Math.round(totalActiveMs / 1000),
    projectActiveSeconds,
    rangeEvents,
  })
}
