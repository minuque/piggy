import { existsSync, mkdirSync, rmSync, statSync } from "node:fs"
import { dirname } from "node:path"
import { DatabaseSync } from "node:sqlite"
import { piggyHomeFile } from "../../infra/piggy-file.js"
import type { ScannedFileRow, SessionActivityRow, UsageEventRow } from "./types.js"

const SCHEMA_VERSION = 1

const SCHEMA_SQL = `
CREATE TABLE IF NOT EXISTS usage_meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS scanned_files (
  path TEXT PRIMARY KEY,
  inode TEXT NOT NULL,
  size INTEGER NOT NULL,
  mtime_ms REAL NOT NULL,
  parsed_offset INTEGER NOT NULL,
  session_id TEXT NOT NULL,
  parent_session_path TEXT,
  project_cwd TEXT NOT NULL,
  session_name TEXT,
  first_message TEXT,
  is_subagent INTEGER NOT NULL,
  last_provider TEXT,
  last_model TEXT
);

CREATE TABLE IF NOT EXISTS usage_events (
  dedup_key TEXT PRIMARY KEY,
  file_path TEXT NOT NULL,
  session_id TEXT NOT NULL,
  root_session_id TEXT NOT NULL,
  is_subagent INTEGER NOT NULL,
  entry_kind TEXT NOT NULL,
  ts_ms INTEGER NOT NULL,
  date_local TEXT NOT NULL,
  project_cwd TEXT NOT NULL,
  provider TEXT NOT NULL,
  model TEXT NOT NULL,
  outcome TEXT NOT NULL,
  input_tokens INTEGER NOT NULL,
  output_tokens INTEGER NOT NULL,
  cache_read INTEGER NOT NULL,
  cache_write INTEGER NOT NULL,
  cache_write_1h INTEGER NOT NULL,
  reasoning_tokens INTEGER NOT NULL,
  cache_known INTEGER NOT NULL,
  duration_ms INTEGER,
  ttft_ms INTEGER,
  raw_cost_usd REAL,
  billed_micro_usd INTEGER,
  equiv_micro_usd INTEGER,
  cost_source TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS session_activity (
  dedup_key TEXT PRIMARY KEY,
  file_path TEXT NOT NULL,
  session_id TEXT NOT NULL,
  root_session_id TEXT NOT NULL,
  is_subagent INTEGER NOT NULL,
  date_local TEXT NOT NULL,
  ts_ms INTEGER NOT NULL,
  kind TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_usage_events_file ON usage_events(file_path);
CREATE INDEX IF NOT EXISTS idx_usage_events_date ON usage_events(date_local);
CREATE INDEX IF NOT EXISTS idx_usage_events_root ON usage_events(root_session_id);
CREATE INDEX IF NOT EXISTS idx_session_activity_file ON session_activity(file_path);
CREATE INDEX IF NOT EXISTS idx_session_activity_date ON session_activity(date_local);
CREATE INDEX IF NOT EXISTS idx_session_activity_root ON session_activity(root_session_id);
`

export function usageDbFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("usage.sqlite", sessionDir, piggyHome)
}

function removeDbFiles(path: string): void {
  for (const suffix of ["", "-wal", "-shm"]) {
    try {
      rmSync(`${path}${suffix}`, { force: true, maxRetries: 5, retryDelay: 20 })
    } catch {}
  }
}

function openInitializedDb(path: string): DatabaseSync {
  mkdirSync(dirname(path), { recursive: true })
  const existed = existsSync(path) && statSync(path).size > 0
  let db: DatabaseSync | undefined

  try {
    db = new DatabaseSync(path)
    db.exec("PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA busy_timeout = 5000;")
    const versionRow = db.prepare("PRAGMA user_version").get() as
      | { user_version?: number }
      | undefined
    const version = versionRow?.user_version ?? 0

    if (existed && version !== SCHEMA_VERSION) {
      db.close()
      db = undefined
      removeDbFiles(path)
      db = new DatabaseSync(path)
      db.exec("PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA busy_timeout = 5000;")
    }

    db.exec(SCHEMA_SQL)
    db.exec(`PRAGMA user_version = ${SCHEMA_VERSION};`)
    db.prepare("SELECT count(*) AS count FROM scanned_files").get()
    db.prepare("SELECT count(*) AS count FROM usage_events").get()
    db.prepare("SELECT count(*) AS count FROM session_activity").get()
    return db
  } catch {
    if (db) {
      try {
        db.close()
      } catch {}
    }

    removeDbFiles(path)
    const fresh = new DatabaseSync(path)
    fresh.exec(
      "PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA busy_timeout = 5000;",
    )
    fresh.exec(SCHEMA_SQL)
    fresh.exec(`PRAGMA user_version = ${SCHEMA_VERSION};`)
    return fresh
  }
}

export class UsageDb {
  private readonly db: DatabaseSync
  private inTransaction = false
  private closed = false

  constructor(readonly path: string) {
    this.db = openInitializedDb(path)
  }

  close(): void {
    if (this.closed) return
    this.closed = true
    try {
      this.db.close()
    } catch {}
  }

  runInTransaction<T>(fn: () => T): T {
    if (this.inTransaction) return fn()
    this.inTransaction = true
    this.db.exec("BEGIN")
    try {
      const result = fn()
      this.db.exec("COMMIT")
      return result
    } catch (error) {
      try {
        this.db.exec("ROLLBACK")
      } catch {}
      throw error
    } finally {
      this.inTransaction = false
    }
  }

  getMeta(key: string): string | undefined {
    const row = this.db.prepare("SELECT value FROM usage_meta WHERE key = ?").get(key) as
      | { value: string }
      | undefined
    return row?.value
  }

  setMeta(key: string, value: string): void {
    this.db.prepare("INSERT OR REPLACE INTO usage_meta (key, value) VALUES (?, ?)").run(key, value)
  }

  listScannedFiles(): ScannedFileRow[] {
    const rows = this.db.prepare("SELECT * FROM scanned_files").all() as Array<{
      path: string
      inode: string
      size: number
      mtime_ms: number
      parsed_offset: number
      session_id: string
      parent_session_path: string | null
      project_cwd: string
      session_name: string | null
      first_message: string | null
      is_subagent: number
      last_provider: string | null
      last_model: string | null
    }>
    return rows.map((row) => ({
      path: row.path,
      inode: row.inode,
      size: row.size,
      mtimeMs: row.mtime_ms,
      parsedOffset: row.parsed_offset,
      sessionId: row.session_id,
      parentSessionPath: row.parent_session_path,
      projectCwd: row.project_cwd,
      sessionName: row.session_name,
      firstMessage: row.first_message,
      isSubagent: row.is_subagent === 1,
      lastProvider: row.last_provider,
      lastModel: row.last_model,
    }))
  }

  upsertScannedFile(file: ScannedFileRow): void {
    this.db
      .prepare(
        `INSERT OR REPLACE INTO scanned_files (
          path, inode, size, mtime_ms, parsed_offset, session_id,
          parent_session_path, project_cwd, session_name, first_message,
          is_subagent, last_provider, last_model
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
      )
      .run(
        file.path,
        file.inode,
        file.size,
        file.mtimeMs,
        file.parsedOffset,
        file.sessionId,
        file.parentSessionPath,
        file.projectCwd,
        file.sessionName,
        file.firstMessage,
        file.isSubagent ? 1 : 0,
        file.lastProvider,
        file.lastModel,
      )
  }

  deleteFileData(filePath: string): void {
    this.db.prepare("DELETE FROM usage_events WHERE file_path = ?").run(filePath)
    this.db.prepare("DELETE FROM session_activity WHERE file_path = ?").run(filePath)
  }

  deleteScannedFile(filePath: string): void {
    this.deleteFileData(filePath)
    this.db.prepare("DELETE FROM scanned_files WHERE path = ?").run(filePath)
  }

  upsertEvents(events: readonly UsageEventRow[]): void {
    if (events.length === 0) return
    const stmt = this.db.prepare(
      `INSERT OR REPLACE INTO usage_events (
        dedup_key, file_path, session_id, root_session_id, is_subagent,
        entry_kind, ts_ms, date_local, project_cwd, provider, model, outcome,
        input_tokens, output_tokens, cache_read, cache_write, cache_write_1h,
        reasoning_tokens, cache_known, duration_ms, ttft_ms, raw_cost_usd,
        billed_micro_usd, equiv_micro_usd, cost_source
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
    )
    for (const event of events) {
      stmt.run(
        event.dedupKey,
        event.filePath,
        event.sessionId,
        event.rootSessionId,
        event.isSubagent ? 1 : 0,
        event.entryKind,
        event.tsMs,
        event.dateLocal,
        event.projectCwd,
        event.provider,
        event.model,
        event.outcome,
        event.inputTokens,
        event.outputTokens,
        event.cacheRead,
        event.cacheWrite,
        event.cacheWrite1h,
        event.reasoningTokens,
        event.cacheKnown ? 1 : 0,
        event.durationMs,
        event.ttftMs,
        event.rawCostUsd,
        event.billedMicroUsd,
        event.equivMicroUsd,
        event.costSource,
      )
    }
  }

  upsertActivities(activities: readonly SessionActivityRow[]): void {
    if (activities.length === 0) return
    const stmt = this.db.prepare(
      `INSERT OR REPLACE INTO session_activity (
        dedup_key, file_path, session_id, root_session_id, is_subagent,
        date_local, ts_ms, kind
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
    )
    for (const activity of activities) {
      stmt.run(
        activity.dedupKey,
        activity.filePath,
        activity.sessionId,
        activity.rootSessionId,
        activity.isSubagent ? 1 : 0,
        activity.dateLocal,
        activity.tsMs,
        activity.kind,
      )
    }
  }

  updateFileRoot(filePath: string, rootSessionId: string, isSubagent: boolean): void {
    const flag = isSubagent ? 1 : 0
    this.db
      .prepare(
        "UPDATE usage_events SET root_session_id = ?, is_subagent = ? WHERE file_path = ? AND (root_session_id != ? OR is_subagent != ?)",
      )
      .run(rootSessionId, flag, filePath, rootSessionId, flag)
    this.db
      .prepare(
        "UPDATE session_activity SET root_session_id = ?, is_subagent = ? WHERE file_path = ? AND (root_session_id != ? OR is_subagent != ?)",
      )
      .run(rootSessionId, flag, filePath, rootSessionId, flag)
  }

  listEvents(): UsageEventRow[] {
    const rows = this.db.prepare("SELECT * FROM usage_events ORDER BY ts_ms ASC").all() as Array<{
      dedup_key: string
      file_path: string
      session_id: string
      root_session_id: string
      is_subagent: number
      entry_kind: string
      ts_ms: number
      date_local: string
      project_cwd: string
      provider: string
      model: string
      outcome: UsageEventRow["outcome"]
      input_tokens: number
      output_tokens: number
      cache_read: number
      cache_write: number
      cache_write_1h: number
      reasoning_tokens: number
      cache_known: number
      duration_ms: number | null
      ttft_ms: number | null
      raw_cost_usd: number | null
      billed_micro_usd: number | null
      equiv_micro_usd: number | null
      cost_source: UsageEventRow["costSource"]
    }>
    return rows.map((row) => ({
      dedupKey: row.dedup_key,
      filePath: row.file_path,
      sessionId: row.session_id,
      rootSessionId: row.root_session_id,
      isSubagent: row.is_subagent === 1,
      entryKind: row.entry_kind,
      tsMs: row.ts_ms,
      dateLocal: row.date_local,
      projectCwd: row.project_cwd,
      provider: row.provider,
      model: row.model,
      outcome: row.outcome,
      inputTokens: row.input_tokens,
      outputTokens: row.output_tokens,
      cacheRead: row.cache_read,
      cacheWrite: row.cache_write,
      cacheWrite1h: row.cache_write_1h,
      reasoningTokens: row.reasoning_tokens,
      cacheKnown: row.cache_known === 1,
      durationMs: row.duration_ms,
      ttftMs: row.ttft_ms,
      rawCostUsd: row.raw_cost_usd,
      billedMicroUsd: row.billed_micro_usd,
      equivMicroUsd: row.equiv_micro_usd,
      costSource: row.cost_source,
    }))
  }

  listActivities(): SessionActivityRow[] {
    const rows = this.db
      .prepare("SELECT * FROM session_activity ORDER BY ts_ms ASC")
      .all() as Array<{
      dedup_key: string
      file_path: string
      session_id: string
      root_session_id: string
      is_subagent: number
      date_local: string
      ts_ms: number
      kind: string
    }>
    return rows.map((row) => ({
      dedupKey: row.dedup_key,
      filePath: row.file_path,
      sessionId: row.session_id,
      rootSessionId: row.root_session_id,
      isSubagent: row.is_subagent === 1,
      dateLocal: row.date_local,
      tsMs: row.ts_ms,
      kind: row.kind,
    }))
  }

  updateEventCosts(
    updates: ReadonlyArray<{
      dedupKey: string
      billedMicroUsd: number | null
      equivMicroUsd: number | null
      costSource: UsageEventRow["costSource"]
    }>,
  ): void {
    if (updates.length === 0) return
    const stmt = this.db.prepare(
      "UPDATE usage_events SET billed_micro_usd = ?, equiv_micro_usd = ?, cost_source = ? WHERE dedup_key = ?",
    )
    for (const item of updates) {
      stmt.run(item.billedMicroUsd, item.equivMicroUsd, item.costSource, item.dedupKey)
    }
  }
}
