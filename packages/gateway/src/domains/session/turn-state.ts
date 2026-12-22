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

export function turnStep(entry: SessionMessageEntry): { toolName?: string; at: number } {
  const { message } = entry
  const at = Date.parse(entry.timestamp)

  if (message.role === "toolResult") return { toolName: message.toolName, at }
  if (message.role !== "assistant") return { at }
  const call = message.content.filter((part) => part.type === "toolCall").at(-1)
  return { ...(call ? { toolName: call.name } : {}), at }
}
