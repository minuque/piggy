import { open } from "node:fs/promises"

const CHUNK_SIZE = 256 * 1024
const MAX_LINE_BYTES = 2 * 1024 * 1024
const EDGE_BYTES = 512
const NEWLINE = 0x0a
const CARRIAGE_RETURN = 0x0d

export interface JsonlHandlers {
  line(line: Buffer, offset: number): void
  oversized(head: Buffer, tail: Buffer, offset: number): void
}

export class JsonlReader {
  private chunk: Buffer | undefined

  async read(path: string, start: number, end: number, handlers: JsonlHandlers): Promise<number> {
    const file = await open(path, "r")
    const chunk = (this.chunk ??= Buffer.allocUnsafe(CHUNK_SIZE))
    const line = new PendingLine()
    let position = start
    let lineOffset = start

    try {
      while (position < end) {
        const length = Math.min(chunk.length, end - position)
        const { bytesRead } = await file.read(chunk, 0, length, position)

        if (bytesRead <= 0) break
        const view = chunk.subarray(0, bytesRead)
        let cursor = 0

        for (;;) {
          const newline = view.indexOf(NEWLINE, cursor)

          if (newline < 0) {
            line.append(view.subarray(cursor))
            break
          }

          const stop =
            newline > cursor && view[newline - 1] === CARRIAGE_RETURN ? newline - 1 : newline
          line.emit(view.subarray(cursor, stop), lineOffset, handlers)
          cursor = newline + 1
          lineOffset = position + cursor
        }

        position += bytesRead
      }
    } finally {
      await file.close()
    }

    return lineOffset
  }
}

class PendingLine {
  private parts: Buffer[] = []
  private bytes = 0
  private edges: { head: Buffer; tail: Buffer } | undefined

  append(part: Buffer): void {
    if (part.length === 0) return
    this.bytes += part.length

    if (this.edges) {
      this.edges.tail = lastBytes(this.edges.tail, part)
      return
    }

    this.parts.push(Buffer.from(part))
    if (this.bytes <= MAX_LINE_BYTES) return
    const whole = Buffer.concat(this.parts, this.bytes)
    this.edges = {
      head: Buffer.from(whole.subarray(0, EDGE_BYTES)),
      tail: Buffer.from(whole.subarray(-EDGE_BYTES)),
    }
    this.parts = []
  }

  emit(last: Buffer, offset: number, handlers: JsonlHandlers): void {
    if (this.bytes === 0) {
      handlers.line(last, offset)
      return
    }

    this.append(last)
    if (this.edges) handlers.oversized(this.edges.head, this.edges.tail, offset)
    else handlers.line(Buffer.concat(this.parts, this.bytes), offset)
    this.parts = []
    this.bytes = 0
    this.edges = undefined
  }
}

function lastBytes(tail: Buffer, part: Buffer): Buffer {
  return Buffer.from(
    part.length >= EDGE_BYTES
      ? part.subarray(-EDGE_BYTES)
      : Buffer.concat([tail, part]).subarray(-EDGE_BYTES),
  )
}
