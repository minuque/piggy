import { readFile } from "node:fs/promises"
import type { DispatchRecord, DispatchStatus, ThinkingLevel } from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic } from "../infra/piggy-file.js"

const VERSION = 1
const SETTLED_KEEP = 200
const STATUSES = new Set<unknown>([
  "running",
  "waiting_ask",
  "completed",
  "failed",
  "stopped",
] satisfies DispatchStatus[])
const STRATEGIES = new Set<unknown>([
  "scratch",
  "shared-readonly",
  "shared-rw",
  "non-git-serialized",
  "git-worktree",
] satisfies DispatchRecord["strategy"][])
const THINKING_LEVELS = new Set<unknown>([
  "off",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
] satisfies ThinkingLevel[])
const REQUIRED_TEXT = [
  "id",
  "dispatcherSessionId",
  "childSessionId",
  "title",
  "prompt",
  "cwd",
] as const
const OPTIONAL_TEXT = [
  "projectCwd",
  "worktreePath",
  "worktreeBranch",
  "baseCommit",
  "summary",
  "error",
  "interrupted",
] as const

interface LedgerState {
  dispatcherSessionId?: string
  records: DispatchRecord[]
}

export function dispatchLedgerFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("dispatch-ledger.json", sessionDir, piggyHome)
}

export const isActiveDispatch = ({ status }: Pick<DispatchRecord, "status">): boolean =>
  status === "running" || status === "waiting_ask"

export const isClosedDispatch = (record: DispatchRecord): boolean =>
  !isActiveDispatch(record) && (record.acknowledged === true || record.cleaned === true)

const holdsWorktree = (record: DispatchRecord): boolean =>
  record.worktreePath !== undefined && record.cleaned !== true

function isModelRef(value: unknown): boolean {
  if (typeof value !== "object" || value === null || Array.isArray(value)) return false
  const model = value as Record<string, unknown>
  return typeof model.provider === "string" && typeof model.id === "string"
}

function isRecord(value: unknown): value is DispatchRecord {
  if (typeof value !== "object" || value === null) return false
  const item = value as Record<string, unknown>
  return (
    REQUIRED_TEXT.every((key) => typeof item[key] === "string") &&
    OPTIONAL_TEXT.every((key) => item[key] === undefined || typeof item[key] === "string") &&
    (item.model === undefined || isModelRef(item.model)) &&
    (item.thinkingLevel === undefined || THINKING_LEVELS.has(item.thinkingLevel)) &&
    STATUSES.has(item.status) &&
    STRATEGIES.has(item.strategy) &&
    (item.access === "readonly" || item.access === "write") &&
    typeof item.createdAt === "number" &&
    typeof item.updatedAt === "number"
  )
}

function prune(records: DispatchRecord[]): DispatchRecord[] {
  const spare = records.filter((item) => isClosedDispatch(item) && !holdsWorktree(item))

  if (spare.length <= SETTLED_KEEP) return records
  const dropped = new Set(
    spare.sort((a, b) => a.updatedAt - b.updatedAt).slice(0, spare.length - SETTLED_KEEP),
  )
  return records.filter((item) => !dropped.has(item))
}

export class DispatchLedger {
  private state: LedgerState | undefined
  private loading: Promise<LedgerState> | undefined
  private writes: Promise<unknown> = Promise.resolve()

  constructor(
    readonly path: string,
    private readonly changed: () => void = () => {},
  ) {}

  get dispatcherSessionId(): string | undefined {
    return this.state?.dispatcherSessionId
  }

  records(): DispatchRecord[] {
    return [...(this.state?.records ?? [])]
  }

  byChild(sessionId: string): DispatchRecord | undefined {
    return this.state?.records.find((item) => item.childSessionId === sessionId)
  }

  get(id: string): DispatchRecord | undefined {
    return this.state?.records.find((item) => item.id === id)
  }

  async load(): Promise<void> {
    if (this.state) return
    this.loading ??= this.read()

    try {
      this.state ??= await this.loading
    } finally {
      this.loading = undefined
    }
  }

  setDispatcher(sessionId: string | undefined): Promise<void> {
    const { records } = this.loaded()
    return this.commit({ ...(sessionId ? { dispatcherSessionId: sessionId } : {}), records })
  }

  add(record: DispatchRecord): Promise<void> {
    const state = this.loaded()
    return this.commit({ ...state, records: prune([...state.records, record]) })
  }

  update(id: string, change: (record: DispatchRecord) => DispatchRecord): Promise<void> {
    return this.updateAll((record) => (record.id === id ? change(record) : record))
  }

  updateAll(change: (record: DispatchRecord) => DispatchRecord): Promise<void> {
    const state = this.loaded()
    let touched = false
    const records = state.records.map((record) => {
      const next = change(record)

      if (next === record) return record
      touched = true
      return { ...next, updatedAt: Date.now() }
    })
    return touched ? this.commit({ ...state, records }) : this.flush()
  }

  async flush(): Promise<void> {
    await this.writes
  }

  private loaded(): LedgerState {
    if (!this.state) throw new Error(`Dispatch ledger is not loaded: ${this.path}`)
    return this.state
  }

  private commit(state: LedgerState): Promise<void> {
    this.state = state
    const write = this.writes.then(async () => {
      if (this.state !== state) return
      await writeJsonAtomic(this.path, { version: VERSION, ...state })
    })

    this.writes = write.catch(() => undefined)
    this.changed()
    return write
  }

  private async read(): Promise<LedgerState> {
    const text = await readFile(this.path, "utf8").catch((error: NodeJS.ErrnoException) => {
      if (error.code === "ENOENT") return undefined
      throw error
    })

    if (text === undefined) return { records: [] }
    const { version, dispatcherSessionId, records } = JSON.parse(text) as Record<string, unknown>

    if (
      version !== VERSION ||
      (dispatcherSessionId !== undefined && typeof dispatcherSessionId !== "string") ||
      !Array.isArray(records) ||
      !records.every(isRecord)
    )
      throw new Error(`Dispatch ledger is corrupted: ${this.path}`)
    return { ...(dispatcherSessionId ? { dispatcherSessionId } : {}), records }
  }
}
