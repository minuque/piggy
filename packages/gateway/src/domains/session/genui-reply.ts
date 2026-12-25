import {
  ASK_WITH_UI_TOOL,
  projectContextForAgent,
  type GenuiReply,
  type GenuiReplyEvent,
  type TranscriptItem,
} from "@piggy/protocol"
import { GatewayError } from "../../core/runtime-types.js"
import { composePrompt, takeStaged, type AttachmentSink } from "./attachments.js"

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

export function genuiReplyEvent(
  toolCallId: string,
  outcome: unknown,
  executing: readonly TranscriptItem[],
  attachments?: AttachmentSink,
  attachmentBatch?: string,
): GenuiReplyEvent {
  const reply = parseGenuiReply(outcome)

  if (!reply || !isGenuiWaiting(executing, toolCallId))
    throw new GatewayError("invalid_request", "outcome does not match a waiting genui tool call")
  if (reply.status !== "replied") return { toolCallId, outcome: reply }
  if (!reply.text.trim() && !attachmentBatch)
    throw new GatewayError("invalid_request", "a genui reply needs text or attachments")
  const { text, images } = composePrompt(reply.text, takeStaged(attachments, attachmentBatch))

  return {
    toolCallId,
    outcome: { status: "replied", text: projectContextForAgent(text) },
    images,
  }
}
