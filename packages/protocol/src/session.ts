import type { TranscriptItem } from "./transcript.js"

export const SIDECHAT_ENTRY = "piggy.sidechat"

export interface SideChatSpec {
  sessionId: string
  parentSessionId: string
  forkedFromEntryId?: string
}

/** SessionMetadata 不带消息数/模型；侧栏卡片从 Pi 文件投影。 */
export interface SessionCard {
  id: string
  messageCount: number
  model?: { provider: string; id: string }
  firstMessage?: string
  /** 会话文件占用的字节数 */
  bytes?: number
}

export interface WorkspaceGit {
  branch: string
  detached: boolean
  worktree: boolean
}

type TranscriptPageMeta = {
  hasMore: boolean
  start?: number
  /** 磁盘会话的文件版本；活会话不带。 */
  version?: string
  /** 别处正在跑回合：piggy 这边只读。 */
  externalTurn: boolean
}

/** 历史接口的返回；unchanged 表示文件版本与 known 相同；append 是请求 after（`<条目数>:<最后一条 id>`）之后的尾巴。 */
export type SessionTranscriptPage =
  | { unchanged: true }
  | ({ items: TranscriptItem[] } & TranscriptPageMeta)
  | ({ append: TranscriptItem[] } & TranscriptPageMeta)
  | ({ prepend: TranscriptItem[] } & TranscriptPageMeta)

export type ContextBucket =
  | "systemPrompt"
  | "memory"
  | "skills"
  | "tools"
  | "mcpTools"
  | "toolResults"
  | "summary"
  | "conversation"

export type ContextItemKind =
  | "section"
  | "file"
  | "skill"
  | "tool"
  | "onDemand"
  | "user"
  | "assistant"
  | "thinking"
  | "toolCall"
  | "toolResult"
  | "command"
  | "summary"
  | "custom"
  | "unattributed"

export type ContextItemSourceKind =
  | "builtin"
  | "piggy"
  | "user"
  | "project"
  | "package"
  | "extension"

export interface ContextPreviewItem {
  bucket: ContextBucket
  kind: ContextItemKind
  label?: string
  subtitle?: string
  source?: ContextItemSourceKind
  sourceDetail?: string
  tokens: number
  exact?: true
  request: number
  content: string
  omitted?: number
  change?: "added" | "changed"
  before?: string
}

/** 相邻两次响应之间的一段；measured 表示合计取自实际用量 */
export interface ContextPreviewRequest {
  tokens: number
  measured: boolean
}

export interface ContextUsagePreview {
  items: ContextPreviewItem[]
  requests: ContextPreviewRequest[]
  /** 上一次实际发出的请求里有、现在已不在上下文的条目 */
  removed?: ContextPreviewItem[]
}

export type ContextChangeReason = "compaction" | "edit" | "system"

/** 与上一次实际发出的请求对比；只在此后发生压缩、上下文编辑或系统提示词变化时给出。delta 只计增删改的条目，内容不变的条目不计 */
export interface ContextPreviousView {
  used: number
  delta: Omit<ContextUsageEstimate["segments"], "idle">
  reasons: ContextChangeReason[]
}

export interface ContextUsageTokens {
  input: number
  output: number
  cacheRead: number
  cacheWrite: number
  total: number
  cost: number
}

export interface ContextCompactionView {
  tokensBefore: number
}

export interface ContextResponseView {
  input: number
  output: number
  cacheRead: number
  cacheWrite: number
  durationMs?: number
  ttftMs?: number
}

export interface ContextSessionStats {
  turns: number
  steps: number
  tps?: number
}

export interface ContextUsageCounts {
  systemPrompt: number
  memory: number
  skills: number
  tools: number
  mcpActive: number
  mcpOnDemand: number
  messages: number
}

export interface ContextUsageEstimate {
  used: number
  window: number
  reserveTokens: number
  autoCompact: boolean
  lastCompaction?: ContextCompactionView
  lastResponse?: ContextResponseView
  sessionStats?: ContextSessionStats
  mcpToolCount: number
  counts?: ContextUsageCounts
  tokens?: ContextUsageTokens
  segments: {
    systemPrompt: number
    memory: number
    skills: number
    tools: number
    mcpTools: number
    toolResults: number
    summary: number
    conversation: number
    idle: number
  }
  previous?: ContextPreviousView
  preview?: ContextUsagePreview
}

/** 已归档会话的持久化映射，键为会话 ID，值为归档时间戳（毫秒） */
export type SessionArchives = Record<string, number>

/** 更新会话归档状态的增量补丁 */
export interface SessionArchivesPatch {
  /** 要归档的会话 ID 列表 */
  archive?: string[]
  /** 要恢复（取消归档）的会话 ID 列表 */
  unarchive?: string[]
  /** 按原来的归档时间放回归档，用于撤销恢复 */
  archivedAt?: SessionArchives
}

export type SessionTreeKind =
  | "user"
  | "assistant"
  | "tool"
  | "bash"
  | "custom"
  | "compaction"
  | "branch_summary"
  | "model"
  | "thinking"
  | "title"
  | "label"
  | "context_edit"
  | "other"

export interface SessionTreeNode {
  id: string
  parentId: string | null
  kind: SessionTreeKind
  text: string
  label?: string
  timestamp: number
}

export interface SessionTreeView {
  nodes: SessionTreeNode[]
  leafId: string | null
}
