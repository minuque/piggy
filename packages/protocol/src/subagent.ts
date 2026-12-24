import type { ModelRef, ThinkingLevel } from "./model.js"
import type { RunProgress } from "./task.js"

export const SUBAGENT_ENTRY = "piggy.subagent"
export const SUBAGENT_MAIN = "main"
export const SUBAGENT_NAME_MAX = 64
export const SUBAGENT_TEXT_MAX = 100_000
export const SUBAGENT_REPLY_TOOL = "reply"
export const SUBAGENT_SPAWN_TOOL = "subagent_spawn"
export const SUBAGENT_SEND_TOOL = "subagent_send"
export const SUBAGENT_ANSWER_TOOL = "subagent_answer"
export const SUBAGENT_STOP_TOOL = "subagent_stop"
export const SUBAGENT_LIST_TOOL = "subagent_list"

export type SubagentState = "working" | "idle" | "failed" | "stopped"

export type SubagentOutcome = Exclude<SubagentState, "working">

export interface SubagentInfo {
  name: string
  outcome: SubagentOutcome
  error?: string
  model?: ModelRef
  thinkingLevel?: ThinkingLevel
  progress?: RunProgress
}

export interface SubagentSpec {
  sessionId: string
  parentSessionId: string
  name: string
  context: "fresh" | "fork"
  tools?: string[]
  schema?: Record<string, unknown>
}

export interface SubagentAnswer {
  name: string
  sessionId: string
  state: SubagentState
  text?: string
  result?: Record<string, unknown>
  error?: string
}

export interface SubagentSummary {
  name: string
  sessionId: string
  state: SubagentState
  model?: string
  archived: boolean
  error?: string
  updatedAt: number
}

export type SubagentCall =
  | {
      op: "subagent.spawn"
      sessionId: string
      name: string
      task: string
      context?: "fresh" | "fork"
      model?: string
      cwd?: string
      tools?: string[]
      wait?: boolean
      once?: boolean
      schema?: Record<string, unknown>
    }
  | { op: "subagent.send"; sessionId: string; to: string; message: string; wait?: boolean }
  | { op: "subagent.answer"; sessionId: string; name: string }
  | { op: "subagent.stop"; sessionId: string; name: string; archive?: boolean }
  | { op: "subagent.list"; sessionId: string; archived?: boolean }

export type SubagentCallResult =
  | ({ op: "subagent.spawn"; model: string; tools: string[] } & SubagentAnswer)
  | ({ op: "subagent.send" } & SubagentAnswer)
  | ({ op: "subagent.answer" } & SubagentAnswer)
  | {
      op: "subagent.stop"
      name: string
      sessionId: string
      state: SubagentState
      archived: boolean
    }
  | { op: "subagent.list"; subagents: SubagentSummary[] }
