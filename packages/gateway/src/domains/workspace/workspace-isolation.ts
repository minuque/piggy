import type { WorkspaceAccess } from "@piggy/protocol"
import type { GitProbe } from "./workspace-git.js"

export interface IsolationInput {
  hasDirectory: boolean
  access: WorkspaceAccess
  git: GitProbe["state"]
  activeWriters: number
  isolate?: boolean
}

export type IsolationDecision =
  | {
      strategy: "scratch" | "shared-readonly" | "shared-rw" | "non-git-serialized" | "git-worktree"
      status: "ready"
    }
  | { strategy: "non-git-serialized"; status: "blocked" }
  | { strategy: "git-worktree"; status: "unavailable" }

export function decideIsolation({
  hasDirectory,
  access,
  git,
  activeWriters,
  isolate,
}: IsolationInput): IsolationDecision {
  if (!hasDirectory) return { strategy: "scratch", status: "ready" }
  if (access === "readonly") return { strategy: "shared-readonly", status: "ready" }

  if (git === "none")
    return { strategy: "non-git-serialized", status: activeWriters > 0 ? "blocked" : "ready" }
  if (!isolate && activeWriters === 0) return { strategy: "shared-rw", status: "ready" }
  return { strategy: "git-worktree", status: git === "repo" ? "ready" : "unavailable" }
}
