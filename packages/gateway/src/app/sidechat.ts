import { SessionManager } from "@earendil-works/pi-coding-agent"
import {
  SIDECHAT_ENTRY,
  type ModelRef,
  type SideChatSpec,
  type ThinkingLevel,
} from "@piggy/protocol"
import { forkPoint, recordAccess, type PiHostSession } from "../domains/session/index.js"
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
  const leafId = forkPoint(source.getBranch(entryId))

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
  if (model) manager.appendModelChange(model.provider, model.id)
  manager.appendThinkingLevelChange(thinkingLevel)
  return manager
}
