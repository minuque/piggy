import { randomUUID } from "node:crypto"
import { existsSync } from "node:fs"
import { stat } from "node:fs/promises"
import { isAbsolute } from "node:path"
import {
  CONTEXT_HANDOFF_SUMMARY_MAX,
  describeDispatch,
  DISPATCH_PROMPT_MAX,
  DISPATCH_RECEIPT_ENTRY,
  DISPATCH_SUMMARY_MAX,
  DISPATCH_TITLE_MAX,
  type DispatchCommand,
  type DispatchCommandResult,
  type DispatcherCall,
  type DispatcherCallResult,
  type DispatchInterruption,
  type DispatchRecord,
  type DispatchStatus,
  type SessionMetadata,
  type ThinkingLevel,
  type TranscriptProgress,
  type WorktreeHandoffResult,
  type WorktreeSetup,
} from "@piggy/protocol"
import type { PiHostService, ReadyGrant } from "../app/service.js"
import { GatewayError, SessionBusyError } from "../core/runtime-types.js"
import {
  INTERRUPTED,
  isAsking,
  readSubagentTurn,
  type AgentNote,
  type PiHostSession,
} from "../domains/session/index.js"
import {
  isActiveDispatch,
  isClosedDispatch,
  type DispatchLedger,
} from "../store/dispatch-ledger.js"
import type { GatewayHandlers } from "./gateway-broker.js"
import type { LiveSessions, SettledEvent } from "./live-sessions.js"
import { RequestLedger } from "./request-ledger.js"
import { resolveModel } from "./resolve-model.js"
import { extractToolTarget, RunProgressTracker } from "./run-progress.js"

const PROMPT_EXCERPT = 2_000
const SESSION_NAME = "Dispatcher"
const INTERRUPTION = {
  question:
    "The gateway restarted while the task waited for an answer. The question can no longer be answered; send the task a message to continue.",
  turn: "The gateway restarted before the task finished; send the task a message to continue.",
} satisfies Record<DispatchInterruption, string>
const THINKING_LEVELS = new Set<unknown>([
  "off",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
] satisfies ThinkingLevel[])

type CallFor<Op extends DispatcherCall["op"]> = Extract<DispatcherCall, { op: Op }>
type ResultFor<Op extends DispatcherCall["op"]> = Extract<DispatcherCallResult, { op: Op }>
type HandoffOptions = { branch?: string; setup?: WorktreeSetup }

export interface DispatcherOptions {
  service: PiHostService
  sessions(): LiveSessions
  ledger: DispatchLedger
  sessionsChanged(): void
  progressUpdated?(records: DispatchRecord[]): void
  reportError(error: unknown): void
}

const invalid = (message: string) => new GatewayError("invalid_request", message)
const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error))

function brief(text: string): string {
  const line = text.replace(/\s+/g, " ").trim()
  return line.length > DISPATCH_SUMMARY_MAX ? `${line.slice(0, DISPATCH_SUMMARY_MAX - 1)}…` : line
}

function parseTitle(value: unknown): string {
  const title = (typeof value === "string" ? value : "").replace(/[\p{Cc}\s<>"&]+/gu, " ").trim()

  if (!title) throw invalid("title is required")
  return title.slice(0, DISPATCH_TITLE_MAX)
}

function parsePrompt(value: unknown): string {
  const prompt = typeof value === "string" ? value.trim() : ""

  if (!prompt || prompt.length > DISPATCH_PROMPT_MAX)
    throw invalid(`prompt must have 1 to ${DISPATCH_PROMPT_MAX} characters`)
  return prompt
}

async function parseCwd(value: unknown): Promise<string | undefined> {
  if (value === undefined) return undefined
  if (typeof value !== "string" || !isAbsolute(value))
    throw invalid("cwd must be an absolute path; leave it out for a scratch folder")
  const info = await stat(value).catch(() => undefined)

  if (!info?.isDirectory()) throw invalid(`Not a directory: ${value}`)
  return value
}

function parseThinking(value: unknown): ThinkingLevel | undefined {
  if (value === undefined) return undefined
  if (!THINKING_LEVELS.has(value)) throw invalid(`Unknown thinkingLevel: ${String(value)}`)
  return value as ThinkingLevel
}

function withStatus(record: DispatchRecord, status: DispatchStatus): DispatchRecord {
  const {
    summary: _summary,
    error: _error,
    interrupted: _interrupted,
    acknowledged: _acknowledged,
    ...rest
  } = record
  return { ...rest, status }
}

export class Dispatcher {
  private readonly reported = new Map<string, DispatchStatus>()
  private readonly asked = new Map<string, string>()
  private readonly background = new Set<Promise<void>>()
  private readonly requests = new RequestLedger<ResultFor<"dispatcher.dispatch">>({
    ttlMs: 60 * 60 * 1_000,
    maxSettled: 1_024,
    maxIdChars: 1_024,
  })
  private opening: Promise<SessionMetadata> | undefined
  private closed = false
  private readonly progressTracker = new RunProgressTracker((sessionId) => {
    const record = this.options.ledger.byChild(sessionId)

    if (this.closed || !record || !isActiveDispatch(record)) {
      this.progressTracker.clear(sessionId)
      return
    }

    this.options.progressUpdated?.(this.records())
  })

  constructor(private readonly options: DispatcherOptions) {}

  async start(): Promise<void> {
    try {
      await this.load()
      await this.reconcile()
    } catch (error) {
      this.options.reportError(error)
    }
  }

  async close(): Promise<void> {
    this.closed = true
    this.progressTracker.clearAll()
    await Promise.all(this.background)
    await this.options.ledger.flush()
  }

  records(): DispatchRecord[] {
    return this.options.ledger.records().map((record) => {
      const progress = isActiveDispatch(record)
        ? this.progressTracker.get(record.childSessionId)
        : undefined
      const question =
        record.status === "waiting_ask" ? this.asked.get(record.childSessionId) : undefined
      return {
        ...record,
        ...(progress ? { progress } : {}),
        ...(question ? { question } : {}),
      }
    })
  }

  progress(sessionId: string, progress: TranscriptProgress): void {
    if (progress.type !== "item_started" || progress.item.role !== "tool") return
    if (progress.item.status !== "running") return
    const record = this.options.ledger.byChild(sessionId)

    if (this.closed || !record || !isActiveDispatch(record)) return
    const target = extractToolTarget(progress.item.input)

    this.progressTracker.record(sessionId, {
      tool: progress.item.toolName,
      ...(target ? { target } : {}),
      at: progress.item.timestamp,
    })
  }

  isDispatcher(sessionId: string): boolean {
    return this.options.ledger.dispatcherSessionId === sessionId
  }

  handlers(): GatewayHandlers {
    return {
      "dispatcher.dispatch": (call) =>
        this.requests.run(this.caller(call.sessionId), call.requestId, () => this.dispatch(call)),
      "dispatcher.list": (call) => this.list(call),
      "dispatcher.handoff_worktree": async (call) => {
        this.caller(call.sessionId)
        return {
          op: "dispatcher.handoff_worktree",
          ...(await this.handoff(call.targetSessionId, call)),
        }
      },
      "dispatcher.cleanup": async (call) => {
        this.caller(call.sessionId)
        return {
          op: "dispatcher.cleanup",
          record: await this.cleanup(call.taskId, call.force === true),
        }
      },
      "dispatcher.ack": async (call) => {
        this.caller(call.sessionId)
        return { op: "dispatcher.ack", records: await this.acknowledge(call.taskIds) }
      },
      "dispatcher.context": ({ sessionId }) => {
        const dispatcher = this.isDispatcher(sessionId)
        const task = this.options.ledger.byChild(sessionId)
        const worktree = task?.access === "write" && !task.cleaned && task.worktreePath

        return {
          op: "dispatcher.context",
          dispatcher,
          records: dispatcher ? this.openRecords() : [],
          ...(worktree ? { worktree } : {}),
        }
      },
    }
  }

  async execute(command: DispatchCommand): Promise<DispatchCommandResult> {
    await this.load()

    switch (command.command) {
      case "open_dispatcher":
        return { command: command.command, dispatcher: await this.open() }
      case "dispatch_refresh":
        await Promise.all(this.openRecords().map(({ id }) => this.refreshStats(id)))
        return { command: command.command, records: this.records() }
      case "dispatch_ack":
        await this.acknowledge(command.taskIds)
        return { command: command.command, records: this.records() }
      case "dispatch_merge":
        await this.merge(command.taskId)
        return { command: command.command, records: this.records() }
      case "dispatch_cleanup":
        await this.cleanup(command.taskId, command.force === true)
        return { command: command.command, records: this.records() }
      case "handoff_session_worktree":
        return {
          command: command.command,
          handoff: await this.handoff(command.sessionId, command),
        }
    }
  }

  open(): Promise<SessionMetadata> {
    this.opening ??= this.ensureSession().finally(() => {
      this.opening = undefined
    })
    return this.opening
  }

  describe(session: SessionMetadata): SessionMetadata {
    const { ledger } = this.options

    if (this.isDispatcher(session.id)) return { ...session, dispatcher: true }
    const owner = ledger.dispatcherSessionId
    return owner && ledger.byChild(session.id) ? { ...session, dispatchedBy: owner } : session
  }

  completeHandoff(sessionId: string, summary: string): string {
    const open = this.isDispatcher(sessionId) ? this.openRecords() : []

    if (!open.length) return summary
    const tasks = `\n\n## Open dispatched tasks\n\n${open.map(describeDispatch).join("\n")}`
    return summary + tasks.slice(0, Math.max(0, CONTEXT_HANDOFF_SUMMARY_MAX - summary.length))
  }

  acting(action: "send" | "stop", sessionId: string, targetSessionId: string): void {
    const record = this.options.ledger.byChild(targetSessionId)

    if (!record || !this.isDispatcher(sessionId)) return
    if (action === "stop") {
      if (isActiveDispatch(record)) this.reported.set(record.id, "stopped")
    } else this.reported.delete(record.id)
  }

  activity(sessionId: string): void {
    const record = this.options.ledger.byChild(sessionId)
    const host = record && this.options.service.liveSession(sessionId)
    const phase = host?.getPhase()

    if (this.closed || !record || !host || (phase !== "turn" && phase !== "retry")) return
    const status = host.awaitingAnswer() ? "waiting_ask" : "running"
    const live = host.modelInfo()
    const modelChanged =
      live !== undefined &&
      (record.model?.provider !== live.model.provider ||
        record.model?.id !== live.model.id ||
        record.thinkingLevel !== live.thinkingLevel)

    const asked = status === "waiting_ask" ? host.pendingQuestion() : undefined
    const question = asked && brief(asked)
    const questionChanged = question !== this.asked.get(sessionId)

    if (question) this.asked.set(sessionId, question)
    else this.asked.delete(sessionId)

    if (record.status === status && !modelChanged) {
      if (questionChanged) this.options.progressUpdated?.(this.records())
      return
    }
    const { acknowledged } = record

    this.save(
      this.options.ledger.update(record.id, (item) => ({
        ...withStatus(item, status),
        ...(live ? { model: live.model, thinkingLevel: live.thinkingLevel } : {}),
        ...(acknowledged && this.reported.has(record.id) ? { acknowledged } : {}),
      })),
    )
  }

  settled(sessionId: string, { aborted, pending, error }: SettledEvent): void {
    const record = this.options.ledger.byChild(sessionId)

    if (this.closed || pending || !record) return
    const host = this.options.service.liveSession(sessionId)
    const turn = host ? readSubagentTurn(host.branch()) : undefined

    if (aborted) this.finish(record.id, "stopped", turn?.text)
    else if (error ?? turn?.error)
      this.finish(record.id, "failed", turn?.text, error ?? turn?.error)
    else this.finish(record.id, turn?.outcome === "stopped" ? "stopped" : "completed", turn?.text)
  }

  async forget(sessionId: string): Promise<void> {
    const { ledger } = this.options

    if (this.isDispatcher(sessionId)) await ledger.setDispatcher(undefined)
    const record = ledger.byChild(sessionId)

    if (!record) return
    this.progressTracker.clear(sessionId)
    this.asked.delete(sessionId)
    const folder = record.worktreePath ?? (record.strategy === "scratch" ? record.cwd : undefined)
    const cleaned = folder !== undefined && !existsSync(folder)

    await ledger.update(record.id, (item) => ({
      ...item,
      ...(isActiveDispatch(item) ? { status: "stopped" as const } : {}),
      ...(cleaned ? { cleaned } : {}),
      ...(cleaned || item.worktreePath === undefined ? { acknowledged: true } : {}),
    }))
  }

  private async load(): Promise<void> {
    await this.options.ledger.load().catch((error: unknown) => {
      throw new GatewayError("internal_error", messageOf(error))
    })
  }

  private async reconcile(): Promise<void> {
    const { service, ledger } = this.options
    const active = ledger.records().filter(isActiveDispatch)

    if (active.length) {
      const known = new Set((await service.sessionMetadata()).map((item) => item.id))
      const outcomes = new Map(
        await Promise.all(
          active.map(async (record) => {
            const settled = known.has(record.childSessionId)
              ? await this.recover(record).catch((error: unknown) => {
                  this.options.reportError(error)
                  return withStatus(record, "stopped")
                })
              : withStatus(record, "stopped")
            return [record.id, settled] as const
          }),
        ),
      )

      await ledger.updateAll((record) => outcomes.get(record.id) ?? record)
    }

    for (const record of ledger.records()) this.reported.set(record.id, record.status)
    this.save(this.refreshAll())
  }

  private async refreshAll(): Promise<void> {
    for (const { id } of this.records()) if (!this.closed) await this.refreshStats(id)
  }

  private async recover(record: DispatchRecord): Promise<DispatchRecord> {
    const branch = await this.options.service.sessionBranch(record.childSessionId)
    const { outcome, error, text } = readSubagentTurn(branch)
    const answered = branch.some(
      (entry) => entry.type === "message" && entry.message.role === "assistant",
    )
    const status =
      !answered || outcome === "stopped" || error === INTERRUPTED
        ? "stopped"
        : outcome === "failed"
          ? "failed"
          : "completed"

    const interrupted: DispatchInterruption =
      record.status === "waiting_ask" || isAsking(branch) ? "question" : "turn"

    return {
      ...withStatus(record, status),
      ...(status === "stopped" ? { interrupted, error: INTERRUPTION[interrupted] } : {}),
      ...(text ? { summary: brief(text) } : {}),
      ...(status === "failed" && error ? { error: brief(error) } : {}),
    }
  }

  private async ensureSession(): Promise<SessionMetadata> {
    const { service, ledger } = this.options
    const current = ledger.dispatcherSessionId
    const find = async (id: string) =>
      (await service.sessionMetadata()).find((item) => item.id === id)
    const found = current ? await find(current) : undefined

    if (found) return this.describe(found)
    if (current)
      await this.options
        .sessions()
        .evict(current)
        .catch(() => undefined)
    const id = await service.createDispatcher(SESSION_NAME)

    await ledger.setDispatcher(id)
    this.options.sessionsChanged()
    const created = await find(id)

    if (!created) throw new GatewayError("internal_error", "The dispatcher session was not saved")
    return this.describe(created)
  }

  private async dispatch(
    call: CallFor<"dispatcher.dispatch">,
  ): Promise<ResultFor<"dispatcher.dispatch">> {
    const { service, ledger } = this.options
    const op = "dispatcher.dispatch"
    const title = parseTitle(call.title)
    const prompt = parsePrompt(call.prompt)
    const cwd = await parseCwd(call.cwd)
    const thinkingLevel = parseThinking(call.thinkingLevel)
    const model =
      call.model === undefined
        ? undefined
        : resolveModel(call.model, (await service.listModels()).models)
    const access = call.access ?? "write"
    const childSessionId = randomUUID()
    const grant = await service.workspace.acquire({
      sessionId: childSessionId,
      access,
      ...(cwd ? { cwd } : {}),
      ...(call.isolate || call.branch ? { isolate: true } : {}),
      ...(call.branch ? { branch: call.branch } : {}),
      ...(call.setup ? { setup: call.setup } : {}),
    })

    if (grant.status === "blocked")
      return { op, status: "blocked", cwd: grant.cwd, blockedBy: grant.blockedBy }
    const record = this.recordOf(grant, {
      title,
      prompt,
      childSessionId,
      sessionId: call.sessionId,
    })
    let started = () => {}
    const opened = new Promise<void>((resolve) => (started = resolve))
    const run = this.options
      .sessions()
      .use(
        childSessionId,
        () =>
          service.createSessionAt(grant, {
            id: childSessionId,
            name: title,
            workspace: { access },
            ...(model ? { model } : {}),
            ...(thinkingLevel ? { thinkingLevel } : {}),
          }),
        async (runtime) => {
          const snapshot = await runtime.snapshot()
          const withModel: DispatchRecord = {
            ...record,
            model: snapshot.model,
            thinkingLevel: snapshot.thinkingLevel,
          }
          this.save(ledger.add(withModel))
          this.options.sessionsChanged()
          started()
          await runtime.prompt({ text: prompt })
          const latest = ledger.get(record.id)

          if (
            latest &&
            isActiveDispatch(latest) &&
            runtime.getPhase() === "idle" &&
            !runtime.hasQueuedMessages()
          )
            this.settled(childSessionId, { aborted: false, pending: false })
        },
      )
      .catch((error: unknown) => {
        if (!ledger.get(record.id)) throw error
        if (!this.closed) this.finish(record.id, "failed", undefined, messageOf(error))
      })

    await Promise.race([opened, run])
    return {
      op,
      status: "dispatched",
      taskId: record.id,
      childSessionId,
      title,
      strategy: record.strategy,
      access: record.access,
      cwd: record.cwd,
      ...(record.projectCwd ? { projectCwd: record.projectCwd } : {}),
      ...(record.worktreePath ? { worktreePath: record.worktreePath } : {}),
    }
  }

  private recordOf(
    { strategy, cwd, access, worktree }: ReadyGrant,
    task: { title: string; prompt: string; childSessionId: string; sessionId: string },
  ): DispatchRecord {
    const now = Date.now()
    const projectCwd = worktree?.repoRoot ?? (strategy === "scratch" ? undefined : cwd)

    return {
      id: randomUUID().slice(0, 8),
      dispatcherSessionId: task.sessionId,
      childSessionId: task.childSessionId,
      title: task.title,
      prompt: task.prompt.slice(0, PROMPT_EXCERPT),
      ...(projectCwd ? { projectCwd } : {}),
      cwd,
      strategy,
      access,
      ...(worktree
        ? {
            worktreePath: worktree.worktreePath,
            baseCommit: worktree.baseCommit,
            ...(worktree.branch ? { worktreeBranch: worktree.branch } : {}),
          }
        : {}),
      status: "running",
      createdAt: now,
      updatedAt: now,
    }
  }

  private async list(call: CallFor<"dispatcher.list">): Promise<ResultFor<"dispatcher.list">> {
    this.caller(call.sessionId)
    await Promise.all(this.openRecords().map(({ id }) => this.refreshStats(id)))
    return { op: "dispatcher.list", records: call.all ? this.records() : this.openRecords() }
  }

  private async acknowledge(taskIds: unknown): Promise<DispatchRecord[]> {
    if (!Array.isArray(taskIds) || !taskIds.length) throw invalid("taskIds must list task ids")
    const targets = new Set(taskIds.map((id) => this.task(id).id))
    const active = this.records().find((item) => targets.has(item.id) && isActiveDispatch(item))

    if (active) throw new SessionBusyError(`Task ${active.id} is still running`)
    await this.options.ledger.updateAll((record) =>
      targets.has(record.id) && !record.acknowledged ? { ...record, acknowledged: true } : record,
    )
    return this.records().filter((record) => targets.has(record.id))
  }

  private async merge(taskId: unknown): Promise<void> {
    const record = this.idleTask(taskId)

    if (!record.worktreePath || record.cleaned)
      throw invalid(`Task ${record.id} has no worktree to merge`)
    const diffStats = await this.options.service.workspace.worktrees.merge(record.worktreePath)

    await this.options.ledger.update(record.id, (item) => ({ ...item, diffStats }))
  }

  private async cleanup(taskId: unknown, force: boolean): Promise<DispatchRecord> {
    const record = this.idleTask(taskId)
    const { workspace } = this.options.service

    if (record.cleaned) return record
    if (!record.worktreePath && record.strategy !== "scratch")
      throw invalid(`Task ${record.id} worked in the project folder; there is nothing to clean up`)
    await this.options.sessions().evict(record.childSessionId)
    if (record.worktreePath) await workspace.removeWorktree(record.worktreePath, { force })
    else await workspace.removeScratch(record.cwd)
    await this.options.ledger.update(record.id, ({ diffStats: _diffStats, ...item }) => ({
      ...item,
      cleaned: true,
    }))
    return this.task(record.id)
  }

  private async handoff(
    sessionId: unknown,
    { branch, setup }: HandoffOptions,
  ): Promise<WorktreeHandoffResult> {
    const { service, ledger } = this.options
    const source = (await service.sessionMetadata()).find((item) => item.id === sessionId)

    if (!source?.cwd) throw new GatewayError("not_found", `No such session: ${String(sessionId)}`)
    if (source.subagent) throw invalid("A subagent works in its main session's folder")
    if (this.isDispatcher(source.id)) throw invalid("The dispatcher itself cannot move")
    if (service.workspace.worktrees.owns(source.cwd))
      throw invalid("The session already works in a worktree")
    if (this.options.sessions().isWorking(source.id))
      throw new SessionBusyError("The session is still running; stop it or wait for it to finish")
    if (setup !== undefined && setup !== "none" && setup !== "install")
      throw invalid('setup must be "none" or "install"')
    const moved = await service.handoffToWorktree(source.id, {
      ...(branch ? { branch } : {}),
      ...(setup ? { setup } : {}),
    })
    const { worktreePath, baseCommit, repoRoot } = moved.worktree
    const record = ledger.byChild(source.id)

    if (record) {
      await ledger.update(record.id, (item) => ({
        ...item,
        childSessionId: moved.sessionId,
        projectCwd: repoRoot,
        cwd: moved.cwd,
        strategy: "git-worktree",
        access: "write",
        worktreePath,
        baseCommit,
        ...(branch ? { worktreeBranch: branch } : {}),
      }))
      await this.refreshStats(record.id)
    }

    this.options.sessionsChanged()
    return {
      sessionId: moved.sessionId,
      cwd: moved.cwd,
      worktreePath,
      dirtySource: moved.dirtySource,
    }
  }

  private finish(id: string, status: DispatchStatus, text?: string, error?: string): void {
    const repeated = this.reported.get(id) === status
    const existing = this.options.ledger.get(id)

    if (existing) {
      this.progressTracker.clear(existing.childSessionId)
      this.asked.delete(existing.childSessionId)
    }

    this.save(
      this.options.ledger.update(id, (item) => ({
        ...withStatus(item, status),
        ...(repeated && item.acknowledged ? { acknowledged: true } : {}),
        ...(text ? { summary: brief(text) } : {}),
        ...(error ? { error: brief(error) } : {}),
      })),
    )
    this.save(this.report(id, status))
  }

  private async report(id: string, status: DispatchStatus): Promise<void> {
    const { ledger, service } = this.options

    await this.refreshStats(id)
    const record = ledger.get(id)
    const target = ledger.dispatcherSessionId

    if (this.closed || !record || record.status !== status || this.reported.get(id) === status)
      return
    this.reported.set(id, status)
    if (!target) return
    await this.options.sessions().use(
      target,
      () => service.openSession(target),
      (runtime) => (runtime as PiHostSession).deliver(this.receipt(record)),
    )
  }

  private receipt(record: DispatchRecord): AgentNote {
    const { id: taskId, childSessionId: sessionId, title, status } = record
    const body = describeDispatch(record).replaceAll("</sender", "<\\/sender")

    return {
      customType: DISPATCH_RECEIPT_ENTRY,
      content: `<sender kind="dispatch" task="${taskId}" session="${sessionId}" name="${title}" state="${status}">\n${body}\n</sender>`,
      details: { subject: { taskId, sessionId, title, status } },
    }
  }

  private async refreshStats(id: string): Promise<void> {
    const { ledger, service } = this.options
    const record = ledger.get(id)

    if (!record?.worktreePath || record.cleaned || !existsSync(record.worktreePath)) return
    const diffStats = await service.workspace.worktrees
      .stats(record.worktreePath)
      .catch((error: unknown) => this.options.reportError(error))

    if (!diffStats || JSON.stringify(diffStats) === JSON.stringify(record.diffStats)) return
    await ledger.update(id, (item) => (item.cleaned ? item : { ...item, diffStats }))
  }

  private openRecords(): DispatchRecord[] {
    return this.records().filter((record) => !isClosedDispatch(record))
  }

  private task(taskId: unknown): DispatchRecord {
    const record = typeof taskId === "string" ? this.options.ledger.get(taskId) : undefined

    if (!record) throw new GatewayError("not_found", `No such task: ${String(taskId)}`)
    return record
  }

  private idleTask(taskId: unknown): DispatchRecord {
    const record = this.task(taskId)

    if (isActiveDispatch(record) || this.options.sessions().isWorking(record.childSessionId))
      throw new SessionBusyError(`Task ${record.id} is still running`)
    return record
  }

  private caller(sessionId: string): string {
    if (!this.isDispatcher(sessionId)) throw invalid("Only the dispatcher can manage tasks")
    return sessionId
  }

  private save(work: Promise<void>): void {
    const tracked = work
      .catch((error: unknown) => {
        if (!this.closed) this.options.reportError(error)
      })
      .finally(() => this.background.delete(tracked))

    this.background.add(tracked)
  }
}
