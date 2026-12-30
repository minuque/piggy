import type {
  ManagedWorktree,
  SessionMetadata,
  WorktreeHandoffResult,
  WorktreeSetup,
} from "@piggy/protocol"
import { GatewayError, SessionBusyError } from "../core/runtime-types.js"

export interface MoveToWorktreeOptions {
  running: boolean
  branch?: string
  setup?: WorktreeSetup
}

export interface MovableSessions {
  readonly workspace: { readonly worktrees: { owns(cwd: string): boolean } }
  sessionMetadata(): Promise<SessionMetadata[]>
  handoffToWorktree(
    sessionId: string,
    options: { branch?: string; setup?: WorktreeSetup },
  ): Promise<{ sessionId: string; cwd: string; worktree: ManagedWorktree; dirtySource: boolean }>
}

export async function moveSessionToWorktree(
  service: MovableSessions,
  sessionId: string,
  { running, branch, setup }: MoveToWorktreeOptions,
): Promise<WorktreeHandoffResult> {
  const source = (await service.sessionMetadata()).find((item) => item.id === sessionId)
  const invalid = (message: string) => new GatewayError("invalid_request", message)

  if (!source?.cwd) throw new GatewayError("not_found", `No such session: ${sessionId}`)
  if (source.sideChat) throw invalid("A side chat stays read-only in its parent's folder")
  if (source.subagent) throw invalid("A subagent works in its main session's folder")
  if (service.workspace.worktrees.owns(source.cwd))
    throw invalid("The session already works in a worktree")
  if (running)
    throw new SessionBusyError("The session is still running; stop it or wait for it to finish")
  if (setup !== undefined && setup !== "none" && setup !== "install")
    throw invalid('setup must be "none" or "install"')
  const moved = await service.handoffToWorktree(source.id, {
    ...(branch ? { branch } : {}),
    ...(setup ? { setup } : {}),
  })

  return {
    sessionId: moved.sessionId,
    cwd: moved.cwd,
    worktreePath: moved.worktree.worktreePath,
    dirtySource: moved.dirtySource,
  }
}
