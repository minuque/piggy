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
import { localDateKey } from "./scanner.js"
import type { ScannedFileRow, SessionActivityRow, UsageEventRow } from "./types.js"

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

export function computeMedianTps(events: readonly UsageEventRow[]): number | undefined {
  const samples: number[] = []

  for (const event of events) {
    if (event.outcome !== "answered") continue
    if (event.outputTokens < 100) continue
    if (event.durationMs === null || event.durationMs < 100) continue

    const decodeMs =
      event.ttftMs !== null && event.ttftMs > 0 && event.ttftMs < event.durationMs
        ? event.durationMs - event.ttftMs
        : event.durationMs

    if (decodeMs <= 0) continue
    const tps = event.outputTokens / (decodeMs / 1000)

    if (Number.isFinite(tps) && tps > 0 && tps <= 10_000) samples.push(tps)
  }

  if (samples.length === 0) return undefined
  samples.sort((a, b) => a - b)
  const mid = Math.floor(samples.length / 2)
  const median = samples.length % 2 === 1 ? samples[mid]! : (samples[mid - 1]! + samples[mid]!) / 2
  return Math.round(median)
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

function buildHeatmap(events: readonly UsageEventRow[], today: string): UsageHeatDay[] {
  const start = addDays(today, -(HEATMAP_DAYS - 1))
  const byDate = new Map<
    string,
    { tokens: number; requests: number; billed: number; equiv: number }
  >()

  for (const event of events) {
    if (event.dateLocal < start || event.dateLocal > today) continue
    let cell = byDate.get(event.dateLocal)

    if (!cell) {
      cell = { tokens: 0, requests: 0, billed: 0, equiv: 0 }
      byDate.set(event.dateLocal, cell)
    }

    cell.tokens += eventTotalTokens(event)
    cell.requests += 1
    cell.billed += eventBilled(event)
    cell.equiv += eventEquiv(event)
  }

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

function computeStreakDays(events: readonly UsageEventRow[], today: string): number {
  const activeDates = new Set<string>()

  for (const event of events) {
    activeDates.add(event.dateLocal)
  }

  let cursor = activeDates.has(today) ? today : addDays(today, -1)

  if (!activeDates.has(cursor)) return 0
  let streak = 0

  while (activeDates.has(cursor)) {
    streak += 1
    cursor = addDays(cursor, -1)
  }

  return streak
}

function buildSeries(
  events: readonly UsageEventRow[],
  range: UsageRange,
  today: string,
): { bucketUnit: "hour" | "day" | "week"; series: UsageBucket[] } {
  const map = new Map<string, UsageBucket>()
  const ensure = (key: string, label: string): UsageBucket => {
    let bucket = map.get(key)

    if (!bucket) {
      bucket = {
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
      map.set(key, bucket)
    }

    return bucket
  }

  const push = (bucket: UsageBucket, event: UsageEventRow) => {
    bucket.requests += 1
    bucket.inputTokens += event.inputTokens
    bucket.outputTokens += event.outputTokens
    bucket.cacheReadTokens += event.cacheRead
    bucket.cacheWriteTokens += event.cacheWrite
    bucket.reasoningTokens += event.reasoningTokens
    bucket.billedMicroUsd += eventBilled(event)
    bucket.equivMicroUsd += eventEquiv(event)
  }

  if (range === "today") {
    for (let hour = 0; hour < 24; hour += 1) {
      const key = String(hour).padStart(2, "0")
      ensure(key, `${key}h`)
    }

    for (const event of events) {
      const hour = String(new Date(event.tsMs).getHours()).padStart(2, "0")
      push(ensure(hour, `${hour}h`), event)
    }

    return { bucketUnit: "hour", series: [...map.values()] }
  }

  if (range === "7d" || range === "30d" || range === "90d") {
    const start = rangeStartDate(range, today)!
    const count = daysBetween(start, today) + 1

    for (let i = 0; i < count; i += 1) {
      const date = addDays(start, i)
      ensure(date, date.slice(5))
    }

    for (const event of events) {
      push(ensure(event.dateLocal, event.dateLocal.slice(5)), event)
    }

    return { bucketUnit: "day", series: [...map.values()] }
  }

  if (events.length === 0) {
    return { bucketUnit: "day", series: [] }
  }

  const firstDate = events.reduce(
    (min, event) => (event.dateLocal < min ? event.dateLocal : min),
    events[0]!.dateLocal,
  )
  const lastDate = events.reduce(
    (max, event) => (event.dateLocal > max ? event.dateLocal : max),
    today,
  )
  const span = daysBetween(firstDate, lastDate)

  if (span <= 90) {
    for (let i = 0; i <= span; i += 1) {
      const date = addDays(firstDate, i)
      ensure(date, date.slice(5))
    }

    for (const event of events) {
      push(ensure(event.dateLocal, event.dateLocal.slice(5)), event)
    }

    return { bucketUnit: "day", series: [...map.values()] }
  }

  for (let i = 0; i <= span; i += 1) {
    const week = isoWeekKey(addDays(firstDate, i))
    ensure(week, week)
  }

  for (const event of events) {
    const week = isoWeekKey(event.dateLocal)
    push(ensure(week, week), event)
  }

  return { bucketUnit: "week", series: [...map.values()] }
}

interface GroupAccumulator {
  key: string
  label: string
  sublabel?: string
  provider?: string
  events: UsageEventRow[]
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
    const medianTps = computeMedianTps(group.events)
    const costSource =
      group.costSources.size > 0 ? dominantCostSource(group.costSources) : undefined
    const activeSeconds = activeByGroup?.get(group.key) ?? computeActiveSeconds(group.events)

    rows.push({
      key: group.key,
      label: group.label,
      ...(group.sublabel !== undefined ? { sublabel: group.sublabel } : {}),
      ...(group.provider !== undefined ? { provider: group.provider } : {}),
      ...(costSource !== undefined ? { costSource } : {}),
      requests: group.events.length,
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
): void {
  let group = map.get(key)

  if (!group) {
    group = {
      key,
      label: meta.label,
      ...(meta.sublabel !== undefined ? { sublabel: meta.sublabel } : {}),
      ...(meta.provider !== undefined ? { provider: meta.provider } : {}),
      events: [],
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

  group.events.push(event)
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

function buildTopSessions(
  events: readonly UsageEventRow[],
  activities: readonly SessionActivityRow[],
  files: readonly ScannedFileRow[],
): UsageSessionRow[] {
  const fileBySessionId = new Map<string, ScannedFileRow>()

  for (const file of files) {
    if (!fileBySessionId.has(file.sessionId) || !file.isSubagent) {
      fileBySessionId.set(file.sessionId, file)
    }
  }

  const turnsByRoot = new Map<string, number>()

  for (const activity of activities) {
    if (activity.kind === "user") {
      turnsByRoot.set(activity.rootSessionId, (turnsByRoot.get(activity.rootSessionId) ?? 0) + 1)
    }
  }

  const sessions = new Map<
    string,
    {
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
  >()

  for (const event of events) {
    let session = sessions.get(event.rootSessionId)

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
      sessions.set(event.rootSessionId, session)
    }

    const tokens = eventTotalTokens(event)
    session.requests += 1
    if (event.isSubagent) session.subagentRequests += 1
    session.inputTokens += event.inputTokens
    session.outputTokens += event.outputTokens
    session.cacheReadTokens += event.cacheRead
    session.cacheWriteTokens += event.cacheWrite
    session.totalTokens += tokens
    session.billedMicroUsd += eventBilled(event)
    session.equivMicroUsd += eventEquiv(event)
    if (event.tsMs > session.lastActivityAt) session.lastActivityAt = event.tsMs

    const modelKey = `${event.provider}/${event.model}`
    let modelEntry = session.models.get(modelKey)

    if (!modelEntry) {
      modelEntry = { model: event.model, provider: event.provider, tokens: 0, cost: new Map() }
      session.models.set(modelKey, modelEntry)
    }

    modelEntry.tokens += tokens
    modelEntry.cost.set(event.costSource, (modelEntry.cost.get(event.costSource) ?? 0) + 1)
  }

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

export function aggregateUsage(input: {
  events: readonly UsageEventRow[]
  activities: readonly SessionActivityRow[]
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

  const projectDisplayByKey = new Map<string, string>()
  const providerSet = new Set<string>()

  for (const event of input.events) {
    if (event.projectCwd) {
      const key = canonicalProjectKey(event.projectCwd)
      if (key) {
        projectDisplayByKey.set(
          key,
          preferDisplayPath(projectDisplayByKey.get(key), event.projectCwd),
        )
      }
    }
    if (event.provider) providerSet.add(event.provider)
  }

  const projects: UsageFilterOption[] = [...projectDisplayByKey.entries()]
    .map(([, display]) => ({ value: display, label: projectName(display) }))
    .sort((a, b) => a.label.localeCompare(b.label) || a.value.localeCompare(b.value))
  const providers: UsageFilterOption[] = [...providerSet]
    .sort((a, b) => a.localeCompare(b))
    .map((provider) => ({ value: provider, label: provider }))

  const matchesFacet = (event: UsageEventRow) =>
    (!projectFilterKey || canonicalProjectKey(event.projectCwd) === projectFilterKey) &&
    (!providerFilter || event.provider === providerFilter)

  const facetEvents = input.events.filter(matchesFacet)
  const rangeEvents = startDate
    ? facetEvents.filter((event) => event.dateLocal >= startDate && event.dateLocal <= today)
    : facetEvents

  const fileProjectKeyByPath = new Map<string, string>()

  for (const file of input.files) {
    fileProjectKeyByPath.set(file.path, canonicalProjectKey(file.projectCwd))
  }

  const rangeActivities = input.activities.filter((activity) => {
    if (startDate && (activity.dateLocal < startDate || activity.dateLocal > today)) return false
    if (projectFilterKey) {
      const key = fileProjectKeyByPath.get(activity.filePath) ?? ""
      if (key !== projectFilterKey) return false
    }
    return true
  })

  const activeDates = new Set<string>()
  const sessions = new Set<string>()
  const unpricedModels = new Set<string>()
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

  for (const event of rangeEvents) {
    activeDates.add(event.dateLocal)
    sessions.add(event.rootSessionId)

    if (event.outcome === "answered") answered += 1
    else if (event.outcome === "failed") failed += 1
    else canceled += 1

    inputTokens += event.inputTokens
    outputTokens += event.outputTokens
    cacheReadTokens += event.cacheRead
    cacheWriteTokens += event.cacheWrite
    cacheWrite1hTokens += event.cacheWrite1h
    reasoningTokens += event.reasoningTokens
    totalTokens += eventTotalTokens(event)

    if (event.cacheKnown) {
      cacheKnownPromptTokens += event.inputTokens + event.cacheRead + event.cacheWrite
      cacheKnownReadTokens += event.cacheRead
    }

    billedMicroUsd += eventBilled(event)
    equivMicroUsd += eventEquiv(event)

    if (event.costSource === "unpriced") {
      unpricedRequests += 1
      unpricedModels.add(`${event.provider}/${event.model}`)
    }

    addEventToGroup(
      byModelMap,
      `${event.provider}/${event.model}`,
      { label: event.model, sublabel: event.provider, provider: event.provider },
      event,
    )
    const projKey = canonicalProjectKey(event.projectCwd) || "unknown"
    const projDisplay =
      (projKey !== "unknown" ? projectDisplayByKey.get(projKey) : undefined) ?? event.projectCwd
    addEventToGroup(
      byProjectMap,
      projKey,
      {
        label: projectName(projDisplay),
        ...(projDisplay ? { sublabel: projDisplay } : {}),
      },
      event,
    )
    addEventToGroup(
      byProviderMap,
      event.provider,
      { label: event.provider, provider: event.provider },
      event,
    )
  }

  const projectActivities = new Map<string, SessionActivityRow[]>()

  for (const activity of rangeActivities) {
    const projKey = fileProjectKeyByPath.get(activity.filePath) || "unknown"
    let list = projectActivities.get(projKey)

    if (!list) {
      list = []
      projectActivities.set(projKey, list)
    }

    list.push(activity)
  }

  const projectActiveSeconds = new Map<string, number>()

  for (const [projKey, list] of projectActivities) {
    projectActiveSeconds.set(projKey, computeActiveSeconds(list))
  }

  const turns = rangeActivities.reduce((sum, item) => sum + (item.kind === "user" ? 1 : 0), 0)
  const medianTps = computeMedianTps(rangeEvents)
  const totals: UsageTotals = {
    requests: rangeEvents.length,
    answered,
    failed,
    canceled,
    sessions: sessions.size,
    turns,
    activeSeconds: computeActiveSeconds(rangeActivities),
    activeDays: activeDates.size,
    streakDays: computeStreakDays(facetEvents, today),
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

  const { bucketUnit, series } = buildSeries(rangeEvents, input.range, today)
  const stamp = [
    input.baseStamp,
    today,
    input.range,
    input.costMode,
    projectFilter ?? "",
    providerFilter ?? "",
  ].join("|")

  return {
    stamp,
    range: input.range,
    bucketUnit,
    costMode: input.costMode,
    currency: input.currency ?? "USD",
    cnyRate: input.cnyRate ?? 7.25,
    priceOverrides: input.priceOverrides ?? {},
    ...(input.modelsDevUpdatedAt !== undefined
      ? { modelsDevUpdatedAt: input.modelsDevUpdatedAt }
      : {}),
    totals,
    series,
    heatmap: buildHeatmap(facetEvents, today),
    byModel: finalizeGroups(byModelMap),
    byProject: finalizeGroups(byProjectMap, projectActiveSeconds),
    byProvider: finalizeGroups(byProviderMap),
    topSessions: buildTopSessions(rangeEvents, rangeActivities, input.files),
    projects,
    providers,
    unpricedModels: [...unpricedModels].sort((a, b) => a.localeCompare(b)),
  }
}
