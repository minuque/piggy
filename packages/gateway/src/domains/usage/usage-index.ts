import { canonicalizeWorkspacePath, type UsageCostSource, type UsageOutcome } from "@piggy/protocol"
import { canonicalizePath, isPathWithin } from "../../infra/directory.js"
import { ColumnTable } from "./column-table.js"
import { dateNumber } from "./date-keys.js"
import type { FileRoot, ScannedFileRow, SessionActivityRow, UsageEventRow } from "./types.js"

export const OUTCOMES = ["answered", "failed", "canceled"] as const satisfies UsageOutcome[]
export const COST_SOURCES = [
  "actual",
  "subscription_equiv",
  "local_free",
  "unpriced",
] as const satisfies UsageCostSource[]

const MIN_TPS_TOKENS = 100
const MIN_TPS_DURATION_MS = 100
const MAX_TPS = 10_000

export type IndexedEvent = Omit<
  UsageEventRow,
  "dedupKey" | "sessionId" | "rootSessionId" | "isSubagent" | "entryKind" | "rawCostUsd"
>

export type IndexedActivity = Pick<SessionActivityRow, "filePath" | "dateLocal" | "tsMs" | "kind">

class Interner<T> {
  readonly values: T[] = []
  private readonly ids = new Map<string, number>()

  get(key: string): number | undefined {
    return this.ids.get(key)
  }

  add(key: string, value: (id: number) => T): number {
    const known = this.ids.get(key)
    if (known !== undefined) return known
    const id = this.values.length
    this.ids.set(key, id)
    this.values.push(value(id))
    return id
  }
}

export interface ModelInfo {
  provider: string
  model: string
  events: number
}

export interface ProjectInfo {
  cwd: string
  key: number
  events: number
}

export function modelKey(provider: string, model: string): string {
  return `${provider}\n${model}`
}

export function canonicalProjectKey(cwd: string): string {
  const trimmed = cwd.trim()
  return trimmed ? canonicalizeWorkspacePath(trimmed) : ""
}

function tpsSample(event: IndexedEvent): number {
  const { durationMs, ttftMs, outputTokens } = event
  if (event.outcome !== "answered" || outputTokens < MIN_TPS_TOKENS) return 0
  if (durationMs === null || durationMs < MIN_TPS_DURATION_MS) return 0
  const decodeMs =
    ttftMs !== null && ttftMs > 0 && ttftMs < durationMs ? durationMs - ttftMs : durationMs
  const tps = outputTokens / (decodeMs / 1000)
  return tps <= MAX_TPS ? tps : 0
}

function costOf(event: IndexedEvent): number {
  if (event.costSource === "actual") return event.billedMicroUsd ?? 0
  return event.costSource === "subscription_equiv" ? (event.equivMicroUsd ?? 0) : 0
}

export class UsageIndex {
  readonly events = new ColumnTable({
    ts: Float64Array,
    date: Uint32Array,
    file: Uint32Array,
    project: Uint32Array,
    model: Uint32Array,
    outcome: Uint8Array,
    costSource: Uint8Array,
    cacheKnown: Uint8Array,
    input: Float64Array,
    output: Float64Array,
    cacheRead: Float64Array,
    cacheWrite: Float64Array,
    cacheWrite1h: Float64Array,
    reasoning: Float64Array,
    cost: Float64Array,
    tps: Float64Array,
  })
  readonly activities = new ColumnTable({
    ts: Float64Array,
    date: Uint32Array,
    file: Uint32Array,
    user: Uint8Array,
  })
  readonly files = new Map<string, ScannedFileRow>()
  readonly paths = new Interner<string>()
  readonly models = new Interner<ModelInfo>()
  readonly projects = new Interner<ProjectInfo>()
  readonly projectKeys = new Interner<string>()
  readonly roots = new Interner<string>()
  readonly fileRoots: number[] = []
  readonly fileIsSubagent: boolean[] = []
  private lastDateKey = ""
  private lastDate = 0

  constructor(private readonly scratchDir?: string) {}

  addEvent(event: IndexedEvent): void {
    const row = this.events.push()
    const columns = this.events.columns
    const model = this.models.add(modelKey(event.provider, event.model), () => ({
      provider: event.provider,
      model: event.model,
      events: 0,
    }))
    const project = this.projectId(event.projectCwd)

    this.models.values[model]!.events += 1
    this.projects.values[project]!.events += 1
    columns.ts[row] = event.tsMs
    columns.date[row] = this.dateId(event.dateLocal)
    columns.file[row] = this.fileId(event.filePath)
    columns.project[row] = project
    columns.model[row] = model
    columns.outcome[row] = OUTCOMES.indexOf(event.outcome)
    columns.costSource[row] = COST_SOURCES.indexOf(event.costSource)
    columns.cacheKnown[row] = event.cacheKnown ? 1 : 0
    columns.input[row] = event.inputTokens
    columns.output[row] = event.outputTokens
    columns.cacheRead[row] = event.cacheRead
    columns.cacheWrite[row] = event.cacheWrite
    columns.cacheWrite1h[row] = event.cacheWrite1h
    columns.reasoning[row] = event.reasoningTokens
    columns.cost[row] = costOf(event)
    columns.tps[row] = tpsSample(event)
  }

  addActivity(activity: IndexedActivity): void {
    const row = this.activities.push()
    const columns = this.activities.columns
    columns.ts[row] = activity.tsMs
    columns.date[row] = this.dateId(activity.dateLocal)
    columns.file[row] = this.fileId(activity.filePath)
    columns.user[row] = activity.kind === "user" ? 1 : 0
  }

  loadFile(events: Iterable<IndexedEvent>, activities: Iterable<IndexedActivity>): void {
    for (const event of events) this.addEvent(event)
    for (const activity of activities) this.addActivity(activity)
  }

  setFile(file: ScannedFileRow): void {
    this.files.delete(file.path)
    this.files.set(file.path, file)
  }

  setRoots(roots: ReadonlyMap<string, FileRoot>): string[] {
    const changed: string[] = []

    for (const [path, { rootSessionId, isSubagent }] of roots) {
      const file = this.fileId(path)
      const root = this.roots.add(rootSessionId, () => rootSessionId)
      if (this.fileRoots[file] === root && this.fileIsSubagent[file] === isSubagent) continue
      this.fileRoots[file] = root
      this.fileIsSubagent[file] = isSubagent
      changed.push(path)
    }

    return changed
  }

  rootOf(path: string): FileRoot {
    const file = this.fileId(path)
    return {
      rootSessionId: this.roots.values[this.fileRoots[file]!]!,
      isSubagent: this.fileIsSubagent[file]!,
    }
  }

  projectCwd(cwd: string): string {
    return this.inScratch(cwd) ? "" : cwd
  }

  private inScratch(cwd: string): boolean {
    return (
      cwd !== "" &&
      this.scratchDir !== undefined &&
      isPathWithin(this.scratchDir, canonicalizePath(cwd))
    )
  }

  projectId(cwd: string): number {
    return this.projects.add(cwd, () => {
      const key = this.inScratch(cwd) ? "" : canonicalProjectKey(cwd)
      return { cwd, key: this.projectKeys.add(key, () => key), events: 0 }
    })
  }

  dropFiles(paths: Iterable<string>): void {
    const dropped = new Set([...paths].map((path) => this.fileId(path)))
    const { file: eventFiles } = this.events.columns
    const { file: activityFiles } = this.activities.columns

    this.dropEvents((row) => dropped.has(eventFiles[row]!))
    this.activities.retain((row) => !dropped.has(activityFiles[row]!))
  }

  dropModels(keys: readonly string[]): void {
    const dropped = new Set(keys.map((key) => this.models.get(key)))
    const { model } = this.events.columns
    this.dropEvents((row) => dropped.has(model[row]!))
  }

  private dropEvents(drop: (row: number) => boolean): void {
    const { model, project } = this.events.columns

    this.events.retain((row) => {
      if (!drop(row)) return true
      this.models.values[model[row]!]!.events -= 1
      this.projects.values[project[row]!]!.events -= 1
      return false
    })
  }

  private fileId(path: string): number {
    return this.paths.add(path, () => path)
  }

  private dateId(dateKey: string): number {
    if (dateKey !== this.lastDateKey) {
      this.lastDateKey = dateKey
      this.lastDate = dateNumber(dateKey)
    }
    return this.lastDate
  }
}
