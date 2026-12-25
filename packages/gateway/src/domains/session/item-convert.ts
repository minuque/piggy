import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import type {
  AssistantTranscriptItem,
  ContextHandoff,
  JsonValue,
  ShellTranscriptItem,
  SystemEvent,
  SystemTranscriptItem,
  Task,
  TaskTranscriptItem,
  ToolTranscriptItem,
  Usage,
  UserTranscriptItem,
} from "@piggy/protocol"
import { CONTEXT_HANDOFF_ENTRY } from "@piggy/protocol"
import { parsePiggyUiCard } from "./piggy-ui-card.js"

type AgentMessage = Extract<SessionEntry, { type: "message" }>["message"]

type UserMessage = Extract<AgentMessage, { role: "user" }>

export type AssistantMessage = Extract<AgentMessage, { role: "assistant" }>

type BashMessage = Extract<AgentMessage, { role: "bashExecution" }>

export type ToolResultMessage = Extract<AgentMessage, { role: "toolResult" }>

type ToolCall = Extract<AssistantMessage["content"][number], { type: "toolCall" }>

type PiUsage = AssistantMessage["usage"]

const count = (value: number | undefined) =>
  value === undefined || !Number.isFinite(value) ? undefined : Math.max(0, Math.floor(value))
const money = (value: number) => (Number.isFinite(value) ? Math.max(0, value) : 0)

export function toJsonValue(value: unknown, seen = new Set<object>()): JsonValue {
  if (value === null || typeof value === "string" || typeof value === "boolean") return value

  if (typeof value === "number") {
    if (!Number.isFinite(value)) throw new TypeError("Protocol JSON numbers must be finite")
    return value
  }

  if (typeof value !== "object") throw new TypeError(`Unsupported JSON value: ${typeof value}`)

  if (seen.has(value)) throw new TypeError("Protocol JSON values must not be circular")
  seen.add(value)

  try {
    if (Array.isArray(value)) return value.map((entry) => toJsonValue(entry, seen))
    const result: Record<string, JsonValue> = {}

    for (const [key, entry] of Object.entries(value)) result[key] = toJsonValue(entry, seen)
    return result
  } finally {
    seen.delete(value)
  }
}

export function sanitizeDetails(value: unknown, seen = new Set<object>()): JsonValue | undefined {
  if (value === null || typeof value === "string" || typeof value === "boolean") return value

  if (typeof value === "number") return Number.isFinite(value) ? value : String(value)

  if (typeof value === "bigint") return value.toString()

  if (value === undefined || typeof value === "function" || typeof value === "symbol")
    return undefined

  if (value instanceof Date) return value.toISOString()

  if (typeof value !== "object") return String(value)

  if (seen.has(value)) return "[Circular]"
  seen.add(value)

  try {
    if (Array.isArray(value)) return value.map((entry) => sanitizeDetails(entry, seen) ?? null)
    const result: Record<string, JsonValue> = {}

    for (const [key, entry] of Object.entries(value)) {
      const normalized = sanitizeDetails(entry, seen)

      if (normalized !== undefined) result[key] = normalized
    }

    return result
  } finally {
    seen.delete(value)
  }
}

function toUsage(usage: PiUsage | undefined): Usage | undefined {
  if (!usage) return undefined
  const reasoning = count((usage as { reasoning?: number }).reasoning)
  return {
    input: count(usage.input) ?? 0,
    output: count(usage.output) ?? 0,
    cacheRead: count(usage.cacheRead) ?? 0,
    cacheWrite: count(usage.cacheWrite) ?? 0,
    ...(reasoning === undefined ? {} : { reasoning }),
    totalTokens: count(usage.totalTokens) ?? 0,
    cost: {
      input: money(usage.cost.input),
      output: money(usage.cost.output),
      cacheRead: money(usage.cost.cacheRead),
      cacheWrite: money(usage.cost.cacheWrite),
      total: money(usage.cost.total),
    },
  }
}

type Media = { type: "text"; text: string } | { type: "image"; data: string; mimeType: string }

function toMedia(content: UserMessage["content"] | ToolResultMessage["content"]): Media[] {
  if (typeof content === "string") return [{ type: "text", text: content }]
  return content.flatMap((part): Media[] => {
    if (part.type === "text") return [{ type: "text", text: part.text }]

    if (part.type === "image") return [{ type: "image", data: part.data, mimeType: part.mimeType }]
    return []
  })
}

export function toShellItem(message: BashMessage, id: string): ShellTranscriptItem {
  return {
    id,
    role: "shell",
    command: message.command,
    output: message.output,
    status: "complete",
    ...(message.exitCode === undefined ? {} : { exitCode: message.exitCode }),
    ...(message.cancelled ? { cancelled: true } : {}),
    ...(message.truncated ? { truncated: true } : {}),
    ...(message.excludeFromContext ? { excludeFromContext: true } : {}),
    timestamp: message.timestamp,
  }
}

export function toUserItem(message: UserMessage, id: string): UserTranscriptItem {
  return { id, role: "user", content: toMedia(message.content), timestamp: message.timestamp }
}

export function toAssistantItem(
  message: AssistantMessage,
  id: string,
  completedAt?: number,
): AssistantTranscriptItem {
  const usage = toUsage(message.usage)
  const content = message.content.flatMap((part): AssistantTranscriptItem["content"] => {
    if (part.type === "text") return [{ type: "text", text: part.text }]

    if (part.type === "thinking")
      return [
        {
          type: "thinking",
          thinking: part.thinking,
          ...(part.redacted === undefined ? {} : { redacted: part.redacted }),
        },
      ]

    if (part.type === "toolCall")
      return [
        {
          type: "toolCall",
          toolCallId: part.id,
          toolName: part.name,
          input: toJsonValue(part.arguments),
        },
      ]
    return []
  })
  const common = {
    id,
    role: "assistant" as const,
    content,
    model: { provider: message.provider, id: message.model },
    ...(message.responseModel === undefined ? {} : { responseModel: message.responseModel }),
    ...(usage ? { usage } : {}),
    timestamp: message.timestamp,
    ...(completedAt !== undefined &&
    Number.isFinite(completedAt) &&
    completedAt >= message.timestamp
      ? { completedAt }
      : {}),
  }
  const errorMessage = message.errorMessage ? { errorMessage: message.errorMessage } : {}

  switch (message.stopReason) {
    case "stop":
    case "length":
    case "toolUse":
      return { ...common, status: "complete", stopReason: message.stopReason }
    case "error":
      return { ...common, status: "error", stopReason: "error", ...errorMessage }
    case "aborted":
      return { ...common, status: "aborted", stopReason: "aborted", ...errorMessage }
    default:
      return { ...common, status: "streaming" }
  }
}

export function toToolItem(
  message: ToolResultMessage,
  call: Pick<ToolCall, "id" | "name" | "arguments">,
  id: string,
): ToolTranscriptItem {
  if (message.toolCallId !== call.id || message.toolName !== call.name)
    throw new TypeError(`Tool result ${message.toolCallId} does not match tool call ${call.id}`)
  const details = sanitizeDetails(message.details)
  const usage = toUsage((message as { usage?: PiUsage }).usage)
  const common = {
    id,
    role: "tool" as const,
    toolCallId: call.id,
    toolName: call.name,
    input: toJsonValue(call.arguments),
    content: toMedia(message.content),
    ...(details === undefined ? {} : { details }),
    ...(usage ? { usage } : {}),
    timestamp: message.timestamp,
  }
  return message.isError
    ? { ...common, status: "error", isError: true }
    : { ...common, status: "complete", isError: false }
}

export function toolCallArguments(value: JsonValue): { [key: string]: JsonValue } {
  if (typeof value === "object" && value !== null && !Array.isArray(value)) return value
  return {}
}

export function indexToolCalls(
  content: AssistantMessage["content"],
  index: Map<string, JsonValue>,
): void {
  for (const part of content) {
    if (part.type !== "toolCall") continue

    try {
      index.set(part.id, toJsonValue(part.arguments))
    } catch {}
  }
}

const TASK_STATUSES = new Set(["queued", "running", "completed", "failed", "stopped"])

export function toTaskItem(
  details: unknown,
  id: string,
  timestamp: number,
): TaskTranscriptItem | undefined {
  const task = details as Partial<Task> | null | undefined

  if (
    !task ||
    typeof task !== "object" ||
    typeof task.id !== "string" ||
    typeof task.description !== "string" ||
    (task.kind !== "agent" && task.kind !== "bash") ||
    !TASK_STATUSES.has(String(task.status))
  )
    return undefined
  return { id, role: "task", task: sanitizeDetails(task) as unknown as Task, timestamp }
}

type CustomContent = Extract<SessionEntry, { type: "custom_message" }>["content"]

export function toExtensionMessage(
  customType: string,
  content: CustomContent,
  details?: unknown,
): SystemEvent {
  const card = parsePiggyUiCard(details)
  const subject = sanitizeDetails((details as { subject?: unknown } | null | undefined)?.subject)
  return {
    kind: "extension_message",
    customType,
    content: toMedia(content),
    ...(card ? { card } : {}),
    ...(subject === undefined ? {} : { subject }),
  }
}

export const COMMAND_ENTRY = "piggy.command"

function commandEvent(entry: SessionEntry): SystemEvent | undefined {
  if (entry.type !== "custom" || entry.customType !== COMMAND_ENTRY) return undefined
  const command = (entry.data as { command?: unknown } | undefined)?.command

  if (typeof command !== "string" || !command.trim()) return undefined
  return { kind: "command", command: command.trim() }
}

export function isHandoffEntry(entry: SessionEntry): boolean {
  return entry.type === "custom" && entry.customType === CONTEXT_HANDOFF_ENTRY
}

function handoffEvent(data: unknown): SystemEvent | undefined {
  const handoff = data as Partial<ContextHandoff> | null | undefined

  if (typeof handoff?.summary !== "string" || !handoff.summary.trim()) return undefined
  const tokensBefore = count(handoff.tokensBefore)
  return {
    kind: "context_handoff",
    summary: handoff.summary,
    ...(tokensBefore ? { tokensBefore } : {}),
  }
}

function systemEvent(entry: SessionEntry): SystemEvent | undefined {
  if (entry.type === "custom")
    return isHandoffEntry(entry) ? handoffEvent(entry.data) : commandEvent(entry)
  switch (entry.type) {
    case "compaction":
      if ((entry.details as { source?: unknown } | undefined)?.source === CONTEXT_HANDOFF_ENTRY)
        return undefined
      return { kind: "compaction", tokensBefore: entry.tokensBefore, summary: entry.summary }
    case "branch_summary":
      return { kind: "branch_summary", summary: entry.summary }
    case "custom_message":
      return entry.display
        ? toExtensionMessage(entry.customType, entry.content, entry.details)
        : undefined
    default:
      return undefined
  }
}

export function systemItem(entry: SessionEntry, event: SystemEvent): SystemTranscriptItem {
  return { id: entry.id, role: "system", event, timestamp: Date.parse(entry.timestamp) }
}

export function toSystemItem(entry: SessionEntry): SystemTranscriptItem | undefined {
  const event = systemEvent(entry)
  return event && systemItem(entry, event)
}
