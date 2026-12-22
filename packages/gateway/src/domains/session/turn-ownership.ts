import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { join } from "node:path"

export class TurnOwnership {
  private readonly known = new Map<string, string | undefined>()

  constructor(private readonly dir: string) {}

  owns(sessionId: string, entryId: string): boolean {
    return this.read(sessionId) === entryId
  }

  record(sessionId: string, entryId: string | undefined): void {
    if (this.read(sessionId) === entryId) return

    if (entryId === undefined) rmSync(this.file(sessionId), { force: true })
    else {
      mkdirSync(this.dir, { recursive: true })
      writeFileSync(this.file(sessionId), entryId)
    }

    this.known.set(sessionId, entryId)
  }

  private read(sessionId: string): string | undefined {
    if (!this.known.has(sessionId)) this.known.set(sessionId, this.load(sessionId))
    return this.known.get(sessionId)
  }

  private load(sessionId: string): string | undefined {
    try {
      return readFileSync(this.file(sessionId), "utf8")
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code === "ENOENT") return undefined
      throw error
    }
  }

  private file(sessionId: string): string {
    return join(this.dir, encodeURIComponent(sessionId))
  }
}
