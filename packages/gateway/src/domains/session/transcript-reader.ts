import type { SessionTranscriptPage, TranscriptItem } from "@piggy/protocol"
import { SessionNotFoundError } from "../../core/runtime-types.js"
import { DiskTranscripts } from "./disk-transcripts.js"
import {
  lightTranscript,
  lightTranscriptImages,
  transcriptPage,
  type TranscriptCursor,
} from "./transcript-page.js"
import type { PiHostSession } from "./session-runtime.js"

interface TranscriptSource {
  live(sessionId: string): Pick<PiHostSession, "historyTranscript" | "sync"> | undefined
  findPath(sessionId: string): Promise<string | undefined>
  ownsTurn(sessionId: string, entryId: string): boolean
}

const MAX_LIGHT_CACHE = 6

export class TranscriptReader {
  private readonly disk = new DiskTranscripts()
  private readonly lightCache = new Map<string, { version: string; items: TranscriptItem[] }>()

  constructor(private readonly source: TranscriptSource) {}

  async page(sessionId: string, cursor: TranscriptCursor = {}): Promise<SessionTranscriptPage> {
    const live = this.source.live(sessionId)

    if (live && (await live.sync())) {
      const full = live.historyTranscript()
      return transcriptPage(full.items, cursor, sessionId, {
        timings: full.timings,
        externalTurn: false,
      })
    }

    const read = await this.disk.read(await this.path(sessionId), cursor.known)

    if ("unchanged" in read) return read
    const externalTurn =
      read.unfinishedEntry !== undefined && !this.source.ownsTurn(sessionId, read.unfinishedEntry)
    return transcriptPage(
      this.lightItems(sessionId, read.version, read.items),
      cursor,
      sessionId,
      { timings: read.timings, version: read.version, externalTurn },
      true,
    )
  }

  private lightItems(
    sessionId: string,
    version: string,
    items: readonly TranscriptItem[],
  ): TranscriptItem[] {
    const cached = this.lightCache.get(sessionId)
    const entry =
      cached?.version === version
        ? cached
        : { version, items: lightTranscript(items, { sessionId }) }

    this.lightCache.delete(sessionId)
    this.lightCache.set(sessionId, entry)

    while (this.lightCache.size > MAX_LIGHT_CACHE) {
      const oldest = this.lightCache.keys().next().value

      if (oldest === undefined) break
      this.lightCache.delete(oldest)
    }

    return entry.items
  }

  async item(sessionId: string, itemId: string): Promise<TranscriptItem | undefined> {
    const found = await this.rawItem(sessionId, itemId)
    return found ? lightTranscriptImages(found, sessionId) : undefined
  }

  async image(
    sessionId: string,
    itemId: string,
    index: number,
  ): Promise<{ buffer: Buffer; mimeType: string } | undefined> {
    if (!Number.isInteger(index) || index < 0) return undefined
    const found = await this.rawItem(sessionId, itemId)

    if (!found) return undefined
    const content =
      found.role === "user" || found.role === "tool"
        ? found.content
        : found.role === "system" && found.event.kind === "extension_message"
          ? found.event.content
          : undefined
    const part = content?.[index]

    if (!part || part.type !== "image" || !/^image\/[\w.+-]+$/i.test(part.mimeType))
      return undefined
    const payload = part.data.startsWith("data:")
      ? part.data.slice(part.data.indexOf(",") + 1)
      : part.data
    return { buffer: Buffer.from(payload, "base64"), mimeType: part.mimeType }
  }

  private async rawItem(sessionId: string, itemId: string): Promise<TranscriptItem | undefined> {
    const live = this.source.live(sessionId)
    const full = live ? live.historyTranscript() : await this.disk.read(await this.path(sessionId))
    return full.items.find((item) => item.id === itemId)
  }

  private async path(sessionId: string): Promise<string> {
    const path = await this.source.findPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    return path
  }
}
