import type {
  WorktreeHandoffResult,
  WorktreeSetup,
  ExtensionUiDialog,
  ExtensionUiRequest,
  ExtensionUiResponse,
  DefaultModelView,
  ModelMetadata,
  ModelRef,
  SessionMetadata,
  SessionPhase,
  SessionSnapshot,
  SessionTranscriptPage,
  ThinkingLevel,
  TranscriptProgress,
  ProtocolErrorCode,
  RestoredDraft,
  SessionTreeView,
  WorkspaceAccess,
  WorkspaceIntent,
} from "@piggy/protocol"

export class GatewayError extends Error {
  constructor(
    readonly code: ProtocolErrorCode,
    message: string,
  ) {
    super(message)
    this.name = "GatewayError"
  }
}

export class SessionBusyError extends GatewayError {
  constructor(message = "Session is busy") {
    super("busy", message)
  }
}

export class SessionNotFoundError extends GatewayError {
  constructor(message = "Session was not found") {
    super("not_found", message)
  }
}

export type PromptInput = { text: string; attachmentBatch?: string }

export interface CreateSessionOptions {
  id: string
  cwd?: string
  name?: string
  workspace?: WorkspaceIntent
  model?: ModelRef
  thinkingLevel?: ThinkingLevel
}

export type SessionRuntimeEvent =
  | { type: "snapshot" }
  | { type: "progress"; progress: TranscriptProgress }
  | { type: "released"; interrupted: boolean; done: Promise<RestoredDraft | undefined> }
  | { type: "settled"; aborted: boolean; pending: boolean; error?: string }
  | { type: "extension_ui"; request: ExtensionUiRequest }
  | { type: "extension_error"; extension: string; event: string; error: string }

export interface SessionRuntime {
  snapshot(): SessionSnapshot | Promise<SessionSnapshot>
  history(after?: string): SessionTranscriptPage
  sync(): Promise<boolean>
  getPhase(): SessionPhase
  prompt(input: PromptInput): Promise<void>
  steer(input: PromptInput): Promise<void>
  followUp(input: PromptInput): Promise<void>
  moveQueued(queueId: string, index: number): Promise<void>
  editQueued(
    queueId: string,
    text: string,
    keepAttachmentIds: readonly string[],
    attachmentBatch?: string,
  ): Promise<void>
  removeQueued(queueId: string): Promise<void>
  steerQueued(queueId: string): Promise<void>
  interruptQueued(queueId: string): Promise<void>
  abort(attachmentBatch?: string): Promise<RestoredDraft | undefined>
  setModel(model: ModelRef): Promise<void>
  setThinking(thinkingLevel: ThinkingLevel): Promise<void>
  compact(instructions?: string): Promise<void>
  shell(line: string, excludeFromContext: boolean): Promise<void>
  tree(): SessionTreeView
  navigateTree(entryId: string, summarize: boolean): Promise<string | undefined>
  reload(): Promise<void>
  subscribe(listener: (event: SessionRuntimeEvent) => void): () => void
  respondExtensionUi(response: ExtensionUiResponse): void
  extensionDialogs(): ExtensionUiDialog[]
  stopTask(taskId: string): void
  recordAskAnswers(
    toolCallId: string,
    answers: unknown,
    text: string,
    attachmentBatch?: string,
  ): Promise<void>
  declineAsk(toolCallId: string): Promise<void>
  respondGenui(toolCallId: string, outcome: unknown, attachmentBatch?: string): Promise<void>
  hasRunningTasks(): boolean
  hasQueuedMessages(): boolean
  dispose(): Promise<void>
}

export interface SessionService {
  listSessions(): Promise<SessionMetadata[]>
  listModels(): Promise<{
    models: ModelMetadata[]
    defaultModel: DefaultModelView | null
    scopedModels: boolean
  }>
  createSession(options: CreateSessionOptions): Promise<SessionRuntime>
  openSession(sessionId: string): Promise<SessionRuntime>
  forkSession(
    sessionId: string,
    entryId?: string,
  ): Promise<{ sessionId: string; editorText?: string }>
  createSideChat(
    sessionId: string,
    options?: { entryId?: string; model?: ModelRef; thinkingLevel?: ThinkingLevel },
  ): Promise<string>
  setSessionAccess(sessionId: string, access: WorkspaceAccess): Promise<void>
  moveToWorktree(
    sessionId: string,
    options: { running: boolean; branch?: string; setup?: WorktreeSetup },
  ): Promise<WorktreeHandoffResult>
  occupy(sessionId: string, active: boolean): void
  watchSession(sessionId: string, listener: () => void): SessionWatch
}

export interface SessionWatch {
  stop(): void
  ready: Promise<void>
}
