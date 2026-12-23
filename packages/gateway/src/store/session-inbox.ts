import { readFile } from "node:fs/promises"
import type { A2aInbox } from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic } from "../infra/piggy-file.js"

export function sessionInboxFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("session-inbox.json", sessionDir, piggyHome)
}

const isInbox = (value: unknown): value is A2aInbox => value === "open" || value === "replies"

export class SessionInboxStore {
  private loaded: Promise<Map<string, A2aInbox>> | undefined
  private queue: Promise<unknown> = Promise.resolve()

  constructor(readonly path: string) {}

  async read(): Promise<ReadonlyMap<string, A2aInbox>> {
    return this.load()
  }

  set(sessionId: string, inbox: A2aInbox): Promise<void> {
    return this.update((inboxes) => {
      if (inboxes.get(sessionId) === inbox) return false
      inboxes.set(sessionId, inbox)
      return true
    })
  }

  remove(sessionId: string): Promise<void> {
    return this.update((inboxes) => inboxes.delete(sessionId))
  }

  private update(change: (inboxes: Map<string, A2aInbox>) => boolean): Promise<void> {
    const run = this.queue.then(async () => {
      const next = new Map(await this.load())

      if (!change(next)) return
      await writeJsonAtomic(this.path, { version: 1, inboxes: Object.fromEntries(next) })
      this.loaded = Promise.resolve(next)
    })

    this.queue = run.catch(() => undefined)
    return run
  }

  private load(): Promise<Map<string, A2aInbox>> {
    this.loaded ??= this.parse().catch((error: unknown) => {
      this.loaded = undefined
      throw error
    })
    return this.loaded
  }

  private async parse(): Promise<Map<string, A2aInbox>> {
    const text = await readFile(this.path, "utf8").catch((error: NodeJS.ErrnoException) => {
      if (error.code === "ENOENT") return undefined
      throw error
    })

    if (text === undefined) return new Map()
    const { version, inboxes } = JSON.parse(text) as { version?: unknown; inboxes?: unknown }

    if (version !== 1 || typeof inboxes !== "object" || inboxes === null)
      throw new Error(`Session inboxes are corrupted: ${this.path}`)
    return new Map(
      Object.entries(inboxes).filter((item): item is [string, A2aInbox] => isInbox(item[1])),
    )
  }
}
