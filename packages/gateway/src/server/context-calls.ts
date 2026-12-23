import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import { CONTEXT_HANDOFF_SUMMARY_MAX, type SessionPhase } from "@piggy/protocol"
import { GatewayError } from "../core/runtime-types.js"
import { readHistory, searchHistory } from "../domains/session/index.js"
import type { GatewayHandlers } from "./gateway-broker.js"

export interface ContextSession {
  branch(): SessionEntry[]
  getPhase(): SessionPhase
  contextTokens(): number | undefined
}

export function contextCalls(
  liveSession: (sessionId: string) => ContextSession | undefined,
  complete: (sessionId: string, summary: string) => string = (_sessionId, summary) => summary,
): GatewayHandlers {
  const open = (sessionId: string) => {
    const session = liveSession(sessionId)

    if (!session) throw new GatewayError("not_found", `Session is not live: ${sessionId}`)
    return session
  }

  return {
    "context.search": (call) => ({
      op: "context.search",
      ...searchHistory(open(call.sessionId).branch(), call),
    }),
    "context.read": (call) =>
      readHistory(open(call.sessionId).branch(), call.sessionId, call.request),
    "context.handoff": (call) => {
      const session = open(call.sessionId)
      const summary = typeof call.summary === "string" ? call.summary.trim() : ""

      if (!summary || summary.length > CONTEXT_HANDOFF_SUMMARY_MAX)
        throw new GatewayError(
          "invalid_request",
          `summary must have 1 to ${CONTEXT_HANDOFF_SUMMARY_MAX} characters`,
        )
      if (session.getPhase() !== "turn")
        throw new GatewayError("invalid_request", "A handoff needs a running turn")
      const tokensBefore = session.contextTokens()
      return {
        op: "context.handoff",
        summary: complete(call.sessionId, summary),
        ...(tokensBefore === undefined ? {} : { tokensBefore }),
      }
    },
  }
}
