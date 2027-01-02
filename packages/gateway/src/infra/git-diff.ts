import { execFile } from "node:child_process"
import { existsSync } from "node:fs"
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

let resolvedGitBin: string | undefined

export function resolveGitBinary(): Promise<string> {
  if (resolvedGitBin !== undefined) return Promise.resolve(resolvedGitBin)
  if (process.platform !== "win32") {
    resolvedGitBin = "git"
    return Promise.resolve(resolvedGitBin)
  }
  const pathEnv = process.env.PATH ?? process.env.Path ?? ""
  for (const rawDir of pathEnv.split(";")) {
    const dir = rawDir.trim().replace(/^"(.*)"$/, "$1")
    if (!dir) continue
    const candidate = path.join(dir, "git.exe")
    if (!existsSync(candidate)) continue
    if (/\\cmd\\git\.exe$/i.test(candidate)) {
      const direct = path.resolve(dir, "..", "mingw64", "bin", "git.exe")
      if (existsSync(direct)) {
        resolvedGitBin = direct
        return Promise.resolve(resolvedGitBin)
      }
    }
    resolvedGitBin = candidate
    return Promise.resolve(resolvedGitBin)
  }
  resolvedGitBin = "git"
  return Promise.resolve(resolvedGitBin)
}

export const runGit: GitRun = async (args, cwd, timeoutMs = GIT_TIMEOUT_MS) => {
  const bin = await resolveGitBinary()
  return (
    await execFileAsync(bin, args, {
      cwd,
      encoding: "utf8",
      windowsHide: true,
      timeout: timeoutMs,
      maxBuffer: GIT_MAX_BUFFER,
    })
  ).stdout
}

async function runGitBuffer(args: string[], cwd: string): Promise<Buffer> {
  const bin = await resolveGitBinary()
  const { stdout } = await execFileAsync(bin, args, {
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

const HEX_COMMIT = /^[0-9a-f]{40,64}$/i

interface LocalGitOk {
  kind: "ok"
  branch: string
  headCommit: string
  remoteHead: string
  defaultRemote: { ref: string; commit: string } | null
}

type LocalGitState = { kind: "not-repo" } | { kind: "fallback" } | LocalGitOk

export async function findLocalGitDirs(
  cwd: string,
): Promise<{ rootDir: string; gitDir: string; commonDir: string } | null> {
  for (let dir = path.resolve(cwd); ;) {
    const dotGit = path.join(dir, ".git")
    const info = await stat(dotGit).catch(() => null)
    if (info?.isDirectory()) {
      return { rootDir: dir, gitDir: dotGit, commonDir: dotGit }
    }
    if (info?.isFile()) {
      const raw = await readFile(dotGit, "utf8").catch(() => "")
      const match = /^gitdir:\s*(.+)$/m.exec(raw)
      if (!match?.[1]) return null
      const gitDir = path.resolve(dir, match[1].trim())
      const commonRaw = await readFile(path.join(gitDir, "commondir"), "utf8").catch(() => "")
      const commonDir = commonRaw.trim() ? path.resolve(gitDir, commonRaw.trim()) : gitDir
      return { rootDir: dir, gitDir, commonDir }
    }
    const parent = path.dirname(dir)
    if (parent === dir) return null
    dir = parent
  }
}

function parsePackedRefs(raw: string): Map<string, string> {
  const map = new Map<string, string>()
  for (const line of raw.split(/\r?\n/)) {
    if (!line || line.startsWith("#") || line.startsWith("^")) continue
    const space = line.indexOf(" ")
    if (space <= 0) continue
    const hash = line.slice(0, space).trim()
    const name = line.slice(space + 1).trim()
    if (name && HEX_COMMIT.test(hash)) map.set(name, hash)
  }
  return map
}

async function readLooseRefRaw(
  gitDir: string,
  commonDir: string,
  refName: string,
): Promise<string | null> {
  const direct = await readFile(path.join(gitDir, refName), "utf8").catch(() => null)
  if (direct !== null) return direct.trim()
  if (commonDir !== gitDir) {
    const shared = await readFile(path.join(commonDir, refName), "utf8").catch(() => null)
    if (shared !== null) return shared.trim()
  }
  return null
}

async function resolveLocalRef(
  gitDir: string,
  commonDir: string,
  refName: string,
  getPacked: () => Promise<Map<string, string>>,
  depth = 0,
): Promise<string | null> {
  if (depth > 8) return null
  const raw = await readLooseRefRaw(gitDir, commonDir, refName)
  if (raw !== null) {
    if (raw.startsWith("ref:")) {
      const target = raw.slice(4).trim()
      return target ? resolveLocalRef(gitDir, commonDir, target, getPacked, depth + 1) : null
    }
    return HEX_COMMIT.test(raw) ? raw : null
  }
  const packed = await getPacked()
  return packed.get(refName) ?? null
}

async function resolveLocalGitState(cwd: string): Promise<LocalGitState> {
  const dirs = await findLocalGitDirs(cwd)
  if (!dirs) return { kind: "not-repo" }

  const { gitDir, commonDir } = dirs
  const headRaw = await readFile(path.join(gitDir, "HEAD"), "utf8").catch(() => null)
  if (headRaw === null) return { kind: "fallback" }

  const trimmedHead = headRaw.trim()
  if (!trimmedHead || trimmedHead === "ref: refs/heads/.invalid") {
    return { kind: "fallback" }
  }

  let packedPromise: Promise<Map<string, string>> | null = null
  const getPacked = () => {
    if (!packedPromise) {
      packedPromise = readFile(path.join(commonDir, "packed-refs"), "utf8")
        .then(parsePackedRefs)
        .catch(() => new Map<string, string>())
    }
    return packedPromise
  }

  let branch: string
  let headCommit: string | null
  if (trimmedHead.startsWith("ref:")) {
    const target = trimmedHead.slice(4).trim()
    if (!target.startsWith("refs/heads/")) return { kind: "fallback" }
    branch = target.slice("refs/heads/".length)
    headCommit = await resolveLocalRef(gitDir, commonDir, target, getPacked)
  } else if (HEX_COMMIT.test(trimmedHead)) {
    branch = "HEAD"
    headCommit = trimmedHead
  } else {
    return { kind: "fallback" }
  }

  if (!headCommit) return { kind: "fallback" }

  let remoteHead = ""
  const originHeadRaw = await readLooseRefRaw(gitDir, commonDir, "refs/remotes/origin/HEAD")
  if (originHeadRaw?.startsWith("ref:")) {
    const sym = originHeadRaw.slice(4).trim()
    if (sym.startsWith("refs/remotes/")) {
      remoteHead = sym.slice("refs/remotes/".length)
    }
  }

  let defaultRemote: { ref: string; commit: string } | null = null
  for (const ref of new Set([remoteHead, "origin/main", "origin/master"])) {
    if (!ref || ref === "origin/HEAD") continue
    const commit = await resolveLocalRef(gitDir, commonDir, `refs/remotes/${ref}`, getPacked)
    if (commit) {
      defaultRemote = { ref, commit }
      break
    }
  }

  return { kind: "ok", branch, headCommit, remoteHead, defaultRemote }
}

async function resolveDefaultBase(
  cwd: string,
  git: GitRun,
  local?: LocalGitState,
): Promise<{ ref: string | null; commit: string } | null> {
  const state = local ?? (git === runGit ? await resolveLocalGitState(cwd) : { kind: "fallback" })
  if (state.kind === "not-repo") return null
  if (state.kind === "ok") {
    if (!state.defaultRemote) {
      return { ref: null, commit: state.headCommit }
    }
    if (state.defaultRemote.commit === state.headCommit) {
      return { ref: state.defaultRemote.ref, commit: state.headCommit }
    }
    const mergeBase = (
      await git(["--no-optional-locks", "merge-base", state.defaultRemote.ref, "HEAD"], cwd).catch(
        () => "",
      )
    ).trim()
    if (mergeBase) return { ref: state.defaultRemote.ref, commit: mergeBase }
    return { ref: null, commit: state.headCommit }
  }

  const remoteHead = (
    await git(["--no-optional-locks", "rev-parse", "--abbrev-ref", "origin/HEAD"], cwd).catch(
      () => "",
    )
  ).trim()

  for (const ref of new Set([remoteHead, "origin/main", "origin/master"])) {
    if (!ref || ref === "origin/HEAD") continue
    const commit = await git(["--no-optional-locks", "merge-base", ref, "HEAD"], cwd).catch(
      () => "",
    )

    if (commit.trim()) return { ref, commit: commit.trim() }
  }

  const head = await git(["--no-optional-locks", "rev-parse", "--verify", "HEAD"], cwd).catch(
    () => "",
  )
  return head.trim() ? { ref: null, commit: head.trim() } : null
}

async function resolveCompareBase(
  cwd: string,
  requestedBase: string | undefined,
  git: GitRun,
  local?: LocalGitState,
): Promise<{ ref: string | null; commit: string } | null> {
  const trimmed = requestedBase?.trim()
  if (!trimmed) return resolveDefaultBase(cwd, git, local)
  if (!isSafeGitRef(trimmed)) return null

  if (trimmed === "HEAD") {
    const state = local ?? (git === runGit ? await resolveLocalGitState(cwd) : { kind: "fallback" })
    if (state.kind === "not-repo") return null
    if (state.kind === "ok") return { ref: "HEAD", commit: state.headCommit }
    const head = (
      await git(["--no-optional-locks", "rev-parse", "--verify", "HEAD"], cwd).catch(() => "")
    ).trim()
    return head ? { ref: "HEAD", commit: head } : null
  }

  const mergeBase = (
    await git(["--no-optional-locks", "merge-base", trimmed, "HEAD"], cwd).catch(() => "")
  ).trim()
  if (mergeBase) return { ref: trimmed, commit: mergeBase }

  const verified = (
    await git(["--no-optional-locks", "rev-parse", "--verify", `${trimmed}^{commit}`], cwd).catch(
      () => "",
    )
  ).trim()
  return verified ? { ref: trimmed, commit: verified } : null
}

function diffNumstatArgs(ws: string[], commit: string): string[] {
  return [
    "--no-optional-locks",
    "diff",
    "--numstat",
    "--no-renames",
    "--no-ext-diff",
    "--no-textconv",
    "-z",
    ...ws,
    commit,
  ]
}

const LS_UNTRACKED_ARGS = [
  "--no-optional-locks",
  "ls-files",
  "--others",
  "--exclude-standard",
  "-z",
]

export async function readGitDiff(
  cwd: string,
  optionsOrGit?: ReadGitDiffOptions | GitRun,
  gitArg: GitRun = runGit,
): Promise<GitDiff | null> {
  const options = typeof optionsOrGit === "function" ? {} : (optionsOrGit ?? {})
  const git = typeof optionsOrGit === "function" ? optionsOrGit : gitArg
  const ws = options.ignoreWhitespace ? ["-w"] : []
  const local: LocalGitState =
    git === runGit ? await resolveLocalGitState(cwd) : { kind: "fallback" }

  if (local.kind === "not-repo") return null

  const commitRef = options.commit?.trim()
  if (commitRef) {
    if (!isSafeGitRef(commitRef)) return null
    const verified = (
      await git(
        ["--no-optional-locks", "rev-parse", "--verify", `${commitRef}^{commit}`],
        cwd,
      ).catch(() => "")
    ).trim()
    if (!verified) return null
    const [branch, numstat] = await Promise.all([
      local.kind === "ok"
        ? Promise.resolve(local.branch)
        : git(["--no-optional-locks", "rev-parse", "--abbrev-ref", "HEAD"], cwd).catch(() => ""),
      git(
        [
          "--no-optional-locks",
          "diff-tree",
          "--no-commit-id",
          "--numstat",
          "--no-renames",
          "--no-ext-diff",
          "--no-textconv",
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

  const requestedBase = options.base?.trim()
  if (local.kind === "ok") {
    if (!requestedBase && !local.defaultRemote) {
      const [numstat, untracked] = await Promise.all([
        git(diffNumstatArgs(ws, local.headCommit), cwd),
        git(LS_UNTRACKED_ARGS, cwd),
      ])
      return {
        branch: local.branch,
        base: null,
        ahead: 0,
        behind: 0,
        files: [...trackedFiles(numstat), ...untrackedFiles(untracked)],
      }
    }
    if (requestedBase === "HEAD") {
      const [numstat, untracked] = await Promise.all([
        git(diffNumstatArgs(ws, local.headCommit), cwd),
        git(LS_UNTRACKED_ARGS, cwd),
      ])
      return {
        branch: local.branch,
        base: "HEAD",
        ahead: 0,
        behind: 0,
        files: [...trackedFiles(numstat), ...untrackedFiles(untracked)],
      }
    }
    if (!requestedBase && local.defaultRemote) {
      const remote = local.defaultRemote
      if (remote.commit === local.headCommit) {
        const [numstat, untracked] = await Promise.all([
          git(diffNumstatArgs(ws, local.headCommit), cwd),
          git(LS_UNTRACKED_ARGS, cwd),
        ])
        return {
          branch: local.branch,
          base: remote.ref,
          ahead: 0,
          behind: 0,
          files: [...trackedFiles(numstat), ...untrackedFiles(untracked)],
        }
      }
      const [mergeBaseRaw, counts, untracked, speculativeNumstat] = await Promise.all([
        git(["--no-optional-locks", "merge-base", remote.ref, "HEAD"], cwd).catch(() => ""),
        git(
          ["--no-optional-locks", "rev-list", "--left-right", "--count", `${remote.ref}...HEAD`],
          cwd,
        ).catch(() => "0 0"),
        git(LS_UNTRACKED_ARGS, cwd),
        git(diffNumstatArgs(ws, remote.commit), cwd).catch(() => ""),
      ])
      const mergeBase = mergeBaseRaw.trim()
      const compareCommit = mergeBase || local.headCommit
      const numstat =
        compareCommit === remote.commit
          ? speculativeNumstat
          : await git(diffNumstatArgs(ws, compareCommit), cwd)
      const [behind = 0, ahead = 0] = mergeBase ? counts.trim().split(/\s+/).map(Number) : [0, 0]
      return {
        branch: local.branch,
        base: mergeBase ? remote.ref : null,
        ahead,
        behind,
        files: [...trackedFiles(numstat), ...untrackedFiles(untracked)],
      }
    }
  }

  const base = await resolveCompareBase(cwd, options.base, git, local)

  if (!base) return null
  const compareCounts =
    base.ref && base.ref !== "HEAD"
      ? git(
          ["--no-optional-locks", "rev-list", "--left-right", "--count", `${base.ref}...HEAD`],
          cwd,
        ).catch(() => "0 0")
      : Promise.resolve("0 0")
  const [branch, counts, numstat, untracked] = await Promise.all([
    local.kind === "ok"
      ? Promise.resolve(local.branch)
      : git(["--no-optional-locks", "rev-parse", "--abbrev-ref", "HEAD"], cwd),
    compareCounts,
    git(diffNumstatArgs(ws, base.commit), cwd),
    git(LS_UNTRACKED_ARGS, cwd),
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
  offset = 0,
  git: GitRun = runGit,
): Promise<GitCommitsResponse> {
  const safeLimit = Math.max(1, Math.min(200, Math.floor(limit || 60)))
  const safeOffset = Math.max(0, Math.floor(offset || 0))
  const local: LocalGitState =
    git === runGit ? await resolveLocalGitState(cwd) : { kind: "fallback" }
  if (local.kind === "not-repo") {
    return { commits: [], total: 0, refs: ["HEAD"] }
  }
  const [countRaw, logRaw, refsRaw, remoteHeadRaw] = await Promise.all([
    git(["--no-optional-locks", "rev-list", "--count", "HEAD"], cwd).catch(() => "0"),
    git(
      [
        "--no-optional-locks",
        "log",
        "-n",
        String(safeLimit),
        ...(safeOffset > 0 ? [`--skip=${safeOffset}`] : []),
        "--format=%H%x1f%h%x1f%s%x1f%an%x1f%ct%x1f%b%x1e",
      ],
      cwd,
    ).catch(() => ""),
    git(
      [
        "--no-optional-locks",
        "for-each-ref",
        "--format=%(refname:short)",
        "--sort=-committerdate",
        "refs/heads",
        "refs/remotes",
      ],
      cwd,
    ).catch(() => ""),
    local.kind === "ok"
      ? Promise.resolve(local.remoteHead)
      : git(["--no-optional-locks", "rev-parse", "--abbrev-ref", "origin/HEAD"], cwd).catch(
          () => "",
        ),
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
