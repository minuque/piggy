import { createReadStream } from "node:fs"
import { mkdir, readFile, readdir, realpath, stat, writeFile } from "node:fs/promises"
import { homedir } from "node:os"
import { join } from "node:path"

import { createLocalBashOperations } from "@earendil-works/pi-coding-agent"

import { MAX_DEPTH, MAX_VISITED, SKIP_DIRS, rankEntries, skipAtRoot } from "./search.js"
import type { DirEntry, Environment, ExecOptions, FileStat, SearchEntry } from "./types.js"

const READ_AHEAD = 8

const missing = (error: unknown) => (error as NodeJS.ErrnoException).code === "ENOENT"

export class LocalEnvironment implements Environment {
  readonly id = "local"
  private readonly shell = createLocalBashOperations()

  exec(command: string, { cwd, ...options }: ExecOptions) {
    return this.shell.exec(command, cwd, options)
  }

  readFile(path: string) {
    return readFile(path)
  }

  writeFile(path: string, content: string | Buffer) {
    return writeFile(path, content)
  }

  async mkdir(path: string) {
    await mkdir(path, { recursive: true })
  }

  async stat(path: string): Promise<FileStat | undefined> {
    try {
      const info = await stat(path)
      const kind = info.isFile() ? "file" : info.isDirectory() ? "directory" : "other"
      return { kind, size: info.size, mtimeMs: info.mtimeMs }
    } catch (error) {
      if (missing(error)) return undefined
      throw error
    }
  }

  async readdir(path: string): Promise<DirEntry[]> {
    const entries = await readdir(path, { withFileTypes: true })
    return entries.flatMap((entry): DirEntry[] => {
      if (entry.isDirectory()) return [{ name: entry.name, kind: "directory" }]
      return entry.isFile() ? [{ name: entry.name, kind: "file" }] : []
    })
  }

  realpath(path: string) {
    return realpath(path)
  }

  async readStream(path: string, range?: { start: number; end: number }) {
    return createReadStream(path, range)
  }

  async search(
    root: string,
    query: string,
    options: { limit?: number; signal?: AbortSignal | undefined } = {},
  ) {
    const entries: SearchEntry[] = []
    await walk(root, listDir(root), "", 0, entries, options.signal)
    return rankEntries(entries, query, options.limit)
  }

  async home() {
    return homedir()
  }

  async close() {}
}

export const localEnvironment = new LocalEnvironment()

const listDir = (dir: string) => readdir(dir, { withFileTypes: true }).catch(() => [])

async function walk(
  dir: string,
  listing: ReturnType<typeof listDir>,
  prefix: string,
  depth: number,
  out: SearchEntry[],
  signal: AbortSignal | undefined,
) {
  const entries = (await listing).filter(
    (entry) => !(depth === 0 && skipAtRoot(entry.name)) && (entry.isDirectory() || entry.isFile()),
  )
  const nested =
    depth < MAX_DEPTH
      ? entries.filter((entry) => entry.isDirectory() && !SKIP_DIRS.has(entry.name))
      : []
  const ahead: Array<ReturnType<typeof listDir>> = []
  let next = 0

  for (const entry of entries) {
    if (out.length >= MAX_VISITED || signal?.aborted) return
    const rel = prefix + entry.name
    out.push(
      entry.isDirectory() ? { path: `${rel}/`, kind: "directory" } : { path: rel, kind: "file" },
    )

    if (entry !== nested[next]) continue
    while (ahead.length < Math.min(nested.length, next + READ_AHEAD))
      ahead.push(listDir(join(dir, nested[ahead.length]!.name)))
    await walk(join(dir, entry.name), ahead[next]!, `${rel}/`, depth + 1, out, signal)
    next += 1
  }
}
