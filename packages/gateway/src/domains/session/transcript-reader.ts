import type { SessionTranscriptPage, TranscriptItem } from "@piggy/protocol"
import { SessionNotFoundError } from "../../core/runtime-types.js"
import { DiskTranscripts } from "./disk-transcripts.js"
import {
  lightTranscriptImages,
  pageRange,
  rangePage,
  transcriptPage,
  type TranscriptCursor,
} from "./transcript-page.js"
import type { PiHostSession } from "./session-runtime.js"

interface TranscriptSource {
  live(sessionId: string): Pick<PiHostSession, "historyTranscript" | "sync"> | undefined
  findPath(sessionId: string): Promise<string | undefined>
  ownsTurn(sessionId: string, entryId: string): boolean
}

export class TranscriptReader {
  private readonly disk = new DiskTranscripts()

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

    const path = await this.path(sessionId)
    const read = await this.disk.read(path, cursor.known)

    if ("unchanged" in read) return read
    const { items, timings, version, unfinishedEntry } = read
    const range = pageRange(items, cursor)
    const externalTurn =
      unfinishedEntry !== undefined && !this.source.ownsTurn(sessionId, unfinishedEntry)
    return rangePage(
      items,
      range,
      sessionId,
      { timings, version, externalTurn },
      await this.disk.load(path, read, range.from, range.to),
    )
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

    if (live) return live.historyTranscript().items.find((item) => item.id === itemId)
    const path = await this.path(sessionId)
    const read = await this.disk.read(path)
    const index = read.items.findIndex((item) => item.id === itemId)

    return index < 0 ? undefined : (await this.disk.load(path, read, index, index + 1))[0]
  }

  private async path(sessionId: string): Promise<string> {
    const path = await this.source.findPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    return path
  }
}
