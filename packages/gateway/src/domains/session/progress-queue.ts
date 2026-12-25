import type { TranscriptProgress } from "@piggy/protocol"
import type { MessageUpdate, TranscriptProjection } from "./transcript.js"

const COALESCE_MS = 16

type Streaming = Extract<TranscriptProgress, { type: "item_updated" | "assistant_delta" }>

type Pending = { progress: Streaming } | { update: MessageUpdate }

function merge(last: Streaming, next: Streaming): Streaming | undefined {
  if (last.type === "assistant_delta" && next.type === "assistant_delta")
    return last.messageId === next.messageId &&
      last.contentIndex === next.contentIndex &&
      last.kind === next.kind
      ? { ...last, delta: last.delta + next.delta }
      : undefined
  return last.type === "item_updated" &&
    next.type === "item_updated" &&
    last.item.id === next.item.id
    ? next
    : undefined
}

export class ProgressQueue {
  private pending: Pending[] = []
  private timer: ReturnType<typeof setTimeout> | undefined

  constructor(
    private readonly projection: Pick<TranscriptProjection, "progress" | "textDelta">,
    private readonly emit: (progress: TranscriptProgress) => void,
  ) {}

  update(event: MessageUpdate): void {
    const waiting = this.pending.find((item) => "update" in item)

    if (waiting) {
      waiting.update = event
      return
    }
    const delta = this.projection.textDelta(event)

    if (delta) this.push(delta)
    else this.pending.push({ update: event })
    this.schedule()
  }

  settle(): void {
    if (!this.pending.some((item) => "update" in item)) return
    this.pending = this.pending.flatMap((item): Pending[] => {
      if (!("update" in item)) return [item]
      const progress = this.projection.progress(item.update)
      return progress?.type === "item_updated" || progress?.type === "assistant_delta"
        ? [{ progress }]
        : []
    })
  }

  forward(progress: TranscriptProgress): void {
    if (progress.type === "item_updated" || progress.type === "assistant_delta") {
      this.push(progress)
      this.schedule()
      return
    }

    this.flush()
    this.emit(progress)
  }

  flush(): void {
    this.settle()
    const { pending } = this

    this.clear()
    for (const item of pending) if ("progress" in item) this.emit(item.progress)
  }

  clear(): void {
    clearTimeout(this.timer)
    this.timer = undefined
    this.pending = []
  }

  private push(progress: Streaming): void {
    const last = this.pending.at(-1)
    const merged = last && "progress" in last ? merge(last.progress, progress) : undefined

    if (merged) this.pending[this.pending.length - 1] = { progress: merged }
    else this.pending.push({ progress })
  }

  private schedule(): void {
    this.timer ??= setTimeout(() => {
      this.timer = undefined
      this.flush()
    }, COALESCE_MS)
  }
}
