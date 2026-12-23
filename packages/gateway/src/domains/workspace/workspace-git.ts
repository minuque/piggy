import path from "node:path"
import { localEnvironment, type Environment } from "@piggy/environment"
import type { WorkspaceGit } from "@piggy/protocol"

type GitReader = Pick<Environment, "stat" | "readFile">

async function findDotGit(
  env: GitReader,
  paths: path.PlatformPath,
  root: string,
): Promise<{ dir: string; kind: "directory" | "file" } | undefined> {
  for (let dir = root; ;) {
    const kind = (await env.stat(paths.join(dir, ".git")))?.kind

    if (kind === "directory" || kind === "file") return { dir, kind }

    const parent = paths.dirname(dir)

    if (parent === dir) return undefined
    dir = parent
  }
}

async function findGitDir(
  env: GitReader,
  paths: path.PlatformPath,
  root: string,
): Promise<{ gitDir: string; worktree: boolean } | undefined> {
  const found = await findDotGit(env, paths, root)

  if (!found) return undefined
  const dotGit = paths.join(found.dir, ".git")

  if (found.kind === "directory") return { gitDir: dotGit, worktree: false }
  const pointer = /^gitdir:\s*(.+)$/m.exec((await env.readFile(dotGit)).toString("utf8"))

  if (!pointer?.[1]) return undefined
  const gitDir = paths.resolve(found.dir, pointer[1].trim())
  return { gitDir, worktree: /[\\/]worktrees[\\/][^\\/]+$/.test(gitDir) }
}

export interface GitHead {
  git: WorkspaceGit
  headPath: string
}

export async function readGitHead(
  env: GitReader,
  paths: path.PlatformPath,
  root: string,
): Promise<GitHead | undefined> {
  const found = await findGitDir(env, paths, root)

  if (!found) return undefined
  const headPath = paths.join(found.gitDir, "HEAD")
  const head = (await env.readFile(headPath)).toString("utf8").trim()
  const ref = /^ref:\s*refs\/heads\/(.+)$/.exec(head)

  if (ref?.[1])
    return { git: { branch: ref[1], detached: false, worktree: found.worktree }, headPath }
  return /^[0-9a-f]{7,}$/i.test(head)
    ? { git: { branch: head.slice(0, 7), detached: true, worktree: found.worktree }, headPath }
    : undefined
}

export async function readGit(
  env: GitReader,
  paths: path.PlatformPath,
  root: string,
): Promise<WorkspaceGit | undefined> {
  return (await readGitHead(env, paths, root))?.git
}

export async function readWorkspaceGitHead(workspace: string): Promise<GitHead | undefined> {
  return readGitHead(localEnvironment, path, workspace)
}

export type GitProbe = { state: "none" } | { state: "repo"; root: string } | { state: "error" }

export async function probeWorkspaceGit(workspace: string): Promise<GitProbe> {
  try {
    const found = await findDotGit(localEnvironment, path, workspace)

    if (!found) return { state: "none" }
    return (await readWorkspaceGitHead(workspace))
      ? { state: "repo", root: found.dir }
      : { state: "error" }
  } catch {
    return { state: "error" }
  }
}
