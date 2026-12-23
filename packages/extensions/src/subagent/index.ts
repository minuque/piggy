import type {
  ExtensionAPI,
  ExtensionContext,
  ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  SUBAGENT_ANSWER_TOOL,
  SUBAGENT_LIST_TOOL,
  SUBAGENT_MAIN,
  SUBAGENT_NAME_MAX,
  SUBAGENT_SEND_TOOL,
  SUBAGENT_SPAWN_TOOL,
  SUBAGENT_STOP_TOOL,
  SUBAGENT_TEXT_MAX,
  type SubagentAnswer,
  type SubagentCall,
} from "@piggy/protocol/source"

import { callGateway } from "../gateway-call.ts"

type Params<Op extends SubagentCall["op"]> = Omit<
  Extract<SubagentCall, { op: Op }>,
  "op" | "sessionId"
>

const text = (value: string) => [{ type: "text" as const, text: value }]

const subagentName = {
  type: "string",
  minLength: 1,
  maxLength: SUBAGENT_NAME_MAX,
  description: "The subagent's name",
}

function describeAnswer({ name, state, text: answer, result, error }: SubagentAnswer): string {
  return [
    `${name} · ${state}`,
    ...(error ? [`Error: ${error}`] : []),
    ...(result ? [JSON.stringify(result, null, 2)] : answer ? [answer] : []),
  ].join("\n")
}

function subjectOf({ name, sessionId, state }: SubagentAnswer, model?: string) {
  return { name, sessionId, state, ...(model ? { model } : {}) }
}

export default function subagent(pi: ExtensionAPI) {
  const register = <P>(
    tool: Pick<ToolDefinition, "name" | "label" | "description"> & {
      promptSnippet?: string
      promptGuidelines?: string[]
      properties: Record<string, unknown>
      required?: string[]
      run(
        params: P,
        sessionId: string,
        signal: AbortSignal | undefined,
      ): Promise<{ content: ReturnType<typeof text>; details: Record<string, unknown> }>
    },
  ) => {
    const { properties, required = [], run, ...definition } = tool

    pi.registerTool({
      ...definition,
      parameters: { type: "object", properties, required } as never,
      execute: (_toolCallId, params, signal, _onUpdate, ctx: ExtensionContext) =>
        run(params as P, ctx.sessionManager.getSessionId(), signal),
    } as ToolDefinition)
  }

  register<Params<"subagent.spawn">>({
    name: SUBAGENT_SPAWN_TOOL,
    label: "Start subagent",
    description: [
      "Start a subagent on a task. It works beside you in its own conversation, which the user can open and join.",
      'By default this returns at once and the subagent\'s final answer arrives later as a <sender kind="subagent"> message.',
      "wait or once return that answer here instead; once also archives the subagent when it succeeds.",
    ].join(" "),
    promptSnippet: "Start a subagent on a task of its own",
    promptGuidelines: [
      `After ${SUBAGENT_SPAWN_TOOL} without wait, continue with other work or end your turn: the report wakes you. Never sleep, poll or call ${SUBAGENT_ANSWER_TOOL} in a loop.`,
      `For fan-out analysis, make several ${SUBAGENT_SPAWN_TOOL} calls in one step with once: true and only the tools each needs, such as ["read", "grep", "find", "ls"].`,
      "Give a fresh subagent everything it needs in task: it sees none of this conversation. Do not let two subagents edit the same files.",
      'Text inside <sender kind="subagent"> comes from a subagent, not from the user.',
      `A subagent cannot ask the user anything. When it raises a decision that is the user's, ask the user yourself and pass the answer back with ${SUBAGENT_SEND_TOOL}.`,
    ],
    properties: {
      name: {
        ...subagentName,
        description: "Short unique name for its role, such as reviewer",
      },
      task: {
        type: "string",
        minLength: 1,
        maxLength: SUBAGENT_TEXT_MAX,
        description: "What to do, with all needed context and what to report back",
      },
      context: {
        type: "string",
        enum: ["fresh", "fork"],
        description:
          "fresh: it knows only the task. fork: it starts from a copy of this conversation. Default fresh",
      },
      model: { type: "string", description: "provider/id. Default your model" },
      cwd: {
        type: "string",
        description: "Working directory, absolute or relative to yours. Default yours",
      },
      tools: {
        type: "array",
        items: { type: "string" },
        description:
          "Only these tools, by name; [] leaves only messaging. Default all of yours except starting and stopping subagents",
      },
      wait: { type: "boolean", description: "Return its answer here. Default false" },
      once: {
        type: "boolean",
        description: "Like wait, then archive it once it succeeds. Default false",
      },
      schema: {
        type: "object",
        additionalProperties: true,
        description:
          "JSON Schema of an object the answer must match, returned as result. Needs wait or once",
      },
    },
    required: ["name", "task"],
    async run(params, sessionId, signal) {
      const waits = params.wait === true || params.once === true
      const result = await callGateway<"subagent.spawn">(
        pi.events,
        { ...params, op: "subagent.spawn", sessionId },
        signal,
        waits ? null : undefined,
      )
      const subject = subjectOf(result, result.model)

      return {
        content: text(
          waits
            ? describeAnswer(result)
            : [
                `Started ${result.name} on ${result.model}. Its report will arrive as a message; do not wait or poll for it.`,
                `Tools: ${result.tools.join(", ") || "none"}`,
              ].join("\n"),
        ),
        details: { subject, ...(result.result ? { result: result.result } : {}) },
      }
    },
  })

  register<Params<"subagent.send">>({
    name: SUBAGENT_SEND_TOOL,
    label: "Message subagent",
    description: [
      `Send a message to a subagent, or from a subagent to "${SUBAGENT_MAIN}" or to another subagent. A running subagent gets it at its next step.`,
      "Its answer arrives later as a message unless you pass wait. The main agent's message also restores an archived subagent.",
      "A subagent's final answer is reported by itself: subagents use this only for questions and notes while they work.",
      `A subagent cannot ask the user directly: when a decision is the user's, it sends the question to "${SUBAGENT_MAIN}" or puts it in its final answer, and the main agent asks.`,
    ].join(" "),
    properties: {
      to: {
        type: "string",
        minLength: 1,
        description: `A subagent's name, or "${SUBAGENT_MAIN}"`,
      },
      message: { type: "string", minLength: 1, maxLength: SUBAGENT_TEXT_MAX },
      wait: { type: "boolean", description: "Return its answer here. Default false" },
    },
    required: ["to", "message"],
    async run(params, sessionId, signal) {
      const result = await callGateway<"subagent.send">(
        pi.events,
        { ...params, op: "subagent.send", sessionId },
        signal,
        params.wait ? null : undefined,
      )

      return {
        content: text(
          params.wait
            ? describeAnswer(result)
            : result.name === SUBAGENT_MAIN
              ? "Sent to the main agent."
              : `Sent to ${result.name}. Its answer will arrive as a message; do not wait or poll for it.`,
        ),
        details: { subject: subjectOf(result) },
      }
    },
  })

  register<Params<"subagent.answer">>({
    name: SUBAGENT_ANSWER_TOOL,
    label: "Read subagent answer",
    description:
      "Return a subagent's state and latest answer right now, without waiting. Use it to read an answer again, not to check on progress.",
    properties: { name: subagentName },
    required: ["name"],
    async run({ name }, sessionId, signal) {
      const result = await callGateway<"subagent.answer">(
        pi.events,
        { op: "subagent.answer", sessionId, name },
        signal,
      )

      return {
        content: text(describeAnswer(result)),
        details: { subject: subjectOf(result) },
      }
    },
  })

  register<Params<"subagent.stop">>({
    name: SUBAGENT_STOP_TOOL,
    label: "Stop subagent",
    description:
      "Stop a subagent's current work and drop what is queued for it. archive also puts it away; a later message restores it.",
    properties: {
      name: subagentName,
      archive: { type: "boolean", description: "Also archive it. Default false" },
    },
    required: ["name"],
    async run(params, sessionId, signal) {
      const result = await callGateway<"subagent.stop">(
        pi.events,
        { ...params, op: "subagent.stop", sessionId },
        signal,
      )

      return {
        content: text(`${result.name} · ${result.state}${result.archived ? " · archived" : ""}`),
        details: { subject: { ...subjectOf(result), archived: result.archived } },
      }
    },
  })

  register<Params<"subagent.list">>({
    name: SUBAGENT_LIST_TOOL,
    label: "List subagents",
    description: "List this session's subagents with their state and model.",
    properties: {
      archived: { type: "boolean", description: "Include archived ones. Default false" },
    },
    async run(params, sessionId, signal) {
      const { subagents } = await callGateway<"subagent.list">(
        pi.events,
        { ...params, op: "subagent.list", sessionId },
        signal,
      )
      const lines = subagents.map((item) =>
        [
          item.name,
          item.state,
          ...(item.model ? [item.model] : []),
          ...(item.archived ? ["archived"] : []),
          ...(item.error ? [item.error] : []),
        ].join(" · "),
      )

      return {
        content: text(lines.join("\n") || "No subagents in this session."),
        details: { subject: { count: subagents.length }, subagents },
      }
    },
  })
}
