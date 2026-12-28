import type { SessionMetadata } from "@piggy/protocol"
import { GatewayError } from "../core/runtime-types.js"
import { isPathWithin } from "../infra/directory.js"
import type { WorkspaceService } from "./workspace-service.js"

export interface SessionRemovalPlan {
  groups: string[][]
  files: number
  folder?: string
  subagents: number
  sideChats: number
}

function usesFolder(sessions: readonly SessionMetadata[], root: string): boolean {
  return sessions.some(({ cwd }) => cwd !== undefined && isPathWithin(root, cwd))
}

export async function planRemoval(
  sessions: readonly SessionMetadata[],
  sessionIds: readonly string[],
  workspace: WorkspaceService,
): Promise<SessionRemovalPlan> {
  const children = new Map<string, string[]>()

  const sideChats = new Set<string>()

  for (const { id, subagent, parentSessionId, sideChat, sideChatParentId } of sessions) {
    const parentId = sideChat ? sideChatParentId : subagent ? parentSessionId : undefined

    if (sideChat) sideChats.add(id)
    if (parentId) children.set(parentId, [...(children.get(parentId) ?? []), id])
  }

  const order = new Set<string>()
  const visit = (id: string) => {
    if (order.has(id)) return
    for (const child of children.get(id) ?? []) visit(child)
    order.add(id)
  }

  for (const id of sessionIds) visit(id)
  const requested = new Set(sessionIds)
  const grouped = new Set<string>()
  const groups: string[][] = []

  for (const id of [...order].reverse()) {
    if (grouped.has(id)) continue
    const group: string[] = []
    const collect = (member: string) => {
      if (grouped.has(member)) return
      grouped.add(member)
      for (const child of children.get(member) ?? []) collect(child)
      group.push(member)
    }

    collect(id)
    groups.push(group)
  }

  const included = [...order].filter((id) => !requested.has(id))
  let files = 0
  const filled: string[] = []

  for (const folder of ownFolders(sessions, order, workspace)) {
    const count = await workspace.scratchFiles(folder)

    files += count
    if (count > 0) filled.push(folder)
  }

  return {
    groups,
    files,
    ...(filled.length === 1 ? { folder: filled[0]! } : {}),
    subagents: included.filter((id) => !sideChats.has(id)).length,
    sideChats: included.filter((id) => sideChats.has(id)).length,
  }
}

function ownFolders(
  sessions: readonly SessionMetadata[],
  doomed: ReadonlySet<string>,
  workspace: WorkspaceService,
): Set<string> {
  const kept = sessions.filter(({ id }) => !doomed.has(id))

  return new Set(
    sessions.flatMap(({ id, cwd }) =>
      doomed.has(id) && cwd && workspace.isScratch(cwd) && !usesFolder(kept, cwd) ? [cwd] : [],
    ),
  )
}

export async function discardFolders(
  sessions: readonly SessionMetadata[],
  sessionIds: readonly string[],
  workspace: WorkspaceService,
  options: { discardFiles?: boolean } = {},
): Promise<Map<string, string>> {
  const doomed = new Set(sessionIds)
  const blocked = new Map<string, string>()

  for (const folder of ownFolders(sessions, doomed, workspace)) {
    try {
      await workspace.removeScratch(folder, { force: options.discardFiles === true })
    } catch (error) {
      if (!(error instanceof GatewayError)) throw error
      for (const { id, cwd } of sessions)
        if (doomed.has(id) && cwd === folder) blocked.set(id, error.message)
    }
  }

  return blocked
}

export async function reclaimWorkspaces(
  kept: readonly SessionMetadata[],
  folders: ReadonlySet<string>,
  workspace: WorkspaceService,
  options: { discardFiles?: boolean },
): Promise<void> {
  for (const cwd of folders) {
    try {
      const root = await workspace.reclaimable(cwd)

      if (root && !usesFolder(kept, root)) await workspace.reclaim(root, options)
    } catch (error) {
      if (!(error instanceof GatewayError)) console.error("workspace reclaim failed:", error)
    }
  }
}
