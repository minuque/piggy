import { existsSync, mkdirSync, rmSync, statSync } from "node:fs"
import { dirname } from "node:path"
import { DatabaseSync, type SQLInputValue, type StatementSync } from "node:sqlite"
import { piggyHomeFile } from "../../infra/piggy-file.js"
import type {
  ComputedCost,
  FileRoot,
  ScannedFileRow,
  SessionActivityRow,
  UsageEventRow,
} from "./types.js"
import type { IndexedActivity, IndexedEvent } from "./usage-index.js"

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
CREATE INDEX IF NOT EXISTS idx_session_activity_file ON session_activity(file_path);
DROP INDEX IF EXISTS idx_usage_events_date;
DROP INDEX IF EXISTS idx_usage_events_date_ts;
DROP INDEX IF EXISTS idx_usage_events_root;
DROP INDEX IF EXISTS idx_session_activity_date;
DROP INDEX IF EXISTS idx_session_activity_root;
DROP INDEX IF EXISTS idx_session_activity_root_ts;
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

function connect(path: string): DatabaseSync {
  const db = new DatabaseSync(path)

  try {
    db.exec(
      "PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA busy_timeout = 5000; PRAGMA wal_autocheckpoint = 4000;",
    )
    return db
  } catch (error) {
    db.close()
    throw error
  }
}

function schemaVersion(db: DatabaseSync): number {
  return Number(db.prepare("PRAGMA user_version").get()?.user_version ?? 0)
}

function initialize(db: DatabaseSync): DatabaseSync {
  db.exec(SCHEMA_SQL)
  db.exec(`PRAGMA user_version = ${SCHEMA_VERSION};`)
  for (const table of ["scanned_files", "usage_events", "session_activity"])
    db.prepare(`SELECT 1 FROM ${table} LIMIT 1`).get()
  return db
}

function openInitializedDb(path: string): DatabaseSync {
  mkdirSync(dirname(path), { recursive: true })
  const existed = existsSync(path) && statSync(path).size > 0
  let db: DatabaseSync | undefined

  try {
    db = connect(path)
    if (!existed || schemaVersion(db) === SCHEMA_VERSION) return initialize(db)
  } catch {}

  db?.close()
  removeDbFiles(path)
  return initialize(connect(path))
}

const EVENT_COLUMNS = [
  "dedup_key",
  "file_path",
  "session_id",
  "root_session_id",
  "is_subagent",
  "entry_kind",
  "ts_ms",
  "date_local",
  "project_cwd",
  "provider",
  "model",
  "outcome",
  "input_tokens",
  "output_tokens",
  "cache_read",
  "cache_write",
  "cache_write_1h",
  "reasoning_tokens",
  "cache_known",
  "duration_ms",
  "ttft_ms",
  "raw_cost_usd",
  "billed_micro_usd",
  "equiv_micro_usd",
  "cost_source",
].join(", ")
const ACTIVITY_COLUMNS =
  "dedup_key, file_path, session_id, root_session_id, is_subagent, date_local, ts_ms, kind"
const STORED_EVENT_COLUMNS = `rowid, file_path, ts_ms, date_local, project_cwd, provider, model, outcome,
  input_tokens, output_tokens, cache_read, cache_write, cache_write_1h, reasoning_tokens,
  cache_known, duration_ms, ttft_ms, raw_cost_usd, billed_micro_usd, equiv_micro_usd, cost_source`

const insertInto = (table: string, columns: string) => {
  const target = `INTO ${table} (${columns}) VALUES (${columns.replace(/[^,]+/g, "?")})`
  return {
    insert: `INSERT ${target} ON CONFLICT(dedup_key) DO NOTHING`,
    replace: `INSERT OR REPLACE ${target}`,
    owner: `SELECT file_path FROM ${table} WHERE dedup_key = ?`,
  }
}
const PUT_EVENT = insertInto("usage_events", EVENT_COLUMNS)
const PUT_ACTIVITY = insertInto("session_activity", ACTIVITY_COLUMNS)

export interface StoredEvent extends IndexedEvent {
  rowid: number
  rawCostUsd: number | null
}

type Nullable = number | null

type StoredEventTuple = [
  rowid: number,
  filePath: string,
  tsMs: number,
  dateLocal: string,
  projectCwd: string,
  provider: string,
  model: string,
  outcome: UsageEventRow["outcome"],
  input: number,
  output: number,
  cacheRead: number,
  cacheWrite: number,
  cacheWrite1h: number,
  reasoning: number,
  cacheKnown: number,
  durationMs: Nullable,
  ttftMs: Nullable,
  rawCostUsd: Nullable,
  billed: Nullable,
  equiv: Nullable,
  costSource: UsageEventRow["costSource"],
]

export class UsageDb {
  private readonly db: DatabaseSync
  private readonly statements = new Map<string, StatementSync>()
  private closed = false

  constructor(readonly path: string) {
    this.db = openInitializedDb(path)
  }

  close(): void {
    if (this.closed) return
    this.closed = true
    this.statements.clear()
    this.db.close()
  }

  transaction<T>(run: () => T): T {
    this.db.exec("BEGIN")

    try {
      const result = run()
      this.db.exec("COMMIT")
      return result
    } catch (error) {
      if (this.db.isTransaction) this.db.exec("ROLLBACK")
      throw error
    }
  }

  getMeta(key: string): string | undefined {
    const row = this.statement("SELECT value FROM usage_meta WHERE key = ?").get(key)
    return row?.value as string | undefined
  }

  setMeta(key: string, value: string): void {
    this.statement("INSERT OR REPLACE INTO usage_meta (key, value) VALUES (?, ?)").run(key, value)
  }

  listScannedFiles(): ScannedFileRow[] {
    return this.statement("SELECT * FROM scanned_files")
      .all()
      .map((row) => ({
        path: row.path as string,
        inode: row.inode as string,
        size: row.size as number,
        mtimeMs: row.mtime_ms as number,
        parsedOffset: row.parsed_offset as number,
        sessionId: row.session_id as string,
        parentSessionPath: row.parent_session_path as string | null,
        projectCwd: row.project_cwd as string,
        sessionName: row.session_name as string | null,
        firstMessage: row.first_message as string | null,
        isSubagent: row.is_subagent === 1,
        lastProvider: row.last_provider as string | null,
        lastModel: row.last_model as string | null,
      }))
  }

  upsertScannedFile(file: ScannedFileRow): void {
    this.statement(
      `INSERT OR REPLACE INTO scanned_files (
        path, inode, size, mtime_ms, parsed_offset, session_id,
        parent_session_path, project_cwd, session_name, first_message,
        is_subagent, last_provider, last_model
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
    ).run(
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
    this.statement("DELETE FROM usage_events WHERE file_path = ?").run(filePath)
    this.statement("DELETE FROM session_activity WHERE file_path = ?").run(filePath)
  }

  deleteScannedFile(filePath: string): void {
    this.deleteFileData(filePath)
    this.statement("DELETE FROM scanned_files WHERE path = ?").run(filePath)
  }

  putEvent(event: UsageEventRow, root: FileRoot): string | undefined {
    return this.put(PUT_EVENT, [
      event.dedupKey,
      event.filePath,
      event.sessionId,
      root.rootSessionId,
      root.isSubagent ? 1 : 0,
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
    ])
  }

  putActivity(activity: SessionActivityRow, root: FileRoot): string | undefined {
    return this.put(PUT_ACTIVITY, [
      activity.dedupKey,
      activity.filePath,
      activity.sessionId,
      root.rootSessionId,
      root.isSubagent ? 1 : 0,
      activity.dateLocal,
      activity.tsMs,
      activity.kind,
    ])
  }

  updateFileRoot(filePath: string, { rootSessionId, isSubagent }: FileRoot): void {
    for (const table of ["usage_events", "session_activity"])
      this.statement(
        `UPDATE ${table} SET root_session_id = ?, is_subagent = ? WHERE file_path = ?`,
      ).run(rootSessionId, isSubagent ? 1 : 0, filePath)
  }

  fileEvents(filePath: string): StoredEvent[] {
    return this.readEvents("WHERE file_path = ? ORDER BY rowid", [filePath])
  }

  modelEvents(models: readonly string[], after: number, limit: number): StoredEvent[] {
    return this.readEvents(
      `WHERE rowid > ? AND provider || char(10) || model IN (SELECT value FROM json_each(?))
        ORDER BY rowid LIMIT ?`,
      [after, JSON.stringify(models), limit],
    )
  }

  fileActivities(filePath: string): IndexedActivity[] {
    return this.tuples<[tsMs: number, dateLocal: string, kind: string]>(
      "SELECT ts_ms, date_local, kind FROM session_activity WHERE file_path = ?",
      [filePath],
    ).map(([tsMs, dateLocal, kind]) => ({ filePath, tsMs, dateLocal, kind }))
  }

  updateEventCost(rowid: number, cost: ComputedCost): void {
    this.statement(
      "UPDATE usage_events SET billed_micro_usd = ?, equiv_micro_usd = ?, cost_source = ? WHERE rowid = ?",
    ).run(cost.billedMicroUsd, cost.equivMicroUsd, cost.costSource, rowid)
  }

  private put(sql: ReturnType<typeof insertInto>, values: SQLInputValue[]): string | undefined {
    if (this.statement(sql.insert).run(...values).changes) return undefined
    const previous = this.statement(sql.owner).get(values[0]!)

    this.statement(sql.replace).run(...values)
    return previous?.file_path as string
  }

  private readEvents(where: string, params: SQLInputValue[]): StoredEvent[] {
    return this.tuples<StoredEventTuple>(
      `SELECT ${STORED_EVENT_COLUMNS} FROM usage_events ${where}`,
      params,
    ).map((row) => ({
      rowid: row[0],
      filePath: row[1],
      tsMs: row[2],
      dateLocal: row[3],
      projectCwd: row[4],
      provider: row[5],
      model: row[6],
      outcome: row[7],
      inputTokens: row[8],
      outputTokens: row[9],
      cacheRead: row[10],
      cacheWrite: row[11],
      cacheWrite1h: row[12],
      reasoningTokens: row[13],
      cacheKnown: row[14] === 1,
      durationMs: row[15],
      ttftMs: row[16],
      rawCostUsd: row[17],
      billedMicroUsd: row[18],
      equivMicroUsd: row[19],
      costSource: row[20],
    }))
  }

  private tuples<T>(sql: string, params: SQLInputValue[]): T[] {
    const statement = this.statement(sql)
    statement.setReturnArrays(true)
    return statement.all(...params) as unknown[] as T[]
  }

  private statement(sql: string): StatementSync {
    let statement = this.statements.get(sql)

    if (!statement) {
      statement = this.db.prepare(sql)
      this.statements.set(sql, statement)
    }

    return statement
  }
}
