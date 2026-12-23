import type { DispatchDiffStats, ManagedWorktree } from "@piggy/protocol"
import { GatewayError, SessionBusyError } from "../../core/runtime-types.js"
import type { GitRun } from "../../infra/git-diff.js"

const MERGE_TIMEOUT_MS = 5 * 60 * 1_000
const LISTED_FILES = 5

const invalid = (message: string) => new GatewayError("invalid_request", message)

const lines = (text: string) => text.split(/\r?\n/).filter(Boolean)

const reason = (error: unknown): string => {
  const { stderr, stdout, message } = error as {
    stderr?: string
    stdout?: string
    message?: string
  }
  return stderr?.trim() || stdout?.trim() || message || String(error)
}

async function unmerged(git: GitRun, { worktreePath, repoRoot, baseCommit }: ManagedWorktree) {
  const target = (await git(["rev-parse", "--verify", "HEAD^{commit}"], repoRoot)).trim()
  const [ahead, base] = await Promise.all([
    git(["rev-list", "--count", "HEAD", "--not", target], worktreePath),
    git(["merge-base", target, "HEAD"], worktreePath).catch(() => baseCommit),
  ])
  return { aheadCommits: Number(ahead.trim()), base: base.trim() }
}

export async function worktreeStats(
  git: GitRun,
  worktree: ManagedWorktree,
): Promise<DispatchDiffStats> {
  const { worktreePath } = worktree
  const { aheadCommits, base } = await unmerged(git, worktree)
  const [numstat, untracked, status] = await Promise.all([
    git(["diff", "--numstat", "--no-renames", base], worktreePath),
    git(["ls-files", "--others", "--exclude-standard"], worktreePath),
    git(["status", "--porcelain"], worktreePath),
  ])
  const changed = lines(numstat).map((line) => line.split("\t").slice(0, 2).map(Number))
  const fresh = lines(untracked).length
  const total = (column: number) => changed.reduce((sum, row) => sum + (row[column] || 0), 0)

  return {
    files: changed.length + fresh,
    insertions: total(0),
    deletions: total(1),
    dirty: status.trim() !== "",
    aheadCommits,
    ...(fresh ? { untracked: fresh } : {}),
  }
}

export async function mergeWorktree(git: GitRun, worktree: ManagedWorktree): Promise<void> {
  const { worktreePath, repoRoot } = worktree
  const succeeds = (args: string[]) =>
    git(args, repoRoot).then(
      () => true,
      () => false,
    )
  const merging = () => succeeds(["rev-parse", "-q", "--verify", "MERGE_HEAD"])

  if (await merging()) throw new SessionBusyError(`A merge is already under way in ${repoRoot}`)
  if (!(await succeeds(["symbolic-ref", "-q", "HEAD"])))
    throw invalid(`${repoRoot} is on a detached HEAD; check out a branch first`)
  if ((await git(["status", "--porcelain"], repoRoot)).trim())
    throw new SessionBusyError(
      `${repoRoot} has uncommitted changes; commit or clear them before merging`,
    )
  if ((await git(["status", "--porcelain"], worktreePath)).trim())
    throw new SessionBusyError(
      `The worktree has uncommitted changes; commit them before merging: ${worktreePath}`,
    )
  if ((await unmerged(git, worktree)).aheadCommits === 0)
    throw invalid(`The worktree has no commits to merge: ${worktreePath}`)
  const head = (await git(["rev-parse", "--verify", "HEAD^{commit}"], worktreePath)).trim()

  if (
    await git(["merge", "--ff-only", head], repoRoot, MERGE_TIMEOUT_MS).then(
      () => true,
      () => false,
    )
  )
    return

  try {
    await git(["merge", "--no-edit", head], repoRoot, MERGE_TIMEOUT_MS)
  } catch (error) {
    const conflicts = lines(
      await git(["diff", "--name-only", "--diff-filter=U"], repoRoot).catch(() => ""),
    )

    if (await merging())
      await git(["merge", "--abort"], repoRoot, MERGE_TIMEOUT_MS).catch((failure: unknown) => {
        throw invalid(
          `The merge failed and could not be aborted in ${repoRoot}: ${reason(failure)}`,
        )
      })
    if (!conflicts.length)
      throw invalid(`Could not merge; ${repoRoot} was left unchanged: ${reason(error)}`)
    const more = conflicts.length - LISTED_FILES
    const listed =
      conflicts.slice(0, LISTED_FILES).join(", ") + (more > 0 ? ` and ${more} more` : "")

    throw invalid(`Merge conflicts in ${listed}; the merge was aborted, ${repoRoot} is unchanged`)
  }
}
