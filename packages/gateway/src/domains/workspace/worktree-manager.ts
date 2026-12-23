import { execFile } from "node:child_process"
import { createHash, randomBytes } from "node:crypto"
import { existsSync } from "node:fs"
import { mkdir, readdir, readFile, rm, rmdir } from "node:fs/promises"
import { homedir } from "node:os"
import { basename, dirname, join, relative, resolve, win32 } from "node:path"
import { promisify } from "node:util"
import type { DispatchDiffStats, ManagedWorktree, WorktreeSetup } from "@piggy/protocol"
import { GatewayError, SessionBusyError } from "../../core/runtime-types.js"
import { canonicalizePath } from "../../infra/directory.js"
import { isSafeGitRef, runGit, type GitRun } from "../../infra/git-diff.js"
import { piggyHomeFile, writeJsonAtomic } from "../../infra/piggy-file.js"
import { probeWorkspaceGit } from "./workspace-git.js"
import { mergeWorktree, worktreeStats } from "./worktree-merge.js"

const FOLDER = ".piggy-worktrees"
const CHECKOUT_TIMEOUT_MS = 5 * 60 * 1_000
const INSTALL_TIMEOUT_MS = 15 * 60 * 1_000
const INSTALLERS = [
  { lockfile: "pnpm-lock.yaml", command: "pnpm install --frozen-lockfile --ignore-scripts" },
  { lockfile: "package-lock.json", command: "npm ci --ignore-scripts" },
]
const execFileAsync = promisify(execFile)

export interface CreateWorktreeOptions {
  cwd: string
  sessionId: string
  branch?: string
  setup?: WorktreeSetup
}

export interface WorktreeCheckout {
  worktree: ManagedWorktree
  cwd: string
}

export interface WorktreeHandoff extends WorktreeCheckout {
  dirtySource: boolean
}

export interface WorktreeManagerOptions {
  file: string
  base?: string
  git?: GitRun
  install?: (command: string, cwd: string) => Promise<void>
}

export function managedWorktreesFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("managed-worktrees.json", sessionDir, piggyHome)
}

export function worktreeBase(
  repoRoot: string,
  platform: NodeJS.Platform = process.platform,
  home: string = homedir(),
): string {
  return platform === "win32" ? win32.parse(repoRoot).root : home
}

async function runInstall(command: string, cwd: string): Promise<void> {
  const [file, ...args] = command.split(" ")

  await execFileAsync(file!, args, {
    cwd,
    shell: process.platform === "win32",
    windowsHide: true,
    timeout: INSTALL_TIMEOUT_MS,
    maxBuffer: 32 * 1024 * 1024,
  })
}

function isManagedWorktree(value: unknown): value is ManagedWorktree {
  if (typeof value !== "object" || value === null) return false
  const item = value as Record<string, unknown>
  return (
    typeof item.worktreePath === "string" &&
    typeof item.repoRoot === "string" &&
    typeof item.baseCommit === "string" &&
    typeof item.sessionId === "string" &&
    typeof item.createdAt === "number" &&
    (item.branch === undefined || typeof item.branch === "string")
  )
}

const invalid = (message: string) => new GatewayError("invalid_request", message)

function gitFailure(action: string, error: unknown): GatewayError {
  const { stderr, message } = error as { stderr?: string; message?: string }
  return invalid(`${action}: ${stderr?.trim() || message || String(error)}`)
}

export class WorktreeManager {
  private readonly git: GitRun
  private records: Promise<ManagedWorktree[]> | undefined
  private queue: Promise<unknown> = Promise.resolve()
  private merges: Promise<unknown> = Promise.resolve()

  constructor(private readonly options: WorktreeManagerOptions) {
    this.git = options.git ?? runGit
  }

  async list(): Promise<ManagedWorktree[]> {
    return [...(await this.load())]
  }

  owns(path: string): boolean {
    return canonicalizePath(path).split("/").includes(FOLDER)
  }

  async create(options: CreateWorktreeOptions): Promise<WorktreeCheckout> {
    const { sessionId, branch } = options
    const cwd = canonicalizePath(options.cwd)
    const probe = await probeWorkspaceGit(cwd)

    if (probe.state !== "repo")
      throw invalid(
        probe.state === "none" ? `Not a Git repository: ${cwd}` : `Git state is unreadable: ${cwd}`,
      )
    if (branch !== undefined && !isSafeGitRef(branch)) throw invalid(`Invalid branch: ${branch}`)
    const sourceRoot = canonicalizePath(probe.root)
    const baseCommit = await this.git(["rev-parse", "--verify", "HEAD^{commit}"], sourceRoot).then(
      (text) => text.trim(),
      () => {
        throw invalid(`The repository has no commits yet: ${sourceRoot}`)
      },
    )
    const repoRoot = await this.mainRoot(sourceRoot)
    const hash = createHash("sha256").update(repoRoot).digest("hex").slice(0, 8)
    const worktreePath = canonicalizePath(
      join(
        this.options.base ?? worktreeBase(repoRoot),
        FOLDER,
        hash,
        randomBytes(4).toString("hex"),
      ),
    )

    await mkdir(dirname(worktreePath), { recursive: true })
    const worktree: ManagedWorktree = {
      worktreePath,
      repoRoot,
      baseCommit,
      ...(branch ? { branch } : {}),
      sessionId,
      createdAt: Date.now(),
      ephemeral: true,
    }

    try {
      await this.git(
        [
          "worktree",
          "add",
          ...(branch ? ["-b", branch] : ["--detach"]),
          "--",
          worktreePath,
          baseCommit,
        ],
        sourceRoot,
        CHECKOUT_TIMEOUT_MS,
      )
      if (options.setup === "install") await this.initialize(worktreePath)
      await this.update((records) => [...records, worktree])
    } catch (error) {
      await this.discard(repoRoot, worktreePath, branch)
      throw error instanceof GatewayError ? error : gitFailure("Could not create a worktree", error)
    }

    const inside = join(worktreePath, relative(sourceRoot, cwd))
    return { worktree, cwd: canonicalizePath(existsSync(inside) ? inside : worktreePath) }
  }

  async initialize(worktreePath: string): Promise<boolean> {
    const installer = INSTALLERS.find(({ lockfile }) => existsSync(join(worktreePath, lockfile)))

    if (!installer) return false
    await (this.options.install ?? runInstall)(installer.command, worktreePath).catch((error) => {
      throw gitFailure(`${installer.command} failed`, error)
    })
    return true
  }

  async handoffToWorktree(options: CreateWorktreeOptions): Promise<WorktreeHandoff> {
    const checkout = await this.create(options)
    const status = await this.git(["status", "--porcelain"], canonicalizePath(options.cwd))

    return { ...checkout, dirtySource: status.trim() !== "" }
  }

  async assign(worktreePath: string, sessionId: string): Promise<ManagedWorktree> {
    const key = canonicalizePath(worktreePath)
    const records = await this.update((items) =>
      items.map((item) => (item.worktreePath === key ? { ...item, sessionId } : item)),
    )
    const worktree = records.find((item) => item.worktreePath === key)

    if (!worktree) throw invalid(`Not a managed worktree: ${worktreePath}`)
    return worktree
  }

  async stats(path: string): Promise<DispatchDiffStats> {
    return worktreeStats(this.git, await this.managed(path))
  }

  merge(path: string): Promise<DispatchDiffStats> {
    const run = this.merges.then(async () => {
      const worktree = await this.managed(path)

      try {
        await mergeWorktree(this.git, worktree)
        return await worktreeStats(this.git, worktree)
      } catch (error) {
        throw error instanceof GatewayError ? error : gitFailure("Could not merge", error)
      }
    })

    this.merges = run.catch(() => undefined)
    return run
  }

  async removeWorktree(path: string, { force = false }: { force?: boolean } = {}): Promise<void> {
    const record = await this.managed(path)
    const key = record.worktreePath

    if (existsSync(join(key, ".git"))) {
      if (!force) await this.requireSaved(record)

      try {
        await this.clear(key)
        await this.git(["worktree", "remove", "--force", key], record.repoRoot, CHECKOUT_TIMEOUT_MS)
      } catch (error) {
        throw gitFailure("Could not remove the worktree", error)
      }
    } else if (existsSync(key)) {
      if (!force) throw invalid(`The worktree lost its Git link; pass force to delete it: ${key}`)
      await rm(key, { recursive: true, force: true, maxRetries: 5 })
    }

    await rmdir(dirname(key)).catch(() => undefined)
    if (existsSync(record.repoRoot)) await this.git(["worktree", "prune"], record.repoRoot)
    await this.update((records) => records.filter((item) => item.worktreePath !== key))
  }

  private async managed(path: string): Promise<ManagedWorktree> {
    const key = canonicalizePath(path)
    const record = (await this.load()).find((item) => item.worktreePath === key)

    if (!record) throw invalid(`Not a managed worktree: ${path}`)
    return record
  }

  private async requireSaved({ worktreePath, baseCommit }: ManagedWorktree): Promise<void> {
    const status = await this.git(["status", "--porcelain"], worktreePath)

    if (status.trim())
      throw new SessionBusyError(`The worktree has uncommitted changes: ${worktreePath}`)
    const unsaved = await this.git(
      [
        "rev-list",
        "--count",
        "HEAD",
        `^${baseCommit}`,
        "--not",
        "--branches",
        "--tags",
        "--remotes",
      ],
      worktreePath,
    )

    if (Number(unsaved.trim()) > 0)
      throw new SessionBusyError(`The worktree has commits on no branch: ${worktreePath}`)
  }

  private async clear(worktreePath: string): Promise<void> {
    for (const name of await readdir(worktreePath))
      if (name !== ".git")
        await rm(join(worktreePath, name), { recursive: true, force: true, maxRetries: 5 })
  }

  private async mainRoot(sourceRoot: string): Promise<string> {
    const common = resolve(
      sourceRoot,
      (await this.git(["rev-parse", "--git-common-dir"], sourceRoot)).trim(),
    )
    return canonicalizePath(basename(common) === ".git" ? dirname(common) : common)
  }

  private async discard(repoRoot: string, worktreePath: string, branch?: string): Promise<void> {
    const created = existsSync(join(worktreePath, ".git"))

    await rm(worktreePath, { recursive: true, force: true, maxRetries: 5 }).catch(() => undefined)
    await rmdir(dirname(worktreePath)).catch(() => undefined)
    await this.git(["worktree", "prune"], repoRoot).catch(() => undefined)
    if (created && branch) await this.git(["branch", "-D", branch], repoRoot).catch(() => undefined)
  }

  private load(): Promise<ManagedWorktree[]> {
    this.records ??= this.read().catch((error: unknown) => {
      this.records = undefined
      throw error
    })
    return this.records
  }

  private async read(): Promise<ManagedWorktree[]> {
    const text = await readFile(this.options.file, "utf8").catch((error: NodeJS.ErrnoException) => {
      if (error.code === "ENOENT") return undefined
      throw error
    })

    if (text === undefined) return []
    const { version, worktrees } = JSON.parse(text) as { version?: unknown; worktrees?: unknown }

    if (version !== 1 || !Array.isArray(worktrees) || !worktrees.every(isManagedWorktree))
      throw new Error(`Managed worktree records are corrupted: ${this.options.file}`)
    return worktrees
  }

  private update(
    change: (records: ManagedWorktree[]) => ManagedWorktree[],
  ): Promise<ManagedWorktree[]> {
    const run = this.queue.then(async () => {
      const worktrees = change(await this.load())

      await writeJsonAtomic(this.options.file, { version: 1, worktrees })
      this.records = Promise.resolve(worktrees)
      return worktrees
    })

    this.queue = run.catch(() => undefined)
    return run
  }
}
