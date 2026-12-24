import { randomUUID } from "node:crypto"
import type { AgentSession, AgentSessionEvent, EventBus } from "@earendil-works/pi-coding-agent"
import type {
  ExtensionUiResponse,
  ModelRef,
  RestoredDraft,
  SessionActivity,
  SessionPhase,
  SessionSnapshot,
  SessionTranscriptPage,
  Task,
  TaskChannels,
  TaskStopEvent,
  TasksEvent,
  SystemEvent,
  SystemTranscriptItem,
  ThinkingLevel,
  TranscriptProgress,
  SessionTreeView,
  ShellTranscriptItem,
  SubagentSpec,
  WorkspaceAccess,
} from "@piggy/protocol"
import { ASK_REPLY_CHANNEL, ASK_TOOL, type AskReplyEvent } from "@piggy/protocol"
import {
  GatewayError,
  SessionBusyError,
  type PromptInput,
  type SessionRuntime,
  type SessionRuntimeEvent,
} from "../../core/runtime-types.js"
import { attributeStack, ExtensionUiBridge, type ExtensionUiDiagnostic } from "./extension-ui.js"
import { canonicalizePath } from "../../infra/directory.js"
import { AgentNotes, type AgentNote } from "./agent-notes.js"
import { ExternalAppendCheck } from "./external-append.js"
import { composePrompt, type AttachmentSink, type PromptImage } from "./attachments.js"
import { MessageQueue } from "./message-queue.js"
import { estimateContextUsage } from "./context-usage.js"
import { firstUserMessageText, sessionListName } from "./session-label.js"
import { readRecordedLoadout, readSessionAccess } from "./session-access.js"
import { activityTime } from "./session-scan.js"
import { readSubagentSpec } from "./subagent-meta.js"
import { TranscriptProjection } from "./transcript.js"
import { COMMAND_ENTRY, toShellItem } from "./item-convert.js"
import { lightLiveProgress, transcriptPage } from "./transcript-page.js"
import { askedQuestion, isAsking, unfinishedTurnEntry } from "./turn-state.js"
import { readTurnTimings } from "./turn-timing.js"
import { sessionTreeView } from "./session-tree.js"
import { parseAskAnswers } from "./ask-answers.js"

const SHELL_LIVE_OUTPUT = 64 * 1024
const SNAPSHOT_SKIP_EVENTS = new Set([
  "message_start",
  "message_update",
  "tool_execution_start",
  "tool_execution_end",
  "tool_execution_update",
  "bash_execution_update",
])
const QUEUE_EVENTS = new Set([
  "agent_start",
  "agent_end",
  "agent_settled",
  "queue_update",
  "compaction_end",
  "auto_retry_end",
])
const TASKS_CHANNEL = "piggy:tasks" satisfies keyof TaskChannels
const TASK_STOP_CHANNEL = "piggy:tasks:stop" satisfies keyof TaskChannels
const PROGRESS_COALESCE_MS = 16
let revisionClock = 0

type StreamingProgress = Extract<TranscriptProgress, { type: "item_updated" | "assistant_delta" }>

function sameStream(a: StreamingProgress, b: StreamingProgress): boolean {
  if (a.type === "assistant_delta" && b.type === "assistant_delta")
    return a.messageId === b.messageId && a.contentIndex === b.contentIndex && a.kind === b.kind
  return a.type === "item_updated" && b.type === "item_updated" && a.item.id === b.item.id
}

function changedElsewhere(sessionId: string): GatewayError {
  return new GatewayError(
    "session_changed_elsewhere",
    `Session ${sessionId} was appended elsewhere; reload history and send again`,
  )
}

export class PiHostSession implements SessionRuntime {
  private readonly projection = new TranscriptProjection()
  private readonly listeners = new Set<(event: SessionRuntimeEvent) => void>()
  private readonly unsubscribeSession: () => void
  private revision = revisionClock
  private busy: Promise<void> | undefined
  private disposed = false
  private readonly ui = new ExtensionUiBridge(
    (request) => {
      if (request.method === "notify") {
        const level = request.notifyType
        this.addNotice({
          kind: "extension_notice",
          level: level === "warning" || level === "error" ? level : "info",
          message: request.message,
        })
        return
      }

      this.emit({ type: "extension_ui", request })
    },
    () => {
      if (!this.disposed) this.broadcastSnapshot()
    },
    (stack) =>
      attributeStack(
        stack,
        this.session.resourceLoader
          .getExtensions()
          .extensions.map((extension) => extension.resolvedPath || extension.path),
      ),
  )
  private loadedExtensionsVersion: number
  private activity: SessionActivity | undefined
  private readonly notices: SystemTranscriptItem[] = []
  private pendingProgress: StreamingProgress[] = []
  private pendingUpdateTimer: ReturnType<typeof setTimeout> | undefined
  private tasks: Task[] = []
  private firstTokens = new Map<number, number>()
  private readonly unsubscribeTasks: (() => void) | undefined
  private readonly appendCheck: ExternalAppendCheck
  private readonly queue: MessageQueue
  private behindFile = false
  private readonly notes: AgentNotes
  readonly access: WorkspaceAccess
  readonly subagent: SubagentSpec | undefined
  private shellItem: ShellTranscriptItem | undefined

  constructor(
    private readonly session: AgentSession,
    private readonly onDispose?: () => void,
    private readonly attachments?: AttachmentSink,
    private readonly events?: EventBus,
    private readonly onSessionInfoChanged?: () => void,
    private readonly extensionsVersion: () => number = () => 0,
    private readonly recordTurn: (entryId: string | undefined) => void = () => {},
  ) {
    this.loadedExtensionsVersion = extensionsVersion()
    const entries = session.sessionManager.getEntries()
    this.subagent = readSubagentSpec(entries, session.sessionId)
    this.access = readSessionAccess(entries)
    this.appendCheck = new ExternalAppendCheck(session.sessionManager)
    this.queue = new MessageQueue(
      session,
      {
        canFlush: () => !this.busy && !this.disposed && !this.queue.isInterrupting(),
        flush: (text, images) => this.runPrompt(text, images),
        changed: () => {
          if (!this.disposed) this.broadcastSnapshot()
        },
        failed: (error) => {
          const errorMessage = error instanceof Error ? error.message : String(error)

          this.addNotice({ kind: "queued_send_failed", errorMessage })
          this.emit({ type: "settled", aborted: false, pending: false, error: errorMessage })
        },
      },
      attachments,
    )
    this.notes = new AgentNotes(session, {
      canFlush: () => !this.busy && !this.disposed && !this.queue.isInterrupting(),
      run: (operation) => this.exclusive(operation),
      recallQueue: () => this.queue.recall(),
      failed: (error) => {
        const errorMessage = error instanceof Error ? error.message : String(error)

        this.addNotice({ kind: "extension_notice", level: "error", message: errorMessage })
        this.emit({ type: "settled", aborted: false, pending: false, error: errorMessage })
      },
      changed: () => {
        if (!this.disposed) this.broadcastSnapshot()
      },
    })
    this.unsubscribeSession = session.subscribe((event) => this.handleEvent(event))
    this.unsubscribeTasks = events?.on(TASKS_CHANNEL, (data) => {
      const event = data as TasksEvent

      if (event.sessionId !== session.sessionId || this.disposed) return
      this.tasks = event.tasks
      this.emit({ type: "snapshot" })
    })
  }

  stopTask(taskId: string): void {
    const event: TaskStopEvent = { sessionId: this.session.sessionId, taskId }
    this.events?.emit(TASK_STOP_CHANNEL, event)
  }

  async recordAskAnswers(
    toolCallId: string,
    answers: unknown,
    text: string,
    attachmentBatch?: string,
  ): Promise<void> {
    const parsed = parseAskAnswers(answers)

    if (!parsed || typeof text !== "string" || !this.askPending(toolCallId))
      throw new GatewayError("invalid_request", "ask answers do not match a waiting ask tool call")
    const staged = (attachmentBatch ? this.attachments?.take(attachmentBatch) : []) ?? []

    if (attachmentBatch && !staged.length)
      throw new GatewayError(
        "invalid_request",
        `Attachment batch ${attachmentBatch} is not staged or has expired`,
      )
    const composed = composePrompt(text, staged)

    this.replyAsk({ toolCallId, text: composed.text, images: composed.images, answers: parsed })
  }

  async declineAsk(toolCallId: string): Promise<void> {
    if (!this.askPending(toolCallId))
      throw new GatewayError("invalid_request", "no waiting ask tool call to decline")
    this.replyAsk({ toolCallId, cancelled: true })
  }

  private replyAsk(reply: AskReplyEvent): void {
    if (!this.events)
      throw new GatewayError("invalid_request", "ask replies need the extension event bus")
    this.events.emit(ASK_REPLY_CHANNEL, reply)
  }

  awaitingAnswer(): boolean {
    if (this.ui.dialogs().length > 0) return true
    return !this.session.isIdle && isAsking(this.session.sessionManager.getBranch())
  }

  pendingQuestion(): string | undefined {
    return this.ui.question() ?? askedQuestion(this.session.sessionManager.getBranch())
  }

  private askPending(toolCallId: string): boolean {
    if (this.session.isIdle) return false
    let called = false

    for (const entry of this.session.sessionManager.getBranch()) {
      if (entry.type !== "message") continue
      const message = entry.message

      if (message.role === "toolResult" && message.toolCallId === toolCallId) return false
      if (
        message.role === "assistant" &&
        message.content.some(
          (part) => part.type === "toolCall" && part.name === ASK_TOOL && part.id === toolCallId,
        )
      )
        called = true
    }

    return called
  }

  hasRunningTasks(): boolean {
    return this.tasks.some((task) => task.status === "running" || task.status === "queued")
  }

  hasQueuedMessages(): boolean {
    return this.busy !== undefined || this.queue.hasPending() || this.notes.hasPending()
  }

  toolNames(kind: "active" | "all"): string[] {
    return kind === "active"
      ? this.session.getActiveToolNames()
      : this.session.getAllTools().map((tool) => tool.name)
  }

  async deliver(note: AgentNote, options: { steer?: boolean } = {}): Promise<void> {
    await this.rejectIfAppended()
    await this.notes.add(note, options.steer === true)
  }

  withdraw(customType: string): AgentNote[] {
    return this.notes.withdraw(customType)
  }

  async interrupt(): Promise<void> {
    this.notes.hush()
    if (this.session.isBashRunning) this.session.abortBash()
    await this.session.abort()
  }

  private settled(aborted: boolean): void {
    this.notes.settle(aborted)
    this.emit({
      type: "settled",
      aborted,
      pending: this.queue.list().length > 0 || this.queue.isInterrupting() || this.notes.willWake(),
    })
    void this.session.waitForIdle().then(() => this.notes.flush())
  }

  contextUsage(preview?: boolean) {
    return estimateContextUsage(this.session, preview, (timestamp) =>
      this.firstTokens.get(timestamp),
    )
  }

  contextTokens(): number | undefined {
    return this.session.getContextUsage()?.tokens ?? undefined
  }

  branch() {
    return this.session.sessionManager.getBranch()
  }

  modelInfo(): { model: ModelRef; thinkingLevel: ThinkingLevel } | undefined {
    const model = this.session.model
    if (!model) return undefined
    return {
      model: { provider: model.provider, id: model.id },
      thinkingLevel: this.session.thinkingLevel,
    }
  }

  get cwd(): string {
    return canonicalizePath(this.session.sessionManager.getCwd())
  }

  get loader() {
    return this.session.resourceLoader
  }

  historyTranscript() {
    const entries = this.session.sessionManager.getBranch()
    return {
      items: this.projection.transcript(entries, { trailing: this.getPhase() === "idle" }),
      timings: readTurnTimings(entries),
    }
  }

  history(after?: string): SessionTranscriptPage {
    const full = this.historyTranscript()
    return transcriptPage(full.items, { after }, this.session.sessionId, {
      timings: full.timings,
      externalTurn: false,
    })
  }

  snapshot(): SessionSnapshot {
    const { session } = this
    const model = session.model

    if (!model) throw new Error("Session has no active model")

    const manager = session.sessionManager
    this.emitPendingUpdate()
    const inFlight = this.projection.inFlight(session.state.streamingMessage)
    const entries = manager.getBranch()
    const createdAt = this.sessionCreatedAt()
    const listName = sessionListName({
      name: session.sessionName,
      firstMessage: firstUserMessageText(entries),
    })
    return {
      id: session.sessionId,
      ...(listName === undefined ? {} : { name: listName }),
      cwd: canonicalizePath(manager.getCwd()),
      createdAt,
      updatedAt: this.sessionUpdatedAt(entries, createdAt),
      phase: this.getPhase(),
      ...(this.activity ? { activity: this.activity } : {}),
      model: { provider: model.provider, id: model.id },
      thinkingLevel: session.thinkingLevel,
      attached: false,
      locked: false,
      revision: this.revision,
      transcript: [
        ...(inFlight ? [inFlight] : []),
        ...this.projection.executing(),
        ...(this.shellItem ? [this.shellItem] : []),
      ],
      queue: this.queue.list(),
      tasks: this.tasks,
      notices: [...this.notices],
      ...(this.access === "readonly" ? { readonly: true } : {}),
      ...(this.extensionsOutdated() ? { extensionsOutdated: true } : {}),
      ...this.extensionUiSnapshot(),
    }
  }

  private extensionUiSnapshot() {
    const extensionUi = this.ui.snapshot()
    return extensionUi ? { extensionUi } : {}
  }

  getPhase(): SessionPhase {
    const { session } = this

    if (session.isCompacting) return "compaction"

    if (session.retryAttempt > 0) return "retry"

    if (session.isStreaming) return "turn"

    if (this.shellItem) return "shell"
    return "idle"
  }

  async prompt(input: PromptInput): Promise<void> {
    if (this.busy || !this.session.isIdle || this.queue.hasPending()) {
      await this.followUp(input)
      return
    }
    await this.exclusive(async () => {
      if (!this.session.isIdle) throw new SessionBusyError("A prompt is already running")
      await this.rejectIfAppended()
      const batch = input.attachmentBatch
      const staged = (batch ? this.attachments?.take(batch) : []) ?? []

      if (batch && !staged.length)
        throw new GatewayError(
          "invalid_request",
          `Attachment batch ${batch} is not staged or has expired`,
        )

      try {
        const composed = composePrompt(input.text, staged)

        if (this.extensionCommand(composed.text)) this.recordCommand(input.text)
        await this.session.prompt(
          composed.text,
          composed.images.length ? { images: composed.images } : undefined,
        )

        await this.session.waitForIdle()
      } catch (error) {
        if (batch) this.attachments?.restore(batch, staged)
        throw error
      } finally {
        this.broadcastSnapshot()
      }
    })
  }

  private async runPrompt(text: string, images: PromptImage[]): Promise<void> {
    await this.exclusive(async () => {
      await this.rejectIfAppended()

      try {
        if (this.extensionCommand(text)) this.recordCommand(text)
        await this.session.prompt(text, images.length ? { images } : undefined)
        await this.session.waitForIdle()
      } finally {
        this.broadcastSnapshot()
      }
    })
  }

  private extensionCommand(text: string): boolean {
    if (!text.startsWith("/")) return false
    const space = text.indexOf(" ")
    const name = space === -1 ? text.slice(1) : text.slice(1, space)

    return name !== "" && this.session.extensionRunner.getCommand(name) !== undefined
  }

  private recordCommand(text: string): void {
    const command = text.trim()
    if (!command) return
    this.session.sessionManager.appendCustomEntry(COMMAND_ENTRY, { command })
  }

  private async runExtensionCommand(
    input: PromptInput,
    behavior: "steer" | "followUp",
  ): Promise<boolean> {
    if (!this.extensionCommand(input.text)) return false
    await this.rejectIfAppended()
    this.recordCommand(input.text)
    await this.session.prompt(input.text, { streamingBehavior: behavior })
    return true
  }

  async steer(input: PromptInput): Promise<void> {
    if (await this.runExtensionCommand(input, "steer")) return
    await this.rejectIfAppended()
    await this.queue.add("steer", input.text, input.attachmentBatch)
  }

  async followUp(input: PromptInput): Promise<void> {
    if (await this.runExtensionCommand(input, "followUp")) return
    await this.rejectIfAppended()
    await this.queue.add("follow_up", input.text, input.attachmentBatch)
  }

  moveQueued(queueId: string, index: number): Promise<void> {
    return this.queue.move(queueId, index)
  }

  editQueued(
    queueId: string,
    text: string,
    keepAttachmentIds: readonly string[],
    attachmentBatch?: string,
  ): Promise<void> {
    return this.queue.replace(queueId, text, keepAttachmentIds, attachmentBatch)
  }

  removeQueued(queueId: string): Promise<void> {
    return this.queue.remove(queueId)
  }

  steerQueued(queueId: string): Promise<void> {
    return this.queue.toSteer(queueId)
  }

  interruptQueued(queueId: string): Promise<void> {
    return this.queue.interrupt(queueId, async () => {
      if (this.session.isBashRunning) this.session.abortBash()
      if (!this.session.isIdle) await this.session.abort()
      while (this.busy) await this.busy
    })
  }

  async abort(attachmentBatch?: string): Promise<RestoredDraft | undefined> {
    this.notes.hush()
    const restored = await this.queue.drain(attachmentBatch)

    if (this.session.isBashRunning) this.session.abortBash()
    await this.session.abort()
    return restored
  }

  async compact(instructions?: string): Promise<void> {
    await this.whenIdle(async () => {
      await this.rejectIfAppended()
      await this.session.compact(instructions).catch(() => undefined)
    })
  }

  async shell(line: string, excludeFromContext: boolean): Promise<void> {
    await this.exclusive(async () => {
      if (!this.session.isIdle) throw new SessionBusyError("Session is busy")
      await this.rejectIfAppended()
      const started: ShellTranscriptItem = {
        id: `shell:${randomUUID()}`,
        role: "shell",
        command: line,
        output: "",
        status: "running",
        ...(excludeFromContext ? { excludeFromContext: true } : {}),
        timestamp: Date.now(),
      }
      this.shellItem = started
      this.forwardProgress({ type: "item_started", item: started })
      this.broadcastSnapshot()

      try {
        const hooked = await this.session.extensionRunner.emitUserBash({
          type: "user_bash",
          command: line,
          excludeFromContext,
          cwd: this.session.sessionManager.getCwd(),
        })

        if (hooked?.result)
          this.session.recordBashResult(line, hooked.result, { excludeFromContext })
        else
          await this.session.executeBash(line, (chunk) => this.appendShellOutput(chunk), {
            excludeFromContext,
            ...(hooked?.operations ? { operations: hooked.operations } : {}),
          })
        const leaf = this.session.sessionManager.getLeafEntry()
        const finished =
          leaf?.type === "message" && leaf.message.role === "bashExecution"
            ? toShellItem(leaf.message, leaf.id)
            : { ...this.shellItem, status: "complete" as const }
        this.forwardProgress({ type: "item_finished", item: finished, replaces: started.id })
      } catch (error) {
        this.forwardProgress({
          type: "item_finished",
          item: {
            ...this.shellItem,
            output: error instanceof Error ? error.message : String(error),
            status: "complete",
            exitCode: 1,
          },
          replaces: started.id,
        })
        throw error
      } finally {
        this.shellItem = undefined
        this.broadcastSnapshot()
      }
    })
  }

  private appendShellOutput(chunk: string): void {
    if (!this.shellItem) return
    const output = (this.shellItem.output + chunk).slice(-SHELL_LIVE_OUTPUT)
    this.shellItem = { ...this.shellItem, output }
    this.forwardProgress({ type: "item_updated", item: this.shellItem })
  }

  tree(): SessionTreeView {
    return sessionTreeView(this.session.sessionManager)
  }

  async navigateTree(entryId: string, summarize: boolean): Promise<string | undefined> {
    let editorText: string | undefined
    await this.whenIdle(async () => {
      await this.rejectIfAppended()
      const writable = this.session.getActiveToolNames()
      const result = await this.session.navigateTree(entryId, { summarize })

      if (
        this.access === "write" &&
        readRecordedLoadout(this.session.sessionManager)?.access === "readonly"
      )
        this.session.setActiveToolsByName([...this.session.getActiveToolNames(), ...writable])
      editorText = result.editorText
    })
    return editorText
  }

  async reload(): Promise<void> {
    await this.whenIdle(() => this.reloadExtensions())
  }

  private async reloadExtensions(): Promise<void> {
    const version = this.extensionsVersion()
    this.ui.reset()

    try {
      await this.session.reload()
      this.loadedExtensionsVersion = version
    } finally {
      this.broadcastSnapshot()
    }
  }

  extensionsOutdated(): boolean {
    return this.loadedExtensionsVersion < this.extensionsVersion()
  }

  extensionsChanged(): void {
    if (!this.disposed) this.broadcastSnapshot()
  }

  extensionDiagnostics(): ExtensionUiDiagnostic[] {
    return this.ui.diagnostics()
  }

  private async whenIdle(operation: () => Promise<unknown>): Promise<void> {
    await this.exclusive(async () => {
      if (!this.session.isIdle) throw new SessionBusyError("Session is busy")
      await operation()
    })
  }

  async setModel(model: ModelRef): Promise<void> {
    const resolved = this.session.modelRuntime.getModel(model.provider, model.id)

    if (!resolved) {
      throw new GatewayError(
        "invalid_request",
        `Model ${model.provider}/${model.id} is unavailable`,
      )
    }

    await this.rejectIfAppended()
    await this.session.setModel(resolved)
    this.broadcastSnapshot()
  }

  async setThinking(thinkingLevel: ThinkingLevel): Promise<void> {
    await this.rejectIfAppended()
    this.session.setThinkingLevel(thinkingLevel)
  }

  setSessionName(name: string): void {
    this.session.setSessionName(name)
  }

  subscribe(listener: (event: SessionRuntimeEvent) => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  async bindExtensions(): Promise<void> {
    await this.session.bindExtensions({
      uiContext: this.ui.context,
      mode: "rpc",
      commandContextActions: {
        waitForIdle: () => this.session.waitForIdle(),
        newSession: async () => ({ cancelled: true }),
        fork: async () => ({ cancelled: true }),
        navigateTree: async () => ({ cancelled: true }),
        switchSession: async () => ({ cancelled: true }),
        reload: () => this.reloadExtensions(),
      },
      onError: (error) => {
        console.error("extension error:", error)

        if (this.disposed) return
        this.emit({
          type: "extension_error",
          extension: error.extensionPath,
          event: error.event,
          error: error.error,
        })
      },
    })
  }

  respondExtensionUi(response: ExtensionUiResponse): void {
    this.ui.respond(response)
  }

  extensionDialogs() {
    return this.ui.dialogs()
  }

  async cancelsFork(entryId: string, position: "at" | "before" = "at"): Promise<boolean> {
    const runner = this.session.extensionRunner

    if (!runner.hasHandlers("session_before_fork")) return false
    const result = await runner.emit({ type: "session_before_fork", entryId, position })
    return result?.cancel === true
  }

  async sync(): Promise<boolean> {
    if (this.disposed) return false
    const foreign = this.appendCheck.take()

    if (foreign === "metadata") this.behindFile = true
    if (foreign !== "message" && !(this.behindFile && this.getPhase() === "idle")) return true
    const interrupted = this.getPhase() !== "idle"
    const done = this.yieldSession()

    this.emit({ type: "released", interrupted, done })
    this.listeners.clear()
    await done
    return false
  }

  private async rejectIfAppended(): Promise<void> {
    if (!(await this.sync())) throw changedElsewhere(this.session.sessionId)
  }

  private async yieldSession(): Promise<RestoredDraft | undefined> {
    this.disposed = true
    this.ui.cancelAll()
    const { sessionManager: manager, extensionRunner: runner } = this.session
    const path = manager.getSessionFile()

    this.unsubscribeSession()
    this.session.dispose()
    if (path) manager.setSessionFile(path)

    if (runner.hasHandlers("session_shutdown"))
      await runner
        .emit({ type: "session_shutdown", reason: "reload" })
        .catch((error: unknown) => console.error("session_shutdown failed:", error))

    const restored = this.queue.hasPending()
      ? await this.queue.drain().catch((error: unknown) => {
          console.error("queue drain on yield failed:", error)
          return undefined
        })
      : undefined

    this.unsubscribeTasks?.()
    this.clearPendingUpdate()
    this.onDispose?.()
    return restored
  }

  private trackTurn(): void {
    this.recordTurn(unfinishedTurnEntry(this.session.sessionManager.getBranch())?.id)
  }

  async dispose(): Promise<void> {
    if (this.disposed) return
    this.disposed = true
    this.ui.cancelAll()
    if (this.session.isBashRunning) {
      this.session.abortBash()
      await this.busy
    }
    try {
      if (!this.session.isIdle) await this.session.abort()
    } catch (error) {
      console.error("abort on dispose failed:", error)
    }
    const runner = this.session.extensionRunner

    if (runner.hasHandlers("session_shutdown"))
      await runner
        .emit({ type: "session_shutdown", reason: "quit" })
        .catch((error: unknown) => console.error("session_shutdown failed:", error))
    this.unsubscribeSession()
    this.unsubscribeTasks?.()
    this.clearPendingUpdate()
    this.session.dispose()
    this.listeners.clear()
    this.onDispose?.()
  }

  private async exclusive<T>(operation: () => Promise<T>): Promise<T> {
    if (this.busy) throw new SessionBusyError("Session is busy")

    const run = operation()
    this.busy = run.then(
      () => undefined,
      () => undefined,
    )

    try {
      return await run
    } finally {
      this.busy = undefined
      if (!this.disposed) {
        this.queue.poke()
        this.notes.flush()
      }
    }
  }

  private addNotice(event: SystemEvent, broadcast = true): void {
    this.notices.push({
      id: `notice-${this.notices.length + 1}`,
      role: "system",
      event,
      timestamp: Date.now(),
    })

    if (broadcast) this.broadcastSnapshot()
  }

  private trackActivity(event: AgentSessionEvent): void {
    switch (event.type) {
      case "auto_retry_start":
        this.activity = {
          kind: "retry",
          attempt: event.attempt,
          maxAttempts: event.maxAttempts,
          retryAt: Date.now() + event.delayMs,
          errorMessage: event.errorMessage,
        }
        return
      case "compaction_start":
        this.activity = { kind: "compaction", reason: event.reason, startedAt: Date.now() }
        return
      case "compaction_end":
        this.activity = undefined

        if (event.errorMessage && !event.aborted)
          this.addNotice({ kind: "compaction_failed", errorMessage: event.errorMessage }, false)
        return
      case "auto_retry_end":
        this.activity = undefined
        return
      default:
    }
  }

  private handleEvent(event: AgentSessionEvent): void {
    this.trackActivity(event)
    this.trackFirstToken(event)
    this.notes.observe(event)
    const progress = this.projection.progress(event)

    if (event.type === "message_end") {
      queueMicrotask(() => {
        if (this.disposed) return
        this.trackTurn()

        if (progress) this.forwardProgress(this.withEntryId(progress, event.message))
        this.broadcastSnapshot()
      })
      return
    }

    if (event.type === "session_info_changed") {
      this.onSessionInfoChanged?.()
    }

    if (progress) this.forwardProgress(progress)

    if (QUEUE_EVENTS.has(event.type)) this.queue.poke()

    if (!SNAPSHOT_SKIP_EVENTS.has(event.type)) this.broadcastSnapshot()

    if (event.type === "agent_settled") this.settled(event.aborted)
  }

  private trackFirstToken(event: AgentSessionEvent): void {
    if (event.type !== "message_update" || event.message.role !== "assistant") return
    const { timestamp } = event.message

    if (!event.assistantMessageEvent.type.endsWith("_delta") || this.firstTokens.has(timestamp))
      return
    this.firstTokens.set(timestamp, Math.max(0, Date.now() - timestamp))

    const oldest = this.firstTokens.keys().next().value

    if (this.firstTokens.size > 64 && oldest !== undefined) this.firstTokens.delete(oldest)
  }

  private withEntryId(progress: TranscriptProgress, message: unknown): TranscriptProgress {
    if (
      progress.type !== "item_finished" ||
      (progress.item.role !== "assistant" && progress.item.role !== "user")
    )
      return progress
    const leaf = this.session.sessionManager.getLeafEntry?.()

    if (leaf?.type !== "message" || leaf.message !== message || leaf.id === progress.item.id)
      return progress
    return { ...progress, item: { ...progress.item, id: leaf.id }, replaces: progress.item.id }
  }

  private forwardProgress(progress: TranscriptProgress): void {
    const next = lightLiveProgress(progress, this.session.sessionId)

    if (next.type === "item_updated" || next.type === "assistant_delta") {
      const last = this.pendingProgress.at(-1)

      if (last && sameStream(last, next)) {
        this.pendingProgress[this.pendingProgress.length - 1] =
          last.type === "assistant_delta" && next.type === "assistant_delta"
            ? { ...last, delta: last.delta + next.delta }
            : next
      } else this.pendingProgress.push(next)

      this.pendingUpdateTimer ??= setTimeout(() => {
        this.pendingUpdateTimer = undefined
        this.emitPendingUpdate()
      }, PROGRESS_COALESCE_MS)
      return
    }

    this.emitPendingUpdate()
    this.revision = ++revisionClock
    this.emit({ type: "progress", progress: next })
  }

  private emitPendingUpdate(): void {
    if (this.pendingUpdateTimer) {
      clearTimeout(this.pendingUpdateTimer)
      this.pendingUpdateTimer = undefined
    }

    const pending = this.pendingProgress
    this.pendingProgress = []

    for (const progress of pending) {
      this.revision = ++revisionClock
      this.emit({ type: "progress", progress })
    }
  }

  private clearPendingUpdate(): void {
    if (this.pendingUpdateTimer) clearTimeout(this.pendingUpdateTimer)
    this.pendingUpdateTimer = undefined
    this.pendingProgress = []
  }

  private broadcastSnapshot(): void {
    this.revision = ++revisionClock
    this.emit({ type: "snapshot" })
  }

  private emit(event: SessionRuntimeEvent): void {
    for (const listener of this.listeners) listener(event)
  }

  private sessionCreatedAt(): number {
    const header = this.session.sessionManager.getHeader()
    const timestamp = header?.timestamp

    if (timestamp === undefined) return Date.now()
    const parsed = Date.parse(timestamp)
    return Number.isFinite(parsed) ? parsed : Date.now()
  }

  private sessionUpdatedAt(entries: readonly object[], createdAt: number): number {
    for (let i = entries.length - 1; i >= 0; i--) {
      const time = activityTime(entries[i] as Record<string, unknown>)

      if (time !== undefined) return time
    }
    return createdAt
  }
}
