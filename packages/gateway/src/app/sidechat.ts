import { SessionManager, type SessionEntry } from "@earendil-works/pi-coding-agent"
import {
  SIDECHAT_ENTRY,
  type ModelRef,
  type SideChatSpec,
  type ThinkingLevel,
} from "@piggy/protocol"
import { recordAccess, type PiHostSession } from "../domains/session/index.js"
import { GatewayError } from "../core/runtime-types.js"

export interface SideChatBranch {
  sessionId: string
  path: string
  sessionDir: string | undefined
  live: PiHostSession | undefined
  entryId?: string
  model?: ModelRef
  thinkingLevel?: ThinkingLevel
}

function closesTurn(entry: SessionEntry): boolean {
  if (entry.type !== "message" || entry.message.role !== "assistant") return false
  const { stopReason, content } = entry.message

  return (
    (stopReason === "stop" || stopReason === "length") &&
    !content.some((part) => part.type === "toolCall")
  )
}

function sideChatForkPoint(branch: readonly SessionEntry[]): string | undefined {
  let closed = branch.length - 1

  while (closed >= 0 && !closesTurn(branch[closed]!)) closed -= 1

  if (closed < 0) return undefined
  const pending = branch.findIndex(
    (entry, index) => index > closed && entry.type === "message" && entry.message.role !== "system",
  )

  return branch.at(pending < 0 ? -1 : pending - 1)!.id
}

export async function branchSideChat(
  source: SessionManager,
  { sessionId, path, sessionDir, live, entryId, ...options }: SideChatBranch,
): Promise<SessionManager> {
  const current = live?.snapshot()
  const context = source.buildSessionContext()
  const model =
    options.model ??
    current?.model ??
    (context.model && { provider: context.model.provider, id: context.model.modelId })
  const thinkingLevel =
    options.thinkingLevel ?? current?.thinkingLevel ?? (context.thinkingLevel as ThinkingLevel)
  const leafId = sideChatForkPoint(source.getBranch(entryId))

  if (leafId && (await live?.cancelsFork(leafId, "at")))
    throw new GatewayError("invalid_request", "扩展取消了这次分叉")

  const manager = leafId
    ? source
    : SessionManager.create(source.getCwd(), sessionDir, { parentSession: path })

  if (leafId) manager.createBranchedSession(leafId)

  recordAccess(manager, "readonly")
  manager.appendCustomEntry(SIDECHAT_ENTRY, {
    sessionId: manager.getSessionId(),
    parentSessionId: sessionId,
    ...(leafId ? { forkedFromEntryId: leafId } : {}),
  } satisfies SideChatSpec)
  if (manager.getSessionName()) manager.appendSessionInfo("")
  if (model) manager.appendModelChange(model.provider, model.id)
  manager.appendThinkingLevelChange(thinkingLevel)
  return manager
}
