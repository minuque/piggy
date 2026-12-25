import type { EventBus, SessionEntry } from "@earendil-works/pi-coding-agent"
import {
  SUGGESTION_CHANNEL,
  SUGGESTION_TEXT_MAX,
  type PromptSuggestion,
  type SuggestionRequest,
} from "@piggy/protocol"

export interface PromptSuggestionsHost {
  branch(): readonly SessionEntry[]
  changed(): void
}

function finishedReply(branch: readonly SessionEntry[]): string | undefined {
  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const entry = branch[index]!

    if (entry.type !== "message") continue
    const { message } = entry
    return message.role === "assistant" && message.stopReason === "stop" ? entry.id : undefined
  }

  return undefined
}

export class PromptSuggestions {
  private suggestion: PromptSuggestion | undefined
  private pending: AbortController | undefined

  constructor(
    private readonly sessionId: string,
    private readonly host: PromptSuggestionsHost,
    private readonly events?: EventBus,
  ) {}

  current(): PromptSuggestion | undefined {
    return this.suggestion
  }

  request(): void {
    this.clear()
    const id = finishedReply(this.host.branch())

    if (!id || !this.events) return
    const controller = new AbortController()
    this.pending = controller
    this.events.emit(SUGGESTION_CHANNEL, {
      sessionId: this.sessionId,
      signal: controller.signal,
      respond: (text) => {
        if (this.pending !== controller) return
        this.pending = undefined
        const clean = text.trim()

        if (!clean || clean.length > SUGGESTION_TEXT_MAX) return
        if (finishedReply(this.host.branch()) !== id) return
        this.suggestion = { id, text: clean }
        this.host.changed()
      },
    } satisfies SuggestionRequest)
  }

  clear(): void {
    this.pending?.abort()
    this.pending = undefined
    this.suggestion = undefined
  }
}
