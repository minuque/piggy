import type { ModelRef, ThinkingLevel } from "./model.js"
import type { RunProgress } from "./task.js"
import type { WorkspaceAccess, WorkspaceStrategy, WorktreeSetup } from "./workspace.js"

export const DISPATCHER_ENTRY = "piggy.dispatcher"
export const DISPATCH_RECEIPT_ENTRY = "piggy.dispatch"
export const DISPATCH_TASK_TOOL = "dispatch_task"
export const DISPATCH_LIST_TOOL = "dispatch_list"
export const DISPATCH_HANDOFF_TOOL = "dispatch_handoff_worktree"
export const DISPATCH_CLEANUP_TOOL = "dispatch_cleanup"
export const DISPATCH_ACK_TOOL = "dispatch_ack"
export const DISPATCH_TOOLS = [
  DISPATCH_TASK_TOOL,
  DISPATCH_LIST_TOOL,
  DISPATCH_HANDOFF_TOOL,
  DISPATCH_CLEANUP_TOOL,
  DISPATCH_ACK_TOOL,
] as const
export const DISPATCH_TITLE_MAX = 80
export const DISPATCH_PROMPT_MAX = 100_000
export const DISPATCH_SUMMARY_MAX = 300

export type DispatchStatus = "running" | "waiting_ask" | "completed" | "failed" | "stopped"

export type DispatchInterruption = "question" | "turn"

/** 任务工作区里还没进主工作区的改动；合入后归零。 */
export interface DispatchDiffStats {
  files: number
  insertions: number
  deletions: number
  dirty: boolean
  aheadCommits: number
  /** files 里还没被 Git 跟踪的新文件数。 */
  untracked?: number
}

export interface DispatchRecord {
  id: string
  dispatcherSessionId: string
  childSessionId: string
  title: string
  /** 只留开头，全文在子会话里。 */
  prompt: string
  projectCwd?: string
  cwd: string
  strategy: WorkspaceStrategy
  access: WorkspaceAccess
  worktreePath?: string
  worktreeBranch?: string
  baseCommit?: string
  status: DispatchStatus
  summary?: string
  error?: string
  interrupted?: DispatchInterruption
  diffStats?: DispatchDiffStats
  acknowledged?: boolean
  cleaned?: boolean
  model?: ModelRef
  thinkingLevel?: ThinkingLevel
  progress?: RunProgress
  /** 等人回答时正在问的话；只随广播带出，不落盘。 */
  question?: string
  createdAt: number
  updatedAt: number
}

export interface DispatchRequest {
  title: string
  prompt: string
  cwd?: string
  access?: WorkspaceAccess
  isolate?: boolean
  branch?: string
  setup?: WorktreeSetup
  /** "provider/id" 或唯一的模型 id。 */
  model?: string
  thinkingLevel?: ThinkingLevel
}

export type DispatchOutcome =
  | {
      status: "dispatched"
      taskId: string
      childSessionId: string
      title: string
      strategy: WorkspaceStrategy
      access: WorkspaceAccess
      cwd: string
      projectCwd?: string
      worktreePath?: string
    }
  | { status: "blocked"; cwd: string; blockedBy: string[] }

export interface WorktreeHandoffResult {
  sessionId: string
  cwd: string
  worktreePath: string
  /** 原目录有未提交改动，新 worktree 里没有这些改动。 */
  dirtySource: boolean
}

export type DispatcherCall =
  | ({ op: "dispatcher.dispatch"; sessionId: string; requestId?: string } & DispatchRequest)
  | { op: "dispatcher.list"; sessionId: string; all?: boolean }
  | {
      op: "dispatcher.handoff_worktree"
      sessionId: string
      targetSessionId: string
      branch?: string
      setup?: WorktreeSetup
    }
  | { op: "dispatcher.cleanup"; sessionId: string; taskId: string; force?: boolean }
  | { op: "dispatcher.ack"; sessionId: string; taskIds: string[] }
  | { op: "dispatcher.context"; sessionId: string }

export type DispatcherCallResult =
  | ({ op: "dispatcher.dispatch" } & DispatchOutcome)
  | { op: "dispatcher.list"; records: DispatchRecord[] }
  | ({ op: "dispatcher.handoff_worktree" } & WorktreeHandoffResult)
  | { op: "dispatcher.cleanup"; record: DispatchRecord }
  | { op: "dispatcher.ack"; records: DispatchRecord[] }
  /** 非调度器会话只会得到 dispatcher: false；可写的 worktree 任务另带自己的 worktree 路径。 */
  | {
      op: "dispatcher.context"
      dispatcher: boolean
      records: DispatchRecord[]
      worktree?: string
    }

/** 一行任务概况：给模型看的快照与交接摘要共用。 */
export function describeDispatch(record: DispatchRecord): string {
  const { diffStats: diff, summary, error } = record
  const detail = (error ?? summary)?.replace(/\s+/g, " ")

  return [
    `- ${record.id}`,
    record.status,
    record.title,
    `session ${record.childSessionId}`,
    `${record.strategy}${record.access === "readonly" ? "" : " (write)"} ${record.cwd}`,
    ...(diff
      ? [
          `+${diff.insertions} -${diff.deletions}, ${diff.files} files, ${diff.aheadCommits} unmerged commits${diff.dirty ? ", uncommitted changes" : ""}`,
        ]
      : []),
    ...(record.cleaned ? ["cleaned"] : []),
    ...(detail ? [detail] : []),
  ].join(" · ")
}
