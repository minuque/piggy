export const A2A_ENTRY = "piggy.a2a"
export const A2A_LIST_TOOL = "a2a_list"
export const A2A_SEND_TOOL = "a2a_send"
export const A2A_ANSWER_TOOL = "a2a_answer"
export const A2A_STOP_TOOL = "a2a_stop"
export const A2A_INBOX_TOOL = "a2a_inbox"
export const A2A_TOOLS = [
  A2A_LIST_TOOL,
  A2A_SEND_TOOL,
  A2A_ANSWER_TOOL,
  A2A_STOP_TOOL,
  A2A_INBOX_TOOL,
] as const
export const A2A_TEXT_MAX = 100_000
export const A2A_ANSWERS_MAX = 20

export type A2aInbox = "open" | "replies"

export type A2aSendKind = "message" | "reply"

export interface A2aPeer {
  sessionId: string
  title: string
  cwd?: string
  running: boolean
  inbox: A2aInbox
  may: A2aSendKind
}

export interface A2aTarget {
  sessionId: string
  title: string
  running: boolean
}

export interface A2aAnswer {
  text: string
  at: number
}

export type A2aCall =
  | { op: "a2a.list"; sessionId: string }
  | {
      op: "a2a.send"
      sessionId: string
      targetSessionId: string
      message: string
      steer?: boolean
      requestId?: string
    }
  | { op: "a2a.answer"; sessionId: string; targetSessionId: string; entries?: number }
  | { op: "a2a.stop"; sessionId: string; targetSessionId: string }
  | { op: "a2a.inbox"; sessionId: string; targetSessionId?: string; inbox?: A2aInbox }

export type A2aCallResult =
  | { op: "a2a.list"; sessions: A2aPeer[]; more: boolean }
  | ({ op: "a2a.send"; as: A2aSendKind } & A2aTarget)
  | ({ op: "a2a.answer"; answers: A2aAnswer[] } & A2aTarget)
  | { op: "a2a.stop"; sessionId: string; title: string; stopped: boolean; withdrawn: number }
  | { op: "a2a.inbox"; sessionId: string; inbox: A2aInbox }
