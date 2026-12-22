import { stat } from "node:fs/promises"
import { SessionManager } from "@earendil-works/pi-coding-agent"
import type { TranscriptItem, TurnTiming } from "@piggy/protocol"
import { TranscriptProjection } from "./transcript.js"
import { readTurnTimings } from "./turn-timing.js"
import { unfinishedTurnEntry } from "./turn-state.js"

const MAX_CACHED = 6
const MAX_CACHED_BYTES = 24 * 1024 * 1024

type Projected = { items: TranscriptItem[]; timings: TurnTiming[] }

type FullRead = { version: string; unfinishedEntry: string | undefined } & Projected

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

  return chars * 2
}

function estimateProjectedBytes(value: Projected): number {
  let bytes = 256

  for (const item of value.items) bytes += estimateItemBytes(item)
  return bytes
}

export async function fileVersion(path: string): Promise<string> {
  const { mtimeMs, size } = await stat(path)
  return `${mtimeMs}:${size}`
}

export class DiskTranscripts {
  private readonly cache = new Map<
    string,
    { version: string; value: Projected; unfinishedEntry: string | undefined; bytes: number }
  >()
  private totalBytes = 0

  async read(path: string): Promise<FullRead>
  async read(path: string, known: string | undefined): Promise<DiskRead>
  async read(path: string, known?: string): Promise<DiskRead> {
    const version = await fileVersion(path)
    const cached = this.cache.get(path)

    if (cached) {
      this.totalBytes -= cached.bytes
      this.cache.delete(path)
    }

    if (known === version) {
      if (cached?.version === version) {
        this.cache.set(path, cached)
        this.totalBytes += cached.bytes
      }

      return { unchanged: true }
    }

    if (cached?.version === version) {
      this.cache.set(path, cached)
      this.totalBytes += cached.bytes
      return { version, unfinishedEntry: cached.unfinishedEntry, ...cached.value }
    }

    const entries = SessionManager.open(path).getBranch()
    const value = {
      items: new TranscriptProjection().transcript(entries),
      timings: readTurnTimings(entries),
    }
    const unfinishedEntry = unfinishedTurnEntry(entries)?.id
    const bytes = estimateProjectedBytes(value)

    this.cache.set(path, { version, value, unfinishedEntry, bytes })
    this.totalBytes += bytes

    while (
      this.cache.size > 1 &&
      (this.cache.size > MAX_CACHED || this.totalBytes > MAX_CACHED_BYTES)
    ) {
      const oldestKey = this.cache.keys().next().value

      if (oldestKey === undefined) break
      const oldest = this.cache.get(oldestKey)

      if (oldest) this.totalBytes -= oldest.bytes
      this.cache.delete(oldestKey)
    }

    return { version, unfinishedEntry, ...value }
  }
}
