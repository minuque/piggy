import type { AgentSession } from "@earendil-works/pi-coding-agent"

export interface AgentNote {
  customType: string
  content: string
  details: Record<string, unknown>
}

export interface AgentNotesHost {
  canFlush(): boolean
  run(operation: () => Promise<void>): Promise<void>
  failed(error: unknown): void
  changed(): void
}

type NotesSession = Pick<AgentSession, "isIdle" | "sendCustomMessage" | "waitForIdle">

export class AgentNotes {
  private waiting: { note: AgentNote; wake: boolean }[] = []

  constructor(
    private readonly session: NotesSession,
    private readonly host: AgentNotesHost,
  ) {}

  hasPending(): boolean {
    return this.waiting.length > 0
  }

  willWake(): boolean {
    return this.waiting.some((item) => item.wake)
  }

  add(note: AgentNote): void {
    this.waiting.push({ note, wake: true })
    this.flush()
  }

  hush(): void {
    for (const item of this.waiting) item.wake = false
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
