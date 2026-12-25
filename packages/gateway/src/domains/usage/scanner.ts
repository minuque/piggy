import type { Stats } from "node:fs"
import { readdir, stat } from "node:fs/promises"
import { join, resolve } from "node:path"
import type { UsageDb } from "./db.js"
import { JsonlReader } from "./jsonl-reader.js"
import { readOversizedLine, readSessionLine } from "./session-entries.js"
import type {
  FileRoot,
  PricingCatalog,
  ScannedFileRow,
  SessionActivityRow,
  UsageEventRow,
} from "./types.js"
import type { UsageIndex } from "./usage-index.js"

const STAT_CONCURRENCY = 32
const COMMIT_ROWS = 2_000
const COMMIT_FILES = 200

interface FileScan {
  state: ScannedFileRow
  replaces: boolean
  events: UsageEventRow[]
  activities: SessionActivityRow[]
}

function normalizePathKey(filePath: string): string {
  const resolved = resolve(filePath)
  return process.platform === "win32" ? resolved.toLowerCase() : resolved
}

async function listJsonlIn(dir: string): Promise<string[]> {
  const names = await readdir(dir).catch(() => [])
  return names.filter((name) => name.endsWith(".jsonl")).map((name) => join(dir, name))
}

async function listSessionJsonlFiles(sessionDir?: string, agentDir?: string): Promise<string[]> {
  if (sessionDir) return listJsonlIn(sessionDir)
  if (!agentDir) return []
  const root = join(agentDir, "sessions")
  const entries = await readdir(root, { withFileTypes: true }).catch(() => [])
  const dirs = entries.filter((entry) => entry.isDirectory() || entry.isSymbolicLink())
  return (await Promise.all(dirs.map((entry) => listJsonlIn(join(root, entry.name))))).flat()
}

async function statFiles(paths: readonly string[]): Promise<Array<Stats | undefined>> {
  const stats = new Array<Stats | undefined>(paths.length)
  let next = 0
  const work = async () => {
    while (next < paths.length) {
      const index = next++
      stats[index] = await stat(paths[index]!).catch(() => undefined)
    }
  }

  await Promise.all(Array.from({ length: STAT_CONCURRENCY }, work))
  return stats
}

function fallbackSessionId(filePath: string): string {
  const name = filePath.split(/[\\/]/).at(-1) ?? filePath
  return name.replace(/\.jsonl$/i, "")
}

export function resolveRootSessionMap(files: Iterable<ScannedFileRow>): Map<string, FileRoot> {
  const keys = new Map<ScannedFileRow, string>()
  const byPath = new Map<string, ScannedFileRow>()
  const byId = new Map<string, ScannedFileRow>()

  for (const file of files) {
    const key = normalizePathKey(file.path)
    keys.set(file, key)
    byPath.set(key, file)
    byId.set(file.sessionId, file)
  }

  const result = new Map<string, FileRoot>()

  for (const [file, key] of keys) {
    let current = file
    const visited = new Set<string>([key])
    let hasParent = Boolean(file.parentSessionPath) || file.isSubagent

    while (current.parentSessionPath) {
      const parent =
        byPath.get(normalizePathKey(current.parentSessionPath)) ??
        byId.get(current.parentSessionPath)

      if (!parent) break
      const parentKey = keys.get(parent)!

      if (visited.has(parentKey)) break
      visited.add(parentKey)
      current = parent
      hasParent = true
    }

    result.set(file.path, { rootSessionId: current.sessionId, isSubagent: hasParent })
  }

  return result
}

function startScan(path: string, info: Stats, known: ScannedFileRow | undefined): FileScan {
  const inode = String(info.ino)
  const appended = known && known.inode === inode && info.size > known.parsedOffset
  const state: ScannedFileRow = appended
    ? { ...known }
    : {
        path,
        inode,
        size: 0,
        mtimeMs: 0,
        parsedOffset: 0,
        sessionId: fallbackSessionId(path),
        parentSessionPath: null,
        projectCwd: "",
        sessionName: null,
        firstMessage: null,
        isSubagent: false,
        lastProvider: null,
        lastModel: null,
      }

  state.size = info.size
  state.mtimeMs = info.mtimeMs
  return { state, replaces: known !== undefined && !appended, events: [], activities: [] }
}

function movesRoots(known: ScannedFileRow | undefined, state: ScannedFileRow): boolean {
  return (
    known?.sessionId !== state.sessionId ||
    known.parentSessionPath !== state.parentSessionPath ||
    known.isSubagent !== state.isSubagent
  )
}

function commit(
  db: UsageDb,
  index: UsageIndex,
  scans: readonly FileScan[],
  removed: readonly string[] = [],
): void {
  const reload = new Set<string>()

  db.transaction(() => {
    let rootsMoved = removed.length > 0

    for (const path of removed) {
      db.deleteScannedFile(path)
      index.files.delete(path)
    }

    for (const { state, replaces } of scans) {
      rootsMoved ||= movesRoots(index.files.get(state.path), state)
      if (replaces) db.deleteFileData(state.path)
      db.upsertScannedFile(state)
      index.setFile(state)
    }

    if (rootsMoved)
      for (const path of index.setRoots(resolveRootSessionMap(index.files.values())))
        db.updateFileRoot(path, index.rootOf(path))

    for (const { state, events, activities } of scans) {
      const root = index.rootOf(state.path)
      const owners = [
        ...events.map((event) => db.putEvent(event, root)),
        ...activities.map((activity) => db.putActivity(activity, root)),
      ]

      for (const owner of owners) if (owner !== undefined) reload.add(owner).add(state.path)
    }
  })

  const replaced = scans.filter((scan) => scan.replaces).map((scan) => scan.state.path)
  const dropped = [...removed, ...replaced, ...reload]

  if (dropped.length > 0) index.dropFiles(dropped)

  for (const { state, events, activities } of scans)
    if (!reload.has(state.path)) index.loadFile(events, activities)
  for (const path of reload) index.loadFile(db.fileEvents(path), db.fileActivities(path))
}

export async function scanUsageFiles(
  db: UsageDb,
  index: UsageIndex,
  catalog: PricingCatalog,
  options: {
    sessionDir?: string | undefined
    agentDir?: string | undefined
    signal: AbortSignal
  },
): Promise<void> {
  const paths = await listSessionJsonlFiles(options.sessionDir, options.agentDir)
  const stats = await statFiles(paths)
  const present = new Set(paths)
  const removed = [...index.files.keys()].filter((path) => !present.has(path))
  const reader = new JsonlReader()
  let scans: FileScan[] = []
  let rows = 0

  options.signal.throwIfAborted()
  if (removed.length > 0) commit(db, index, [], removed)

  for (const [position, path] of paths.entries()) {
    const info = stats[position]
    const known = index.files.get(path)

    if (
      !info ||
      (known?.inode === String(info.ino) &&
        known.size === info.size &&
        known.mtimeMs === info.mtimeMs)
    )
      continue

    const scan = startScan(path, info, known)
    const { state, events, activities } = scan
    const parsedOffset = await reader
      .read(path, state.parsedOffset, info.size, {
        line: (line, offset) => readSessionLine(state, line, offset, catalog, events, activities),
        oversized: (head, tail, offset) => readOversizedLine(state, head, tail, offset, activities),
      })
      .catch((error: NodeJS.ErrnoException) => {
        if (error.code === "ENOENT") return undefined
        throw error
      })

    if (parsedOffset === undefined) continue
    state.parsedOffset = parsedOffset
    options.signal.throwIfAborted()
    scans.push(scan)
    rows += events.length + activities.length

    if (rows < COMMIT_ROWS && scans.length < COMMIT_FILES) continue
    commit(db, index, scans)
    scans = []
    rows = 0
  }

  if (scans.length > 0) commit(db, index, scans)
}
