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

export interface FileStatResponse {
  kind: "file" | "directory" | "other"
  size: number
  mtimeMs: number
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

/** 在工作区里新建空文件或文件夹，path 为工作区相对路径。 */
export interface FileCreateRequest {
  cwd: string
  path: string
  kind: "file" | "directory"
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

export const PREVIEW_LINK_MESSAGE_TYPE = "piggy-preview-link"

export interface PreviewLinkMessage {
  type: typeof PREVIEW_LINK_MESSAGE_TYPE
  href: string
}

export function isPreviewLinkMessage(value: unknown): value is PreviewLinkMessage {
  if (typeof value !== "object" || value === null) return false
  const candidate = value as { type?: unknown; href?: unknown }
  return (
    candidate.type === PREVIEW_LINK_MESSAGE_TYPE &&
    typeof candidate.href === "string" &&
    /^https?:\/\//i.test(candidate.href)
  )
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
