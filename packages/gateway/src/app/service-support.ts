import { join } from "node:path"
import { ModelRuntime } from "@earendil-works/pi-coding-agent"
import type { SessionMetadata } from "@piggy/protocol"
import { sessionListName, type IndexedSession } from "../domains/session/index.js"
import { canonicalizePath } from "../infra/directory.js"

export function createDefaultRuntime(
  agentDir: string | undefined,
): Promise<Awaited<ReturnType<typeof ModelRuntime.create>>> {
  return ModelRuntime.create({
    allowModelNetwork: false,
    ...(agentDir
      ? { authPath: join(agentDir, "auth.json"), modelsPath: join(agentDir, "models.json") }
      : {}),
  })
}

export interface ListedSession {
  info: IndexedSession
  path: string
  parentPath: string | undefined
  base: SessionMetadata
  subagent: Pick<SessionMetadata, "subagent" | "subagentInfo">
  sideChat: Pick<SessionMetadata, "sideChat" | "sideChatParentId" | "sideChatForkEntryId">
}

export function listSession(info: IndexedSession): ListedSession {
  const sessionName = sessionListName(info)
  const { model } = info.card

  return {
    info,
    path: canonicalizePath(info.path),
    parentPath: info.parentSessionPath ? canonicalizePath(info.parentSessionPath) : undefined,
    base: {
      id: info.id,
      createdAt: info.created.getTime(),
      updatedAt: info.modified.getTime(),
      ...(sessionName ? { sessionName } : {}),
      ...(info.cwd ? { cwd: canonicalizePath(info.cwd) } : {}),
    },
    sideChat: info.sideChat
      ? {
          sideChat: true,
          sideChatParentId: info.sideChat.parentSessionId,
          ...(info.sideChat.forkedFromEntryId
            ? { sideChatForkEntryId: info.sideChat.forkedFromEntryId }
            : {}),
        }
      : {},
    subagent: {
      ...(info.subagent ? { subagent: true } : {}),
      ...(info.subagentInfo
        ? { subagentInfo: { ...info.subagentInfo, ...(model ? { model } : {}) } }
        : {}),
    },
  }
}
