import {
  A2A_ANSWERS_MAX,
  A2A_ENTRY,
  A2A_TEXT_MAX,
  type A2aAnswer,
  type A2aCall,
  type A2aCallResult,
  type A2aInbox,
  type A2aPeer,
  type A2aSendKind,
  type A2aTarget,
  type SessionMetadata,
} from "@piggy/protocol"
import type { PiHostService } from "../app/service.js"
import { GatewayError } from "../core/runtime-types.js"
import {
  assistantText,
  cutText,
  type AgentNote,
  type PiHostSession,
} from "../domains/session/index.js"
import type { SessionArchivesStore } from "../store/session-archives.js"
import type { SessionInboxStore } from "../store/session-inbox.js"
import type { GatewayHandlers } from "./gateway-broker.js"
import type { LiveSessions } from "./live-sessions.js"
import { RequestLedger } from "./request-ledger.js"

const LIST_MAX = 50
const TITLE_CHARS = 80
const ANSWER_CHARS = 50_000

type CallFor<Op extends A2aCall["op"]> = Extract<A2aCall, { op: Op }>
type ResultFor<Op extends A2aCall["op"]> = Extract<A2aCallResult, { op: Op }>

export interface A2aOptions {
  service: PiHostService
  sessions(): LiveSessions
  archives: SessionArchivesStore
  inboxes: SessionInboxStore
  trusted?(sourceSessionId: string, targetSessionId: string): boolean
  acting?(action: "send" | "stop", sourceSessionId: string, targetSessionId: string): void
}

const invalid = (message: string) => new GatewayError("invalid_request", message)

function titleOf({ sessionName }: SessionMetadata): string {
  const title = (sessionName ?? "").replace(/[\p{Cc}<>"&]+/gu, " ").trim()
  return cutText(title, TITLE_CHARS).text || "Untitled session"
}

export class A2a {
  private readonly grants = new Map<string, Map<string, number>>()
  private readonly wokenBy = new Map<string, Set<string>>()
  private readonly sends = new RequestLedger<ResultFor<"a2a.send">>({
    ttlMs: 60 * 60 * 1_000,
    maxSettled: 1_024,
    maxIdChars: 1_024,
  })

  constructor(private readonly options: A2aOptions) {}

  handlers(): GatewayHandlers {
    return {
      "a2a.list": (call) => this.list(call),
      "a2a.send": (call) =>
        this.sends.run(this.caller(call.sessionId), call.requestId, () => this.send(call)),
      "a2a.answer": (call) => this.answer(call),
      "a2a.stop": (call) => this.stop(call),
      "a2a.inbox": (call) => this.inbox(call),
    }
  }

  userMessage(sessionId: string): void {
    this.wokenBy.delete(sessionId)
  }

  async forget(sessionId: string): Promise<void> {
    this.wokenBy.delete(sessionId)
    this.grants.delete(sessionId)
    await this.options.inboxes.remove(sessionId)
  }

  private async list({ sessionId }: CallFor<"a2a.list">): Promise<ResultFor<"a2a.list">> {
    this.caller(sessionId)
    const [sessions, inboxes] = await Promise.all([this.peers(), this.options.inboxes.read()])
    const reachable = [...sessions]
      .sort((a, b) => (b.updatedAt ?? b.createdAt) - (a.updatedAt ?? a.createdAt))
      .flatMap((item): A2aPeer[] => {
        if (item.id === sessionId) return []
        const inbox = inboxes.get(item.id) ?? "open"
        const may = this.sendKind(sessionId, item.id, inbox)

        return may
          ? [{ ...this.describe(item), ...(item.cwd ? { cwd: item.cwd } : {}), inbox, may }]
          : []
      })
    return {
      op: "a2a.list",
      sessions: reachable.slice(0, LIST_MAX),
      more: reachable.length > LIST_MAX,
    }
  }

  private async send(call: CallFor<"a2a.send">): Promise<ResultFor<"a2a.send">> {
    const { sessionId, targetSessionId } = call
    const message = typeof call.message === "string" ? call.message.trim() : ""

    if (!message || message.length > A2A_TEXT_MAX)
      throw invalid(`message must have 1 to ${A2A_TEXT_MAX} characters`)
    const { source, target, inbox } = await this.resolve(sessionId, targetSessionId)
    const as = this.sendKind(sessionId, targetSessionId, inbox)

    if (!as)
      throw invalid(
        inbox === "replies"
          ? `${titleOf(target)} accepts only replies to its own messages, and you have no reply left`
          : `You already used your reply to ${titleOf(target)}; it must write to you again first`,
      )

    if (as === "message") {
      this.addGrants(targetSessionId, sessionId, 1)
      this.markWoken(targetSessionId, sessionId)
    } else this.addGrants(sessionId, targetSessionId, -1)

    this.options.acting?.("send", sessionId, targetSessionId)

    try {
      await this.use(targetSessionId, (host) =>
        host.deliver(this.note(source, as, message), { steer: call.steer === true }),
      )
    } catch (error) {
      if (as === "message") this.revoke(targetSessionId, sessionId)
      else this.addGrants(sessionId, targetSessionId, 1)
      throw error
    }

    return { op: "a2a.send", as, ...this.describe(target), running: true }
  }

  private async answer(call: CallFor<"a2a.answer">): Promise<ResultFor<"a2a.answer">> {
    const { entries = 1 } = call

    if (!Number.isInteger(entries) || entries < 1 || entries > A2A_ANSWERS_MAX)
      throw invalid(`entries must be an integer from 1 to ${A2A_ANSWERS_MAX}`)
    const target = await this.controlled(call.sessionId, call.targetSessionId, "read")
    const branch = await this.options.service.sessionBranch(call.targetSessionId)
    const answers: A2aAnswer[] = []
    let left = ANSWER_CHARS

    for (let index = branch.length - 1; index >= 0 && answers.length < entries; index -= 1) {
      const entry = branch[index]!

      if (entry.type !== "message" || entry.message.role !== "assistant") continue
      const text = assistantText(entry.message.content)

      if (!text) continue
      const part = cutText(text, left)

      left -= part.text.length
      answers.unshift({
        text: part.omitted ? `${part.text}\n\n[${part.omitted} more characters omitted]` : text,
        at: Date.parse(entry.timestamp),
      })
      if (left <= 0) break
    }

    return { op: "a2a.answer", ...this.describe(target), answers }
  }

  private async stop(call: CallFor<"a2a.stop">): Promise<ResultFor<"a2a.stop">> {
    const { targetSessionId } = call
    const target = await this.controlled(call.sessionId, targetSessionId, "stop")
    const { sessionId, title, running } = this.describe(target)
    let withdrawn: AgentNote[] = []

    this.options.acting?.("stop", call.sessionId, targetSessionId)

    if (this.options.service.liveSession(targetSessionId))
      await this.use(targetSessionId, async (host) => {
        withdrawn = host.withdraw(A2A_ENTRY)
        await host.interrupt()
      })

    for (const { details } of withdrawn) {
      const { sessionId: from, kind } = details.subject as { sessionId: string; kind: A2aSendKind }

      if (kind === "message") this.revoke(targetSessionId, from)
    }

    return { op: "a2a.stop", sessionId, title, stopped: running, withdrawn: withdrawn.length }
  }

  private async inbox(call: CallFor<"a2a.inbox">): Promise<ResultFor<"a2a.inbox">> {
    const { sessionId, targetSessionId = sessionId, inbox } = call

    this.caller(sessionId)
    if (targetSessionId !== sessionId) await this.resolve(sessionId, targetSessionId)

    if (inbox !== undefined) {
      if (inbox !== "open" && inbox !== "replies")
        throw invalid('inbox must be "open" or "replies"')
      if (targetSessionId !== sessionId && !this.trusted(sessionId, targetSessionId))
        throw invalid("You can change only your own inbox")
      await this.options.inboxes.set(targetSessionId, inbox)
    }

    return {
      op: "a2a.inbox",
      sessionId: targetSessionId,
      inbox: (await this.options.inboxes.read()).get(targetSessionId) ?? "open",
    }
  }

  private caller(sessionId: string): string {
    const host = this.options.service.liveSession(sessionId)

    if (!host) throw new GatewayError("not_found", `Session is not live: ${sessionId}`)
    if (host.subagent)
      throw invalid("Only a main session can reach other sessions; subagents use subagent_send")
    return sessionId
  }

  private async peers(): Promise<SessionMetadata[]> {
    const [sessions, { archives }] = await Promise.all([
      this.options.service.sessionMetadata(),
      this.options.archives.read(),
    ])
    return sessions.filter(
      (item) => !item.subagent && !item.sideChat && archives[item.id] === undefined,
    )
  }

  private async resolve(sessionId: string, targetSessionId: string) {
    this.caller(sessionId)
    if (sessionId === targetSessionId) throw invalid("You cannot reach yourself")
    const [peers, inboxes, all] = await Promise.all([
      this.peers(),
      this.options.inboxes.read(),
      this.options.service.sessionMetadata(),
    ])
    const target = peers.find((item) => item.id === targetSessionId)

    if (!target)
      throw new GatewayError(
        "not_found",
        `No session you can reach: ${String(targetSessionId)}. Archived sessions and subagents are out of reach`,
      )
    const source = all.find((item) => item.id === sessionId) ?? { id: sessionId, createdAt: 0 }
    return { source, target, inbox: inboxes.get(targetSessionId) ?? "open" }
  }

  private async controlled(
    sessionId: string,
    targetSessionId: string,
    action: "read" | "stop",
  ): Promise<SessionMetadata> {
    const { target, inbox } = await this.resolve(sessionId, targetSessionId)

    if (inbox !== "open" && !this.trusted(sessionId, targetSessionId))
      throw invalid(
        `${titleOf(target)} accepts only replies to its own messages; you cannot ${action} it`,
      )
    return target
  }

  private trusted(sessionId: string, targetSessionId: string): boolean {
    return this.options.trusted?.(sessionId, targetSessionId) === true
  }

  private sendKind(from: string, to: string, inbox: A2aInbox): A2aSendKind | undefined {
    if (this.trusted(from, to)) return "message"
    if (inbox === "open" && !this.wokenBy.get(from)?.has(to)) return "message"
    return this.grants.get(from)?.get(to) ? "reply" : undefined
  }

  private addGrants(holder: string, to: string, change: number): void {
    const held = this.grants.get(holder) ?? new Map<string, number>()
    const count = Math.max(0, (held.get(to) ?? 0) + change)

    if (count) held.set(to, count)
    else held.delete(to)
    this.grants.set(holder, held)
  }

  private markWoken(sessionId: string, by: string): void {
    const sources = this.wokenBy.get(sessionId) ?? new Set<string>()

    sources.add(by)
    this.wokenBy.set(sessionId, sources)
  }

  private revoke(holder: string, to: string): void {
    this.addGrants(holder, to, -1)
    if (!this.grants.get(holder)?.has(to)) this.wokenBy.get(holder)?.delete(to)
  }

  private describe(session: SessionMetadata): A2aTarget {
    return {
      sessionId: session.id,
      title: titleOf(session),
      running: this.options.sessions().isWorking(session.id),
    }
  }

  private note(source: SessionMetadata, kind: A2aSendKind, message: string): AgentNote {
    const title = titleOf(source)
    const body = message.replaceAll("</sender", "<\\/sender")

    return {
      customType: A2A_ENTRY,
      content: `<sender kind="agent" session="${source.id}" name="${title}">\n${body}\n</sender>`,
      details: { subject: { sessionId: source.id, title, kind } },
    }
  }

  private use<T>(sessionId: string, operation: (host: PiHostSession) => Promise<T>): Promise<T> {
    const { service } = this.options
    return this.options.sessions().use(
      sessionId,
      () => service.openSession(sessionId),
      (runtime) => operation(runtime as PiHostSession),
    )
  }
}
