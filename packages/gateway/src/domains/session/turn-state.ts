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

export function isAsking(branch: readonly SessionEntry[]): boolean {
  const answered = new Set<string>()

  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const entry = branch[index]!

    if (entry.type !== "message") continue
    const { message } = entry

    if (message.role === "toolResult") answered.add(message.toolCallId)
    else if (message.role === "assistant")
      return message.content.some(
        (part) => part.type === "toolCall" && part.name === ASK_TOOL && !answered.has(part.id),
      )
    else return false
  }

  return false
}
