import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import {
  SUBAGENT_ENTRY,
  SUBAGENT_REPLY_TOOL,
  type SubagentInfo,
  type SubagentSpec,
} from "@piggy/protocol"

export type TurnOutcome = Pick<SubagentInfo, "outcome" | "error">

export interface SubagentTurn extends TurnOutcome {
  text?: string
  result?: Record<string, unknown>
}

export interface CutText {
  text: string
  omitted: number
}

export const INTERRUPTED = "The run was interrupted before it finished."

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value)

export function parseSubagentEntry(
  data: unknown,
  sessionId: string,
): { name: string; spec?: SubagentSpec } | undefined {
  if (!isRecord(data)) return undefined
  if (data.sessionId !== undefined && data.sessionId !== sessionId) return undefined
  const name = data.name ?? data.agent

  if (typeof name !== "string" || !name) return undefined
  if (typeof data.sessionId !== "string" || typeof data.parentSessionId !== "string")
    return { name }
  return { name, spec: data as unknown as SubagentSpec }
}

export function readSubagentSpec(
  entries: readonly SessionEntry[],
  sessionId: string,
): SubagentSpec | undefined {
  for (const entry of entries) {
    if (entry.type !== "custom" || entry.customType !== SUBAGENT_ENTRY) continue
    const spec = parseSubagentEntry(entry.data, sessionId)?.spec

    if (spec) return spec
  }

  return undefined
}

export function messageOutcome(message: Record<string, unknown>): TurnOutcome | undefined {
  const error = typeof message.errorMessage === "string" ? message.errorMessage : ""

  switch (message.role) {
    case "assistant":
      if (message.stopReason === "error")
        return { outcome: "failed", error: error || "The model request failed." }
      if (message.stopReason === "aborted") return { outcome: "stopped" }
      return message.stopReason === "toolUse"
        ? { outcome: "failed", error: INTERRUPTED }
        : { outcome: "idle" }
    case "toolResult":
      return message.toolName === SUBAGENT_REPLY_TOOL && message.isError !== true
        ? { outcome: "idle" }
        : { outcome: "failed", error: INTERRUPTED }
    case "user":
      return { outcome: "failed", error: INTERRUPTED }
    default:
      return undefined
  }
}

export function assistantText(content: readonly { type: string; text?: string }[]): string {
  return content
    .flatMap((part) => (part.type === "text" && part.text ? [part.text] : []))
    .join("\n")
    .trim()
}

export function readSubagentTurn(branch: readonly SessionEntry[]): SubagentTurn {
  const accepted = new Set<string>()
  let last: TurnOutcome | undefined
  let text = ""
  let result: Record<string, unknown> | undefined

  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const entry = branch[index]!

    if (entry.type !== "message") continue
    const { message } = entry

    last ??= messageOutcome(message as unknown as Record<string, unknown>)

    if (message.role === "toolResult" && message.toolName === SUBAGENT_REPLY_TOOL)
      if (!message.isError) accepted.add(message.toolCallId)

    if (message.role === "user") break

    if (message.role !== "assistant") continue
    text ||= assistantText(message.content)
    const reply = message.content.find((part) => part.type === "toolCall" && accepted.has(part.id))

    if (reply?.type === "toolCall") result ??= reply.arguments as Record<string, unknown>
  }

  return {
    ...(last ?? { outcome: "idle" }),
    ...(text ? { text } : {}),
    ...(result ? { result } : {}),
  }
}

export function forkPoint(branch: readonly SessionEntry[]): string | undefined {
  const answered = new Set<string>()

  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const entry = branch[index]!

    if (entry.type !== "message") continue
    const { message } = entry

    if (message.role === "toolResult") answered.add(message.toolCallId)

    if (message.role !== "assistant") continue
    const open = message.content.some((part) => part.type === "toolCall" && !answered.has(part.id))

    return open ? (entry.parentId ?? undefined) : branch.at(-1)!.id
  }

  return branch.at(-1)?.id
}

export function cutText(text: string, limit: number): CutText {
  return text.length > limit
    ? { text: text.slice(0, limit), omitted: text.length - limit }
    : { text, omitted: 0 }
}
