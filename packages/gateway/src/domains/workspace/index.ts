export { loadAuthorizedWorkspaces, saveAuthorizedWorkspaces } from "./authorized-workspaces.js"
export {
  workspaceGitFile,
  WorkspaceGitStore,
  type WorkspaceGitChanges,
} from "./workspace-git-store.js"
export {
  probeWorkspaceGit,
  readGit,
  readGitHead,
  readWorkspaceGitHead,
  type GitHead,
  type GitProbe,
} from "./workspace-git.js"
export {
  decideIsolation,
  type IsolationDecision,
  type IsolationInput,
} from "./workspace-isolation.js"
export { WorkspaceOccupancy } from "./workspace-occupancy.js"
export {
  managedWorktreesFile,
  worktreeBase,
  WorktreeManager,
  type CreateWorktreeOptions,
  type WorktreeCheckout,
  type WorktreeHandoff,
  type WorktreeManagerOptions,
} from "./worktree-manager.js"
