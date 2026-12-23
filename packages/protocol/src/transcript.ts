import type { PiggyUiCard } from "./extension-ui.js"
import type { ModelRef, ThinkingLevel } from "./model.js"
import type { Task } from "./task.js"

export type JsonValue =
  | string
  | number
  | boolean
  | null
  | JsonValue[]
  | { [key: string]: JsonValue }

type TextContent = { type: "text"; text: string }

type ImageContent = { type: "image"; data: string; mimeType: string }

type ThinkingContent = { type: "thinking"; thinking: string; redacted?: boolean }

type ToolCallContent = { type: "toolCall"; toolCallId: string; toolName: string; input: JsonValue }

export interface Usage {
  input: number
  output: number
  cacheRead: number
  cacheWrite: number
  reasoning?: number
  totalTokens: number
  cost: { input: number; output: number; cacheRead: number; cacheWrite: number; total: number }
}

export interface UserTranscriptItem {
  id: string
  role: "user"
  content: Array<TextContent | ImageContent>
  timestamp: number
}

interface AssistantBase {
  id: string
  role: "assistant"
  content: Array<TextContent | ThinkingContent | ToolCallContent>
  model: ModelRef
  responseModel?: string
  usage?: Usage
  timestamp: number
  completedAt?: number
}

type StreamingAssistant = AssistantBase & { status: "streaming" }

type CompleteAssistant = AssistantBase & {
  status: "complete"
  stopReason: "stop" | "length" | "toolUse"
}

type ErrorAssistant = AssistantBase & {
  status: "error"
  stopReason: "error"
  errorMessage?: string
}

type AbortedAssistant = AssistantBase & {
  status: "aborted"
  stopReason: "aborted"
  errorMessage?: string
}

export type AssistantTranscriptItem =
  | StreamingAssistant
  | CompleteAssistant
  | ErrorAssistant
  | AbortedAssistant

interface ToolBase {
  id: string
  role: "tool"
  toolCallId: string
  toolName: string
  input: JsonValue
  content: Array<TextContent | ImageContent>
  details?: JsonValue
  usage?: Usage
  timestamp: number
  /** 历史里的大块输出只给开头；展开时按 id 取完整条目。 */
  truncated?: boolean
}

type RunningTool = ToolBase & { status: "running"; isError: false }

type CompleteTool = ToolBase & { status: "complete"; isError: false }

type ErrorTool = ToolBase & { status: "error"; isError: true }

export type ToolTranscriptItem = RunningTool | CompleteTool | ErrorTool

export interface ShellTranscriptItem {
  id: string
  role: "shell"
  command: string
  output: string
  status: "running" | "complete"
  exitCode?: number
  cancelled?: boolean
  truncated?: boolean
  excludeFromContext?: boolean
  timestamp: number
}

/** 后台任务结束的通知：任务此刻的状态。 */
export interface TaskTranscriptItem {
  id: string
  role: "task"
  task: Task
  timestamp: number
}

export type SystemEvent =
  | { kind: "model_change"; model: ModelRef; previous: ModelRef }
  | {
      kind: "thinking_level_change"
      thinkingLevel: ThinkingLevel
      previous: ThinkingLevel
      model?: ModelRef
    }
  | { kind: "compaction"; tokensBefore: number; summary: string }
  | { kind: "context_handoff"; summary: string; tokensBefore?: number }
  | { kind: "branch_summary"; summary: string }
  | {
      kind: "extension_message"
      customType: string
      content: Array<TextContent | ImageContent>
      card?: PiggyUiCard
      subject?: JsonValue
    }
  | { kind: "compaction_failed"; errorMessage: string }
  | { kind: "queued_send_failed"; errorMessage: string }
  | { kind: "extension_notice"; level: "info" | "warning" | "error"; message: string }
  | { kind: "command"; command: string }

/** 会话里的非对话事件；notice 类只存在 gateway 内存，不落盘。 */
export interface SystemTranscriptItem {
  id: string
  role: "system"
  event: SystemEvent
  timestamp: number
}

export type TranscriptItem =
  | UserTranscriptItem
  | AssistantTranscriptItem
  | ToolTranscriptItem
  | ShellTranscriptItem
  | TaskTranscriptItem
  | SystemTranscriptItem

/** 增量活动；快照始终是权威。 */
export type TranscriptProgress =
  | { type: "item_started"; item: TranscriptItem }
  | {
      type: "assistant_delta"
      messageId: string
      contentIndex: number
      kind: "text" | "thinking" | "toolCall"
      delta: string
    }
  | {
      type: "item_updated"
      item: AssistantTranscriptItem | ToolTranscriptItem | ShellTranscriptItem
    }
  | {
      type: "item_finished"
      item:
        | UserTranscriptItem
        | CompleteAssistant
        | ErrorAssistant
        | AbortedAssistant
        | CompleteTool
        | ErrorTool
        | ShellTranscriptItem
      /** 落盘后换成会话条目 id：此前流式阶段用的临时 id。 */
      replaces?: string
    }
