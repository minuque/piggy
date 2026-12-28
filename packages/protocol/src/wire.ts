import type { BoardEvent } from "./board.js"
import type { DailyEvent } from "./daily.js"
import type { DispatchRecord, WorktreeHandoffResult } from "./dispatcher.js"
import type {
  AskAnswer,
  ExtensionUiRequest,
  ExtensionUiResponse,
  ExtensionUiSnapshot,
} from "./extension-ui.js"
import type { GenuiReply } from "./genui.js"
import type { HostCall, HostCallResult, HostCapability, HostError, HostEvent } from "./host.js"
import type { KeybindingsView } from "./keybindings.js"
import type { ModelMetadata, ModelRef, ThinkingLevel } from "./model.js"
import type { DefaultModelView } from "./provider.js"
import type { UserPreferences } from "./preferences.js"
import type {
  SessionArchives,
  SessionTranscriptPage,
  SessionTreeView,
  WorkspaceGit,
} from "./session.js"
import type { SubagentInfo } from "./subagent.js"
import type { PromptSuggestion } from "./suggestion.js"
import type { Task } from "./task.js"
import type { WorkspaceAccess, WorkspaceIntent, WorktreeSetup } from "./workspace.js"
import type { SystemTranscriptItem, TranscriptItem, TranscriptProgress } from "./transcript.js"

/** 协议版本；两端写字面量 1，类型保证一致。 */
export type ProtocolVersion = 1

export const WEBSOCKET_PATH = "/api/v1/pi"

export type SessionPhase = "idle" | "turn" | "shell" | "compaction" | "branch_summary" | "retry"

/** 进行中的重试或压缩；retryAt 是下次重试的时间戳。 */
export type SessionActivity =
  | {
      kind: "retry"
      attempt: number
      maxAttempts: number
      retryAt: number
      errorMessage: string
    }
  | { kind: "compaction"; reason: "manual" | "threshold" | "overflow"; startedAt: number }

export interface SessionMetadata {
  id: string
  createdAt: number
  updatedAt?: number
  parentSessionId?: string
  sessionName?: string
  cwd?: string
  awaitingAnswer?: boolean
  subagent?: boolean
  subagentInfo?: SubagentInfo
  ephemeral?: boolean
  projectCwd?: string
  /** 唯一的全局调度器会话。 */
  dispatcher?: boolean
  /** 派发出本会话的调度器会话 id。 */
  dispatchedBy?: string
  sideChat?: boolean
  sideChatParentId?: string
  sideChatForkEntryId?: string
}

export interface QueuedAttachment {
  id: string
  name: string
  mimeType: string
  size: number
}

export interface QueuedMessage {
  id: string
  kind: "steer" | "follow_up"
  text: string
  attachments: QueuedAttachment[]
  held?: boolean
}

export interface RestoredDraft {
  text: string
  attachmentBatch?: string
  attachments: QueuedAttachment[]
}

export interface SessionSnapshot {
  id: string
  name?: string
  cwd: string
  createdAt: number
  updatedAt: number
  phase: SessionPhase
  activity?: SessionActivity
  model: ModelRef
  thinkingLevel: ThinkingLevel
  attached: boolean
  locked: boolean
  revision: number
  transcript: TranscriptItem[]
  queue: QueuedMessage[]
  tasks: Task[]
  notices: SystemTranscriptItem[]
  readonly?: boolean
  extensionsOutdated?: boolean
  extensionUi?: ExtensionUiSnapshot
  promptSuggestion?: PromptSuggestion
}

export interface ServerSnapshot {
  serverId: string
  protocolVersion: ProtocolVersion
  revision: number
  sessions: SessionMetadata[]
  models: ModelMetadata[]
  defaultModel: DefaultModelView | null
  scopedModels: boolean
  workspaceGit: Record<string, WorkspaceGit>
  runningSessions: Record<string, number>
  dispatches: DispatchRecord[]
}

/** 桌面端直接操作调度账本的命令，不经过模型。 */
export type DispatchCommand =
  | { command: "open_dispatcher" }
  | { command: "dispatch_refresh" }
  | { command: "dispatch_ack"; taskIds: string[] }
  | { command: "dispatch_merge"; taskId: string }
  | { command: "dispatch_cleanup"; taskId: string; force?: boolean }
  | {
      command: "handoff_session_worktree"
      sessionId: string
      branch?: string
      setup?: WorktreeSetup
    }

export type DispatchCommandResult =
  | { command: "open_dispatcher"; dispatcher: SessionMetadata }
  | {
      command: "dispatch_refresh" | "dispatch_ack" | "dispatch_merge" | "dispatch_cleanup"
      records: DispatchRecord[]
    }
  | { command: "handoff_session_worktree"; handoff: WorktreeHandoffResult }

/** 会话命令名照 pi RPC（prompt / steer / abort / set_model / set_thinking_level）；会话路由是 piggy 自己的。 */
export type Command =
  | {
      command: "create_session"
      cwd?: string
      name?: string
      model?: ModelRef
      thinkingLevel?: ThinkingLevel
      workspace?: WorkspaceIntent
    }
  | { command: "set_session_access"; sessionId: string; access: WorkspaceAccess }
  /** 外部回合没结束时拒绝挂载。 */
  | { command: "attach_session"; sessionId: string; after?: string }
  | { command: "detach_session"; sessionId: string }
  | { command: "fork_session"; sessionId: string; entryId?: string }
  | {
      command: "create_sidechat"
      sessionId: string
      entryId?: string
      model?: ModelRef
      thinkingLevel?: ThinkingLevel
    }
  | { command: "get_tree"; sessionId: string }
  | { command: "shell"; sessionId: string; line: string; excludeFromContext?: boolean }
  | { command: "navigate_tree"; sessionId: string; entryId: string; summarize?: boolean }
  | { command: "sync_history"; sessionId: string; after?: string }
  /** prompt 可带一个附件 batch：Gateway 按 batch 原子消费已 stage 的附件。 */
  | {
      command: "prompt"
      sessionId: string
      message: string
      attachmentBatch?: string
      requestId?: string
    }
  | {
      command: "steer"
      sessionId: string
      message: string
      attachmentBatch?: string
      requestId?: string
    }
  | {
      command: "follow_up"
      sessionId: string
      message: string
      attachmentBatch?: string
      requestId?: string
    }
  | {
      command: "move_queued"
      sessionId: string
      queueId: string
      index: number
    }
  | {
      command: "edit_queued"
      sessionId: string
      queueId: string
      message: string
      keepAttachmentIds: string[]
      attachmentBatch?: string
    }
  | { command: "remove_queued"; sessionId: string; queueId: string }
  | { command: "steer_queued"; sessionId: string; queueId: string }
  | { command: "interrupt_queued"; sessionId: string; queueId: string }
  | { command: "abort"; sessionId: string; attachmentBatch?: string }
  | { command: "set_model"; sessionId: string; model: ModelRef }
  | { command: "set_thinking_level"; sessionId: string; level: ThinkingLevel }
  /** 手动压缩上下文；instructions 是压缩时要保留的重点。 */
  | { command: "compact"; sessionId: string; instructions?: string }
  /** 重新加载扩展、技能、提示词模板与上下文文件。 */
  | { command: "reload"; sessionId: string }
  | {
      command: "extension_ui_response"
      sessionId: string
      response: ExtensionUiResponse
    }
  | { command: "stop_task"; sessionId: string; taskId: string }
  | {
      command: "record_ask_answers"
      sessionId: string
      toolCallId: string
      answers: AskAnswer[]
      text: string
      attachmentBatch?: string
    }
  | { command: "decline_ask"; sessionId: string; toolCallId: string }
  /** 回应 ask_with_ui；attachmentBatch 只随 replied 生效。 */
  | {
      command: "respond_genui"
      sessionId: string
      toolCallId: string
      outcome: GenuiReply
      attachmentBatch?: string
    }
  /** 按需盯住一个会话文件：外部进程（如 Pi TUI）往里追加时推 session_file_changed。 */
  | { command: "watch_session"; sessionId: string }
  | { command: "unwatch_session"; sessionId: string }
  | DispatchCommand

export type CommandResult =
  | DispatchCommandResult
  | { command: "detach_session"; sessionId: string }
  | { command: "sync_history"; sessionId: string }
  | { command: "extension_ui_response"; sessionId: string }
  | { command: "watch_session"; sessionId: string }
  | { command: "unwatch_session"; sessionId: string }
  | { command: "get_tree"; sessionId: string; tree: SessionTreeView }
  | { command: "navigate_tree"; session: SessionSnapshot; editorText?: string }
  | { command: "fork_session"; session: SessionSnapshot; editorText?: string }
  | { command: "create_sidechat"; session: SessionSnapshot; metadata: SessionMetadata }
  | {
      command: "abort"
      session: SessionSnapshot
      restored?: RestoredDraft
    }
  | {
      command: Exclude<
        Command["command"],
        | "detach_session"
        | "sync_history"
        | "extension_ui_response"
        | "watch_session"
        | "unwatch_session"
        | "get_tree"
        | "navigate_tree"
        | "fork_session"
        | "create_sidechat"
        | "abort"
        | DispatchCommand["command"]
      >
      session: SessionSnapshot
    }

export type ProtocolErrorCode =
  | "version"
  | "busy"
  | "session_locked"
  /** 会话文件在 piggy 持有期间被别处追加：运行时已释放，重拉历史后再发。 */
  | "session_changed_elsewhere"
  | "not_found"
  | "invalid_request"
  | "not_implemented"
  | "internal_error"

export interface ProtocolError {
  code: ProtocolErrorCode
  message: string
}

export type ClientMessage =
  | { type: "hello"; version: ProtocolVersion; capabilities?: HostCapability[] }
  | { type: "request"; id: string; command: Command }
  | { type: "host_response"; id: string; ok: true; result: HostCallResult }
  | { type: "host_response"; id: string; ok: false; error: HostError }
  | { type: "host_event"; event: HostEvent }

export type ServerEvent =
  | { type: "server_snapshot"; snapshot: ServerSnapshot }
  | { type: "session_snapshot"; snapshot: SessionSnapshot }
  | { type: "session_running_changed"; sessionId: string; runningSince?: number }
  | { type: "subagent_updated"; session: SessionMetadata }
  | { type: "dispatch_ledger_updated"; records: DispatchRecord[] }
  | DailyEvent
  | BoardEvent
  | {
      type: "session_progress"
      sessionId: string
      progress: TranscriptProgress
    }
  | {
      type: "extension_ui_request"
      sessionId: string
      request: ExtensionUiRequest
    }
  | {
      type: "extension_error"
      sessionId: string
      extension: string
      event: string
      error: string
    }
  | { type: "session_history"; sessionId: string; page: SessionTranscriptPage }
  /** 会话文件变了（外部追加、改名或删除）：客户端自己决定要不要重拉历史。 */
  | { type: "session_file_changed"; sessionId: string }
  /** 别的进程写了这个会话，网关已停手并断开挂载；没发出的排队消息退回草稿。 */
  | {
      type: "session_released"
      sessionId: string
      interrupted: boolean
      restored?: RestoredDraft
    }
  | { type: "preferences_changed"; preferences: UserPreferences }
  | { type: "keybindings_changed"; keybindings: KeybindingsView }
  | { type: "session_archives_changed"; archives: SessionArchives }
  | {
      type: "workspace_git_changed"
      changes: Record<string, WorkspaceGit | null>
    }

export type ServerMessage =
  | { type: "hello"; snapshot: ServerSnapshot }
  | { type: "hello_error"; error: ProtocolError }
  | { type: "response"; id: string; ok: true; result: CommandResult }
  | { type: "response"; id: string; ok: false; error: ProtocolError }
  | { type: "event"; event: ServerEvent }
  | { type: "host_request"; id: string; call: HostCall }
