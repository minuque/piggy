import { readFile } from "node:fs/promises"
import type { SessionArchives } from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic } from "../infra/piggy-file.js"
import { FileWatcher } from "./file-watcher.js"

const PATCH_FIELDS = ["archive", "unarchive", "archivedAt"]

export class SessionArchivesError extends Error {}

export class SessionArchivesCorruptedError extends Error {
  constructor(readonly path: string) {
    super(`归档索引文件已损坏：${path}`)
  }
}

export function sessionArchivesFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("session-archives.json", sessionDir, piggyHome)
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

function normalizeArchives(raw: Record<string, unknown>, path: string): SessionArchives {
  if (raw.version !== 1 || !isRecord(raw.archives)) throw new SessionArchivesCorruptedError(path)

  const normalized: SessionArchives = {}

  for (const id of Object.keys(raw.archives).sort()) {
    const timestamp = raw.archives[id]

    if (!id || typeof timestamp !== "number" || !Number.isFinite(timestamp) || timestamp < 0)
      throw new SessionArchivesCorruptedError(path)
    normalized[id] = timestamp
  }

  return normalized
}

function sortArchives(archives: SessionArchives): SessionArchives {
  const sorted: SessionArchives = {}

  for (const id of Object.keys(archives).sort()) {
    const timestamp = archives[id]

    if (timestamp !== undefined) sorted[id] = timestamp
  }

  return sorted
}

function validateIdList(value: unknown, field: string): string[] {
  if (value === undefined) return []

  if (!Array.isArray(value)) throw new SessionArchivesError(`${field} 必须是字符串数组`)
  const ids: string[] = []

  for (const item of value) {
    if (typeof item !== "string" || item.trim().length === 0)
      throw new SessionArchivesError(`${field} 里的会话 ID 不能为空`)
    ids.push(item)
  }

  return ids
}

function validateTimes(value: unknown): [string, number][] {
  if (value === undefined) return []

  if (!isRecord(value)) throw new SessionArchivesError("archivedAt 必须是对象")

  return Object.entries(value).map(([id, timestamp]) => {
    if (!id.trim() || typeof timestamp !== "number" || !Number.isFinite(timestamp) || timestamp < 0)
      throw new SessionArchivesError("archivedAt 里的归档时间必须是非负数字")
    return [id, timestamp]
  })
}

function parsePatch(input: unknown): {
  archive: string[]
  unarchive: string[]
  archivedAt: [string, number][]
} {
  if (!isRecord(input)) throw new SessionArchivesError("归档请求必须是对象")

  const unknown = Object.keys(input).filter((key) => !PATCH_FIELDS.includes(key))

  if (unknown.length > 0) throw new SessionArchivesError(`未知归档字段：${unknown.join(", ")}`)
  return {
    archive: validateIdList(input.archive, "archive"),
    unarchive: validateIdList(input.unarchive, "unarchive"),
    archivedAt: validateTimes(input.archivedAt),
  }
}

type Loaded = { state: "missing" } | { state: "ok"; archives: SessionArchives }

export class SessionArchivesStore {
  private queue: Promise<unknown> = Promise.resolve()
  private snapshot: string | undefined
  private onChange: ((archives: SessionArchives) => void) | undefined
  private readonly watcher: FileWatcher

  constructor(readonly path: string) {
    this.watcher = new FileWatcher(path, {
      prime: async () => {
        const loaded = await this.load().catch(() => undefined)

        if (loaded) this.snapshot ??= JSON.stringify(loaded.state === "ok" ? loaded.archives : {})
      },
      changed: () => void this.flush(),
    })
  }

  read(): Promise<{ archives: SessionArchives; exists: boolean }> {
    return this.enqueue(async () => {
      const loaded = await this.load()

      if (loaded.state === "missing") {
        this.snapshot ??= "{}"
        return { archives: {}, exists: false }
      }

      this.snapshot ??= JSON.stringify(loaded.archives)
      return { archives: loaded.archives, exists: true }
    })
  }

  patch(input: unknown): Promise<SessionArchives> {
    return this.enqueue(async () => {
      const { archive, unarchive, archivedAt } = parsePatch(input)
      const loaded = await this.load()
      const current = loaded.state === "ok" ? loaded.archives : {}
      const next: SessionArchives = { ...current }
      const now = Date.now()

      for (const id of archive) {
        if (next[id] === undefined) next[id] = now
      }

      for (const [id, timestamp] of archivedAt) next[id] = timestamp

      for (const id of unarchive) {
        if (next[id] !== undefined) delete next[id]
      }

      const sorted = sortArchives(next)

      if (JSON.stringify(sorted) === JSON.stringify(current)) return sorted
      await writeJsonAtomic(this.path, { version: 1, archives: sorted })
      const committed = this.commit(sorted)

      await this.watcher.attach()
      return committed
    })
  }

  remove(ids: readonly string[]): Promise<void> {
    return this.enqueue(async () => {
      let loaded: Loaded

      try {
        loaded = await this.load()
      } catch {
        return
      }

      if (loaded.state === "missing") return
      const { archives } = loaded
      const removed = ids.filter((id) => archives[id] !== undefined)

      if (removed.length === 0) return
      const next: SessionArchives = { ...archives }

      for (const id of removed) delete next[id]
      const sorted = sortArchives(next)

      await writeJsonAtomic(this.path, { version: 1, archives: sorted })
      this.commit(sorted)
      await this.watcher.attach()
    })
  }

  watch(onChange: (archives: SessionArchives) => void): void {
    this.onChange = onChange
    this.watcher.start()
  }

  close(): void {
    this.onChange = undefined
    this.watcher.close()
  }

  private enqueue<T>(task: () => Promise<T>): Promise<T> {
    const run = this.queue.then(task, task)

    this.queue = run.catch(() => undefined)
    return run
  }

  private async load(): Promise<Loaded> {
    let text: string

    try {
      text = await readFile(this.path, "utf-8")
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code === "ENOENT") return { state: "missing" }
      throw error
    }

    let raw: unknown

    try {
      raw = JSON.parse(text)
    } catch {
      throw new SessionArchivesCorruptedError(this.path)
    }

    if (!isRecord(raw)) throw new SessionArchivesCorruptedError(this.path)
    return { state: "ok", archives: normalizeArchives(raw, this.path) }
  }

  private commit(archives: SessionArchives): SessionArchives {
    const key = JSON.stringify(archives)
    const changed = this.snapshot !== key

    this.snapshot = key

    if (changed) this.emit(archives)
    return archives
  }

  private emit(archives: SessionArchives): void {
    try {
      this.onChange?.(archives)
    } catch (error) {
      console.error("session archives listener failed:", error)
    }
  }

  private flush(): Promise<void> {
    return this.enqueue(async () => {
      if (this.watcher.closed) return
      let loaded: Loaded

      try {
        loaded = await this.load()
      } catch {
        return
      }

      const next = loaded.state === "ok" ? loaded.archives : {}
      const key = JSON.stringify(next)

      if (key === this.snapshot) return
      this.snapshot = key
      this.emit(next)
    })
  }
}
