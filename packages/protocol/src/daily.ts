export const DAILY_READ_TOOL = "daily_read"
export const DAILY_LIST_TOOL = "daily_list"
export const DAILY_EDIT_TOOL = "daily_edit"
export const DAILY_COMMENT_RESOLVE_TOOL = "daily_comment_resolve"
export const DAILY_READ_TOOLS = [DAILY_READ_TOOL, DAILY_LIST_TOOL] as const
export const DAILY_TOOLS = [
  ...DAILY_READ_TOOLS,
  DAILY_EDIT_TOOL,
  DAILY_COMMENT_RESOLVE_TOOL,
] as const
export const DAILY_CONTENT_MAX = 400_000
export const DAILY_COMMENT_MAX = 10_000

export interface DailyNote {
  /** YYYY-MM-DD。 */
  date: string
  exists: boolean
  content: string
  /** 内容 sha256 的前 16 位；不存在时为空串。 */
  rev: string
  updatedAt?: number
}

export interface DailySummary {
  date: string
  updatedAt: number
  preview: string
  todoOpen: number
  todoDone: number
  commentOpen: number
}

export interface DailySearchHit {
  date: string
  updatedAt: number
  snippets: string[]
}

/** 批注存在 .meta 旁路文件里，不写进笔记正文。 */
export interface DailyComment {
  id: string
  date: string
  quote: string
  body: string
  sessionId?: string
  resolved?: boolean
  createdAt: number
  updatedAt: number
}

export type DailyConflictCode = "rev_mismatch" | "human_editing_paragraph"

export interface DailyEditConflict {
  code: DailyConflictCode
  message: string
  rev: string
}

export type DailySaveResult =
  | { status: "saved"; note: DailyNote }
  | { status: "conflict"; conflict: DailyEditConflict; note: DailyNote }

/** replace 与 toggle_todo 必须带 expectedRev；append 带了才校验。 */
export type DailyEdit =
  | { mode: "append"; text: string; expectedRev?: string }
  | { mode: "replace"; oldText: string; newText: string; expectedRev?: string }
  | { mode: "toggle_todo"; text: string; done?: boolean; expectedRev?: string }

/** 用户正在编辑的段落：当前文本，以及它上次保存时的样子。空数组表示失焦。 */
export interface DailyFocus {
  date: string
  paragraphs: string[]
}

export interface DailyCommentPatch {
  date: string
  resolved?: boolean
  sessionId?: string
}

export type DailySource = "user" | "agent" | "external"

export type DailyEvent =
  | ({ type: "daily_note_updated"; source: DailySource } & DailyNote)
  | { type: "daily_comments_updated"; date: string; comments: DailyComment[] }

export type DailyCall =
  | { op: "daily.read"; sessionId: string; date?: string }
  | { op: "daily.list"; sessionId: string; limit?: number }
  | { op: "daily.search"; sessionId: string; query: string; limit?: number }
  | ({ op: "daily.edit"; sessionId: string; date?: string } & DailyEdit)
  | { op: "daily.comment_resolve"; sessionId: string; commentId: string; date?: string }

export type DailyCallResult =
  | { op: "daily.read"; note: DailyNote; comments: DailyComment[] }
  | { op: "daily.list"; summaries: DailySummary[] }
  | { op: "daily.search"; hits: DailySearchHit[] }
  | ({ op: "daily.edit" } & DailySaveResult)
  | { op: "daily.comment_resolve"; comment: DailyComment }

export function isDailyDate(value: unknown): value is string {
  if (typeof value !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const time = Date.parse(`${value}T00:00:00Z`)
  return !Number.isNaN(time) && new Date(time).toISOString().slice(0, 10) === value
}

/** 本机时区的日历日期。 */
export function localDailyDate(now = new Date()): string {
  const pad = (value: number, size = 2) => String(value).padStart(size, "0")
  return `${pad(now.getFullYear(), 4)}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}
