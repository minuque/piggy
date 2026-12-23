import { mkdir, rm } from "node:fs/promises"
import { dirname, join } from "node:path"
import type {
  ManagedWorktree,
  SessionMetadata,
  WorkspaceAccess,
  WorkspaceIntent,
  WorkspaceStrategy,
} from "@piggy/protocol"
import { GatewayError, SessionBusyError } from "../core/runtime-types.js"
import {
  decideIsolation,
  managedWorktreesFile,
  probeWorkspaceGit,
  WorkspaceOccupancy,
  WorktreeManager,
  type WorktreeHandoff,
} from "../domains/workspace/index.js"
import { canonicalizePath, isPathWithin } from "../infra/directory.js"
import { piggyHomeFile } from "../infra/piggy-file.js"

export interface WorkspaceServiceOptions {
  sessionDir?: string | undefined
  piggyHome?: string | undefined
  worktreeBase?: string | undefined
}

export interface WorkspaceRequest extends WorkspaceIntent {
  sessionId: string
  cwd?: string
}

export type WorkspaceGrant =
  | {
      status: "ready"
      strategy: WorkspaceStrategy
      cwd: string
      access: WorkspaceAccess
      worktree?: ManagedWorktree
    }
  | { status: "blocked"; strategy: "non-git-serialized"; cwd: string; blockedBy: string[] }

export function requireAccess(access: unknown): asserts access is WorkspaceAccess {
  if (access !== "readonly" && access !== "write")
    throw new GatewayError("invalid_request", 'access must be "readonly" or "write"')
}

export class WorkspaceService {
  readonly occupancy = new WorkspaceOccupancy()
  readonly worktrees: WorktreeManager
  readonly dispatcherDir: string
  private readonly scratchRoot: string

  constructor({ sessionDir, piggyHome, worktreeBase }: WorkspaceServiceOptions) {
    this.dispatcherDir = canonicalizePath(piggyHomeFile("dispatcher", sessionDir, piggyHome))
    this.scratchRoot = canonicalizePath(piggyHomeFile("scratch", sessionDir, piggyHome))
    this.worktrees = new WorktreeManager({
      file: managedWorktreesFile(sessionDir, piggyHome),
      ...(worktreeBase ? { base: worktreeBase } : {}),
    })
  }

  async acquire(request: WorkspaceRequest): Promise<WorkspaceGrant> {
    const { sessionId, access, isolate, branch, setup } = request

    requireAccess(access)
    if (setup !== undefined && setup !== "none" && setup !== "install")
      throw new GatewayError("invalid_request", 'setup must be "none" or "install"')

    if (!request.cwd) {
      const cwd = canonicalizePath(join(this.scratchRoot, sessionId))

      await mkdir(cwd, { recursive: true })
      return this.grant(sessionId, "scratch", cwd, access)
    }

    const cwd = canonicalizePath(request.cwd)
    const git = access === "readonly" ? { state: "none" as const } : await probeWorkspaceGit(cwd)
    const writers = this.occupancy
      .overlapping(git.state === "repo" ? git.root : cwd, sessionId)
      .filter((item) => item.mode === "write")
    const decision = decideIsolation({
      hasDirectory: true,
      access,
      git: git.state,
      activeWriters: writers.length,
      ...(isolate ? { isolate } : {}),
    })

    if (decision.status === "blocked")
      return {
        status: "blocked",
        strategy: decision.strategy,
        cwd,
        blockedBy: writers.map((item) => item.sessionId),
      }
    if (decision.status === "unavailable")
      throw new GatewayError("invalid_request", `Git state is unreadable, cannot isolate ${cwd}`)
    if (decision.strategy !== "git-worktree")
      return this.grant(sessionId, decision.strategy, cwd, access)
    const checkout = await this.worktrees.create({
      cwd,
      sessionId,
      ...(branch ? { branch } : {}),
      ...(setup ? { setup } : {}),
    })
    return {
      ...this.grant(sessionId, decision.strategy, checkout.cwd, access),
      worktree: checkout.worktree,
    }
  }

  async require(request: WorkspaceRequest) {
    const grant = await this.acquire(request)

    if (grant.status === "blocked")
      throw new SessionBusyError(
        `Another session is writing in ${grant.cwd}, which is not a Git repository; wait for it to finish`,
      )
    return grant
  }

  async abandon(sessionId: string, worktree?: ManagedWorktree): Promise<void> {
    this.occupancy.leave(sessionId)
    if (worktree) await this.worktrees.removeWorktree(worktree.worktreePath, { force: true })
  }

  async removeWorktree(path: string, options: { force?: boolean } = {}): Promise<void> {
    const [occupant] = this.occupancy.overlapping(path)

    if (occupant)
      throw new SessionBusyError(`Session ${occupant.sessionId} is still open in ${path}`)
    await this.worktrees.removeWorktree(path, options)
  }

  async removeScratch(path: string): Promise<void> {
    const key = canonicalizePath(path)

    if (canonicalizePath(dirname(key)) !== this.scratchRoot)
      throw new GatewayError("invalid_request", `Not a scratch folder: ${path}`)
    const [occupant] = this.occupancy.overlapping(key)

    if (occupant)
      throw new SessionBusyError(`Session ${occupant.sessionId} is still open in ${path}`)
    await rm(key, { recursive: true, force: true, maxRetries: 5 })
  }

  async reclaimable(cwd: string): Promise<string | undefined> {
    if (canonicalizePath(dirname(cwd)) === this.scratchRoot) return cwd
    if (!this.worktrees.owns(cwd)) return undefined
    return (await this.worktrees.list()).find((item) => isPathWithin(item.worktreePath, cwd))
      ?.worktreePath
  }

  reclaim(root: string): Promise<void> {
    return this.worktrees.owns(root) ? this.removeWorktree(root) : this.removeScratch(root)
  }

  handoff(
    request: Omit<WorkspaceRequest, "access" | "isolate"> & { cwd: string },
  ): Promise<WorktreeHandoff> {
    return this.worktrees.handoffToWorktree(request)
  }

  async projects(): Promise<
    (cwd: string) => Pick<SessionMetadata, "ephemeral" | "projectCwd"> | undefined
  > {
    const records = await this.worktrees.list().catch((error: unknown) => {
      console.error("managed worktrees unreadable:", error)
      return []
    })

    return (cwd) => {
      if (isPathWithin(this.scratchRoot, cwd) || isPathWithin(this.dispatcherDir, cwd))
        return { ephemeral: true }
      if (!this.worktrees.owns(cwd)) return undefined
      const record = records.find((item) => isPathWithin(item.worktreePath, cwd))
      return { ephemeral: true, ...(record ? { projectCwd: record.repoRoot } : {}) }
    }
  }

  private grant(
    sessionId: string,
    strategy: WorkspaceStrategy,
    cwd: string,
    access: WorkspaceAccess,
  ): Extract<WorkspaceGrant, { status: "ready" }> {
    this.occupancy.enter(sessionId, cwd, access)
    return { status: "ready", strategy, cwd, access }
  }
}
