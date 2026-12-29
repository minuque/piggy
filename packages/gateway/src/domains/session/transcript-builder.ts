import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import {
  ASK_TOOL,
  SIDECHAT_ENTRY,
  type JsonValue,
  type ModelRef,
  type ThinkingLevel,
  type ToolTranscriptItem,
  type TranscriptItem,
} from "@piggy/protocol"
import { isThinkingLevel } from "../providers/index.js"
import { readAskOutcome, type AskOutcome } from "./ask-answers.js"
import {
  indexToolCalls,
  toAssistantItem,
  toShellItem,
  toSystemItem,
  toTaskItem,
  toolCallArguments,
  toToolItem,
  toUserItem,
  type AssistantMessage,
  type ToolResultMessage,
} from "./item-convert.js"

type Selection = { model: ModelRef; thinking: ThinkingLevel | undefined }
type Pending<T> = { value: T; entryId: string; timestamp: number }

const sameModel = (a: ModelRef, b: ModelRef) => a.provider === b.provider && a.id === b.id

const withOutcome = (item: ToolTranscriptItem, outcome: AskOutcome): ToolTranscriptItem => ({
  ...item,
  details: outcome as unknown as JsonValue,
})

function entryTime(entry: SessionEntry): number {
  const time = Date.parse(entry.timestamp)
  return Number.isFinite(time) ? time : 0
}

export class TranscriptBuilder {
  private readonly items: TranscriptItem[] = []
  private readonly toolCalls = new Map<string, JsonValue>()
  private readonly outcomes = new Map<string, AskOutcome>()
  private readonly asks = new Map<string, number[]>()
  private selectedThinking: ThinkingLevel | undefined
  private current: Selection | undefined
  private pendingModel: Pending<ModelRef> | undefined
  private pendingThinking: Pending<ThinkingLevel> | undefined

  list(trailing: boolean): TranscriptItem[] {
    return trailing ? [...this.items, ...this.pendingItems()] : [...this.items]
  }

  add(entry: SessionEntry): void {
    switch (entry.type) {
      case "message":
        this.addMessage(entry)
        return
      case "model_change":
        this.pendingModel = {
          value: { provider: entry.provider, id: entry.modelId },
          entryId: entry.id,
          timestamp: entryTime(entry),
        }
        return
      case "thinking_level_change":
        if (!isThinkingLevel(entry.thinkingLevel)) return
        this.selectedThinking = entry.thinkingLevel
        this.pendingThinking = {
          value: entry.thinkingLevel,
          entryId: entry.id,
          timestamp: entryTime(entry),
        }
        return
      case "custom_message":
        this.addSystem(
          toTaskItem(entry.details, entry.id, Date.parse(entry.timestamp)) ?? toSystemItem(entry),
        )
        return
      case "custom":
        if (entry.customType === SIDECHAT_ENTRY) {
          this.reset()
          return
        }
        this.addAskOutcome(entry)
        this.addSystem(toSystemItem(entry))
        return
      default:
        this.addAskOutcome(entry)
        this.addSystem(toSystemItem(entry))
    }
  }

  private reset(): void {
    this.items.length = 0
    this.toolCalls.clear()
    this.outcomes.clear()
    this.asks.clear()
    this.selectedThinking = undefined
    this.current = undefined
    this.pendingModel = undefined
    this.pendingThinking = undefined
  }

  addStoredTool(
    toolCallId: string,
    toolName: string,
    timestamp: number,
  ): ToolTranscriptItem | undefined {
    const input = this.toolCalls.get(toolCallId)

    if (input === undefined) return undefined
    const item: ToolTranscriptItem = {
      id: toolCallId,
      role: "tool",
      toolCallId,
      toolName,
      input,
      content: [],
      timestamp,
      status: "complete",
      isError: false,
    }

    this.items.push(item)
    return item
  }

  private addMessage(entry: Extract<SessionEntry, { type: "message" }>): void {
    const { message } = entry

    switch (message.role) {
      case "user":
        this.announcePending()
        this.items.push(toUserItem(message, entry.id))
        return
      case "bashExecution":
        this.items.push(toShellItem(message, entry.id))
        return
      case "assistant":
        this.addAssistant(message, entry)
        return
      case "toolResult":
        this.addTool(message)
        return
      default:
    }
  }

  private addSystem(item: TranscriptItem | undefined): void {
    if (!item) return
    this.announcePending()
    this.items.push(item)
  }

  private addAssistant(message: AssistantMessage, entry: SessionEntry): void {
    const model = { provider: message.provider, id: message.model }
    const thinking = isThinkingLevel(message.thinkingLevel)
      ? message.thinkingLevel
      : this.selectedThinking

    this.select({ model, thinking }, entry.id, message.timestamp)
    indexToolCalls(message.content, this.toolCalls)
    const completedAt = Date.parse(entry.timestamp)

    this.items.push(
      toAssistantItem(message, entry.id, Number.isFinite(completedAt) ? completedAt : undefined),
    )
  }

  private addTool(message: ToolResultMessage): void {
    const input = this.toolCalls.get(message.toolCallId)

    if (input === undefined) return
    const { toolCallId: id, toolName: name } = message
    const item = toToolItem(message, { id, name, arguments: toolCallArguments(input) }, id)

    if (name !== ASK_TOOL || item.details !== undefined) {
      this.items.push(item)
      return
    }
    const outcome = this.outcomes.get(id)

    this.asks.set(id, [...(this.asks.get(id) ?? []), this.items.length])
    this.items.push(outcome ? withOutcome(item, outcome) : item)
  }

  private addAskOutcome(entry: SessionEntry): void {
    const found = readAskOutcome(entry)

    if (!found) return
    const { toolCallId, outcome } = found

    this.outcomes.set(toolCallId, outcome)
    for (const index of this.asks.get(toolCallId) ?? [])
      this.items[index] = withOutcome(this.items[index] as ToolTranscriptItem, outcome)
  }

  private select(next: Selection, entryId: string, timestamp: number): void {
    const { current, pendingModel, pendingThinking } = this

    if (!current) {
      this.settle(next)
      return
    }

    if (!pendingModel && !pendingThinking) {
      this.announceActual(entryId, timestamp, next)
      this.current = next
      return
    }
    const targetModel = pendingModel?.value ?? current.model
    const targetThinking = pendingThinking?.value ?? current.thinking
    const onTarget = sameModel(next.model, targetModel)
    const carryOver =
      (sameModel(next.model, current.model) && !onTarget) ||
      (onTarget &&
        pendingThinking !== undefined &&
        next.thinking !== undefined &&
        next.thinking === current.thinking &&
        targetThinking !== current.thinking)

    if (carryOver) return
    if (onTarget) this.announcePending()
    this.announceActual(entryId, timestamp, next)
    this.settle(next)
  }

  private settle(selection: Selection): void {
    this.current = selection
    this.pendingModel = undefined
    this.pendingThinking = undefined
  }

  private announcePending(): void {
    const { current, pendingModel, pendingThinking } = this

    if (!current || (!pendingModel && !pendingThinking)) return
    this.items.push(...this.pendingItems())
    this.settle({
      model: pendingModel?.value ?? current.model,
      thinking: pendingThinking?.value ?? current.thinking,
    })
  }

  private pendingItems(): TranscriptItem[] {
    const { current, pendingModel, pendingThinking } = this

    if (!current) return []
    const model = pendingModel?.value ?? current.model
    return [
      ...(pendingModel ? modelChange(current, model, pendingModel) : []),
      ...(pendingThinking
        ? thinkingChange(current, model, pendingThinking.value, pendingThinking)
        : []),
    ]
  }

  private announceActual(entryId: string, timestamp: number, next: Selection): void {
    if (!this.current) return
    const at = { entryId, timestamp }

    this.items.push(
      ...modelChange(this.current, next.model, at),
      ...(next.thinking ? thinkingChange(this.current, next.model, next.thinking, at) : []),
    )
  }
}

type Moment = { entryId: string; timestamp: number }

function modelChange(
  { model: previous }: Selection,
  model: ModelRef,
  { entryId, timestamp }: Moment,
): TranscriptItem[] {
  if (sameModel(model, previous)) return []
  return [
    {
      id: `${entryId}:model`,
      role: "system",
      event: { kind: "model_change", model, previous },
      timestamp,
    },
  ]
}

function thinkingChange(
  { thinking: previous }: Selection,
  model: ModelRef,
  thinkingLevel: ThinkingLevel,
  { entryId, timestamp }: Moment,
): TranscriptItem[] {
  if (!previous || thinkingLevel === previous) return []
  return [
    {
      id: `${entryId}:thinking`,
      role: "system",
      event: { kind: "thinking_level_change", thinkingLevel, previous, model },
      timestamp,
    },
  ]
}
