import type { ToolCall } from "@earendil-works/pi-ai"
import type { SessionEntry, SessionMessageEntry } from "@earendil-works/pi-coding-agent"
import { ASK_TOOL } from "@piggy/protocol"

export function unfinishedTurnEntry(
  branch: readonly SessionEntry[],
): SessionMessageEntry | undefined {
  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const entry = branch[index]

    if (entry?.type !== "message") continue
    const message = entry.message

    if (message.role === "toolResult") return message.toolName === ASK_TOOL ? undefined : entry

    if (message.role === "user") return entry

    if (message.role === "assistant") return message.stopReason === "toolUse" ? entry : undefined
  }

  return undefined
}

export function pendingAsk(branch: readonly SessionEntry[]): ToolCall | undefined {
  const answered = new Set<string>()

  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const entry = branch[index]!

    if (entry.type !== "message") continue
    const { message } = entry

    if (message.role === "toolResult") answered.add(message.toolCallId)
    else if (message.role === "assistant")
      return message.content.find(
        (part): part is ToolCall =>
          part.type === "toolCall" && part.name === ASK_TOOL && !answered.has(part.id),
      )
    else return undefined
  }

  return undefined
}

export function isAsking(branch: readonly SessionEntry[]): boolean {
  return pendingAsk(branch) !== undefined
}

export function askedQuestion(branch: readonly SessionEntry[]): string | undefined {
  const questions: unknown = pendingAsk(branch)?.arguments?.questions

  if (!Array.isArray(questions)) return undefined
  const first: unknown = (questions[0] as { question?: unknown } | undefined)?.question
  return typeof first === "string" && first.trim() ? first.trim() : undefined
}
