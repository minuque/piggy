import { closeSync, existsSync, fstatSync, openSync, readSync } from "node:fs"
import type { SessionManager } from "@earendil-works/pi-coding-agent"

const NEWLINE = 0x0a

export function completeLength(path: string): number {
  if (!existsSync(path)) return 0
  const file = openSync(path, "r")

  try {
    const { size } = fstatSync(file)
    const last = Buffer.alloc(1)

    return size > 0 && readSync(file, last, 0, 1, size - 1) === 1 && last[0] === NEWLINE ? size : 0
  } finally {
    closeSync(file)
  }
}

export type ForeignAppend = "none" | "metadata" | "message"

export class ExternalAppendCheck {
  constructor(
    private readonly manager: SessionManager,
    private offset = 0,
  ) {}

  take(): ForeignAppend {
    let found: ForeignAppend = "none"

    for (const line of this.appendedLines()) {
      const entry = parse(line)

      if (!entry?.id || entry.type === "session" || this.manager.getEntry(entry.id)) continue
      if (entry.type === "message") return "message"
      found = "metadata"
    }

    return found
  }

  private appendedLines(): string[] {
    const path = this.manager.getSessionFile()

    if (!path || !existsSync(path)) return []
    const file = openSync(path, "r")

    try {
      const { size } = fstatSync(file)

      if (size < this.offset) this.offset = 0
      const buffer = Buffer.alloc(size - this.offset)
      let filled = 0

      while (filled < buffer.length) {
        const count = readSync(file, buffer, filled, buffer.length - filled, this.offset + filled)

        if (count === 0) break
        filled += count
      }

      const end = buffer.subarray(0, filled).lastIndexOf(NEWLINE) + 1

      this.offset += end
      return buffer.toString("utf8", 0, end).split("\n")
    } finally {
      closeSync(file)
    }
  }
}

function parse(line: string): { id?: string; type?: string } | undefined {
  if (!line.trim()) return undefined

  try {
    return JSON.parse(line) as { id?: string; type?: string }
  } catch {
    return undefined
  }
}
