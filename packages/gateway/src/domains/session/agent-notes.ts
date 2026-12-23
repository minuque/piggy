import type { AgentSession, AgentSessionEvent } from "@earendil-works/pi-coding-agent"

export interface AgentNote {
  customType: string
  content: string
  details: Record<string, unknown>
}

export interface AgentNotesHost {
  canFlush(): boolean
  run(operation: () => Promise<void>): Promise<void>
  recallQueue(): void
  failed(error: unknown): void
  changed(): void
}

type NotesSession = Pick<
  AgentSession,
  "isIdle" | "isStreaming" | "sendCustomMessage" | "waitForIdle"
>

export class AgentNotes {
  private waiting: { note: AgentNote; wake: boolean }[] = []
  private steered: AgentNote[] = []

  constructor(
    private readonly session: NotesSession,
    private readonly host: AgentNotesHost,
  ) {}

  hasPending(): boolean {
    return this.waiting.length > 0 || this.steered.length > 0
  }

  willWake(): boolean {
    return this.waiting.some((item) => item.wake)
  }

  async add(note: AgentNote, steer: boolean): Promise<void> {
    if (!steer || !this.session.isStreaming) {
      this.waiting.push({ note, wake: true })
      this.flush()
      return
    }

    this.steered.push(note)
    await this.session.sendCustomMessage(
      { ...note, display: true },
      { triggerTurn: true, deliverAs: "steer" },
    )
  }

  observe(event: AgentSessionEvent): void {
    if (event.type !== "message_end" || event.message.role !== "custom") return
    const { details } = event.message

    this.steered = this.steered.filter((note) => note.details !== details)
  }

  settle(aborted: boolean): void {
    if (!this.steered.length) return
    this.host.recallQueue()
    this.waiting.unshift(...this.steered.map((note) => ({ note, wake: !aborted })))
    this.steered = []
  }

  hush(): void {
    for (const item of this.waiting) item.wake = false
  }

  withdraw(customType: string): AgentNote[] {
    const notes = [...this.steered, ...this.waiting.map((item) => item.note)].filter(
      (note) => note.customType === customType,
    )

    if (this.steered.some((note) => note.customType === customType)) this.host.recallQueue()
    this.steered = this.steered.filter((note) => note.customType !== customType)
    this.waiting = this.waiting.filter((item) => item.note.customType !== customType)
    return notes
  }

  flush(): void {
    if (!this.waiting.length || !this.host.canFlush() || !this.session.isIdle) return
    const batch = this.waiting
    this.waiting = []
    const wake = batch.some((item) => item.wake)

    void this.host
      .run(async () => {
        for (const [index, { note }] of batch.entries())
          await this.session.sendCustomMessage(
            { ...note, display: true },
            { triggerTurn: wake && index === batch.length - 1 },
          )
        await this.session.waitForIdle()
      })
      .catch((error: unknown) => this.host.failed(error))
      .finally(() => this.host.changed())
  }
}
