import { ASK_WITH_UI_TOOL, type GenuiReply, type TranscriptItem } from "@piggy/protocol"

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

export function parseGenuiReply(value: unknown): GenuiReply | undefined {
  if (!isRecord(value)) return undefined

  switch (value.status) {
    case "submitted":
      return isRecord(value.values)
        ? {
            status: "submitted",
            values: value.values as Extract<GenuiReply, { status: "submitted" }>["values"],
          }
        : undefined
    case "declined":
      return { status: "declined" }
    case "replied":
      return typeof value.text === "string" ? { status: "replied", text: value.text } : undefined
    default:
      return undefined
  }
}

export function isGenuiWaiting(executing: readonly TranscriptItem[], toolCallId: string): boolean {
  return executing.some(
    (item) =>
      item.role === "tool" &&
      item.toolCallId === toolCallId &&
      item.toolName === ASK_WITH_UI_TOOL &&
      isRecord(item.details) &&
      isRecord(item.details.genui),
  )
}
