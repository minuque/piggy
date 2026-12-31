import type { AgentSessionEvent, SessionEntry } from "@earendil-works/pi-coding-agent"
import type {
  AssistantTranscriptItem,
  JsonValue,
  TranscriptItem,
  TranscriptProgress,
  ToolTranscriptItem,
} from "@piggy/protocol"
import {
  indexToolCalls,
  isHandoffEntry,
  sanitizeDetails,
  toAssistantItem,
  toExtensionMessage,
  toJsonValue,
  toolCallArguments,
  toSystemItem,
  toTaskItem,
  toToolItem,
  toUserItem,
} from "./item-convert.js"
import { TranscriptBuilder } from "./transcript-builder.js"

type AgentMessage = Extract<SessionEntry, { type: "message" }>["message"]

export type MessageUpdate = Extract<AgentSessionEvent, { type: "message_update" }>

type SessionMessage = Extract<
  AgentSessionEvent,
  { type: "message_start" | "message_update" | "message_end" }
>["message"]

export class TranscriptProjection {
  private readonly toolCalls = new Map<string, JsonValue>()
  private streamingMessageId: string | undefined
  private readonly runningTools = new Map<string, ToolTranscriptItem>()
  private userMessageId: string | undefined
  private streamingParts: string[] = []
  private nextMessageId = 0
  private builder = new TranscriptBuilder()
  private builtCount = 0
  private builtLast: string | undefined
  private listed: { trailing: boolean; items: TranscriptItem[] } | undefined

  progress(event: AgentSessionEvent): TranscriptProgress | undefined {
    const progress = this.project(event)

    if (event.type === "agent_end") {
      this.runningTools.clear()
      this.toolCalls.clear()
    } else if (progress && "item" in progress && progress.item.role === "tool") {
      const { item } = progress

      if (item.status === "running") this.runningTools.set(item.id, item)
      else this.runningTools.delete(item.id)
    }
    return progress
  }

  private project(event: AgentSessionEvent): TranscriptProgress | undefined {
    if ("parentToolCallId" in event && event.parentToolCallId !== undefined) return undefined

    switch (event.type) {
      case "message_start":
        return this.messageProgress(event.message, "started")
      case "message_update":
        return this.textDelta(event) ?? this.updated(event)
      case "message_end":
        return this.messageProgress(event.message, "finished")
      case "tool_execution_start": {
        let input: JsonValue

        try {
          input = toJsonValue(event.args)
        } catch {
          return undefined
        }

        this.toolCalls.set(event.toolCallId, input)
        return {
          type: "item_started",
          item: {
            id: event.toolCallId,
            role: "tool",
            toolCallId: event.toolCallId,
            toolName: event.toolName,
            input,
            content: [],
            timestamp: Date.now(),
            status: "running",
            isError: false,
          },
        }
      }

      case "tool_execution_update": {
        const input = this.toolCalls.get(event.toolCallId)
        const partial = event.partialResult as { content?: unknown; details?: unknown } | undefined

        if (input === undefined || !partial) return undefined
        const details = toDetails(partial.details)
        return {
          type: "item_updated",
          item: {
            id: event.toolCallId,
            role: "tool",
            toolCallId: event.toolCallId,
            toolName: event.toolName,
            input,
            content: toolText(partial.content),
            ...(details === undefined ? {} : { details }),
            timestamp: Date.now(),
            status: "running",
            isError: false,
          },
        }
      }

      case "entry_appended": {
        const item = isHandoffEntry(event.entry) ? toSystemItem(event.entry) : undefined
        return item && { type: "item_started", item }
      }

      default:
        return undefined
    }
  }

  transcript(
    entries: readonly SessionEntry[],
    options: { trailing?: boolean } = {},
  ): TranscriptItem[] {
    const trailing = options.trailing !== false

    if (this.builtCount > 0 && entries[this.builtCount - 1]?.id !== this.builtLast) {
      this.builder = new TranscriptBuilder()
      this.builtCount = 0
      this.listed = undefined
    }

    if (this.listed?.trailing === trailing && entries.length === this.builtCount)
      return this.listed.items

    for (; this.builtCount < entries.length; this.builtCount += 1)
      this.builder.add(entries[this.builtCount]!)
    this.builtLast = entries.at(-1)?.id
    this.listed = { trailing, items: this.builder.list(trailing) }
    return this.listed.items
  }

  executing(): TranscriptItem[] {
    return [...this.runningTools.values()]
  }

  inFlight(message: unknown): AssistantTranscriptItem | undefined {
    const id = this.streamingMessageId
    const current = message as AgentMessage | undefined
    return id && current?.role === "assistant" ? toAssistantItem(current, id) : undefined
  }

  textDelta(
    event: MessageUpdate,
  ): Extract<TranscriptProgress, { type: "assistant_delta" }> | undefined {
    const update = event.assistantMessageEvent
    const id = this.streamingMessageId

    if (!id || (update.type !== "text_delta" && update.type !== "thinking_delta")) return undefined
    const kind = update.type === "text_delta" ? "text" : "thinking"

    if (this.streamingParts[update.contentIndex] !== kind) return undefined
    return {
      type: "assistant_delta",
      messageId: id,
      contentIndex: update.contentIndex,
      kind,
      delta: update.delta,
    }
  }

  updated({ message }: MessageUpdate): TranscriptProgress | undefined {
    return this.messageProgress(message, "updated")
  }

  private messageProgress(
    message: SessionMessage,
    stage: "started" | "updated" | "finished",
  ): TranscriptProgress | undefined {
    switch (message.role) {
      case "user": {
        if (stage === "updated") return undefined

        if (stage === "started") {
          this.userMessageId = this.allocateId()
          return { type: "item_started", item: toUserItem(message, this.userMessageId) }
        }
        const id = this.userMessageId ?? this.allocateId()
        this.userMessageId = undefined
        return { type: "item_finished", item: toUserItem(message, id) }
      }
      case "assistant": {
        if (stage === "finished") indexToolCalls(message.content, this.toolCalls)

        const id =
          stage === "started"
            ? (this.streamingMessageId = this.allocateId())
            : (this.streamingMessageId ?? this.allocateId())
        const completedAt = stage === "finished" ? Date.now() : undefined
        const item = toAssistantItem(message, id, completedAt)

        this.streamingParts = item.content.map((part) => part.type)

        if (stage === "finished") {
          this.streamingMessageId = undefined
          this.streamingParts = []

          if ("stopReason" in item) return { type: "item_finished", item }
          return undefined
        }

        if (stage === "updated") return { type: "item_updated", item }
        return { type: "item_started", item }
      }

      case "toolResult": {
        if (stage !== "finished") return undefined
        const args = this.toolCalls.get(message.toolCallId)

        if (args === undefined) return undefined
        this.toolCalls.delete(message.toolCallId)
        const { toolCallId: id, toolName: name } = message
        const item = toToolItem(message, { id, name, arguments: toolCallArguments(args) }, id)
        return {
          type: "item_finished",
          item: item as Extract<ToolTranscriptItem, { status: "complete" | "error" }>,
        }
      }

      case "custom": {
        if (stage !== "finished") return undefined
        const id = this.allocateId()
        const item =
          toTaskItem(message.details, id, message.timestamp) ??
          (message.display
            ? {
                id,
                role: "system" as const,
                event: toExtensionMessage(message.customType, message.content, message.details),
                timestamp: message.timestamp,
              }
            : undefined)
        return item ? { type: "item_started", item } : undefined
      }

      default:
        return undefined
    }
  }

  private allocateId(): string {
    this.nextMessageId += 1
    return `m${this.nextMessageId}`
  }
}

const toDetails = (value: unknown) => (value === undefined ? undefined : sanitizeDetails(value))

function toolText(content: unknown): Array<{ type: "text"; text: string }> {
  if (!Array.isArray(content)) return []
  return content.flatMap((part: unknown) => {
    const block = part as { type?: unknown; text?: unknown }
    return block?.type === "text" && typeof block.text === "string"
      ? [{ type: "text" as const, text: block.text }]
      : []
  })
}
