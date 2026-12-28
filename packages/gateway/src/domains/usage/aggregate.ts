import type {
  UsageBucket,
  UsageCostMode,
  UsageCurrency,
  UsageFilterOption,
  UsageHeatDay,
  UsageModelPriceOverride,
  UsageRange,
  UsageSummaryResponse,
  UsageTotals,
} from "@piggy/protocol"
import {
  addDays,
  dateKeyOf,
  dateNumber,
  daysBetween,
  isoWeekKey,
  localDateKey,
} from "./date-keys.js"
import type { ScannedFileRow } from "./types.js"
import { canonicalProjectKey, COST_SOURCES, type UsageIndex } from "./usage-index.js"
import {
  Groups,
  median,
  projectName,
  RootVisits,
  Session,
  Tally,
  TokenSums,
  toSeconds,
  type Group,
  type SessionShare,
} from "./usage-tally.js"

const HEATMAP_DAYS = 84
const TOP_SESSIONS_LIMIT = 50
const MAX_DAILY_SPAN = 90
const UNKNOWN_PROJECT = "unknown"
const UNPRICED = COST_SOURCES.indexOf("unpriced")
const VALID_RANGES = new Set<UsageRange>(["today", "7d", "30d", "90d", "all"])
const VALID_COST_MODES = new Set<UsageCostMode>(["dual", "actual", "calculate"])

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

function preferDisplayPath(existing: string | undefined, candidate: string): string {
  const clean = candidate.trim().replace(/[\\/]+$/, "") || candidate.trim()
  if (!existing) return clean
  const score = (value: string) =>
    (value.includes("\\") || value.includes("/") ? 1 : 0) + (/[A-Z]/.test(value) ? 2 : 0)
  return score(clean) > score(existing) ? clean : existing
}

function buildHeatmap(days: ReadonlyMap<number, TokenSums>, today: string): UsageHeatDay[] {
  const start = addDays(today, 1 - HEATMAP_DAYS)
  const dates = Array.from({ length: HEATMAP_DAYS }, (_, day) => addDays(start, day))
  const cells = dates.map((date) => days.get(dateNumber(date)))
  const maxTokens = Math.max(0, ...cells.map((cell) => cell?.total ?? 0))

  return cells.map((cell, day) => {
    const tokens = cell?.total ?? 0
    return {
      date: dates[day]!,
      tokens,
      requests: cell?.requests ?? 0,
      billedMicroUsd: cell?.billed ?? 0,
      equivMicroUsd: cell?.equiv ?? 0,
      level: (tokens === 0
        ? 0
        : Math.max(1, Math.ceil((tokens / maxTokens) * 4))) as UsageHeatDay["level"],
    }
  })
}

function computeStreak(days: ReadonlyMap<number, unknown>, today: string): number {
  let cursor = days.has(dateNumber(today)) ? today : addDays(today, -1)

  if (!days.has(dateNumber(cursor))) return 0
  let streak = 0

  while (days.has(dateNumber(cursor))) {
    streak += 1
    cursor = addDays(cursor, -1)
  }

  return streak
}

function bucketOf(key: string, label: string, sums: TokenSums = new TokenSums()): UsageBucket {
  return {
    key,
    label,
    requests: sums.requests,
    inputTokens: sums.input,
    outputTokens: sums.output,
    cacheReadTokens: sums.cacheRead,
    cacheWriteTokens: sums.cacheWrite,
    reasoningTokens: sums.reasoning,
    billedMicroUsd: sums.billed,
    equivMicroUsd: sums.equiv,
  }
}

function buildSeries(
  range: UsageRange,
  today: string,
  days: ReadonlyMap<number, TokenSums>,
  hours: readonly TokenSums[],
): Pick<UsageSummaryResponse, "bucketUnit" | "series"> {
  if (range === "today") {
    const series = hours.map((sums, hour) => {
      const key = String(hour).padStart(2, "0")
      return bucketOf(key, `${key}h`, sums)
    })
    return { bucketUnit: "hour", series }
  }

  let first = rangeStartDate(range, today)
  let last = today

  if (first === undefined) {
    if (days.size === 0) return { bucketUnit: "day", series: [] }
    const dates = [...days.keys()].sort((a, b) => a - b)
    first = dateKeyOf(dates[0]!)
    if (dates.at(-1)! > dateNumber(today)) last = dateKeyOf(dates.at(-1)!)
  }

  const span = daysBetween(first, last)
  const dates = Array.from({ length: Math.max(0, span + 1) }, (_, day) => addDays(first, day))

  if (range !== "all" || span <= MAX_DAILY_SPAN) {
    const series = dates.map((date) => bucketOf(date, date.slice(5), days.get(dateNumber(date))))
    return { bucketUnit: "day", series }
  }

  const weeks = new Map<string, TokenSums>()

  for (const date of dates) {
    const week = isoWeekKey(date)
    const sums = weeks.get(week) ?? new TokenSums()
    const day = days.get(dateNumber(date))
    if (day) sums.merge(day)
    weeks.set(week, sums)
  }

  return {
    bucketUnit: "week",
    series: [...weeks].map(([week, sums]) => bucketOf(week, week, sums)),
  }
}

interface Cell extends SessionShare {
  root: number
  model: number
  project: number
  slots: readonly number[]
}

function sessionFiles(index: UsageIndex): Map<string, ScannedFileRow> {
  const files = new Map<string, ScannedFileRow>()

  for (const file of index.files.values())
    if (!files.has(file.sessionId) || !file.isSubagent) files.set(file.sessionId, file)
  return files
}

function projectDisplays(index: UsageIndex): Map<number, string> {
  const displays = new Map<number, string>()

  for (const { cwd, key, events } of index.projects.values)
    if (events > 0 && index.projectKeys.values[key])
      displays.set(key, preferDisplayPath(displays.get(key), cwd))
  return displays
}

interface DateWindow {
  start: number
  end: number
}

function collectActivity(index: UsageIndex, window: DateWindow, project: number | undefined) {
  const { ts, date, file, user } = index.activities.columns
  const rootCount = index.roots.values.length
  const overall = new RootVisits(rootCount)
  const projects = new RootVisits(rootCount)
  const turns = new Float64Array(rootCount)
  const sources = index.paths.values.map((path, id) => {
    const cwd = index.files.get(path)?.projectCwd ?? ""
    const { key } = index.projects.values[index.projectId(cwd)]!
    const root = index.fileRoots[id]!
    const tracked = !index.fileIsSubagent[id]
    return {
      included: project === undefined || key === project,
      root,
      overall: tracked ? overall.slot(0, root) : -1,
      project: tracked ? projects.slot(key, root) : -1,
    }
  })

  for (let row = 0; row < index.activities.length; row += 1) {
    if (date[row]! < window.start || date[row]! > window.end) continue
    const source = sources[file[row]!]!
    if (!source.included) continue
    if (user[row] === 1) turns[source.root]! += 1
    if (source.overall < 0) continue
    overall.touch(source.overall, ts[row]!)
    projects.touch(source.project, ts[row]!)
  }

  return { turns, overall, projects }
}

export function aggregateUsage(input: {
  index: UsageIndex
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
  const { index, range, costMode } = input
  const today = localDateKey((input.now ?? new Date()).getTime())
  const startDate = rangeStartDate(range, today)
  const window: DateWindow = startDate
    ? { start: dateNumber(startDate), end: dateNumber(today) }
    : { start: 0, end: Infinity }
  const projectFilter = input.project?.trim() || undefined
  const providerFilter = input.provider?.trim() || undefined
  const projectKey = projectFilter
    ? (index.projectKeys.get(canonicalProjectKey(projectFilter)) ?? -1)
    : undefined

  index.events.sort()
  index.activities.sort()

  const activity = collectActivity(index, window, projectKey)
  const displays = projectDisplays(index)
  const files = sessionFiles(index)
  const projectActiveMs = new Map(
    activity.projects.activeMs.map((ms, key) => [
      index.projectKeys.values[key]! || UNKNOWN_PROJECT,
      ms,
    ]),
  )
  const rootCount = index.roots.values.length
  const byModel = new Groups(rootCount)
  const byProject = new Groups(rootCount)
  const byProvider = new Groups(rootCount)
  const days = new Map<number, TokenSums>()
  const hours = Array.from({ length: 24 }, () => new TokenSums())
  const outcomes = [0, 0, 0]
  const cells = new Map<string, Cell>()
  const recentCells: Cell[] = []
  const { columns, length } = index.events
  const { ts, date, file, model, project, outcome, costSource, tps } = columns
  let day: TokenSums | undefined
  let dayDate = -1

  const modelGroups: Array<readonly [Group, Group]> = []
  const projectGroups: Group[] = []

  const groupsOfModel = (modelId: number) => {
    const { provider, model: label } = index.models.values[modelId]!
    return (modelGroups[modelId] ??= [
      byModel.of(`${provider}/${label}`, { label, sublabel: provider, provider }),
      byProvider.of(provider, { label: provider, provider }),
    ])
  }

  const groupOfProject = (projectId: number) => {
    const known = projectGroups[projectId]
    if (known) return known
    const { key } = index.projects.values[projectId]!
    const display = displays.get(key) ?? ""
    const group = byProject.of(index.projectKeys.values[key]! || UNKNOWN_PROJECT, {
      label: projectName(display),
      ...(display ? { sublabel: display } : {}),
    })

    projectGroups[projectId] = group
    return group
  }

  const createCell = (root: number, modelId: number, projectId: number): Cell => {
    const [modelGroup, providerGroup] = groupsOfModel(modelId)
    const projectGroup = groupOfProject(projectId)
    return {
      root,
      model: modelId,
      project: projectId,
      groups: [modelGroup, providerGroup, projectGroup],
      slots: [
        byModel.visits.slot(modelGroup.id, root),
        byProvider.visits.slot(providerGroup.id, root),
        byProject.visits.slot(projectGroup.id, root),
      ],
      tally: new Tally(),
      subagentRequests: 0,
      lastActivityAt: 0,
    }
  }

  const cellOf = (root: number, modelId: number, projectId: number): Cell => {
    const recent = recentCells[root]
    if (recent?.model === modelId && recent.project === projectId) return recent
    const id = `${root}:${modelId}:${projectId}`
    const cell = cells.get(id) ?? createCell(root, modelId, projectId)

    cells.set(id, cell)
    recentCells[root] = cell
    return cell
  }

  for (let row = 0; row < length; row += 1) {
    const modelId = model[row]!
    const projectId = project[row]!
    if (projectKey !== undefined && index.projects.values[projectId]!.key !== projectKey) continue
    if (providerFilter !== undefined && index.models.values[modelId]!.provider !== providerFilter)
      continue

    if (!day || date[row] !== dayDate) {
      dayDate = date[row]!
      day = days.get(dayDate)
      if (!day) days.set(dayDate, (day = new TokenSums()))
    }

    day.add(columns, row)
    if (dayDate < window.start || dayDate > window.end) continue

    const at = ts[row]!
    const source = file[row]!
    const cell = cellOf(index.fileRoots[source]!, modelId, projectId)
    const { tally, slots } = cell

    tally.sums.add(columns, row)
    tally.costs.add(costSource[row]!, row)
    if (tps[row]! > 0) tally.tps.push(tps[row]!)
    outcomes[outcome[row]!]! += 1
    if (range === "today") hours[new Date(at).getHours()]!.add(columns, row)
    cell.lastActivityAt = at

    if (index.fileIsSubagent[source]) cell.subagentRequests += 1
    else {
      byModel.visits.touch(slots[0]!, at)
      byProvider.visits.touch(slots[1]!, at)
      byProject.visits.touch(slots[2]!, at)
    }
  }

  const overall = new Tally()
  const sessions = new Map<number, Session>()

  for (const cell of cells.values()) {
    const { root, tally } = cell
    let session = sessions.get(root)

    if (!session) {
      const id = index.roots.values[root]!
      const file = files.get(id)
      const cwd = file?.projectCwd || index.projects.values[cell.project]!.cwd
      session = new Session(id, file, root, index.projectCwd(cwd))
      sessions.set(root, session)
    }

    overall.merge(tally)
    session.add(cell)
    for (const group of cell.groups) group.tally.merge(tally)
  }

  const { sums } = overall
  const medianTps = median(overall.tps)
  const modelRows = byModel.rows()
  const unpriced = byModel.all.filter(({ tally }) => tally.costs.counts[UNPRICED]! > 0)
  const totals: UsageTotals = {
    requests: sums.requests,
    answered: outcomes[0]!,
    failed: outcomes[1]!,
    canceled: outcomes[2]!,
    sessions: sessions.size,
    turns: activity.turns.reduce((total, turns) => total + turns, 0),
    activeSeconds: toSeconds(activity.overall.activeMs[0]),
    activeDays: [...days.keys()].filter((at) => at >= window.start && at <= window.end).length,
    streakDays: computeStreak(days, today),
    inputTokens: sums.input,
    outputTokens: sums.output,
    cacheReadTokens: sums.cacheRead,
    cacheWriteTokens: sums.cacheWrite,
    cacheWrite1hTokens: sums.cacheWrite1h,
    reasoningTokens: sums.reasoning,
    totalTokens: sums.total,
    cacheKnownPromptTokens: sums.cacheKnownPrompt,
    cacheKnownReadTokens: sums.cacheKnownRead,
    billedMicroUsd: sums.billed,
    equivMicroUsd: sums.equiv,
    unpricedRequests: overall.costs.counts[UNPRICED]!,
    ...(medianTps !== undefined ? { medianTps } : {}),
  }
  const projects: UsageFilterOption[] = [...displays.values()]
    .map((display) => ({ value: display, label: projectName(display) }))
    .sort((a, b) => a.label.localeCompare(b.label) || a.value.localeCompare(b.value))
  const providers = new Set(
    index.models.values.filter(({ events }) => events > 0).map(({ provider }) => provider),
  )
  const stamp = [input.baseStamp, today, range, costMode, projectFilter ?? "", providerFilter ?? ""]

  return {
    stamp: stamp.join("|"),
    range,
    ...buildSeries(range, today, days, hours),
    costMode,
    currency: input.currency ?? "USD",
    cnyRate: input.cnyRate ?? 7.25,
    priceOverrides: input.priceOverrides ?? {},
    ...(input.modelsDevUpdatedAt !== undefined
      ? { modelsDevUpdatedAt: input.modelsDevUpdatedAt }
      : {}),
    totals,
    heatmap: buildHeatmap(days, today),
    byModel: modelRows,
    byProject: byProject.rows((group) => projectActiveMs.get(group.key)),
    byProvider: byProvider.rows(),
    topSessions: [...sessions.values()]
      .sort(
        (a, b) =>
          b.sums.cost - a.sums.cost ||
          b.sums.total - a.sums.total ||
          b.lastActivityAt - a.lastActivityAt,
      )
      .slice(0, TOP_SESSIONS_LIMIT)
      .map((session) => session.row(activity.turns[session.root]!)),
    projects,
    providers: [...providers]
      .sort((a, b) => a.localeCompare(b))
      .map((provider) => ({ value: provider, label: provider })),
    unpricedModels: unpriced.map(({ key }) => key).sort((a, b) => a.localeCompare(b)),
  }
}
