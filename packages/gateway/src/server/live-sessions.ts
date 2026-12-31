import { randomUUID } from "node:crypto"
import type {
  Command,
  CommandResult,
  RestoredDraft,
  ServerEvent,
  ServerMessage,
  SessionMetadata,
  SessionSnapshot,
  TranscriptProgress,
} from "@piggy/protocol"
import {
  GatewayError,
  SessionBusyError,
  type SessionRuntime,
  type SessionRuntimeEvent,
  type SessionService,
} from "../core/runtime-types.js"
import { requireAccess } from "../app/workspace-service.js"
import { RequestLedger } from "./request-ledger.js"

export interface ClientConnection {
  readonly sessionIds: Set<string>
  readonly closed: boolean
  send(message: ServerMessage): void
}

interface LiveSession {
  id: string
  runtime: SessionRuntime
  connections: Set<ClientConnection>
  unsubscribe: () => void
  operationCount: number
  unwatch: () => void
  disposing?: Promise<void>
}

export type SettledEvent = Omit<Extract<SessionRuntimeEvent, { type: "settled" }>, "type">

export interface LiveSessionHooks {
  settled(sessionId: string, event: SettledEvent): void
  progress?(sessionId: string, progress: TranscriptProgress): void
  userMessage(sessionId: string): Promise<void>
  describe(session: SessionMetadata): SessionMetadata
}

export interface LiveSessionOptions {
  hooks?: LiveSessionHooks
  service: SessionService
  broadcastServerSnapshot(): void
  broadcastEvent(event: ServerEvent): void
  reportError(error: unknown): void
  isClosing(): boolean
}

type RunCommand =
  | "prompt"
  | "steer"
  | "follow_up"
  | "move_queued"
  | "edit_queued"
  | "remove_queued"
  | "steer_queued"
  | "interrupt_queued"
  | "abort"
  | "set_model"
  | "set_thinking_level"
  | "compact"
  | "shell"
  | "navigate_tree"
  | "reload"
  | "stop_task"
  | "record_ask_answers"
  | "decline_ask"
  | "respond_genui"

function toMetadata(snapshot: SessionSnapshot): SessionMetadata {
  return {
    id: snapshot.id,
    createdAt: snapshot.createdAt,
    updatedAt: snapshot.updatedAt,
    ...(snapshot.name === undefined ? {} : { sessionName: snapshot.name }),
    cwd: snapshot.cwd,
  }
}

function changedElsewhere(sessionId: string): GatewayError {
  return new GatewayError(
    "session_changed_elsewhere",
    `Session ${sessionId} was appended elsewhere`,
  )
}

const PARKED_LIMIT = 5

export class LiveSessions {
  private readonly live = new Map<string, LiveSession>()
  private readonly parked = new Set<string>()
  private readonly running = new Map<string, number>()
  private readonly opening = new Map<string, Promise<LiveSession>>()
  private readonly requests = new RequestLedger()
  private readonly takenOver = new WeakMap<ClientConnection, Set<string>>()
  private readonly watched = new Map<string, Map<ClientConnection, () => void>>()

  constructor(private readonly options: LiveSessionOptions) {}

  async execute(connection: ClientConnection, command: Command): Promise<CommandResult> {
    switch (command.command) {
      case "create_session": {
        const id = randomUUID()
        const { command: _command, ...rest } = command
        const session = await this.attachTo(connection, id, () =>
          this.options.service.createSession({ id, ...rest }),
        )
        return { command: "create_session", session }
      }

      case "set_session_access": {
        const live = this.attached(connection, command.sessionId)

        requireAccess(command.access)
        if (await this.isSideChat(command.sessionId))
          throw new GatewayError("invalid_request", "侧边聊天固定为只读")
        await this.reopenWith(live, () =>
          this.options.service.setSessionAccess(command.sessionId, command.access),
        )
        const snapshot = await this.broadcastSnapshot(live)
        return { command: "set_session_access", session: { ...snapshot, attached: true } }
      }

      case "fork_session": {
        const { sessionId: forkId, editorText } = await this.options.service.forkSession(
          command.sessionId,
          command.entryId,
        )
        const session = await this.attachTo(connection, forkId, () =>
          this.options.service.openSession(forkId),
        )
        return { command: "fork_session", session, ...(editorText ? { editorText } : {}) }
      }

      case "handoff_session_worktree": {
        const handoff = await this.options.service.moveToWorktree(command.sessionId, {
          running: this.isWorking(command.sessionId),
          ...(command.branch ? { branch: command.branch } : {}),
          ...(command.setup ? { setup: command.setup } : {}),
        })

        this.options.broadcastServerSnapshot()
        return { command: command.command, handoff }
      }

      case "create_sidechat": {
        const { command: _command, sessionId, ...options } = command
        const sideChatId = await this.options.service.createSideChat(sessionId, options)
        const session = await this.attachTo(connection, sideChatId, () =>
          this.options.service.openSession(sideChatId),
        )
        const metadata = (await this.options.service.listSessions()).find(
          (item) => item.id === sideChatId,
        )

        if (!metadata) throw new GatewayError("not_found", `Session ${sideChatId} not found`)
        return { command: "create_sidechat", session, metadata }
      }

      case "attach_session": {
        const session = await this.attachTo(
          connection,
          command.sessionId,
          () => this.options.service.openSession(command.sessionId),
          command.after,
        )
        return { command: "attach_session", session }
      }

      case "sync_history": {
        const live = this.attached(connection, command.sessionId)

        if (!(await live.runtime.sync())) throw changedElsewhere(command.sessionId)
        this.sendHistory(connection, live, command.after)
        return { command: "sync_history", sessionId: command.sessionId }
      }

      case "detach_session":
        await this.detach(connection, command.sessionId)
        return { command: "detach_session", sessionId: command.sessionId }
      case "prompt":
        return this.run(connection, command, (runtime) =>
          this.requests.run(command.sessionId, command.requestId, () =>
            runtime.prompt({
              text: command.message,
              ...(command.attachmentBatch === undefined
                ? {}
                : { attachmentBatch: command.attachmentBatch }),
            }),
          ),
        )
      case "steer":
      case "follow_up": {
        const input = {
          text: command.message,
          ...(command.attachmentBatch === undefined
            ? {}
            : { attachmentBatch: command.attachmentBatch }),
        }
        return this.run(connection, command, (runtime) =>
          this.requests.run(command.sessionId, command.requestId, () =>
            command.command === "steer" ? runtime.steer(input) : runtime.followUp(input),
          ),
        )
      }
      case "move_queued":
        return this.run(connection, command, (runtime) =>
          runtime.moveQueued(command.queueId, command.index),
        )
      case "edit_queued":
        return this.run(connection, command, (runtime) =>
          runtime.editQueued(
            command.queueId,
            command.message,
            command.keepAttachmentIds,
            command.attachmentBatch,
          ),
        )
      case "remove_queued":
        return this.run(connection, command, (runtime) => runtime.removeQueued(command.queueId))
      case "steer_queued":
        return this.run(connection, command, (runtime) => runtime.steerQueued(command.queueId))
      case "interrupt_queued":
        return this.run(connection, command, (runtime) => runtime.interruptQueued(command.queueId))
      case "abort":
        return this.run(connection, command, async (runtime) => {
          const restored = await runtime.abort(command.attachmentBatch)
          return restored ? { restored } : undefined
        })
      case "set_model":
        return this.run(connection, command, (runtime) => runtime.setModel(command.model))
      case "set_thinking_level":
        return this.run(connection, command, (runtime) => runtime.setThinking(command.level))
      case "shell":
        return this.run(connection, command, (runtime) =>
          runtime.shell(command.line, command.excludeFromContext === true),
        )
      case "get_tree":
        return {
          command: "get_tree",
          sessionId: command.sessionId,
          tree: this.attached(connection, command.sessionId).runtime.tree(),
        }
      case "navigate_tree":
        return this.run(connection, command, async (runtime) => {
          const editorText = await runtime.navigateTree(command.entryId, command.summarize === true)
          return editorText ? { editorText } : undefined
        })
      case "compact":
        return this.run(connection, command, (runtime) => runtime.compact(command.instructions))
      case "reload":
        return this.run(connection, command, (runtime) => runtime.reload())
      case "stop_task":
        return this.run(connection, command, async (runtime) => runtime.stopTask(command.taskId))
      case "record_ask_answers":
        return this.run(connection, command, (runtime) =>
          runtime.recordAskAnswers(
            command.toolCallId,
            command.answers,
            command.text,
            command.attachmentBatch,
          ),
        )
      case "decline_ask":
        return this.run(connection, command, (runtime) => runtime.declineAsk(command.toolCallId))
      case "respond_genui":
        return this.run(connection, command, (runtime) =>
          runtime.respondGenui(command.toolCallId, command.outcome, command.attachmentBatch),
        )
      case "extension_ui_response":
        this.attached(connection, command.sessionId).runtime.respondExtensionUi(command.response)
        return { command: "extension_ui_response", sessionId: command.sessionId }
      case "watch_session":
        await this.watchFile(connection, command.sessionId)
        return { command: "watch_session", sessionId: command.sessionId }
      case "unwatch_session":
        this.unwatchFile(connection, command.sessionId)
        return { command: "unwatch_session", sessionId: command.sessionId }
    }
  }

  async disconnect(connection: ClientConnection) {
    this.clearWatches(connection)
    const sessions = [...connection.sessionIds].flatMap((id) => this.live.get(id) ?? [])
    connection.sessionIds.clear()

    for (const live of sessions) live.connections.delete(connection)
    const results = await Promise.allSettled(sessions.map((live) => this.maybeDispose(live)))

    for (const result of results)
      if (result.status === "rejected") this.options.reportError(result.reason)
  }

  private async isSideChat(sessionId: string): Promise<boolean> {
    const sessions = await this.options.service.listSessions()
    return sessions.some((item) => item.id === sessionId && item.sideChat)
  }

  async listMetadata(): Promise<SessionMetadata[]> {
    const stored = await this.options.service.listSessions()
    const liveById = new Map<string, SessionSnapshot>()

    for (const live of this.live.values())
      if (!live.disposing) liveById.set(live.id, await this.snapshotOf(live))

    const metadata = stored.map((item) => {
      const snapshot = liveById.get(item.id)

      if (!snapshot) return item
      liveById.delete(item.id)
      const liveMeta = toMetadata(snapshot)
      const updatedAt = Math.max(item.updatedAt ?? 0, liveMeta.updatedAt ?? 0)
      return {
        ...item,
        ...liveMeta,
        ...(updatedAt > 0 ? { updatedAt } : {}),
      }
    })

    for (const snapshot of liveById.values()) metadata.push(toMetadata(snapshot))
    return metadata
  }

  hasWork(): boolean {
    return this.opening.size > 0 || [...this.live.values()].some((live) => this.isBusy(live))
  }

  isWorking(sessionId: string): boolean {
    const live = this.live.get(sessionId)
    return live !== undefined && !live.disposing && this.isBusy(live)
  }

  async use<T>(
    sessionId: string,
    open: () => Promise<SessionRuntime>,
    operation: (runtime: SessionRuntime) => Promise<T>,
  ): Promise<T> {
    const live = await this.acquire(sessionId, open)

    this.unpark(sessionId)
    live.operationCount += 1

    try {
      return await operation(live.runtime)
    } finally {
      live.operationCount -= 1
      this.scheduleDispose(live)
    }
  }

  runningSessions(): Record<string, number> {
    return Object.fromEntries(this.running)
  }

  async evict(sessionId: string) {
    const pending = this.opening.get(sessionId)
    if (pending) await pending.catch(() => undefined)

    const live = this.live.get(sessionId)
    if (!live) return

    if (live.disposing) {
      await live.disposing
      return
    }

    if (this.inUse(live)) throw new SessionBusyError("会话正在使用中，请先停止运行或关闭会话")

    await this.release(live)
  }

  async close() {
    for (const watchers of this.watched.values()) for (const stop of watchers.values()) stop()
    this.watched.clear()
    await Promise.allSettled([...this.opening.values()])
    const sessions = [...this.live.values()]
    this.live.clear()
    this.parked.clear()
    await Promise.all(
      sessions.map(async (live) => {
        if (live.disposing) return live.disposing
        live.unsubscribe()
        live.unwatch()
        await live.runtime.dispose()
      }),
    )
  }

  private async watchFile(connection: ClientConnection, sessionId: string) {
    const watchers = this.watched.get(sessionId) ?? new Map<ClientConnection, () => void>()

    this.watched.set(sessionId, watchers)

    if (watchers.has(connection)) return
    const { stop, ready } = this.options.service.watchSession(sessionId, () =>
      connection.send({ type: "event", event: { type: "session_file_changed", sessionId } }),
    )

    watchers.set(connection, stop)
    await ready
  }

  private unwatchFile(connection: ClientConnection, sessionId: string) {
    const watchers = this.watched.get(sessionId)

    watchers?.get(connection)?.()

    if (!watchers?.delete(connection) || watchers.size > 0) return
    this.watched.delete(sessionId)
  }

  private clearWatches(connection: ClientConnection) {
    for (const [sessionId, watchers] of [...this.watched]) {
      const stop = watchers.get(connection)

      if (!stop) continue
      stop()
      watchers.delete(connection)

      if (watchers.size === 0) this.watched.delete(sessionId)
    }
  }

  private async attachTo(
    connection: ClientConnection,
    id: string,
    acquire: () => Promise<SessionRuntime>,
    after?: string,
  ): Promise<SessionSnapshot> {
    const live = await this.acquire(id, acquire)

    if (connection.closed) {
      await this.maybeDispose(live)
      throw new GatewayError("invalid_request", "Connection closed while attaching to a session")
    }

    this.unpark(live.id)
    this.takenOver.get(connection)?.delete(live.id)
    connection.sessionIds.add(live.id)
    live.connections.add(connection)
    this.sendHistory(connection, live, after)
    const snapshot = await this.broadcastSnapshot(live)
    this.options.broadcastServerSnapshot()

    for (const request of live.runtime.extensionDialogs())
      connection.send({
        type: "event",
        event: { type: "extension_ui_request", sessionId: live.id, request },
      })
    return { ...snapshot, attached: true }
  }

  private sendHistory(connection: ClientConnection, live: LiveSession, after?: string) {
    connection.send({
      type: "event",
      event: { type: "session_history", sessionId: live.id, page: live.runtime.history(after) },
    })
  }

  private async detach(connection: ClientConnection, sessionId: string) {
    this.takenOver.get(connection)?.delete(sessionId)

    if (!connection.sessionIds.delete(sessionId)) return
    const live = this.live.get(sessionId)

    if (live) {
      live.connections.delete(connection)

      if (live.connections.size > 0 && !live.disposing) await this.broadcastSnapshot(live)
      await this.maybeDispose(live)
    }

    this.options.broadcastServerSnapshot()
  }

  private attached(connection: ClientConnection, sessionId: string): LiveSession {
    if (this.takenOver.get(connection)?.has(sessionId)) throw changedElsewhere(sessionId)

    if (!connection.sessionIds.has(sessionId))
      throw new GatewayError(
        "invalid_request",
        `Connection is not attached to session ${sessionId}`,
      )
    const live = this.live.get(sessionId)

    if (!live || live.disposing)
      throw new GatewayError("not_found", `Session is not live: ${sessionId}`)
    return live
  }

  private async run(
    connection: ClientConnection,
    command: Extract<Command, { command: RunCommand }>,
    operation: (
      runtime: SessionRuntime,
    ) => Promise<{ restored?: RestoredDraft; editorText?: string } | void>,
  ): Promise<CommandResult> {
    const live = this.attached(connection, command.sessionId)
    live.operationCount += 1

    try {
      if (
        command.command === "prompt" ||
        command.command === "steer" ||
        command.command === "follow_up"
      )
        await this.options.hooks?.userMessage(command.sessionId)
      const extra = await operation(live.runtime)
      const snapshot = await this.broadcastSnapshot(live)
      const session = { ...snapshot, attached: true }

      if (command.command === "abort")
        return {
          command: command.command,
          session,
          ...(extra?.restored ? { restored: extra.restored } : {}),
        }

      if (command.command === "navigate_tree")
        return {
          command: command.command,
          session,
          ...(extra?.editorText ? { editorText: extra.editorText } : {}),
        }
      return { command: command.command, session }
    } finally {
      live.operationCount -= 1
      this.scheduleDispose(live)
    }
  }

  private async acquire(id: string, acquire: () => Promise<SessionRuntime>): Promise<LiveSession> {
    for (;;) {
      const existing = this.live.get(id)

      if (existing) {
        if (existing.disposing) {
          await existing.disposing
          continue
        }

        return existing
      }

      const pending = this.opening.get(id)

      if (pending) return pending
      const created = this.create(id, acquire)
      this.opening.set(id, created)

      try {
        return await created
      } finally {
        if (this.opening.get(id) === created) this.opening.delete(id)
      }
    }
  }

  private async create(id: string, acquire: () => Promise<SessionRuntime>): Promise<LiveSession> {
    const runtime = await acquire()

    if (this.options.isClosing()) {
      await runtime.dispose()
      throw new GatewayError("internal_error", "Gateway closed while opening a session")
    }

    const snapshot = await runtime.snapshot()

    if (snapshot.id !== id) {
      await runtime.dispose()
      throw new GatewayError("invalid_request", `Runtime returned session ${snapshot.id} for ${id}`)
    }

    const live: LiveSession = {
      id,
      runtime,
      connections: new Set(),
      unsubscribe: () => {},
      operationCount: 0,
      unwatch: () => {},
    }

    live.unsubscribe = runtime.subscribe((event) => this.handleEvent(live, event))
    this.live.set(id, live)
    const sync = () => void live.runtime.sync().catch((error) => this.options.reportError(error))
    const watch = this.options.service.watchSession(id, sync)
    live.unwatch = watch.stop
    void watch.ready.then(sync)
    return live
  }

  private handleEvent(live: LiveSession, event: SessionRuntimeEvent) {
    if (event.type === "released") {
      live.disposing = this.handOver(live, event)
      return
    }

    if (event.type === "settled") {
      const { type: _type, ...detail } = event

      this.options.hooks?.settled(live.id, detail)
      return
    }

    if (event.type === "extension_ui") {
      const message: ServerMessage = {
        type: "event",
        event: { type: "extension_ui_request", sessionId: live.id, request: event.request },
      }

      for (const connection of live.connections) connection.send(message)
      return
    }

    if (event.type === "extension_error") {
      const { type: _type, ...detail } = event
      const message: ServerMessage = {
        type: "event",
        event: { type: "extension_error", sessionId: live.id, ...detail },
      }

      for (const connection of live.connections) connection.send(message)
      return
    }

    if (event.type === "progress") {
      const message: ServerMessage = {
        type: "event",
        event: { type: "session_progress", sessionId: live.id, progress: event.progress },
      }

      for (const connection of live.connections) connection.send(message)
      this.options.hooks?.progress?.(live.id, event.progress)
    } else {
      void this.broadcastSnapshot(live).catch((error) => this.options.reportError(error))
    }

    this.scheduleDispose(live)
  }

  private async snapshotOf(live: LiveSession): Promise<SessionSnapshot> {
    const snapshot = await live.runtime.snapshot()
    return {
      ...snapshot,
      phase: live.runtime.getPhase(),
      attached: live.connections.size > 0,
      locked: true,
    }
  }

  private async broadcastSnapshot(live: LiveSession) {
    const snapshot = await this.snapshotOf(live)
    if (live.disposing) return snapshot
    const running =
      snapshot.phase !== "idle" ||
      snapshot.tasks.some((task) => task.status === "running" || task.status === "queued")

    if (running) this.markRunning(live.id, true)

    for (const connection of live.connections)
      connection.send({ type: "event", event: { type: "session_snapshot", snapshot } })

    if (!running) this.markRunning(live.id, false)
    return snapshot
  }

  private markRunning(sessionId: string, running: boolean) {
    if (this.running.has(sessionId) === running) return

    if (!running) {
      this.running.delete(sessionId)
      this.options.broadcastEvent({ type: "session_running_changed", sessionId })
      return
    }

    const runningSince = Date.now()
    this.running.set(sessionId, runningSince)
    this.options.broadcastEvent({ type: "session_running_changed", sessionId, runningSince })
  }

  private scheduleDispose(live: LiveSession) {
    void this.maybeDispose(live).catch((error) => this.options.reportError(error))
  }

  private inUse(live: LiveSession): boolean {
    return (
      this.options.isClosing() ||
      live.disposing !== undefined ||
      live.connections.size > 0 ||
      this.isBusy(live)
    )
  }

  private isBusy(live: LiveSession): boolean {
    return (
      live.operationCount > 0 ||
      live.runtime.getPhase() !== "idle" ||
      live.runtime.hasRunningTasks() ||
      live.runtime.hasQueuedMessages()
    )
  }

  private async maybeDispose(live: LiveSession): Promise<void> {
    if (this.inUse(live)) return live.disposing

    await this.park(live)
  }

  private unpark(sessionId: string): void {
    if (this.parked.delete(sessionId)) this.options.service.occupy(sessionId, true)
  }

  private async reopenWith(live: LiveSession, change: () => Promise<void>): Promise<void> {
    if (this.isBusy(live)) throw new SessionBusyError()
    const reopening = this.replaceRuntime(live, change)

    live.disposing = reopening.catch(() => undefined)

    try {
      await reopening
    } catch (error) {
      this.live.delete(live.id)
      live.unwatch()

      for (const connection of live.connections) {
        connection.sessionIds.delete(live.id)
        connection.send({
          type: "event",
          event: { type: "session_released", sessionId: live.id, interrupted: false },
        })
      }
      live.connections.clear()
      throw error
    }

    this.scheduleDispose(live)
  }

  private async replaceRuntime(live: LiveSession, change: () => Promise<void>): Promise<void> {
    live.unsubscribe()
    await live.runtime.dispose()
    await change()
    const runtime = await this.options.service.openSession(live.id)

    if (this.options.isClosing()) {
      await runtime.dispose()
      throw new GatewayError("internal_error", "Gateway closed while reopening a session")
    }

    live.runtime = runtime
    live.unsubscribe = runtime.subscribe((event) => this.handleEvent(live, event))
    delete live.disposing
  }

  private async park(live: LiveSession): Promise<void> {
    if (this.parked.has(live.id)) return
    this.parked.add(live.id)
    this.options.service.occupy(live.id, false)
    const overflow = [...this.parked].slice(0, Math.max(0, this.parked.size - PARKED_LIMIT))

    for (const id of overflow) {
      this.parked.delete(id)
      const victim = this.live.get(id)

      if (victim && !this.inUse(victim)) await this.release(victim)
    }
  }

  private async handOver(
    live: LiveSession,
    event: Extract<SessionRuntimeEvent, { type: "released" }>,
  ): Promise<void> {
    const { interrupted, done } = event

    live.unwatch()
    for (const connection of live.connections) {
      const taken = this.takenOver.get(connection) ?? new Set<string>()

      this.takenOver.set(connection, taken.add(live.id))
    }
    this.options.hooks?.settled(live.id, {
      aborted: false,
      pending: false,
      error: "The session was taken over by another program.",
    })
    this.parked.delete(live.id)
    const restored = await done.finally(() => {
      if (this.live.get(live.id) === live) this.live.delete(live.id)
    })
    const connections = [...live.connections]

    live.connections.clear()
    for (const [index, connection] of connections.entries()) {
      connection.sessionIds.delete(live.id)
      connection.send({
        type: "event",
        event: {
          type: "session_released",
          sessionId: live.id,
          interrupted,
          ...(index === 0 && restored ? { restored } : {}),
        },
      })
    }
    const tasksRunning = live.runtime.hasRunningTasks()

    if (!tasksRunning) this.markRunning(live.id, false)
    if (this.options.isClosing()) return
    this.options.broadcastServerSnapshot()

    if (tasksRunning) void this.reopen(live.id)
  }

  private async reopen(id: string): Promise<void> {
    try {
      await this.maybeDispose(await this.acquire(id, () => this.options.service.openSession(id)))
    } catch (error) {
      this.markRunning(id, false)

      if (!(error instanceof GatewayError)) this.options.reportError(error)
    }
  }

  private async release(live: LiveSession): Promise<void> {
    this.parked.delete(live.id)
    live.unsubscribe()
    live.unwatch()
    live.disposing = live.runtime.dispose().finally(() => {
      if (this.live.get(live.id) === live) this.live.delete(live.id)
    })
    await live.disposing

    if (!this.options.isClosing()) this.options.broadcastServerSnapshot()
  }
}
