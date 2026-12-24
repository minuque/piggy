import { randomUUID } from "node:crypto"
import type { AgentSession } from "@earendil-works/pi-coding-agent"
import type { QueuedAttachment, QueuedMessage, RestoredDraft } from "@piggy/protocol"
import {
  composePrompt,
  type AttachmentSink,
  type PromptImage,
  type StagedAttachment,
} from "./attachments.js"
import { GatewayError, SessionBusyError } from "../../core/runtime-types.js"

type Kind = QueuedMessage["kind"]

interface Entry {
  id: string
  kind: Kind
  text: string
  staged: StagedAttachment[]
  outgoing: string
  images: PromptImage[]
  piText: string | undefined
}

export interface QueueHost {
  canFlush(): boolean
  flush(text: string, images: PromptImage[]): Promise<void>
  changed(): void
  failed(error: unknown): void
}

type QueueSession = Pick<
  AgentSession,
  | "isStreaming"
  | "isIdle"
  | "steer"
  | "followUp"
  | "clearQueue"
  | "getSteeringMessages"
  | "getFollowUpMessages"
>

function meta(item: StagedAttachment): QueuedAttachment {
  return { id: item.id, name: item.name, mimeType: item.mimeType, size: item.size }
}

export class MessageQueue {
  private entries: Entry[] = []
  private chain: Promise<unknown> = Promise.resolve()
  private syncing = false
  private blocked = false
  private interrupting = false

  constructor(
    private readonly session: QueueSession,
    private readonly host: QueueHost,
    private readonly attachments?: AttachmentSink,
  ) {}

  hasPending(): boolean {
    return this.entries.length > 0 || this.interrupting
  }

  isInterrupting(): boolean {
    return this.interrupting
  }

  list(): QueuedMessage[] {
    if (!this.syncing) this.reconcile()
    return this.ordered().map((entry) => ({
      id: entry.id,
      kind: entry.kind,
      text: entry.text,
      attachments: entry.staged.map(meta),
      ...(entry.piText === undefined ? { held: true } : {}),
    }))
  }

  poke(): void {
    void this.run(() => {
      this.reconcile()
      return this.pump()
    }).catch((error: unknown) => this.host.failed(error))
  }

  add(kind: Kind, text: string, batch?: string): Promise<void> {
    return this.run(async () => {
      const staged = (batch ? this.attachments?.take(batch) : []) ?? []

      if (batch && !staged.length)
        throw new GatewayError(
          "invalid_request",
          `Attachment batch ${batch} is not staged or has expired`,
        )
      const composed = composePrompt(text, staged)
      const entry: Entry = {
        id: randomUUID(),
        kind,
        text,
        staged,
        outgoing: composed.text,
        images: composed.images,
        piText: undefined,
      }

      this.reconcile()
      this.entries.push(entry)
      this.blocked = false

      try {
        await this.pump()
      } catch (error) {
        this.entries = this.entries.filter((item) => item !== entry)
        if (batch) this.attachments?.restore(batch, staged)
        throw error
      }
    })
  }

  move(id: string, index: number): Promise<void> {
    return this.edit(id, (entry) => {
      if (entry.kind !== "follow_up")
        throw new GatewayError("invalid_request", "Only follow-up messages can be reordered")
      const follow = this.entries.filter((item) => item.kind === "follow_up" && item !== entry)
      const at = Math.max(0, Math.min(follow.length, Math.trunc(index)))

      follow.splice(at, 0, entry)
      this.entries = [...this.entries.filter((item) => item.kind === "steer"), ...follow]
    })
  }

  replace(id: string, text: string, keep: readonly string[], batch?: string): Promise<void> {
    return this.run(async () => {
      const entry = this.take(id)
      const added = (batch ? this.attachments?.take(batch) : []) ?? []

      if (batch && !added.length)
        throw new GatewayError(
          "invalid_request",
          `Attachment batch ${batch} is not staged or has expired`,
        )
      const staged = [...entry.staged.filter((item) => keep.includes(item.id)), ...added]

      if (!text.trim() && !staged.length) {
        if (batch) this.attachments?.restore(batch, added)
        throw new GatewayError("invalid_request", "Queued message cannot be empty")
      }
      const previous = { ...entry }
      const composed = composePrompt(text, staged)

      Object.assign(entry, {
        text,
        staged,
        outgoing: composed.text,
        images: composed.images,
        piText: undefined,
      })
      this.blocked = false

      try {
        await this.pump()
      } catch (error) {
        Object.assign(entry, previous, { piText: undefined })
        if (batch) this.attachments?.restore(batch, added)
        throw error
      }
    })
  }

  remove(id: string): Promise<void> {
    return this.edit(id, (entry) => {
      this.entries = this.entries.filter((item) => item !== entry)
    })
  }

  toSteer(id: string): Promise<void> {
    return this.edit(id, (entry) => {
      if (entry.kind !== "follow_up")
        throw new GatewayError("invalid_request", "Message is already a steer")
      this.entries = this.entries.filter((item) => item !== entry)
      this.entries.push({ ...entry, kind: "steer", piText: undefined })
    })
  }

  async interrupt(id: string, stop: () => Promise<void>): Promise<void> {
    const { target, wasBusy } = await this.run(async () => {
      const entry = this.take(id)

      if (entry.kind !== "follow_up")
        throw new GatewayError("invalid_request", "Cannot interrupt with a steer message")
      const busy = this.session.isStreaming || !this.session.isIdle || !this.host.canFlush()

      this.entries = this.entries.filter((item) => item !== entry)
      this.unsend()
      this.interrupting = true
      this.blocked = false
      this.host.changed()
      return { target: entry, wasBusy: busy }
    })

    try {
      if (wasBusy) await stop()
      this.dispatchEntry(target)
    } catch (error) {
      await this.run(async () => {
        this.entries.unshift(target)
        this.host.changed()
      })
      this.interrupting = false
      this.poke()
      throw error
    } finally {
      this.interrupting = false
    }
  }

  drain(batch?: string): Promise<RestoredDraft | undefined> {
    return this.run(async () => {
      this.reconcile()
      this.syncing = true
      this.session.clearQueue()
      this.syncing = false
      const all = this.ordered()

      this.entries = []
      this.blocked = false

      if (!all.length) return undefined
      this.host.changed()
      return this.restore(all, batch)
    })
  }

  recall(): void {
    this.reconcile()
    this.unsend()
  }

  private unsend(): void {
    this.syncing = true
    this.session.clearQueue()
    this.syncing = false
    for (const entry of this.entries) entry.piText = undefined
  }

  private edit(id: string, change: (entry: Entry) => void): Promise<void> {
    return this.run(async () => {
      change(this.take(id))
      this.blocked = false
      await this.pump()
    })
  }

  private take(id: string): Entry {
    this.reconcile()
    const entry = this.entries.find((item) => item.id === id)

    if (!entry) throw new GatewayError("not_found", `Queued message ${id} was already delivered`)
    return entry
  }

  private run<T>(operation: () => Promise<T>): Promise<T> {
    const next = this.chain.then(operation)

    this.chain = next.catch(() => undefined)
    return next
  }

  private ordered(): Entry[] {
    return [
      ...this.entries.filter((entry) => entry.kind === "steer"),
      ...this.entries.filter((entry) => entry.kind === "follow_up"),
    ]
  }

  private piQueue(kind: Kind): readonly string[] {
    return kind === "steer"
      ? this.session.getSteeringMessages()
      : this.session.getFollowUpMessages()
  }

  private reconcile(): void {
    for (const kind of ["steer", "follow_up"] as const) {
      const live = [...this.piQueue(kind)]

      this.entries = this.entries.filter((entry) => {
        if (entry.kind !== kind || entry.piText === undefined) return true
        const at = live.indexOf(entry.piText)

        if (at < 0) return false
        live.splice(at, 1)
        return true
      })

      for (const text of live)
        this.entries.push({
          id: randomUUID(),
          kind,
          text,
          staged: [],
          outgoing: text,
          images: [],
          piText: text,
        })
    }
  }

  private inSync(): boolean {
    return (["steer", "follow_up"] as const).every((kind) => {
      const live = this.piQueue(kind)
      const mine = this.entries.filter((entry) => entry.kind === kind)
      const pushed = mine.filter((entry) => entry.piText !== undefined)
      const heldBeforePushed = mine.findIndex((entry) => entry.piText === undefined)

      return (
        pushed.length === live.length &&
        pushed.every((entry, index) => entry.piText === live[index]) &&
        (heldBeforePushed < 0 || heldBeforePushed >= pushed.length)
      )
    })
  }

  private async pump(): Promise<void> {
    if (this.interrupting) return
    if (!this.session.isStreaming) {
      this.flushWhenIdle()
      return
    }

    let changed = false

    this.syncing = true

    try {
      if (!this.inSync()) {
        this.session.clearQueue()
        for (const entry of this.entries) entry.piText = undefined
        changed = true
      }

      for (const entry of this.ordered()) {
        if (entry.piText !== undefined) continue
        await this.push(entry)
        changed = true
      }
    } finally {
      this.syncing = false
    }

    if (!this.session.isStreaming) {
      this.flushWhenIdle()
      return
    }

    if (changed) this.host.changed()
  }

  private async push(entry: Entry): Promise<void> {
    const disposition =
      entry.kind === "steer"
        ? await this.session.steer(entry.outgoing, entry.images.length ? entry.images : undefined)
        : await this.session.followUp(
            entry.outgoing,
            entry.images.length ? entry.images : undefined,
          )

    if (disposition === "handled") {
      this.entries = this.entries.filter((item) => item !== entry)
      return
    }

    const pushed = this.piQueue(entry.kind).at(-1)

    entry.piText = pushed
    if (pushed !== undefined) entry.outgoing = pushed
  }

  private flushWhenIdle(): void {
    if (this.session.getSteeringMessages().length || this.session.getFollowUpMessages().length)
      this.unsend()

    const next = this.ordered()[0]

    if (!next || this.blocked || !this.session.isIdle || !this.host.canFlush()) {
      if (next) this.host.changed()
      return
    }

    this.entries = this.entries.filter((entry) => entry !== next)
    this.host.changed()
    this.dispatchEntry(next)
  }

  private dispatchEntry(entry: Entry): void {
    this.host.flush(entry.outgoing, entry.images).catch((error: unknown) =>
      this.run(async () => {
        this.entries.unshift(entry)

        if (!(error instanceof SessionBusyError)) {
          this.blocked = true
          this.host.failed(error)
        }

        this.host.changed()
      }),
    )
  }

  private restore(entries: Entry[], batch?: string): RestoredDraft {
    const text = entries
      .map((entry) => entry.text.trim())
      .filter(Boolean)
      .join("\n\n")
    const staged = entries.flatMap((entry) => entry.staged)

    if (!staged.length || !this.attachments) return { text, attachments: [] }
    const target = batch ?? randomUUID()

    this.attachments.restore(
      target,
      staged.map((item) => ({ ...item, batch: target })),
    )
    return { text, attachmentBatch: target, attachments: staged.map(meta) }
  }
}
