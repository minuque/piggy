/** @ 文件引用候选：cwd 相对路径，目录带尾斜杠。 */
export interface FileSearchEntry {
  path: string
  kind: "file" | "directory"
}

export interface ComposerCommand {
  name: string
  description: string
  /** 模板用法提示，如 "<issue-number>"。 */
  argumentHint?: string
}

/** 读文本：二进制或超限时只给分类，不给 content。 */
export interface FileTextResponse {
  content?: string
  size: number
  binary: boolean
  tooLarge: boolean
}

/** 目录里的一项。 */
export interface DirectoryEntry {
  name: string
  kind: "file" | "directory"
  /** 被 git 忽略时为 true，其余省略。 */
  ignored?: true
}

export interface DirectoryListResponse {
  entries: DirectoryEntry[]
}

/** 内容搜索的一条命中：工作区相对路径、行号（从 1 起）与那一行。 */
export interface ContentSearchMatch {
  path: string
  line: number
  text: string
}

/** 内容搜索没搜全的原因，界面据此给出不同的提示。 */
export type SearchTruncation =
  | "result-limit"
  | "deadline"
  | "candidate-limit"
  | "content-file-limit"
  | "content-byte-limit"

export interface ContentSearchResponse {
  matches: ContentSearchMatch[]
  truncated: boolean
  truncationReasons: SearchTruncation[]
}

/** 相对 origin/main 的一个变更文件；二进制与未跟踪文件没有行数。 */
export interface GitDiffFile {
  path: string
  added: number | null
  deleted: number | null
  untracked: boolean
}

/** 工作区（含未提交改动）相对 origin/main 分叉点的差异。 */
export interface GitDiff {
  branch: string
  base: string | null
  ahead: number
  behind: number
  files: GitDiffFile[]
}

export interface GitCommit {
  hash: string
  shortHash: string
  subject: string
  body: string
  author: string
  timestampMs: number
}

export interface GitCommitsResponse {
  commits: GitCommit[]
  total: number
  refs: string[]
}

export interface GitFileDiffResponse {
  oldContent: string
  newContent: string
  binary: boolean
  tooLarge: boolean
}

export type WorkspaceAccess = "readonly" | "write"

export type WorkspaceStrategy =
  | "scratch"
  | "shared-readonly"
  | "shared-rw"
  | "non-git-serialized"
  | "git-worktree"

export type WorktreeSetup = "none" | "install"

export interface WorkspaceIntent {
  access: WorkspaceAccess
  isolate?: boolean
  branch?: string
  setup?: WorktreeSetup
}

export interface WorkspaceOccupant {
  sessionId: string
  mode: WorkspaceAccess
}

export interface ManagedWorktree {
  worktreePath: string
  repoRoot: string
  baseCommit: string
  branch?: string
  sessionId: string
  createdAt: number
  ephemeral: true
}

export interface WorktreeHandoffResult {
  sessionId: string
  cwd: string
  worktreePath: string
  /** 原目录有未提交改动，新 worktree 里没有这些改动。 */
  dirtySource: boolean
}
