import type {
  ExtensionAPI,
  ExtensionContext,
  ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  describeDispatch,
  DISPATCH_ACK_TOOL,
  DISPATCH_CLEANUP_TOOL,
  DISPATCH_HANDOFF_TOOL,
  DISPATCH_LIST_TOOL,
  DISPATCH_PROMPT_MAX,
  DISPATCH_TASK_TOOL,
  DISPATCH_TITLE_MAX,
  type DispatchRequest,
  type WorktreeSetup,
} from "@piggy/protocol/source"

import { HANDOFF_TOOL } from "../context-references/context-tools.ts"
import { callGateway } from "../gateway-call.ts"
import { dispatcherPrompt, staleContext, worktreePrompt } from "./guide.ts"

interface Call {
  sessionId: string
  toolCallId: string
  signal: AbortSignal | undefined
}

const text = (value: string) => [{ type: "text" as const, text: value }]

const branch = { type: "string", minLength: 1, description: "Name of a new branch to create" }
const setup = {
  type: "string",
  enum: ["none", "install"],
  description: "install runs the lockfile's package install in the new worktree. Default none",
}

function registerTools(pi: ExtensionAPI): void {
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

  register<DispatchRequest>({
    name: DISPATCH_TASK_TOOL,
    label: "Dispatch task",
    description: [
      "Start a task in a session of its own and return at once; its result arrives later as a message.",
      "The workspace is chosen for you: a scratch folder without cwd, the folder itself when it is free or read-only, a Git worktree when it is busy or isolate is set.",
      "A folder outside Git that another session is writing in is reported as blocked, and nothing starts.",
    ].join(" "),
    promptSnippet: "Start a task in its own session",
    properties: {
      title: {
        type: "string",
        minLength: 1,
        maxLength: DISPATCH_TITLE_MAX,
        description: "Short name the user will see",
      },
      prompt: {
        type: "string",
        minLength: 1,
        maxLength: DISPATCH_PROMPT_MAX,
        description: "Everything the task needs: goal, context, constraints, what to report back",
      },
      cwd: { type: "string", description: "Absolute project folder. Leave out for scratch work" },
      access: {
        type: "string",
        enum: ["readonly", "write"],
        description: "readonly for research and review. Default write",
      },
      isolate: { type: "boolean", description: "Always work in a new Git worktree" },
      branch: { ...branch, description: "New branch for the worktree; implies isolate" },
      setup,
      model: { type: "string", description: "provider/id. Default the user's default model" },
      thinkingLevel: {
        type: "string",
        enum: ["off", "minimal", "low", "medium", "high", "xhigh", "max"],
      },
    },
    required: ["title", "prompt"],
    async run(params, { sessionId, toolCallId, signal }) {
      const { op: _op, ...result } = await callGateway<"dispatcher.dispatch">(
        pi.events,
        {
          ...params,
          op: "dispatcher.dispatch",
          sessionId,
          requestId: `dispatch:${sessionId}:${toolCallId}`,
        },
        signal,
        null,
      )

      if (result.status === "blocked")
        return {
          content: text(
            `Not started: ${result.cwd} is outside Git and session ${result.blockedBy.join(", ")} is writing in it. Wait for it to finish, or dispatch with access "readonly".`,
          ),
          details: { subject: { title: params.title, status: result.status }, ...result },
        }
      const { taskId, childSessionId, title, status, strategy, access, cwd, projectCwd } = result

      return {
        content: text(
          [
            `Task ${taskId} started: ${title}`,
            `session ${childSessionId} · ${strategy} · ${access} · ${cwd}`,
            ...(strategy === "git-worktree" && access === "write"
              ? [
                  "The task is told to commit its changes in the worktree so the user can merge them.",
                ]
              : []),
            "Its result arrives as a message; do not wait or poll for it.",
          ].join("\n"),
        ),
        details: {
          subject: {
            taskId,
            sessionId: childSessionId,
            title,
            status,
            strategy,
            cwd,
            ...(projectCwd ? { projectCwd } : {}),
          },
        },
      }
    },
  })

  register<{ all?: boolean }>({
    name: DISPATCH_LIST_TOOL,
    label: "List tasks",
    description:
      "List open tasks: status, session id, workspace, unmerged changes and result summary. Settled tasks are left out unless all is set.",
    properties: { all: { type: "boolean", description: "Include settled tasks. Default false" } },
    async run({ all }, { sessionId, signal }) {
      const { records } = await callGateway<"dispatcher.list">(
        pi.events,
        { op: "dispatcher.list", sessionId, ...(all === undefined ? {} : { all }) },
        signal,
      )

      return {
        content: text(records.length ? records.map(describeDispatch).join("\n") : "No tasks."),
        details: { subject: { count: records.length } },
      }
    },
  })

  register<{ session: string; branch?: string; setup?: WorktreeSetup }>({
    name: DISPATCH_HANDOFF_TOOL,
    label: "Move task to worktree",
    description:
      "Continue an idle session in a new Git worktree with write access, keeping its conversation. The session gets a new id; uncommitted changes in the old folder stay there.",
    properties: {
      session: { type: "string", minLength: 1, description: "Session id of the task" },
      branch,
      setup,
    },
    required: ["session"],
    async run({ session, ...options }, { sessionId, signal }) {
      const moved = await callGateway<"dispatcher.handoff_worktree">(
        pi.events,
        { ...options, op: "dispatcher.handoff_worktree", sessionId, targetSessionId: session },
        signal,
        null,
      )

      return {
        content: text(
          [
            `Moved to session ${moved.sessionId} in ${moved.cwd}. It is idle; send it the next step.`,
            ...(moved.dirtySource
              ? ["The old folder has uncommitted changes that the worktree does not contain."]
              : []),
          ].join("\n"),
        ),
        details: { subject: { sessionId: moved.sessionId } },
      }
    },
  })

  register<{ task: string; force?: boolean }>({
    name: DISPATCH_CLEANUP_TOOL,
    label: "Clean up task",
    description:
      "Remove a finished task's worktree or scratch folder. Unsaved work makes it fail; force discards that work, so set it only when the user asked for exactly that.",
    properties: {
      task: { type: "string", minLength: 1, description: "Task id" },
      force: { type: "boolean", description: "Discard uncommitted or unmerged work" },
    },
    required: ["task"],
    async run({ task, force }, { sessionId, signal }) {
      const { record } = await callGateway<"dispatcher.cleanup">(
        pi.events,
        {
          op: "dispatcher.cleanup",
          sessionId,
          taskId: task,
          ...(force === undefined ? {} : { force }),
        },
        signal,
        null,
      )

      return {
        content: text(`Cleaned up ${record.title}.`),
        details: { subject: { taskId: record.id, title: record.title } },
      }
    },
  })

  register<{ tasks: string[] }>({
    name: DISPATCH_ACK_TOOL,
    label: "Settle tasks",
    description:
      "Mark finished tasks as dealt with, so they leave the open list and the user's inbox. Use it once the user has the result.",
    properties: {
      tasks: { type: "array", items: { type: "string" }, minItems: 1, description: "Task ids" },
    },
    required: ["tasks"],
    async run({ tasks }, { sessionId, signal }) {
      const { records } = await callGateway<"dispatcher.ack">(
        pi.events,
        { op: "dispatcher.ack", sessionId, taskIds: tasks },
        signal,
      )

      return {
        content: text(`Settled ${records.map((record) => record.title).join(", ")}.`),
        details: { subject: { count: records.length } },
      }
    },
  })
}

export default function dispatcher(pi: ExtensionAPI) {
  let active = false
  const context = (ctx: ExtensionContext) =>
    callGateway<"dispatcher.context">(pi.events, {
      op: "dispatcher.context",
      sessionId: ctx.sessionManager.getSessionId(),
    })

  pi.on("session_start", async (_event, ctx) => {
    active = (await context(ctx)).dispatcher

    if (active) registerTools(pi)
  })

  pi.on("before_agent_start", async (event, ctx) => {
    if (!active) {
      const worktree = (await context(ctx).catch(() => undefined))?.worktree

      return worktree
        ? { systemPrompt: `${event.systemPrompt}\n\n${worktreePrompt(worktree)}` }
        : undefined
    }
    const { records } = await context(ctx)
    const stale = pi.getActiveTools().includes(HANDOFF_TOOL) ? staleContext(ctx) : undefined

    return { systemPrompt: `${event.systemPrompt}\n\n${dispatcherPrompt(records, stale)}` }
  })
}
