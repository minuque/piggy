import { basename } from "node:path"
import type { UsageCostSource, UsageGroupRow, UsageSessionRow } from "@piggy/protocol"
import type { ScannedFileRow } from "./types.js"
import { COST_SOURCES, type UsageIndex } from "./usage-index.js"

const ACTIVE_GAP_MS = 5 * 60 * 1000
const ACTUAL = COST_SOURCES.indexOf("actual")

export function projectName(cwd: string): string {
  if (!cwd) return "Unknown"
  const normalized = cwd.replaceAll("\\", "/").replace(/\/+$/, "")
  const name = basename(normalized)
  return name || cwd
}

class CostTally {
  readonly counts = COST_SOURCES.map(() => 0)
  private readonly firstSeen = COST_SOURCES.map(() => 0)

  add(source: number, order: number): void {
    if (this.counts[source] === 0) this.firstSeen[source] = order
    this.counts[source]! += 1
  }

  merge(other: CostTally): void {
    for (let source = 0; source < COST_SOURCES.length; source += 1) {
      const count = other.counts[source]!
      if (count === 0) continue
      const first = other.firstSeen[source]!
      if (this.counts[source] === 0 || first < this.firstSeen[source]!)
        this.firstSeen[source] = first
      this.counts[source]! += count
    }
  }

  dominant(): UsageCostSource {
    let best = 0

    for (let source = 1; source < COST_SOURCES.length; source += 1) {
      const lead = this.counts[source]! - this.counts[best]!
      if (lead > 0 || (lead === 0 && this.firstSeen[source]! < this.firstSeen[best]!)) best = source
    }

    return COST_SOURCES[best]!
  }
}

export class TokenSums {
  requests = 0
  input = 0
  output = 0
  cacheRead = 0
  cacheWrite = 0
  cacheWrite1h = 0
  reasoning = 0
  cacheKnownPrompt = 0
  cacheKnownRead = 0
  billed = 0
  equiv = 0

  add(columns: UsageIndex["events"]["columns"], row: number): void {
    const input = columns.input[row]!
    const cacheRead = columns.cacheRead[row]!
    const cacheWrite = columns.cacheWrite[row]!

    this.requests += 1
    this.input += input
    this.output += columns.output[row]!
    this.cacheRead += cacheRead
    this.cacheWrite += cacheWrite
    this.cacheWrite1h += columns.cacheWrite1h[row]!
    this.reasoning += columns.reasoning[row]!
    if (columns.cacheKnown[row] === 1) {
      this.cacheKnownPrompt += input + cacheRead + cacheWrite
      this.cacheKnownRead += cacheRead
    }
    if (columns.costSource[row] === ACTUAL) this.billed += columns.cost[row]!
    else this.equiv += columns.cost[row]!
  }

  merge(other: TokenSums): void {
    this.requests += other.requests
    this.input += other.input
    this.output += other.output
    this.cacheRead += other.cacheRead
    this.cacheWrite += other.cacheWrite
    this.cacheWrite1h += other.cacheWrite1h
    this.reasoning += other.reasoning
    this.cacheKnownPrompt += other.cacheKnownPrompt
    this.cacheKnownRead += other.cacheKnownRead
    this.billed += other.billed
    this.equiv += other.equiv
  }

  get total(): number {
    return this.input + this.output + this.cacheRead + this.cacheWrite
  }

  get cost(): number {
    return this.billed + this.equiv
  }
}

export class RootVisits {
  readonly activeMs: number[] = []
  readonly roots: number[] = []
  private readonly lastTs: number[] = []
  private readonly slotGroup: number[] = []
  private readonly slots = new Map<number, number>()

  constructor(private readonly rootCount: number) {}

  slot(group: number, root: number): number {
    const key = group * this.rootCount + root
    let slot = this.slots.get(key)

    if (slot === undefined) {
      slot = this.slotGroup.length
      this.slots.set(key, slot)
      this.slotGroup.push(group)
      this.lastTs.push(-Infinity)
      while (this.roots.length <= group) {
        this.roots.push(0)
        this.activeMs.push(0)
      }
      this.roots[group]! += 1
    }

    return slot
  }

  touch(slot: number, ts: number): void {
    const delta = ts - this.lastTs[slot]!
    if (delta > 0 && delta < ACTIVE_GAP_MS) this.activeMs[this.slotGroup[slot]!]! += delta
    this.lastTs[slot] = ts
  }
}

export class Tally {
  readonly sums = new TokenSums()
  readonly costs = new CostTally()
  readonly tps: number[] = []

  merge(other: Tally): void {
    this.sums.merge(other.sums)
    this.costs.merge(other.costs)
    for (const sample of other.tps) this.tps.push(sample)
  }
}

export interface Group {
  id: number
  key: string
  label: string
  sublabel?: string
  provider?: string
  tally: Tally
}

export class Groups {
  readonly all: Group[] = []
  readonly visits: RootVisits
  private readonly byKey = new Map<string, Group>()

  constructor(rootCount: number) {
    this.visits = new RootVisits(rootCount)
  }

  of(key: string, meta: Pick<Group, "label" | "sublabel" | "provider">): Group {
    let group = this.byKey.get(key)

    if (!group) {
      group = {
        ...meta,
        key,
        id: this.all.length,
        tally: new Tally(),
      }
      this.byKey.set(key, group)
      this.all.push(group)
    }

    return group
  }

  rows(activeMsOf: (group: Group) => number | undefined = () => undefined): UsageGroupRow[] {
    const rows = this.all.map((group): UsageGroupRow => {
      const { id, key, label, sublabel, provider } = group
      const { sums, costs, tps } = group.tally
      const medianTps = median(tps)
      return {
        key,
        label,
        ...(sublabel !== undefined ? { sublabel } : {}),
        ...(provider !== undefined ? { provider } : {}),
        costSource: costs.dominant(),
        requests: sums.requests,
        sessions: this.visits.roots[id]!,
        activeSeconds: toSeconds(activeMsOf(group) || this.visits.activeMs[id]),
        inputTokens: sums.input,
        outputTokens: sums.output,
        cacheReadTokens: sums.cacheRead,
        cacheWriteTokens: sums.cacheWrite,
        reasoningTokens: sums.reasoning,
        totalTokens: sums.total,
        cacheKnownPromptTokens: sums.cacheKnownPrompt,
        cacheKnownReadTokens: sums.cacheKnownRead,
        billedMicroUsd: sums.billed,
        equivMicroUsd: sums.equiv,
        ...(medianTps !== undefined ? { medianTps } : {}),
      }
    })

    return rows.sort(
      (a, b) =>
        b.billedMicroUsd + b.equivMicroUsd - (a.billedMicroUsd + a.equivMicroUsd) ||
        b.totalTokens - a.totalTokens ||
        a.key.localeCompare(b.key),
    )
  }
}

export function toSeconds(ms = 0): number {
  return Math.round(ms / 1000)
}

function selectRank(values: Float64Array, rank: number): number {
  let low = 0
  let high = values.length - 1

  while (low < high) {
    const pivot = values[(low + high) >>> 1]!
    let left = low
    let right = high

    while (left <= right) {
      while (values[left]! < pivot) left += 1
      while (values[right]! > pivot) right -= 1
      if (left > right) break
      const swapped = values[left]!
      values[left++] = values[right]!
      values[right--] = swapped
    }

    if (rank <= right) high = right
    else if (rank >= left) low = left
    else break
  }

  return values[rank]!
}

export function median(samples: readonly number[]): number | undefined {
  if (samples.length === 0) return undefined
  const values = Float64Array.from(samples)
  const mid = values.length >> 1
  const upper = selectRank(values, mid)
  if (values.length % 2 === 1) return Math.round(upper)
  return Math.round((selectRank(values.subarray(0, mid), mid - 1) + upper) / 2)
}

export interface SessionShare {
  groups: readonly [model: Group, ...others: Group[]]
  tally: Tally
  subagentRequests: number
  lastActivityAt: number
}

export class Session {
  readonly sums = new TokenSums()
  readonly projectCwd: string
  subagentRequests = 0
  lastActivityAt = 0
  private readonly models = new Map<Group, Tally>()

  constructor(
    readonly id: string,
    private readonly file: ScannedFileRow | undefined,
    readonly root: number,
    projectCwd: string,
  ) {
    this.projectCwd = file?.projectCwd || projectCwd
  }

  add(share: SessionShare): void {
    const model = share.groups[0]
    const tally = this.models.get(model) ?? new Tally()

    this.models.set(model, tally)
    tally.merge(share.tally)
    this.sums.merge(share.tally.sums)
    this.subagentRequests += share.subagentRequests
    this.lastActivityAt = Math.max(this.lastActivityAt, share.lastActivityAt)
  }

  row(turns: number): UsageSessionRow {
    const { id, file, projectCwd, sums } = this
    const title = file?.sessionName || file?.firstMessage || id.slice(0, 8)
    const [model, tally] = [...this.models].reduce((best, next) =>
      next[1].sums.total > best[1].sums.total ? next : best,
    )

    return {
      sessionId: id,
      title: title.length > 64 ? `${title.slice(0, 64)}…` : title,
      projectCwd,
      projectName: projectName(projectCwd),
      primaryModel: model.label,
      primaryProvider: model.provider!,
      costSource: tally.costs.dominant(),
      turns,
      requests: sums.requests,
      subagentRequests: this.subagentRequests,
      inputTokens: sums.input,
      outputTokens: sums.output,
      cacheReadTokens: sums.cacheRead,
      cacheWriteTokens: sums.cacheWrite,
      totalTokens: sums.total,
      billedMicroUsd: sums.billed,
      equivMicroUsd: sums.equiv,
      lastActivityAt: this.lastActivityAt,
    }
  }
}
