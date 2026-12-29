import type { Stats } from "node:fs"
import { open, stat } from "node:fs/promises"
import {
  CURRENT_SESSION_VERSION,
  SessionManager,
  type SessionEntry,
} from "@earendil-works/pi-coding-agent"
import {
  ASK_TOOL,
  GENUI_TOOLS,
  SIDECHAT_ENTRY,
  type ToolTranscriptItem,
  type TranscriptItem,
} from "@piggy/protocol"
import { readRange, scanJsonl, type JsonlMark } from "../../infra/jsonl-file.js"
import {
  largeToolResultHead,
  parseEntryLine,
  type RawEntry,
  type ToolResultHead,
} from "./entry-line.js"
import { toolCallArguments, toToolItem } from "./item-convert.js"
import { TranscriptBuilder } from "./transcript-builder.js"
import { turnMark } from "./turn-state.js"

const EAGER_TOOLS: ReadonlySet<string> = new Set([ASK_TOOL, ...GENUI_TOOLS])
const MAX_CACHED = 6
const MAX_CACHED_BYTES = 24 * 1024 * 1024

type Stored = { entryId: string; offset: number; length: number }

type Line = { id: string; parentId: string | null } & (
  | { entry: SessionEntry }
  | { head: ToolResultHead; stored: Stored }
)

export interface FullRead {
  version: string
  items: readonly TranscriptItem[]
  unfinishedEntry: string | undefined
  stored: ReadonlyMap<TranscriptItem, Stored>
}

export type DiskRead = { unchanged: true } | FullRead

function estimateItemBytes(item: TranscriptItem): number {
  if (item.role === "task") return 512

  if (item.role === "system") return 256

  if (item.role === "shell") return 64 + item.command.length + item.output.length
  let chars = 64

  for (const part of item.content) {
    if (part.type === "text") chars += part.text.length
    else if (part.type === "thinking") chars += part.thinking.length
    else if (part.type === "image") chars += part.data.length
    else if (part.type === "toolCall" && typeof part.input === "string") chars += part.input.length
    else if (part.type === "toolCall") chars += 256
  }

  if (item.role === "tool" && item.details !== undefined)
    chars += JSON.stringify(item.details).length

  return chars * 2
}

const versionOf = ({ mtimeMs, size }: Stats) => `${mtimeMs}:${size}`

function currentBranch(lines: readonly Line[]): Line[] {
  const byId = new Map(lines.map((line) => [line.id, line]))
  const branch = new Set<Line>()

  for (
    let line = lines.at(-1);
    line && !branch.has(line);
    line = line.parentId ? byId.get(line.parentId) : undefined
  )
    branch.add(line)
  return [...branch].reverse()
}

class DiskTranscript {
  private readonly builder = new TranscriptBuilder()
  private readonly stored = new Map<TranscriptItem, Stored>()
  private leaf: string | null = null
  private unfinished: string | undefined
  private measured = 0
  bytes = 256
  mark: JsonlMark | undefined
  view: FullRead | undefined

  follows(lines: readonly Line[]): boolean {
    let leaf = this.leaf

    return lines.every(({ id, parentId }) => {
      const next = parentId === leaf

      leaf = id
      return next
    })
  }

  append(lines: readonly Line[]): void {
    for (const line of lines) {
      if ("entry" in line) {
        const { entry } = line
        const mark = turnMark(entry)

        if (entry.type === "custom" && entry.customType === SIDECHAT_ENTRY) {
          this.stored.clear()
          this.unfinished = undefined
        }
        this.builder.add(entry)
        if (mark) this.unfinished = mark.open ? line.id : undefined
      } else this.appendStored(line)
      this.leaf = line.id
    }
  }

  publish(version: string): FullRead {
    const items = this.builder.list(true)

    for (; this.measured < items.length; this.measured += 1)
      this.bytes += estimateItemBytes(items[this.measured]!)
    this.view = {
      version,
      items,
      unfinishedEntry: this.unfinished,
      stored: this.stored,
    }
    return this.view
  }

  private appendStored({ head, stored }: Extract<Line, { stored: Stored }>): void {
    const { toolCallId, toolName } = head
    const time = Date.parse(head.timestamp)
    const item = this.builder.addStoredTool(toolCallId, toolName, time)

    if (item) this.stored.set(item, stored)
    this.unfinished = head.id
  }
}

class UnsupportedSessionFile extends Error {}

function parseLine(bytes: Buffer, offset: number): Line | undefined {
  const head = largeToolResultHead(bytes)

  if (head && !EAGER_TOOLS.has(head.toolName)) {
    const { id, parentId } = head
    return { id, parentId, head, stored: { entryId: id, offset, length: bytes.length } }
  }
  const entry = parseEntryLine(bytes.toString("utf8"))

  if (!entry || entry.type === "session") return undefined
  return toLine(entry)
}

function toLine(entry: RawEntry): Line {
  const { id, parentId } = entry

  if (typeof id !== "string") throw new UnsupportedSessionFile()
  return {
    id,
    parentId: typeof parentId === "string" ? parentId : null,
    entry: entry as unknown as SessionEntry,
  }
}

function checkHeader(bytes: Buffer): boolean {
  const header = parseEntryLine(bytes.toString("utf8"))

  if (!header) return false
  if (
    header.type !== "session" ||
    typeof header.id !== "string" ||
    typeof header.version !== "number" ||
    header.version < CURRENT_SESSION_VERSION
  )
    throw new UnsupportedSessionFile()
  return true
}

async function readLines(
  path: string,
  info: Stats,
  from?: JsonlMark,
): Promise<{ lines: Line[]; mark: JsonlMark | undefined } | undefined> {
  const lines: Line[] = []
  let started = from !== undefined
  const visit = (bytes: Buffer, offset: number) => {
    if (!started) started = checkHeader(bytes)
    else {
      const line = parseLine(bytes, offset)

      if (line) lines.push(line)
    }

    return true
  }
  const scan = await scanJsonl(path, info, visit, from)

  if (!scan) return undefined
  const { mark, rest } = scan
  const last = started && rest.length ? parseLine(rest, mark.offset) : undefined

  if (!started) throw new UnsupportedSessionFile()
  if (last) lines.push(last)
  return { lines, mark: last ? undefined : mark }
}

async function readWhole(path: string, info: Stats): Promise<DiskTranscript> {
  const transcript = new DiskTranscript()

  try {
    const read = await readLines(path, info)

    transcript.append(currentBranch(read?.lines ?? []))
    transcript.mark = read?.mark
    return transcript
  } catch (error) {
    if (!(error instanceof UnsupportedSessionFile)) throw error
  }
  const migrated = new DiskTranscript()
  const branch = SessionManager.open(path).getBranch()

  migrated.append(branch.map((entry) => ({ id: entry.id, parentId: entry.parentId, entry })))
  return migrated
}

async function readFollowing(
  path: string,
  info: Stats,
  transcript: DiskTranscript,
): Promise<DiskTranscript | undefined> {
  if (!transcript.mark) return undefined
  const read = await readLines(path, info, transcript.mark).catch((error: unknown) => {
    if (error instanceof UnsupportedSessionFile) return undefined
    throw error
  })

  if (!read || !transcript.follows(read.lines)) return undefined
  transcript.append(read.lines)
  transcript.mark = read.mark
  return transcript
}

export class DiskTranscripts {
  private readonly cache = new Map<string, DiskTranscript>()

  async read(path: string): Promise<FullRead>
  async read(path: string, known: string | undefined): Promise<DiskRead>
  async read(path: string, known?: string): Promise<DiskRead> {
    const info = await stat(path)
    const version = versionOf(info)

    if (known === version) return { unchanged: true }
    const cached = this.cache.get(path)

    this.cache.delete(path)
    if (cached?.view?.version === version) {
      this.cache.set(path, cached)
      return cached.view
    }
    const transcript =
      (cached && (await readFollowing(path, info, cached))) ?? (await readWhole(path, info))
    const view = transcript.publish(version)

    this.cache.set(path, transcript)
    this.trim()
    return view
  }

  async load(
    path: string,
    { items, stored }: FullRead,
    from: number,
    to: number,
  ): Promise<TranscriptItem[]> {
    const slice = items.slice(from, to)

    if (!slice.some((item) => stored.has(item))) return slice
    const file = await open(path, "r")

    try {
      return await Promise.all(
        slice.map(async (item) => {
          const at = stored.get(item)

          if (!at) return item
          const bytes = await readRange(file, at.offset, at.length)
          return restoreTool(item as ToolTranscriptItem, at, bytes)
        }),
      )
    } finally {
      await file.close()
    }
  }

  private trim(): void {
    let total = 0

    for (const { bytes } of this.cache.values()) total += bytes

    for (const [path, { bytes }] of this.cache) {
      if (this.cache.size <= 1 || (this.cache.size <= MAX_CACHED && total <= MAX_CACHED_BYTES))
        return
      this.cache.delete(path)
      total -= bytes
    }
  }
}

function restoreTool(item: ToolTranscriptItem, stored: Stored, bytes: Buffer): ToolTranscriptItem {
  const entry = parseEntryLine(bytes.toString("utf8")) as SessionEntry | undefined

  if (
    entry?.type !== "message" ||
    entry.id !== stored.entryId ||
    entry.message.role !== "toolResult"
  )
    return { ...item, truncated: true }
  const { toolCallId: id, toolName: name } = entry.message
  return toToolItem(entry.message, { id, name, arguments: toolCallArguments(item.input) }, id)
}
