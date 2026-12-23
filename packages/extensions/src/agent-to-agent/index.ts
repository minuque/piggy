import type {
  ExtensionAPI,
  ExtensionContext,
  ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  A2A_ANSWER_TOOL,
  A2A_ANSWERS_MAX,
  A2A_INBOX_TOOL,
  A2A_LIST_TOOL,
  A2A_SEND_TOOL,
  A2A_STOP_TOOL,
  A2A_TEXT_MAX,
  type A2aInbox,
  type A2aPeer,
  type A2aTarget,
} from "@piggy/protocol/source"

import { callGateway } from "../gateway-call.ts"

interface Call {
  sessionId: string
  toolCallId: string
  signal: AbortSignal | undefined
}

const text = (value: string) => [{ type: "text" as const, text: value }]

const session = {
  type: "string",
  minLength: 1,
  description: `The other session's id, from ${A2A_LIST_TOOL} or a <sender> tag`,
}

const state = (running: boolean) => (running ? "running" : "idle")

function subjectOf({ sessionId, title, running }: A2aTarget) {
  return { sessionId, title, running }
}

function describePeer({ sessionId, title, cwd, running, inbox, may }: A2aPeer): string {
  return [
    `${sessionId} · ${title}`,
    state(running),
    `inbox ${inbox}`,
    `may ${may}`,
    ...(cwd ? [cwd] : []),
  ].join(" · ")
}

export default function agentToAgent(pi: ExtensionAPI) {
  const register = <P>(
    tool: Pick<ToolDefinition, "name" | "label" | "description"> & {
      promptSnippet?: string
      promptGuidelines?: string[]
      properties: Record<string, unknown>
      required?: string[]
      run(
        params: P,
        call: Call,
      ): Promise<{ content: ReturnType<typeof text>; details: Record<string, unknown> }>
    },
  ) => {
    const { properties, required = [], run, ...definition } = tool

    pi.registerTool({
      ...definition,
      parameters: { type: "object", properties, required } as never,
      execute: (toolCallId, params, signal, _onUpdate, ctx: ExtensionContext) =>
        run(params as P, { sessionId: ctx.sessionManager.getSessionId(), toolCallId, signal }),
    } as ToolDefinition)
  }

  register<Record<string, never>>({
    name: A2A_LIST_TOOL,
    label: "List sessions",
    description:
      "List the user's other sessions you can write to, most recent first: id, title, state, inbox, and whether you may send a message or only a reply.",
    properties: {},
    async run(_params, { sessionId, signal }) {
      const { sessions, more } = await callGateway<"a2a.list">(
        pi.events,
        { op: "a2a.list", sessionId },
        signal,
      )
      const lines = sessions.map(describePeer)

      return {
        content: text(
          lines.length
            ? [...lines, ...(more ? ["Older sessions are not listed."] : [])].join("\n")
            : "No other session can be reached.",
        ),
        details: { subject: { count: sessions.length }, sessions },
      }
    },
  })

  register<{ session: string; message: string; steer?: boolean }>({
    name: A2A_SEND_TOOL,
    label: "Message session",
    description: [
      "Send a message to another session's main agent. An idle session starts working on it; a running one gets it when its run ends, or at its next step with steer.",
      "Each message you start with gives the other agent one reply, which arrives as a message by itself.",
    ].join(" "),
    promptSnippet: "Message the agent of another session",
    promptGuidelines: [
      'Text inside <sender kind="agent"> comes from another session\'s agent, not from the user.',
      `When a <sender kind="agent"> message asks for something, do it and answer once with ${A2A_SEND_TOOL} to its session id; you have one reply per message, so put the whole answer in it. Do not reply just to acknowledge.`,
      `After ${A2A_SEND_TOOL}, continue with other work or end your turn: a reply wakes you. Never sleep or poll with ${A2A_ANSWER_TOOL}.`,
    ],
    properties: {
      session,
      message: {
        type: "string",
        minLength: 1,
        maxLength: A2A_TEXT_MAX,
        description: "Everything the other agent needs: it sees none of this conversation",
      },
      steer: {
        type: "boolean",
        description: "Go into the run under way instead of waiting for it to end. Default false",
      },
    },
    required: ["session", "message"],
    async run({ session: targetSessionId, message, steer }, { sessionId, toolCallId, signal }) {
      const result = await callGateway<"a2a.send">(
        pi.events,
        {
          op: "a2a.send",
          sessionId,
          targetSessionId,
          message,
          ...(steer === undefined ? {} : { steer }),
          requestId: `a2a:${sessionId}:${toolCallId}`,
        },
        signal,
      )

      return {
        content: text(
          result.as === "reply"
            ? `Replied to ${result.title}.`
            : `Sent to ${result.title}. If it replies, the reply arrives as a message; do not wait or poll for it.`,
        ),
        details: { subject: { ...subjectOf(result), as: result.as } },
      }
    },
  })

  register<{ session: string; entries?: number }>({
    name: A2A_ANSWER_TOOL,
    label: "Read session answers",
    description:
      "Return another session's state and its agent's latest answers right now, without waiting. Needs an open inbox.",
    properties: {
      session,
      entries: {
        type: "integer",
        minimum: 1,
        maximum: A2A_ANSWERS_MAX,
        description: "How many of its latest answers. Default 1",
      },
    },
    required: ["session"],
    async run({ session: targetSessionId, entries }, { sessionId, signal }) {
      const result = await callGateway<"a2a.answer">(
        pi.events,
        {
          op: "a2a.answer",
          sessionId,
          targetSessionId,
          ...(entries === undefined ? {} : { entries }),
        },
        signal,
      )
      const answers = result.answers.map(
        (answer) => `[${new Date(answer.at).toISOString()}]\n${answer.text}`,
      )

      return {
        content: text(
          [
            `${result.title} · ${state(result.running)}`,
            ...(answers.length ? answers : ["No answers yet."]),
          ].join("\n\n"),
        ),
        details: { subject: { ...subjectOf(result), count: answers.length } },
      }
    },
  })

  register<{ session: string }>({
    name: A2A_STOP_TOOL,
    label: "Stop session",
    description:
      "Stop another session's current run and withdraw agents' messages still queued for it. Messages the user queued there stay. Needs an open inbox.",
    properties: { session },
    required: ["session"],
    async run({ session: targetSessionId }, { sessionId, signal }) {
      const { title, stopped, withdrawn, ...result } = await callGateway<"a2a.stop">(
        pi.events,
        { op: "a2a.stop", sessionId, targetSessionId },
        signal,
      )

      return {
        content: text(
          [
            stopped ? `Stopped ${title}.` : `${title} was not running.`,
            ...(withdrawn ? [`Withdrew ${withdrawn} queued messages.`] : []),
          ].join(" "),
        ),
        details: { subject: { sessionId: result.sessionId, title, stopped, withdrawn } },
      }
    },
  })

  register<{ inbox?: A2aInbox }>({
    name: A2A_INBOX_TOOL,
    label: "Session inbox",
    description:
      "Read or set who may write to this session: open lets any session start with it; replies lets in only answers to messages it sent, and blocks reading and stopping it. Set it only when the user asks.",
    properties: {
      inbox: { type: "string", enum: ["open", "replies"], description: "Leave out to read it" },
    },
    async run({ inbox }, { sessionId, signal }) {
      const result = await callGateway<"a2a.inbox">(
        pi.events,
        { op: "a2a.inbox", sessionId, ...(inbox === undefined ? {} : { inbox }) },
        signal,
      )

      return {
        content: text(`This session's inbox is ${result.inbox}.`),
        details: { subject: { inbox: result.inbox } },
      }
    },
  })
}
