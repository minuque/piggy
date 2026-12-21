import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import type { SessionTreeKind, SessionTreeNode, SessionTreeView } from "@piggy/protocol"

const MAX_TEXT = 240
const ARG_KEYS = ["path", "file_path", "command", "pattern", "query", "url", "name"]

interface TreeSource {
  getEntries(): SessionEntry[]
  getLeafId(): string | null
  getLabel(id: string): string | undefined
}

type Block = { type?: unknown; text?: unknown }
type ToolCall = { name: string; arguments: unknown }

function clip(text: string): string {
  const flat = text.replace(/\s+/g, " ").trim()
  return flat.length > MAX_TEXT ? `${flat.slice(0, MAX_TEXT)}…` : flat
}

function contentText(content: unknown): string {
  if (typeof content === "string") return content
  if (!Array.isArray(content)) return ""
  return (content as Block[])
    .flatMap((block) =>
      block?.type === "text" && typeof block.text === "string" ? [block.text] : [],
    )
    .join(" ")
}

function toolSummary(call: ToolCall | undefined, fallback: string): string {
  if (!call) return fallback
  const args = call.arguments && typeof call.arguments === "object" ? call.arguments : {}
  const record = args as Record<string, unknown>
  const key = ARG_KEYS.find((name) => typeof record[name] === "string" && record[name] !== "")
  return key ? `${call.name} ${record[key] as string}` : call.name
}

function collectToolCalls(entries: readonly SessionEntry[]): Map<string, ToolCall> {
  const calls = new Map<string, ToolCall>()

  for (const entry of entries) {
    if (entry.type !== "message" || entry.message.role !== "assistant") continue

    for (const part of entry.message.content) {
      if (part.type === "toolCall")
        calls.set(part.id, { name: part.name, arguments: part.arguments })
    }
  }

  return calls
}

function describe(
  entry: SessionEntry,
  calls: Map<string, ToolCall>,
): { kind: SessionTreeKind; text: string } {
  switch (entry.type) {
    case "message": {
      const message = entry.message as { role: string } & Record<string, unknown>

      switch (message.role) {
        case "user":
          return { kind: "user", text: contentText(message.content) }
        case "assistant": {
          const text = contentText(message.content)

          if (text) return { kind: "assistant", text }

          if (message.stopReason === "aborted") return { kind: "assistant", text: "(aborted)" }

          if (typeof message.errorMessage === "string")
            return { kind: "assistant", text: message.errorMessage }
          return { kind: "assistant", text: "" }
        }
        case "toolResult":
          return {
            kind: "tool",
            text: toolSummary(
              calls.get(String(message.toolCallId)),
              String(message.toolName ?? "tool"),
            ),
          }
        case "bashExecution":
          return { kind: "bash", text: String(message.command ?? "") }
        default:
          return { kind: "other", text: message.role }
      }
    }
    case "custom_message":
      return { kind: "custom", text: `[${entry.customType}] ${contentText(entry.content)}` }
    case "compaction":
      return { kind: "compaction", text: `${Math.round(entry.tokensBefore / 1000)}k tokens` }
    case "branch_summary":
      return { kind: "branch_summary", text: entry.summary }
    case "model_change":
      return { kind: "model", text: entry.modelId }
    case "thinking_level_change":
      return { kind: "thinking", text: entry.thinkingLevel }
    case "session_info":
      return { kind: "title", text: entry.name ?? "" }
    case "label":
      return { kind: "label", text: entry.label ?? "" }
    case "context_edit":
      return { kind: "context_edit", text: entry.targetId }
    default:
      return { kind: "other", text: entry.type }
  }
}

export function sessionTreeView(source: TreeSource): SessionTreeView {
  const entries = source.getEntries()
  const calls = collectToolCalls(entries)
  const nodes = entries.map((entry): SessionTreeNode => {
    const { kind, text } = describe(entry, calls)
    const label = source.getLabel(entry.id)
    const timestamp = Date.parse(entry.timestamp)
    return {
      id: entry.id,
      parentId: entry.parentId,
      kind,
      text: clip(text),
      ...(label ? { label } : {}),
      timestamp: Number.isFinite(timestamp) ? timestamp : 0,
    }
  })
  return { nodes, leafId: source.getLeafId() }
}
