import type { Stats } from "node:fs"
import { open, type FileHandle } from "node:fs/promises"

const CHUNK_BYTES = 1024 * 1024
const TAIL_BYTES = 1024
const NEWLINE = 0x0a

export interface JsonlMark {
  ino: number
  offset: number
  tail: Buffer
}

export interface JsonlScan {
  mark: JsonlMark
  rest: Buffer
}

export type JsonlVisitor = (line: Buffer, offset: number) => boolean

export async function readRange(file: FileHandle, offset: number, length: number): Promise<Buffer> {
  const buffer = Buffer.allocUnsafe(length)
  let filled = 0

  while (filled < length) {
    const { bytesRead } = await file.read(buffer, filled, length - filled, offset + filled)

    if (bytesRead === 0) break
    filled += bytesRead
  }

  return buffer.subarray(0, filled)
}

async function continues(file: FileHandle, info: Stats, from: JsonlMark): Promise<boolean> {
  if (info.ino !== from.ino || info.size <= from.offset) return false
  const { length } = from.tail
  return from.tail.equals(await readRange(file, from.offset - length, length))
}

export async function scanJsonl(
  path: string,
  info: Stats,
  visit: JsonlVisitor,
  from?: JsonlMark,
): Promise<JsonlScan | undefined> {
  const file = await open(path, "r")

  try {
    if (from && !(await continues(file, info, from))) return undefined
    let position = from?.offset ?? 0
    let offset = position
    let carry: Buffer[] = []
    const buffer = Buffer.allocUnsafe(Math.min(CHUNK_BYTES, Math.max(0, info.size - position)))

    while (position < info.size) {
      const wanted = Math.min(buffer.length, info.size - position)
      const { bytesRead } = await file.read(buffer, 0, wanted, position)

      if (bytesRead === 0) break
      const chunk = buffer.subarray(0, bytesRead)
      let start = 0

      for (let end = chunk.indexOf(NEWLINE); end >= 0; end = chunk.indexOf(NEWLINE, start)) {
        const piece = chunk.subarray(start, end)
        const line = carry.length ? Buffer.concat([...carry, piece]) : piece

        carry = []
        if (!visit(line, offset)) return undefined
        start = end + 1
        offset = position + start
      }

      if (start < bytesRead) carry.push(Buffer.from(chunk.subarray(start)))
      position += bytesRead
    }

    const length = Math.min(TAIL_BYTES, offset)
    const tail = await readRange(file, offset - length, length)
    return { mark: { ino: info.ino, offset, tail }, rest: Buffer.concat(carry) }
  } finally {
    await file.close()
  }
}
