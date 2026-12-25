import type { ToolCall } from "@earendil-works/pi-ai"
import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import { ASK_TOOL, ASK_WITH_UI_TOOL, WAITING_TOOLS } from "@piggy/protocol"

type TurnMark = { open: boolean } | undefined

export function turnMark(entry: SessionEntry): TurnMark {
  if (entry.type !== "message") return undefined
  const { message } = entry

  switch (message.role) {
    case "user":
      return { open: true }
    case "toolResult":
      return { open: message.toolName !== ASK_TOOL }
    case "assistant":
      return { open: message.stopReason === "toolUse" }
    default:
      return undefined
  }
}

export function unfinishedTurnEntry(branch: readonly SessionEntry[]): SessionEntry | undefined {
  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const mark = turnMark(branch[index]!)

    if (mark) return mark.open ? branch[index] : undefined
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
          part.type === "toolCall" && WAITING_TOOLS.includes(part.name) && !answered.has(part.id),
      )
    else return undefined
  }

  return undefined
}

export function isAsking(branch: readonly SessionEntry[]): boolean {
  return pendingAsk(branch) !== undefined
}

function firstQuestion(
  args: ToolCall["arguments"] | undefined,
): { question?: unknown } | undefined {
  const questions: unknown = args?.questions
  return Array.isArray(questions) ? questions[0] : undefined
}

export function askedQuestion(branch: readonly SessionEntry[]): string | undefined {
  const call = pendingAsk(branch)

  if (!call) return undefined
  const asked = call.name === ASK_WITH_UI_TOOL ? call.arguments : firstQuestion(call.arguments)
  const question: unknown = asked?.question
  return typeof question === "string" && question.trim() ? question.trim() : undefined
}
