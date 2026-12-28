import type { Stats } from "node:fs"
import {
  ASK_ANSWERS_ENTRY,
  SIDECHAT_ENTRY,
  SUBAGENT_ENTRY,
  SUBAGENT_REPLY_TOOL,
  WAITING_TOOLS,
  type SessionCard,
  type SideChatSpec,
  type SubagentInfo,
  type ThinkingLevel,
} from "@piggy/protocol"
import { scanJsonl, type JsonlMark } from "../../infra/jsonl-file.js"
import { isThinkingLevel } from "../providers/index.js"
import { largeToolResultHead, parseEntryLine, type ToolResultHead } from "./entry-line.js"
import { parseSidechatEntry } from "./sidechat-meta.js"
import { messageOutcome, parseSubagentEntry, type TurnOutcome } from "./subagent-meta.js"

const FIRST_MESSAGE_MAX_CHARS = 256

export interface IndexedSession {
  path: string
  id: string
  cwd: string
  name?: string
  firstMessage?: string
  parentSessionPath?: string
  created: Date
  modified: Date
  subagent?: true
  subagentInfo?: Omit<SubagentInfo, "model" | "progress">
  sideChat?: Omit<SideChatSpec, "sessionId">
  version: string
  card: SessionCard
  pendingAsk?: string
}

type BranchNode = { outcome?: TurnOutcome } & (
  | {
      id?: string | undefined
      parentId?: string | null | undefined
      kind: "model_change"
      provider: string
      modelId: string
    }
  | {
      id?: string | undefined
      parentId?: string | null | undefined
      kind: "thinking_level_change"
      thinkingLevel: ThinkingLevel
    }
  | { id?: string | undefined; parentId?: string | null | undefined; kind: "user" }
  | {
      id?: string | undefined
      parentId?: string | null | undefined
      kind: "assistant"
      stopReason?: string | undefined
      hasText: boolean
      toolCallIds?: string[] | undefined
      askCallIds?: string[] | undefined
    }
  | {
      id?: string | undefined
      parentId?: string | null | undefined
      kind: "toolResult"
      toolCallId: string
    }
  | { id?: string | undefined; parentId?: string | null | undefined; kind: "note" }
  | { id?: string | undefined; parentId?: string | null | undefined; kind: "other" }
)

function messageText(message: Record<string, unknown>): string {
  const content = message.content

  if (typeof content === "string") return content

  if (!Array.isArray(content)) return ""
  return content
    .filter((block): block is { type: "text"; text: string } => block?.type === "text")
    .map((block) => block.text)
    .join(" ")
}

function hasAssistantText(message: Record<string, unknown>): boolean {
  const content = message.content

  if (typeof content === "string") return content.length > 0

  if (!Array.isArray(content)) return false
  return content.some(
    (block) =>
      block &&
      typeof block === "object" &&
      (block as { type?: unknown }).type === "text" &&
      typeof (block as { text?: unknown }).text === "string" &&
      (block as { text: string }).text.length > 0,
  )
}

function assistantToolCallIds(message: Record<string, unknown>): string[] | undefined {
  const content = message.content

  if (!Array.isArray(content)) return undefined
  const ids: string[] = []

  for (const block of content) {
    if (
      block &&
      typeof block === "object" &&
      (block as { type?: unknown }).type === "toolCall" &&
      typeof (block as { id?: unknown }).id === "string"
    )
      ids.push((block as { id: string }).id)
  }

  return ids.length > 0 ? ids : undefined
}

export function activityTime(entry: Record<string, unknown>): number | undefined {
  const message = entry.message as Record<string, unknown> | undefined

  if (!message || (message.role !== "user" && message.role !== "assistant")) return undefined

  if (typeof message.timestamp === "number") return message.timestamp
  const at = new Date(String(entry.timestamp)).getTime()
  return Number.isNaN(at) ? undefined : at
}

function trimFirstMessage(text: string): string | undefined {
  if (!text) return undefined
  return text.length > FIRST_MESSAGE_MAX_CHARS ? text.slice(0, FIRST_MESSAGE_MAX_CHARS) : text
}

function askCallIds(message: Record<string, unknown>): string[] | undefined {
  const content = message.content

  if (!Array.isArray(content)) return undefined
  const ids = content.flatMap((block) => {
    const call = block as { type?: unknown; name?: unknown; id?: unknown } | null
    return call?.type === "toolCall" &&
      typeof call.name === "string" &&
      WAITING_TOOLS.includes(call.name) &&
      typeof call.id === "string"
      ? [call.id]
      : []
  })
  return ids.length > 0 ? ids : undefined
}

function answeredAskId(entry: Record<string, unknown>): string | undefined {
  if (entry.type === "custom" && entry.customType === ASK_ANSWERS_ENTRY) {
    const id = (entry.data as { toolCallId?: unknown } | undefined)?.toolCallId
    return typeof id === "string" ? id : undefined
  }

  const message = entry.type === "message" ? (entry.message as Record<string, unknown>) : undefined

  if (message?.role !== "toolResult" || typeof message.toolCallId !== "string") return undefined
  return message.toolCallId
}

function toBranchNode(entry: Record<string, unknown>): BranchNode {
  const id = typeof entry.id === "string" ? entry.id : undefined
  const parentId = typeof entry.parentId === "string" ? entry.parentId : null

  if (
    entry.type === "model_change" &&
    typeof entry.provider === "string" &&
    typeof entry.modelId === "string"
  ) {
    return { id, parentId, kind: "model_change", provider: entry.provider, modelId: entry.modelId }
  }

  if (entry.type === "thinking_level_change" && isThinkingLevel(entry.thinkingLevel)) {
    return { id, parentId, kind: "thinking_level_change", thinkingLevel: entry.thinkingLevel }
  }

  if (entry.type === "message") {
    const message = entry.message as Record<string, unknown> | undefined

    if (message?.role === "user") return { id, parentId, kind: "user" }

    if (message?.role === "assistant") {
      const toolCallIds = assistantToolCallIds(message)
      return {
        id,
        parentId,
        kind: "assistant",
        ...(typeof message.stopReason === "string" ? { stopReason: message.stopReason } : {}),
        hasText: hasAssistantText(message),
        ...(toolCallIds ? { toolCallIds } : {}),
        ...(askCallIds(message) ? { askCallIds: askCallIds(message) } : {}),
      }
    }

    if (message?.role === "toolResult" && typeof message.toolCallId === "string")
      return { id, parentId, kind: "toolResult", toolCallId: message.toolCallId }

    if (message) return { id, parentId, kind: "note" }
  }

  if (entry.type === "custom_message") return { id, parentId, kind: "note" }

  return { id, parentId, kind: "other" }
}

function pendingAsk(
  branch: readonly BranchNode[],
  answered: ReadonlySet<string>,
): string | undefined {
  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const node = branch[index]!

    if (
      node.kind === "other" ||
      node.kind === "model_change" ||
      node.kind === "thinking_level_change" ||
      node.kind === "toolResult"
    )
      continue

    if (node.kind === "assistant" && !node.hasText && !node.toolCallIds) continue
    return node.kind === "assistant" && node.askCallIds?.some((id) => !answered.has(id))
      ? node.id
      : undefined
  }

  return undefined
}

function currentBranch(nodes: readonly BranchNode[]): BranchNode[] {
  const last = nodes.at(-1)

  if (!last?.id) return [...nodes]
  const byId = new Map<string, BranchNode>()

  for (const node of nodes) if (node.id) byId.set(node.id, node)
  const branch: BranchNode[] = []
  const visited = new Set<BranchNode>()

  for (
    let current: BranchNode | undefined = last;
    current && !visited.has(current);
    current = current.parentId ? byId.get(current.parentId) : undefined
  ) {
    visited.add(current)
    branch.push(current)
  }

  return branch.reverse()
}

class BranchTally {
  private readonly toolCalls = new Set<string>()
  private model: { provider: string; id: string } | undefined
  private messageCount = 0
  thinkingLevel: ThinkingLevel | undefined

  add(node: BranchNode): void {
    switch (node.kind) {
      case "model_change":
        this.model = { provider: node.provider, id: node.modelId }
        return
      case "thinking_level_change":
        this.thinkingLevel = node.thinkingLevel
        return
      case "user":
        this.messageCount += 1
        return
      case "assistant":
        for (const callId of node.toolCallIds ?? []) this.toolCalls.add(callId)
        if (node.hasText || (node.stopReason !== "error" && node.stopReason !== "aborted"))
          this.messageCount += 1
        return
      case "toolResult":
        if (this.toolCalls.has(node.toolCallId)) this.messageCount += 1
        return
      default:
    }
  }

  card(id: string, firstMessage: string | undefined): SessionCard {
    return {
      id,
      messageCount: this.messageCount,
      ...(this.model ? { model: this.model } : {}),
      ...(firstMessage ? { firstMessage } : {}),
    }
  }
}

function lastOutcome(branch: readonly BranchNode[]): TurnOutcome {
  for (let index = branch.length - 1; index >= 0; index -= 1) {
    const { outcome } = branch[index]!

    if (outcome) return outcome
  }

  return { outcome: "idle" }
}

class SessionScanner {
  private header: Record<string, unknown> | undefined
  private rejected = false
  private name: string | undefined
  private firstMessage: string | undefined
  private modified: number | undefined
  private subagent = false
  private subagentName: string | undefined
  private sideChat: SideChatSpec | undefined
  private readonly nodes: BranchNode[] = []
  private branch: BranchNode[] = []
  private tally = new BranchTally()
  private branchKnown = true
  private readonly answeredAsks = new Set<string>()

  feed(line: string): boolean {
    if (this.rejected) return false

    if (!this.header) {
      const entry = parseEntryLine(line)

      if (!entry) return true

      if (entry.type !== "session" || typeof entry.id !== "string") {
        this.rejected = true
        return false
      }

      this.header = entry
      return true
    }

    const entry = parseEntryLine(line)

    if (!entry) return true

    if (!this.subagent && entry.type === "custom" && entry.customType === SUBAGENT_ENTRY) {
      this.subagentName = parseSubagentEntry(entry.data, String(this.header.id))?.name
      this.subagent = this.subagentName !== undefined
    }

    if (!this.sideChat && entry.type === "custom" && entry.customType === SIDECHAT_ENTRY) {
      this.sideChat = parseSidechatEntry(entry.data, String(this.header.id))
      if (this.sideChat) {
        this.name = undefined
        this.firstMessage = undefined
      }
    }

    if (entry.type === "session_info") {
      this.name = typeof entry.name === "string" ? entry.name.trim() || undefined : undefined
    } else if (entry.type === "message") {
      const time = activityTime(entry)

      if (time !== undefined) this.modified = time

      if (!this.firstMessage) {
        const message = entry.message as Record<string, unknown> | undefined

        if (message?.role === "user") this.firstMessage = trimFirstMessage(messageText(message))
      }
    }

    const answered = answeredAskId(entry)

    if (answered) this.answeredAsks.add(answered)
    const node = toBranchNode(entry)
    const outcome =
      this.subagent && entry.type === "message"
        ? messageOutcome(entry.message as Record<string, unknown>)
        : undefined

    this.append(outcome ? { ...node, outcome } : node)
    return true
  }

  feedBytes(line: Buffer): boolean {
    const head = this.header ? largeToolResultHead(line) : undefined

    if (!head || head.toolName === SUBAGENT_REPLY_TOOL) return this.feed(line.toString("utf8"))
    this.feedToolResult(head)
    return true
  }

  private feedToolResult({ id, parentId, toolCallId, toolName }: ToolResultHead): void {
    const outcome = this.subagent ? messageOutcome({ role: "toolResult", toolName }) : undefined

    this.answeredAsks.add(toolCallId)
    this.append({ id, parentId, kind: "toolResult", toolCallId, ...(outcome ? { outcome } : {}) })
  }

  private append(node: BranchNode): void {
    this.nodes.push(node)
    const last = this.branch.at(-1)
    const follows = last ? last.id !== undefined && node.parentId === last.id : !node.parentId

    this.branchKnown &&= follows && node.id !== undefined
    if (!this.branchKnown) return
    this.branch.push(node)
    this.tally.add(node)
  }

  private resolveBranch(): void {
    if (this.branchKnown) return
    this.branch = currentBranch(this.nodes)
    this.tally = new BranchTally()
    for (const node of this.branch) this.tally.add(node)
    this.branchKnown = this.nodes.at(-1)?.id !== undefined
  }

  finish(path: string, mtime: Date, version: string): IndexedSession | undefined {
    const header = this.header

    if (this.rejected || !header || typeof header.id !== "string") return undefined
    const created = new Date(String(header.timestamp))
    const fallbackModified = Number.isNaN(created.getTime()) ? mtime : created
    this.resolveBranch()
    const { branch, tally } = this
    const asking = pendingAsk(branch, this.answeredAsks)
    const { thinkingLevel } = tally
    const { sessionId: _sessionId, ...sideChat } = this.sideChat ?? {}

    return {
      path,
      id: header.id,
      cwd: typeof header.cwd === "string" ? header.cwd : "",
      ...(this.name ? { name: this.name } : {}),
      ...(this.firstMessage ? { firstMessage: this.firstMessage } : {}),
      ...(typeof header.parentSession === "string"
        ? { parentSessionPath: header.parentSession }
        : {}),
      created,
      version,
      ...(this.subagent ? { subagent: true as const } : {}),
      ...(this.subagentName
        ? {
            subagentInfo: {
              name: this.subagentName,
              ...lastOutcome(branch),
              ...(thinkingLevel ? { thinkingLevel } : {}),
            },
          }
        : {}),
      ...(this.sideChat ? { sideChat: sideChat as Omit<SideChatSpec, "sessionId"> } : {}),
      modified: new Date(this.modified ?? fallbackModified.getTime()),
      card: tally.card(header.id, this.firstMessage),
      ...(asking ? { pendingAsk: asking } : {}),
    }
  }
}

export function indexSessionText(
  path: string,
  text: string,
  mtime: Date,
  version = "",
): IndexedSession | undefined {
  const scanner = new SessionScanner()

  for (const line of text.split("\n")) {
    if (!scanner.feed(line)) return undefined
  }

  return scanner.finish(path, mtime, version)
}

export interface ResumableScan {
  scanner: SessionScanner
  mark: JsonlMark
}

export async function scanSessionFile(
  path: string,
  info: Stats,
  resume?: ResumableScan,
): Promise<{ session: IndexedSession | undefined; resumable?: ResumableScan }> {
  const scanner = resume?.scanner ?? new SessionScanner()
  const scan = await scanJsonl(path, info, (line) => scanner.feedBytes(line), resume?.mark)

  if (!scan) return resume ? scanSessionFile(path, info) : { session: undefined }
  const unterminated = scan.rest.length > 0

  if (unterminated) scanner.feedBytes(scan.rest)
  const session = scanner.finish(path, info.mtime, `${info.mtimeMs}:${info.size}`)
  return unterminated ? { session } : { session, resumable: { scanner, mark: scan.mark } }
}
