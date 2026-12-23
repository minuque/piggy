import type { A2aCall, A2aCallResult } from "./a2a.js"
import type { BoardCall, BoardCallResult } from "./board.js"
import type { DailyCall, DailyCallResult } from "./daily.js"
import type { DispatcherCall, DispatcherCallResult } from "./dispatcher.js"
import type { HostErrorCode } from "./host.js"
import type { ModelToolsCall, ModelToolsCallResult } from "./model-tools.js"
import type { SubagentCall, SubagentCallResult } from "./subagent.js"

export type GatewayCallErrorCode = Exclude<HostErrorCode, "human_control">

export interface GatewayCallError {
  code: GatewayCallErrorCode
  message: string
}

export interface ContextSearchHit {
  entryId: string
  role: "user" | "assistant"
  snippet: string
  timestamp: string
}

export type ContextReadRequest =
  | { mode: "items"; entries: string[]; around?: number }
  | { mode: "range"; from?: string; to?: string; limit?: number; cursor?: string }
  | { mode: "tail"; count?: number }

export interface ContextHandoff {
  summary: string
  toolCallId: string
  tokensBefore?: number
}

export type GatewayCall =
  | { op: "context.search"; sessionId: string; query: string; before?: string; limit?: number }
  | { op: "context.read"; sessionId: string; request: ContextReadRequest }
  | { op: "context.handoff"; sessionId: string; summary: string }
  | SubagentCall
  | A2aCall
  | DispatcherCall
  | DailyCall
  | ModelToolsCall
  | BoardCall

export type GatewayCallResult =
  | { op: "context.search"; hits: ContextSearchHit[]; more: boolean }
  | { op: "context.read"; text: string; next?: string; omitted?: string[]; missing?: string[] }
  | { op: "context.handoff"; summary: string; tokensBefore?: number }
  | SubagentCallResult
  | A2aCallResult
  | DispatcherCallResult
  | DailyCallResult
  | ModelToolsCallResult
  | BoardCallResult

export type GatewayCallFor<Op extends GatewayCall["op"]> = Extract<GatewayCall, { op: Op }>

export type GatewayCallResultFor<Op extends GatewayCall["op"]> = Extract<
  GatewayCallResult,
  { op: Op }
>

export type GatewayCallOutcome<Op extends GatewayCall["op"] = GatewayCall["op"]> =
  | { ok: true; result: GatewayCallResultFor<Op> }
  | { ok: false; error: GatewayCallError }

export interface GatewayCallEnvelope {
  call: GatewayCall
  timeoutMs?: number | null
  signal?: AbortSignal
  respond(outcome: GatewayCallOutcome): void
}

export const GATEWAY_CALL_CHANNEL = "piggy:gateway:call"

export interface GatewayChannels {
  [GATEWAY_CALL_CHANNEL]: GatewayCallEnvelope
}

export const CONTEXT_HANDOFF_ENTRY = "piggy.context-handoff"
export const CONTEXT_HANDOFF_SUMMARY_MAX = 100_000
