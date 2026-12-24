import { realpath, stat } from "node:fs/promises"
import { dirname, isAbsolute, relative, resolve } from "node:path"
import {
  SUBAGENT_ENTRY,
  SUBAGENT_MAIN,
  SUBAGENT_NAME_MAX,
  SUBAGENT_TEXT_MAX,
  type ModelRef,
  type SessionMetadata,
  type SubagentAnswer,
  type SubagentCall,
  type SubagentInfo,
  type SubagentState,
  type SubagentSummary,
  type TranscriptProgress,
} from "@piggy/protocol"
import type { PiHostService } from "../app/service.js"
import { missingTools } from "../app/subagent-session.js"
import { GatewayError, type SessionRuntime } from "../core/runtime-types.js"
import {
  cutText,
  modelFromBranch,
  readSubagentTurn,
  type AgentNote,
  type PiHostSession,
  type SubagentTurn,
} from "../domains/session/index.js"
import { canonicalizePath } from "../infra/directory.js"
import type { SessionArchivesStore } from "../store/session-archives.js"
import type { GatewayHandlers } from "./gateway-broker.js"
import type { LiveSessionHooks, LiveSessions, SettledEvent } from "./live-sessions.js"
import { resolveModel } from "./resolve-model.js"
import { extractToolTarget, RunProgressTracker } from "./run-progress.js"

const REPORT_CHARS = 16_000
const ANSWER_CHARS = 50_000
const USER_STOPPED = "The user stopped this subagent."
const NO_REPLY = "It finished without calling reply."
const MAIN_STOPPED = "The main agent stopped this subagent."

interface Waiter {
  from: string
  resolve(answer: SubagentAnswer): void
}

interface Run {
  waiters: Set<Waiter>
  owed: Set<string>
  once: boolean
  stoppedByMain: boolean
}

interface Caller {
  sessionId: string
  mainId: string
  name: string
  host: PiHostSession
}

interface Subagent {
  sessionId: string
  parentSessionId: string
  info: SubagentInfo
  updatedAt: number
  archived: boolean
}

type SpawnCall = Extract<SubagentCall, { op: "subagent.spawn" }>

export interface SubagentsOptions {
  service: PiHostService
  sessions(): LiveSessions
  archives: SessionArchivesStore
  updated(session: SessionMetadata): void
  reportError(error: unknown): void
}

const invalid = (message: string) => new GatewayError("invalid_request", message)

function requireText(value: unknown, field: string, max: number): string {
  const text = typeof value === "string" ? value.trim() : ""

  if (!text || text.length > max) throw invalid(`${field} must have 1 to ${max} characters`)
  return text
}

function parseName(value: unknown): string {
  const name = requireText(value, "name", SUBAGENT_NAME_MAX)

  if (/[\p{Cc}<>"&]/u.test(name)) throw invalid('name cannot contain control characters or <>"&')
  if (name.toLowerCase() === SUBAGENT_MAIN) throw invalid(`"${SUBAGENT_MAIN}" is the main agent`)
  return name
}

function parseTools(value: unknown): string[] | undefined {
  if (value === undefined) return undefined

  if (!Array.isArray(value) || value.some((item) => typeof item !== "string" || !item.trim()))
    throw invalid("tools must be a list of tool names")
  const tools = [...new Set(value.map((item: string) => item.trim()))]

  if (tools.some((name) => /^[+-]/.test(name)))
    throw invalid("tools takes plain tool names, without + or -")
  return tools
}

function parseSchema({ schema, wait, once }: SpawnCall): Record<string, unknown> | undefined {
  if (schema === undefined) return undefined

  if (!wait && !once) throw invalid("schema needs wait or once")

  if (typeof schema !== "object" || schema === null || schema.type !== "object")
    throw invalid('schema must be a JSON Schema with type "object"')
  return schema
}

const cut = (text: string, limit: number, more: string) => {
  const part = cutText(text, limit)
  return part.omitted ? `${part.text}\n\n[${part.omitted} more characters${more}]` : part.text
}

const within = (root: string, path: string) => {
  const rest = relative(root, path)
  return rest === "" || (!rest.startsWith("..") && !isAbsolute(rest))
}

export class Subagents implements Omit<LiveSessionHooks, "activity"> {
  private readonly runs = new Map<string, Run>()
  private readonly failures = new Map<string, string>()
  private readonly reserved = new Set<string>()
  private readonly metaCache = new Map<string, SessionMetadata>()
  private readonly progressTracker = new RunProgressTracker((sessionId) => {
    if (!this.isRunning(sessionId)) {
      this.progressTracker.clear(sessionId)
      return
    }
    const cached = this.metaCache.get(sessionId)

    if (cached) {
      this.options.updated(this.describe(cached))
      return
    }

    void this.announce(sessionId).catch((reason) => this.options.reportError(reason))
  })

  constructor(private readonly options: SubagentsOptions) {}

  close(): void {
    this.progressTracker.clearAll()
    this.metaCache.clear()
  }

  progress(sessionId: string, progress: TranscriptProgress): void {
    if (progress.type !== "item_started" || progress.item.role !== "tool") return
    if (progress.item.status !== "running") return
    const host = this.options.service.liveSession(sessionId)

    if (!host?.subagent || !this.isRunning(sessionId)) return
    const target = extractToolTarget(progress.item.input)

    this.progressTracker.record(sessionId, {
      tool: progress.item.toolName,
      ...(target ? { target } : {}),
      at: progress.item.timestamp,
    })
  }

  private isRunning(sessionId: string): boolean {
    return this.runs.has(sessionId) || this.options.sessions().isWorking(sessionId)
  }

  handlers(): GatewayHandlers {
    return {
      "subagent.spawn": (call, signal) => this.spawn(call, signal),
      "subagent.send": async (call, signal) => ({
        op: "subagent.send",
        ...(await this.send(call, signal)),
      }),
      "subagent.answer": async ({ sessionId, name }) => {
        const target = await this.find(this.caller(sessionId), name)
        return { op: "subagent.answer", ...(await this.answer(target)) }
      },
      "subagent.stop": (call) => this.stop(call),
      "subagent.list": async ({ sessionId, archived }) => ({
        op: "subagent.list",
        subagents: (await this.children(this.caller(sessionId).mainId))
          .filter((item) => archived === true || !item.archived)
          .map((item) => this.summary(item)),
      }),
    }
  }

  settled(sessionId: string, { aborted, pending, error }: SettledEvent): void {
    if (pending) return
    if (!this.runs.has(sessionId) && !this.options.service.liveSession(sessionId)?.subagent) return
    this.settle(sessionId, aborted, error)
  }

  private settle(sessionId: string, aborted: boolean, error?: string): void {
    const run = this.runs.get(sessionId)
    const host = this.options.service.liveSession(sessionId)
    const turn = host ? readSubagentTurn(host.branch()) : undefined

    this.runs.delete(sessionId)
    this.progressTracker.clear(sessionId)
    this.metaCache.delete(sessionId)
    const unanswered =
      run && !aborted && host?.subagent?.schema && turn?.outcome === "idle" && !turn.result
    const failure = error ?? (unanswered ? NO_REPLY : undefined)

    if (failure) this.failures.set(sessionId, failure)
    void this.finish(sessionId, run, aborted, turn).catch((reason) =>
      this.options.reportError(reason),
    )
  }

  async userMessage(sessionId: string): Promise<void> {
    if (!this.options.service.liveSession(sessionId)?.subagent) return
    this.failures.delete(sessionId)
    await this.options.archives.patch({ unarchive: [sessionId] })
  }

  private async spawn(call: SpawnCall, signal: AbortSignal) {
    const caller = this.mainCaller(call.sessionId)
    const name = parseName(call.name)
    const task = requireText(call.task, "task", SUBAGENT_TEXT_MAX)
    const tools = parseTools(call.tools)
    const schema = parseSchema(call)

    if (call.context !== undefined && call.context !== "fresh" && call.context !== "fork")
      throw invalid('context must be "fresh" or "fork"')
    const key = JSON.stringify([caller.mainId, name])

    if (this.reserved.has(key)) throw this.duplicate(name)
    this.reserved.add(key)

    try {
      const taken = (await this.children(caller.mainId)).some(
        (item) => !item.archived && item.info.name === name,
      )

      if (taken) throw this.duplicate(name)
      const parent = caller.host.snapshot()
      const model = await this.resolveModel(call.model, parent.model)
      const cwd = await this.resolveCwd(call.cwd, caller.host.cwd)
      const sessionId = await this.options.service.createSubagent(caller.host, {
        name,
        context: call.context ?? "fresh",
        model,
        thinkingLevel: parent.thinkingLevel,
        cwd,
        ...(tools ? { tools } : {}),
        ...(schema ? { schema } : {}),
      })
      const active = await this.openFresh(sessionId, tools)
      const base = {
        op: "subagent.spawn" as const,
        model: `${model.provider}/${model.id}`,
        tools: active,
      }

      if (!call.wait && !call.once) {
        await this.dispatch(sessionId, caller.sessionId, task)
        return { ...base, name, sessionId, state: "working" as const }
      }
      const answer = this.wait(sessionId, caller.sessionId, signal, call.once === true)

      await this.dispatch(sessionId, undefined, task)
      return { ...base, ...(await answer) }
    } finally {
      this.reserved.delete(key)
    }
  }

  private async openFresh(sessionId: string, tools: string[] | undefined): Promise<string[]> {
    const { service } = this.options

    try {
      const active = await this.use(sessionId, async (host) => {
        const missing = missingTools(tools ?? [], host.toolNames("all"))

        if (missing.length)
          throw invalid(`Unknown tools: ${missing.join(", ")}. Use names of your own tools`)
        return host.toolNames("active")
      })
      await this.announce(sessionId)
      return active
    } catch (error) {
      await this.options
        .sessions()
        .evict(sessionId)
        .catch(() => undefined)
      await service.discardSubagent(sessionId)
      throw error
    }
  }

  private async send(
    call: Extract<SubagentCall, { op: "subagent.send" }>,
    signal: AbortSignal,
  ): Promise<SubagentAnswer> {
    const caller = this.caller(call.sessionId)
    const message = requireText(call.message, "message", SUBAGENT_TEXT_MAX)
    const fromMain = caller.sessionId === caller.mainId

    if (call.to === SUBAGENT_MAIN) {
      if (fromMain) throw invalid("You are the main agent; name a subagent")
      if (call.wait) throw invalid("A message to main cannot wait; its reply arrives as a message")
      await this.deliver(caller.mainId, caller, "working", message, "message")
      return { name: SUBAGENT_MAIN, sessionId: caller.mainId, state: "working" }
    }
    const target = await this.find(caller, call.to)
    const { sessionId } = target

    if (sessionId === caller.sessionId) throw invalid("You cannot message yourself")

    if (target.archived) {
      if (!fromMain)
        throw invalid(`${target.info.name} is archived; only the main agent can restore it`)
      await this.options.archives.patch({ unarchive: [sessionId] })
    }

    if (call.wait && this.waitsOn(sessionId, caller.sessionId))
      throw invalid(`${target.info.name} is already waiting for you; send without wait`)

    const answer = call.wait ? this.wait(sessionId, caller.sessionId, signal, false) : undefined

    try {
      if (fromMain)
        await this.dispatch(sessionId, call.wait ? undefined : caller.sessionId, message)
      else {
        const run = this.run(sessionId)

        if (!call.wait) run.owed.add(caller.sessionId)
        await this.deliver(sessionId, caller, "working", message, "message")
      }
    } catch (error) {
      this.settleFailed(sessionId, error)
      if (!answer) throw error
    }

    return answer ?? { name: target.info.name, sessionId, state: "working" }
  }

  private async stop(call: Extract<SubagentCall, { op: "subagent.stop" }>) {
    const caller = this.mainCaller(call.sessionId)
    const target = await this.find(caller, call.name)
    const { sessionId, info } = target
    const run = this.runs.get(sessionId)
    const before = this.state(target).state

    if (run) run.stoppedByMain = true
    const host = this.options.service.liveSession(sessionId)

    if (host) await this.use(sessionId, () => host.abort())

    if (run && this.runs.get(sessionId) === run) this.settle(sessionId, true)

    if (call.archive) await this.options.archives.patch({ archive: [sessionId] })
    const { archives } = await this.options.archives.read()
    return {
      op: "subagent.stop" as const,
      name: info.name,
      sessionId,
      state: before === "working" ? ("stopped" as const) : before,
      archived: archives[sessionId] !== undefined,
    }
  }

  private async dispatch(sessionId: string, owedTo: string | undefined, text: string) {
    const run = this.run(sessionId)

    if (owedTo) run.owed.add(owedTo)
    this.failures.delete(sessionId)
    const busy = await this.use(sessionId, async (host) => {
      const saved = modelFromBranch(host.branch())
      const { model } = host.snapshot()

      if (saved && (saved.provider !== model.provider || saved.id !== model.id))
        throw invalid(`Model ${saved.provider}/${saved.id} is unavailable`)
      if (host.getPhase() === "idle") return false
      await host.steer({ text })
      return true
    }).catch((error: unknown) => {
      if (!this.options.sessions().isWorking(sessionId)) this.runs.delete(sessionId)
      throw error
    })

    if (busy) return
    void this.use(sessionId, async (host) => {
      await host.prompt({ text })

      if (
        this.runs.get(sessionId) === run &&
        host.getPhase() === "idle" &&
        !host.hasQueuedMessages()
      )
        this.settle(sessionId, false)
    }).catch((error: unknown) => {
      if (this.runs.get(sessionId) === run) this.settleFailed(sessionId, error)
    })
  }

  private settleFailed(sessionId: string, error: unknown) {
    this.settle(sessionId, false, error instanceof Error ? error.message : String(error))
  }

  private async finish(
    sessionId: string,
    run: Run | undefined,
    aborted: boolean,
    turn: SubagentTurn | undefined,
  ) {
    const all = await this.subagents()
    const target = all.find((item) => item.sessionId === sessionId)

    if (!target) return
    const answer = await this.answer(target, turn ?? (await this.turn(sessionId)))

    if (aborted) {
      answer.state = "stopped"
      answer.error = run?.stoppedByMain ? MAIN_STOPPED : USER_STOPPED
    }

    if (run) {
      const waited = new Set([...run.waiters].map((waiter) => waiter.from))

      if (run.once && answer.state === "idle")
        await this.options.archives.patch({ archive: [sessionId] })
      for (const waiter of run.waiters) waiter.resolve(answer)

      for (const to of run.owed) {
        const archived = all.some((item) => item.sessionId === to && item.archived)

        if (waited.has(to) || archived || (run.stoppedByMain && to === target.parentSessionId))
          continue
        const body = answer.error ?? (answer.result ? JSON.stringify(answer.result) : answer.text)

        await this.deliver(
          to,
          { name: answer.name, sessionId },
          answer.state,
          body || "(finished without a text answer)",
          "report",
        ).catch((error) => this.options.reportError(error))
      }
    }

    await this.announce(sessionId)
  }

  private note(
    from: Pick<Caller, "name" | "sessionId">,
    state: SubagentState,
    text: string,
    kind: "report" | "message",
  ): AgentNote {
    const body = cut(text, REPORT_CHARS, "; read them with subagent_answer").replaceAll(
      "</sender",
      "<\\/sender",
    )

    return {
      customType: SUBAGENT_ENTRY,
      content: `<sender kind="subagent" name="${from.name}" state="${state}">\n${body}\n</sender>`,
      details: { subject: { name: from.name, sessionId: from.sessionId, state, kind } },
    }
  }

  private async deliver(
    to: string,
    from: Pick<Caller, "name" | "sessionId">,
    state: SubagentState,
    text: string,
    kind: "report" | "message",
  ): Promise<void> {
    const note = this.note(from, state, text, kind)

    await this.use(to, async (host) => {
      await host.deliver(note)

      if (!host.subagent) return
      this.failures.delete(to)
      if (kind === "report") this.run(to).owed.add(host.subagent.parentSessionId)
    })
  }

  private wait(
    sessionId: string,
    from: string,
    signal: AbortSignal,
    once: boolean,
  ): Promise<SubagentAnswer> {
    const run = this.run(sessionId)

    run.once ||= once
    return new Promise((resolveAnswer) => {
      const waiter = { from, resolve: resolveAnswer }
      const leave = () => {
        if (this.runs.get(sessionId) === run && run.waiters.delete(waiter)) run.owed.add(from)
      }

      run.waiters.add(waiter)
      if (signal.aborted) leave()
      else signal.addEventListener("abort", leave, { once: true })
    })
  }

  private waitsOn(from: string, target: string, seen = new Set<string>()): boolean {
    if (from === target) return true
    if (seen.has(from)) return false
    seen.add(from)
    return [...this.runs].some(
      ([sessionId, run]) =>
        [...run.waiters].some((waiter) => waiter.from === from) &&
        this.waitsOn(sessionId, target, seen),
    )
  }

  private run(sessionId: string): Run {
    let run = this.runs.get(sessionId)

    if (!run) {
      run = { waiters: new Set(), owed: new Set(), once: false, stoppedByMain: false }
      this.runs.set(sessionId, run)
    }

    return run
  }

  private use<T>(sessionId: string, operation: (host: PiHostSession) => Promise<T>): Promise<T> {
    const { service } = this.options
    return this.options.sessions().use(
      sessionId,
      () => service.openSession(sessionId),
      (runtime: SessionRuntime) => operation(runtime as PiHostSession),
    )
  }

  private caller(sessionId: string): Caller {
    const host = this.options.service.liveSession(sessionId)

    if (!host) throw new GatewayError("not_found", `Session is not live: ${sessionId}`)
    return {
      sessionId,
      host,
      mainId: host.subagent?.parentSessionId ?? sessionId,
      name: host.subagent?.name ?? SUBAGENT_MAIN,
    }
  }

  private mainCaller(sessionId: string): Caller {
    const caller = this.caller(sessionId)

    if (caller.sessionId !== caller.mainId)
      throw invalid("Only the main agent can start or stop subagents")
    return caller
  }

  private duplicate(name: string): GatewayError {
    return invalid(`A subagent named "${name}" already exists; send to it or pick another name`)
  }

  private async subagents(): Promise<Subagent[]> {
    const [sessions, { archives }] = await Promise.all([
      this.options.service.sessionMetadata(),
      this.options.archives.read(),
    ])
    return sessions.flatMap((item) =>
      item.subagentInfo && item.parentSessionId
        ? [
            {
              sessionId: item.id,
              parentSessionId: item.parentSessionId,
              info: item.subagentInfo,
              updatedAt: item.updatedAt ?? item.createdAt,
              archived: archives[item.id] !== undefined,
            },
          ]
        : [],
    )
  }

  private async children(mainId: string): Promise<Subagent[]> {
    return (await this.subagents()).filter((item) => item.parentSessionId === mainId)
  }

  private async turn(sessionId: string): Promise<SubagentTurn> {
    return readSubagentTurn(await this.options.service.sessionBranch(sessionId))
  }

  private async find({ mainId }: Caller, name: unknown): Promise<Subagent> {
    const children = await this.children(mainId)
    const named = children.filter((item) => item.info.name === name)
    const target = named.find((item) => !item.archived) ?? named[0]

    if (target) return target
    const names = children.flatMap((item) => (item.archived ? [] : [item.info.name]))
    throw new GatewayError(
      "not_found",
      `No subagent named "${String(name)}". ${names.length ? `Current: ${names.join(", ")}` : "There are none"}`,
    )
  }

  private state({ sessionId, info }: Subagent): { state: SubagentState; error?: string } {
    if (this.runs.has(sessionId) || this.options.sessions().isWorking(sessionId))
      return { state: "working" }
    const failure = this.failures.get(sessionId)

    if (failure) return { state: "failed", error: failure }
    return { state: info.outcome, ...(info.error ? { error: info.error } : {}) }
  }

  private summary(item: Subagent): SubagentSummary {
    const { sessionId, info, archived, updatedAt } = item
    return {
      name: info.name,
      sessionId,
      ...this.state(item),
      ...(info.model ? { model: `${info.model.provider}/${info.model.id}` } : {}),
      archived,
      updatedAt,
    }
  }

  private async answer(target: Subagent, settled?: SubagentTurn): Promise<SubagentAnswer> {
    const { sessionId, info } = target
    const turn = settled ?? (await this.turn(sessionId))
    const failure = this.failures.get(sessionId)
    const { state, error } = settled ? this.settledState(settled, failure) : this.state(target)

    return {
      name: info.name,
      sessionId,
      state,
      ...(turn.text ? { text: cut(turn.text, ANSWER_CHARS, " omitted") } : {}),
      ...(turn.result ? { result: turn.result } : {}),
      ...(error ? { error } : {}),
    }
  }

  private settledState(
    turn: SubagentTurn,
    failure: string | undefined,
  ): { state: SubagentState; error?: string } {
    if (failure) return { state: "failed", error: failure }
    return { state: turn.outcome, ...(turn.error ? { error: turn.error } : {}) }
  }

  private async announce(sessionId: string): Promise<void> {
    const session = (await this.options.service.sessionMetadata()).find(
      (item) => item.id === sessionId,
    )

    if (!session) return
    if (this.isRunning(sessionId)) this.metaCache.set(sessionId, session)
    else {
      this.metaCache.delete(sessionId)
      this.progressTracker.clear(sessionId)
    }
    this.options.updated(this.describe(session))
  }

  describe(session: SessionMetadata): SessionMetadata {
    if (!session.subagentInfo) return session
    const error = this.failures.get(session.id)
    const live = this.options.service.liveSession(session.id)?.modelInfo()
    const progress = this.isRunning(session.id) ? this.progressTracker.get(session.id) : undefined
    const { progress: _progress, ...base } = session.subagentInfo
    const info: SubagentInfo = {
      ...base,
      ...(live ? { model: live.model, thinkingLevel: live.thinkingLevel } : {}),
      ...(error ? { outcome: "failed", error } : {}),
      ...(progress ? { progress } : {}),
    }
    return { ...session, subagentInfo: info }
  }

  private async resolveModel(value: unknown, inherited: ModelRef): Promise<ModelRef> {
    if (value === undefined) return inherited
    const { models } = await this.options.service.listModels()
    return resolveModel(value, models, inherited.provider)
  }

  private async resolveCwd(value: unknown, parentCwd: string): Promise<string> {
    if (value === undefined) return parentCwd
    const wanted = resolve(parentCwd, requireText(value, "cwd", 4_096))
    const real = await realpath(wanted).catch(() => undefined)

    if (!real || !(await stat(real)).isDirectory()) throw invalid(`Not a directory: ${wanted}`)
    const cwd = canonicalizePath(real)
    const root = canonicalizePath(await realpath(parentCwd).catch(() => parentCwd))

    if (within(root, cwd)) return cwd

    for (let path = cwd; ; path = dirname(path)) {
      if (await this.options.service.isKnownWorkspace(path)) return cwd
      if (dirname(path) === path) break
    }

    throw invalid(`${wanted} is outside this session's folder and the user's projects`)
  }
}
