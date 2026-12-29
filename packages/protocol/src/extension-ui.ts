export const ASK_TOOL = "ask_user_question"

export const ASK_ANSWERS_ENTRY = "piggy.ask-answers"

export const ASK_REPLY_CHANNEL = "piggy:ask:reply"

export const ASK_DECLINED_TEXT =
  "The user closed these questions without answering. Do not assume an answer."

/** ask 的结构化回答，字段照 rpiv-ask-user-question 写在工具结果 details.answers 里的格式。 */
export interface AskAnswer {
  questionIndex: number
  question: string
  kind: "option" | "custom" | "multi"
  answer: string | null
  selected?: string[]
}

export type AskReplyEvent =
  | {
      toolCallId: string
      text: string
      images: { type: "image"; data: string; mimeType: string }[]
      answers: AskAnswer[]
    }
  | { toolCallId: string; cancelled: true }

/** 扩展经 ctx.ui 发来的请求；状态类走 SessionSnapshot.extensionUi，此处只保留对话框与一次性事件。 */
export type ExtensionUiRequest =
  | { id: string; method: "select"; title: string; options: string[]; timeout?: number }
  | { id: string; method: "confirm"; title: string; message: string; timeout?: number }
  | { id: string; method: "input"; title: string; placeholder?: string; timeout?: number }
  | { id: string; method: "editor"; title: string; prefill?: string }
  | { id: string; method: "notify"; message: string; notifyType?: "info" | "warning" | "error" }
  | { id: string; method: "set_editor_text"; text: string; mode?: "replace" | "insert" }

/** 对话框类请求的回答；照 pi RPC 的 extension_ui_response。 */
export type ExtensionUiResponse =
  | { id: string; value: string }
  | { id: string; confirmed: boolean }
  | { id: string; cancelled: true }

export type ExtensionUiDialog = Extract<
  ExtensionUiRequest,
  { method: "select" | "confirm" | "input" | "editor" }
>

export interface ExtensionUiWidget {
  key: string
  lines: string[]
  placement?: "aboveEditor" | "belowEditor"
}

export interface ExtensionUiSnapshot {
  title?: string
  workingMessage?: string
  statuses: Record<string, string>
  widgets: ExtensionUiWidget[]
  dialogs: ExtensionUiDialog[]
}

export interface ExtensionDiagnostic {
  api: string
  count: number
  note: string
}

export type PiggyUiTone = "default" | "info" | "success" | "warning" | "danger"

export interface PiggyUiKvItem {
  label: string
  value: string
  tone?: PiggyUiTone
}

export interface PiggyUiKvCard {
  version: 1
  kind: "kv_card"
  title: string
  badge?: string
  tone?: PiggyUiTone
  items: PiggyUiKvItem[]
  detail?: string
}

export interface PiggyUiDiffFile {
  path: string
  add: number
  del: number
}

export type PiggyUiTurnArtifactKind = "file" | "image" | "board"

export interface PiggyUiTurnArtifact {
  kind: PiggyUiTurnArtifactKind
  label: string
  target: string
}

export interface PiggyUiDiffSummaryCard {
  version: 1
  kind: "diff_summary"
  title: string
  files: PiggyUiDiffFile[]
  artifacts?: PiggyUiTurnArtifact[]
  detail?: string
}

export interface PiggyUiNoticeCard {
  version: 1
  kind: "notice_card"
  title: string
  body: string
  tone?: PiggyUiTone
}

/** 扩展通过 pi.sendMessage({ details: { piggyUi } }) 输出的受控卡片形状。 */
export type PiggyUiCard = PiggyUiKvCard | PiggyUiDiffSummaryCard | PiggyUiNoticeCard
