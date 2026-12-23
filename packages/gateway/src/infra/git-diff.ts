import { execFile } from "node:child_process"
import { readFile, stat } from "node:fs/promises"
import path from "node:path"
import { promisify } from "node:util"
import type {
  GitCommit,
  GitCommitsResponse,
  GitDiff,
  GitDiffFile,
  GitFileDiffResponse,
} from "@piggy/protocol"

const GIT_TIMEOUT_MS = 15_000
const GIT_MAX_BUFFER = 32 * 1024 * 1024
const TEXT_LIMIT = 1024 * 1024
const BINARY_PROBE = 8000
const SAFE_REF = /^[A-Za-z0-9._/@+-]{1,200}$/
const execFileAsync = promisify(execFile)

export type GitRun = (args: string[], cwd: string, timeoutMs?: number) => Promise<string>

export interface ReadGitDiffOptions {
  base?: string | undefined
  commit?: string | undefined
  ignoreWhitespace?: boolean | undefined
}

export const runGit: GitRun = async (args, cwd, timeoutMs = GIT_TIMEOUT_MS) =>
  (
    await execFileAsync("git", args, {
      cwd,
      encoding: "utf8",
      windowsHide: true,
      timeout: timeoutMs,
      maxBuffer: GIT_MAX_BUFFER,
    })
  ).stdout

async function runGitBuffer(args: string[], cwd: string): Promise<Buffer> {
  const { stdout } = await execFileAsync("git", args, {
    cwd,
    encoding: "buffer",
    windowsHide: true,
    timeout: GIT_TIMEOUT_MS,
    maxBuffer: TEXT_LIMIT + 64 * 1024,
  })
  return stdout
}

export function isSafeGitRef(ref: string): boolean {
  if (!SAFE_REF.test(ref)) return false
  if (ref.startsWith("-") || ref.includes("..") || ref.includes("@{") || ref.includes("//")) {
    return false
  }
  return true
}

export function normalizeGitRelativePath(raw: string): string | null {
  const cleaned = raw.trim().replaceAll("\\", "/").replace(/^\.\//, "")
  if (
    !cleaned ||
    cleaned.startsWith("/") ||
    cleaned.startsWith("-") ||
    /^[A-Za-z]:/.test(cleaned)
  ) {
    return null
  }
  const segments = cleaned.split("/")
  if (segments.some((seg) => seg === "" || seg === "." || seg === "..")) {
    return null
  }
  return segments.join("/")
}

function lineCount(value: string | undefined): number | null {
  const count = Number(value)
  return value === "-" || !Number.isInteger(count) ? null : count
}

function trackedFiles(numstat: string): GitDiffFile[] {
  return numstat
    .split("\0")
    .filter(Boolean)
    .map((record) => {
      const [added, deleted, ...rest] = record.split("\t")
      return {
        path: rest.join("\t"),
        added: lineCount(added),
        deleted: lineCount(deleted),
        untracked: false,
      }
    })
}

function untrackedFiles(list: string): GitDiffFile[] {
  return list
    .split("\0")
    .filter(Boolean)
    .map((filePath) => ({ path: filePath, added: null, deleted: null, untracked: true }))
}

async function resolveDefaultBase(
  cwd: string,
  git: GitRun,
): Promise<{ ref: string | null; commit: string } | null> {
  const remoteHead = (
    await git(["rev-parse", "--abbrev-ref", "origin/HEAD"], cwd).catch(() => "")
  ).trim()

  for (const ref of new Set([remoteHead, "origin/main", "origin/master"])) {
    if (!ref || ref === "origin/HEAD") continue
    const commit = await git(["merge-base", ref, "HEAD"], cwd).catch(() => "")

    if (commit.trim()) return { ref, commit: commit.trim() }
  }

  const head = await git(["rev-parse", "--verify", "HEAD"], cwd).catch(() => "")
  return head.trim() ? { ref: null, commit: head.trim() } : null
}

async function resolveCompareBase(
  cwd: string,
  requestedBase: string | undefined,
  git: GitRun,
): Promise<{ ref: string | null; commit: string } | null> {
  const trimmed = requestedBase?.trim()
  if (!trimmed) return resolveDefaultBase(cwd, git)
  if (!isSafeGitRef(trimmed)) return null

  if (trimmed === "HEAD") {
    const head = (await git(["rev-parse", "--verify", "HEAD"], cwd).catch(() => "")).trim()
    return head ? { ref: "HEAD", commit: head } : null
  }

  const mergeBase = (await git(["merge-base", trimmed, "HEAD"], cwd).catch(() => "")).trim()
  if (mergeBase) return { ref: trimmed, commit: mergeBase }

  const verified = (
    await git(["rev-parse", "--verify", `${trimmed}^{commit}`], cwd).catch(() => "")
  ).trim()
  return verified ? { ref: trimmed, commit: verified } : null
}

export async function readGitDiff(
  cwd: string,
  optionsOrGit?: ReadGitDiffOptions | GitRun,
  gitArg: GitRun = runGit,
): Promise<GitDiff | null> {
  const options = typeof optionsOrGit === "function" ? {} : (optionsOrGit ?? {})
  const git = typeof optionsOrGit === "function" ? optionsOrGit : gitArg
  const ws = options.ignoreWhitespace ? ["-w"] : []

  const commitRef = options.commit?.trim()
  if (commitRef) {
    if (!isSafeGitRef(commitRef)) return null
    const verified = (
      await git(["rev-parse", "--verify", `${commitRef}^{commit}`], cwd).catch(() => "")
    ).trim()
    if (!verified) return null
    const [branch, numstat] = await Promise.all([
      git(["rev-parse", "--abbrev-ref", "HEAD"], cwd).catch(() => ""),
      git(
        [
          "diff-tree",
          "--no-commit-id",
          "--numstat",
          "--no-renames",
          "-r",
          "--root",
          "-z",
          ...ws,
          verified,
        ],
        cwd,
      ),
    ])
    return {
      branch: branch.trim(),
      base: commitRef,
      ahead: 0,
      behind: 0,
      files: trackedFiles(numstat),
    }
  }

  const base = await resolveCompareBase(cwd, options.base, git)

  if (!base) return null
  const compareCounts =
    base.ref && base.ref !== "HEAD"
      ? git(["rev-list", "--left-right", "--count", `${base.ref}...HEAD`], cwd).catch(() => "0 0")
      : Promise.resolve("0 0")
  const [branch, counts, numstat, untracked] = await Promise.all([
    git(["rev-parse", "--abbrev-ref", "HEAD"], cwd),
    compareCounts,
    git(["diff", "--numstat", "--no-renames", "-z", ...ws, base.commit], cwd),
    git(["ls-files", "--others", "--exclude-standard", "-z"], cwd),
  ])
  const [behind = 0, ahead = 0] = counts.trim().split(/\s+/).map(Number)
  return {
    branch: branch.trim(),
    base: base.ref,
    ahead,
    behind,
    files: [...trackedFiles(numstat), ...untrackedFiles(untracked)],
  }
}

export async function readGitCommits(
  cwd: string,
  limit = 60,
  git: GitRun = runGit,
): Promise<GitCommitsResponse> {
  const safeLimit = Math.max(1, Math.min(200, Math.floor(limit || 60)))
  const [countRaw, logRaw, refsRaw, remoteHeadRaw] = await Promise.all([
    git(["rev-list", "--count", "HEAD"], cwd).catch(() => "0"),
    git(
      ["log", "-n", String(safeLimit), "--format=%H%x1f%h%x1f%s%x1f%an%x1f%ct%x1f%b%x1e"],
      cwd,
    ).catch(() => ""),
    git(
      [
        "for-each-ref",
        "--format=%(refname:short)",
        "--sort=-committerdate",
        "refs/heads",
        "refs/remotes",
      ],
      cwd,
    ).catch(() => ""),
    git(["rev-parse", "--abbrev-ref", "origin/HEAD"], cwd).catch(() => ""),
  ])

  const commits: GitCommit[] = []
  for (const record of logRaw.split("\x1e")) {
    const trimmed = record.trim()
    if (!trimmed) continue
    const [hash = "", shortHash = "", subject = "", author = "", tsRaw = "0", body = ""] =
      trimmed.split("\x1f")
    if (!hash) continue
    const ts = Number(tsRaw)
    commits.push({
      hash,
      shortHash: shortHash || hash.slice(0, 7),
      subject,
      body: body.trim(),
      author,
      timestampMs: Number.isFinite(ts) ? ts * 1000 : 0,
    })
  }

  const refSet = new Set<string>()
  const remoteHead = remoteHeadRaw.trim()
  if (remoteHead && remoteHead !== "origin/HEAD") refSet.add(remoteHead)
  refSet.add("HEAD")
  for (const line of refsRaw.split(/\r?\n/)) {
    const ref = line.trim()
    if (!ref || ref === "origin/HEAD" || ref.endsWith("/HEAD")) continue
    refSet.add(ref)
    if (refSet.size >= 24) break
  }

  const total = Number(countRaw.trim())
  return {
    commits,
    total: Number.isInteger(total) && total >= 0 ? total : commits.length,
    refs: [...refSet],
  }
}

function isBinaryBuffer(buf: Buffer): boolean {
  return buf.subarray(0, BINARY_PROBE).includes(0)
}

async function readWorkingFile(
  cwd: string,
  relPath: string,
): Promise<{ buf: Buffer; tooLarge: boolean }> {
  const abs = path.resolve(cwd, relPath)
  const relCheck = path.relative(cwd, abs)
  if (relCheck.startsWith("..") || path.isAbsolute(relCheck)) {
    return { buf: Buffer.alloc(0), tooLarge: false }
  }
  const info = await stat(abs).catch(() => null)
  if (!info || !info.isFile()) return { buf: Buffer.alloc(0), tooLarge: false }
  if (info.size > TEXT_LIMIT) return { buf: Buffer.alloc(0), tooLarge: true }
  const buf = await readFile(abs).catch(() => Buffer.alloc(0))
  return { buf, tooLarge: false }
}

async function readGitBlob(cwd: string, spec: string): Promise<{ buf: Buffer; tooLarge: boolean }> {
  try {
    const buf = await runGitBuffer(["show", spec], cwd)
    if (buf.length > TEXT_LIMIT) return { buf: Buffer.alloc(0), tooLarge: true }
    return { buf, tooLarge: false }
  } catch (error) {
    if (error instanceof Error && /maxBuffer/i.test(error.message)) {
      return { buf: Buffer.alloc(0), tooLarge: true }
    }
    return { buf: Buffer.alloc(0), tooLarge: false }
  }
}

export async function readGitFileDiff(
  cwd: string,
  rawPath: string,
  options: ReadGitDiffOptions = {},
  git: GitRun = runGit,
): Promise<GitFileDiffResponse | null> {
  const relPath = normalizeGitRelativePath(rawPath)
  if (!relPath) return null

  const commitRef = options.commit?.trim()
  if (commitRef) {
    if (!isSafeGitRef(commitRef)) return null
    const verified = (
      await git(["rev-parse", "--verify", `${commitRef}^{commit}`], cwd).catch(() => "")
    ).trim()
    if (!verified) return null
    const parent = (
      await git(["rev-parse", "--verify", `${verified}^`], cwd).catch(() => "")
    ).trim()
    const [oldRes, newRes] = await Promise.all([
      parent
        ? readGitBlob(cwd, `${parent}:${relPath}`)
        : Promise.resolve({ buf: Buffer.alloc(0), tooLarge: false }),
      readGitBlob(cwd, `${verified}:${relPath}`),
    ])
    if (oldRes.tooLarge || newRes.tooLarge) {
      return { oldContent: "", newContent: "", binary: false, tooLarge: true }
    }
    if (isBinaryBuffer(oldRes.buf) || isBinaryBuffer(newRes.buf)) {
      return { oldContent: "", newContent: "", binary: true, tooLarge: false }
    }
    return {
      oldContent: oldRes.buf.toString("utf8"),
      newContent: newRes.buf.toString("utf8"),
      binary: false,
      tooLarge: false,
    }
  }

  const base = await resolveCompareBase(cwd, options.base, git)
  const [oldRes, newRes] = await Promise.all([
    base
      ? readGitBlob(cwd, `${base.commit}:${relPath}`)
      : Promise.resolve({ buf: Buffer.alloc(0), tooLarge: false }),
    readWorkingFile(cwd, relPath),
  ])
  if (oldRes.tooLarge || newRes.tooLarge) {
    return { oldContent: "", newContent: "", binary: false, tooLarge: true }
  }
  if (isBinaryBuffer(oldRes.buf) || isBinaryBuffer(newRes.buf)) {
    return { oldContent: "", newContent: "", binary: true, tooLarge: false }
  }
  return {
    oldContent: oldRes.buf.toString("utf8"),
    newContent: newRes.buf.toString("utf8"),
    binary: false,
    tooLarge: false,
  }
}
