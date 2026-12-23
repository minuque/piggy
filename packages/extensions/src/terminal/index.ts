import { resolve } from "node:path"
import type {
  ExtensionAPI,
  ExtensionContext,
  ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  TERMINAL_AGENT_MAX,
  TERMINAL_OUTPUT_MAX,
  TERMINAL_SCROLLBACK_DEFAULT,
  TERMINAL_SCROLLBACK_MAX,
  TERMINAL_WAIT_MAX_MS,
  type TerminalOutput,
  type TerminalSummary,
  type TerminalWaited,
  type TerminalWaitOptions,
} from "@piggy/protocol/source"

import { registerExitWake } from "./exit-wake.ts"
import { callTerminal } from "./host-call.ts"

const OPEN = "terminal_open"
const SEND = "terminal_send"
const READ = "terminal_read"
const CAPTURE = "terminal_capture"
const LIST = "terminal_list"
const CLOSE = "terminal_close"

const SUBJECT_COMMAND_MAX = 200
const MAX_WAIT_SECONDS = TERMINAL_WAIT_MAX_MS / 1_000

interface WaitParams {
  wait?: TerminalWaitOptions["wait"]
  match?: string
  ignoreCase?: boolean
  timeout?: number
}

const terminalId = {
  type: "string",
  minLength: 1,
  description: `Terminal id from ${OPEN} or ${LIST}`,
}

const waitProperties = (wait: string, timeout: number) => ({
  wait: {
    type: "string",
    enum: ["quiet", "exit", "none"],
    description: `quiet: output has settled. exit: the program ended. none: return at once. Default ${wait}`,
  },
  match: {
    type: "string",
    minLength: 1,
    description:
      "Wait until the new output matches this regular expression (RE2 syntax, multiline) instead. Text you type is echoed and can match too",
  },
  ignoreCase: { type: "boolean", description: "Match case-insensitively" },
  timeout: {
    type: "number",
    exclusiveMinimum: 0,
    maximum: MAX_WAIT_SECONDS,
    description: `Longest wait in seconds. Default ${timeout}. Running out is not an error: you get the output so far`,
  },
})

function waitOptions({ wait, match, ignoreCase, timeout }: WaitParams): TerminalWaitOptions {
  return {
    ...(wait === undefined ? {} : { wait }),
    ...(match ? { match } : {}),
    ...(ignoreCase ? { ignoreCase } : {}),
    ...(timeout === undefined
      ? {}
      : { timeoutMs: Math.min(Math.max(1, Math.round(timeout * 1_000)), TERMINAL_WAIT_MAX_MS) }),
  }
}

function subjectOf(terminal: TerminalSummary, waited?: TerminalWaited) {
  const { id, title, command, status, exitCode, ports } = terminal
  return {
    terminalId: id,
    title,
    ...(command ? { command: command.slice(0, SUBJECT_COMMAND_MAX) } : {}),
    status,
    ...(exitCode === undefined ? {} : { exitCode }),
    ...(ports?.length ? { ports } : {}),
    ...(waited ? { waited } : {}),
  }
}

function describe(terminal: TerminalSummary): string {
  const { id, title, status, exitCode, ports } = terminal
  return [
    `${id} "${title}"`,
    exitCode === undefined ? status : `${status} with code ${exitCode}`,
    ...(ports?.length ? [`listening on ${ports.map((port) => `:${port}`).join(", ")}`] : []),
  ].join(" · ")
}

const text = (value: string) => [{ type: "text" as const, text: value }]

function outputResult(
  { terminal, output, skipped }: Omit<TerminalOutput, "waited">,
  empty: string,
  waited?: TerminalWaited,
) {
  const lines = [describe(terminal) + (waited === "timeout" ? " · wait timed out" : "")]

  if (skipped > 0) lines.push(`[${skipped} earlier characters skipped]`)
  lines.push(output || empty)
  return { content: text(lines.join("\n")), details: { subject: subjectOf(terminal, waited) } }
}

export default function terminal(pi: ExtensionAPI) {
  const exits = registerExitWake(pi)
  const sessionOf = (ctx: ExtensionContext) => ctx.sessionManager.getSessionId()

  const register = <Params>(
    tool: Pick<ToolDefinition, "name" | "label" | "description"> & {
      promptSnippet?: string
      promptGuidelines?: string[]
      properties: Record<string, unknown>
      required?: string[]
      run(
        params: Params,
        ctx: ExtensionContext,
        signal: AbortSignal | undefined,
      ): Promise<{ content: ReturnType<typeof text>; details: Record<string, unknown> }>
    },
  ) => {
    const { properties, required = [], run, ...definition } = tool

    pi.registerTool({
      ...definition,
      parameters: { type: "object", properties, required } as never,
      execute: (_toolCallId, params, signal, _onUpdate, ctx) =>
        exits.track(() => run(params as Params, ctx, signal)),
    } as ToolDefinition)
  }

  const settled = (result: TerminalOutput) => {
    exits.seen(result.terminal)
    return outputResult(result, "(no new output)", result.waited)
  }

  register<WaitParams & { cwd?: string; title?: string; command?: string; reveal?: boolean }>({
    name: OPEN,
    label: "Open terminal",
    description: [
      "Open a terminal tab in the piggy desktop, shared with the user, and return its first output.",
      "With command the terminal runs that command and ends with it; without one it is an interactive shell.",
      `At most ${TERMINAL_AGENT_MAX} of your terminals run at once in a session.`,
    ].join(" "),
    promptSnippet: "Run dev servers, REPLs and interactive programs in a terminal that stays open",
    promptGuidelines: [
      `Use bash for commands that finish on their own; use ${OPEN} for dev servers, watchers, REPLs and programs that ask for input.`,
      `Never sleep or poll for terminal output: pass wait or match to ${OPEN}, ${SEND} or ${READ}.`,
      `Reuse a running terminal instead of opening a second one for the same job, and ${CLOSE} those you no longer need.`,
    ],
    properties: {
      command: { type: "string", description: "Command to run. Default an interactive shell" },
      title: { type: "string", description: "Short tab label, such as dev server" },
      cwd: {
        type: "string",
        description:
          "Working directory, absolute or relative to the session's. Default the session's",
      },
      ...waitProperties("quiet", 10),
      reveal: {
        type: "boolean",
        description:
          "Switch the user's view to this terminal. Default false; set it only when they must act there",
      },
    },
    async run({ cwd, title, command, reveal, ...wait }, ctx, signal) {
      const call = {
        op: "terminal.open" as const,
        sessionId: sessionOf(ctx),
        cwd: resolve(ctx.cwd, cwd?.trim() || "."),
        ...(title?.trim() ? { title: title.trim() } : {}),
        ...(command?.trim() ? { command: command.trim() } : {}),
        reveal: reveal ?? false,
        ...waitOptions(wait),
      }
      return settled(await callTerminal<"terminal.open">(pi.events, call, signal))
    },
  })

  register<WaitParams & { terminalId: string; text?: string; keys?: string[]; enter?: boolean }>({
    name: SEND,
    label: "Send to terminal",
    description: [
      "Type into a terminal and return the output that follows.",
      'Pass what to type in text, with enter to submit it, such as {"text": "npm test", "enter": true}.',
      "keys presses named keys in order: Enter, Escape, Tab, Space, Backspace, Delete, Up, Down, Left, Right, Home, End, PageUp, PageDown and C-<letter> (C-c, C-d, C-z, C-l). Any other name is an error, never typed as text.",
    ].join(" "),
    properties: {
      terminalId,
      text: { type: "string", description: "Text to type as is, sent before keys" },
      keys: {
        type: "array",
        items: { type: "string" },
        minItems: 1,
        description: "Key names such as Enter or C-c, sent in order",
      },
      enter: { type: "boolean", description: "Press Enter at the end. Default false" },
      ...waitProperties("quiet", 5),
    },
    required: ["terminalId"],
    async run({ terminalId: id, text: typed, keys, enter, ...wait }, ctx, signal) {
      if (!keys?.length && !typed && !enter)
        throw new Error("Nothing to send: pass text, keys or enter")
      const call = {
        op: "terminal.send" as const,
        sessionId: sessionOf(ctx),
        terminalId: id,
        ...(keys?.length ? { keys } : {}),
        ...(typed ? { data: typed } : {}),
        ...(enter ? { enter } : {}),
        ...waitOptions(wait),
      }
      return settled(await callTerminal<"terminal.send">(pi.events, call, signal))
    },
  })

  register<WaitParams & { terminalId: string }>({
    name: READ,
    label: "Read terminal",
    description: [
      `Return what a terminal printed since you last read it, at most its last ${TERMINAL_OUTPUT_MAX} characters.`,
      `${OPEN} and ${SEND} count as reads. A full-screen program returns its current screen.`,
      `Use ${CAPTURE} to see earlier output again.`,
    ].join(" "),
    properties: { terminalId, ...waitProperties("none", 10) },
    required: ["terminalId"],
    async run({ terminalId: id, ...wait }, ctx, signal) {
      const call = {
        op: "terminal.read" as const,
        sessionId: sessionOf(ctx),
        terminalId: id,
        ...waitOptions(wait),
      }
      return settled(await callTerminal<"terminal.read">(pi.events, call, signal))
    },
  })

  register<{ terminalId: string; scrollback?: number }>({
    name: CAPTURE,
    label: "Capture terminal",
    description: `Return a terminal's current screen as plain text with the lines before it, read or not. It leaves what ${READ} returns next unchanged.`,
    properties: {
      terminalId,
      scrollback: {
        type: "integer",
        minimum: 0,
        maximum: TERMINAL_SCROLLBACK_MAX,
        description: `Lines before the screen. Default ${TERMINAL_SCROLLBACK_DEFAULT}`,
      },
    },
    required: ["terminalId"],
    async run({ terminalId: id, scrollback }, ctx, signal) {
      const call = {
        op: "terminal.capture" as const,
        sessionId: sessionOf(ctx),
        terminalId: id,
        ...(scrollback === undefined ? {} : { scrollback }),
      }
      const result = await callTerminal<"terminal.capture">(pi.events, call, signal)
      return outputResult(result, "(empty screen)")
    },
  })

  register<Record<string, never>>({
    name: LIST,
    label: "List terminals",
    description:
      "List this session's terminals, yours and the user's: id, title, state, ports, directory and command.",
    properties: {},
    async run(_params, ctx, signal) {
      const { terminals } = await callTerminal<"terminal.list">(
        pi.events,
        { op: "terminal.list", sessionId: sessionOf(ctx) },
        signal,
      )
      const lines = terminals.map((item) =>
        [
          describe(item),
          item.byAgent ? "opened by you" : "opened by the user",
          item.cwd,
          ...(item.command ? [`$ ${item.command}`] : []),
        ].join(" · "),
      )
      return {
        content: text(lines.join("\n") || "No terminals in this session."),
        details: {
          subject: { count: terminals.length },
          terminals: terminals.map((item) => subjectOf(item)),
        },
      }
    },
  })

  register<{ terminalId: string }>({
    name: CLOSE,
    label: "Close terminal",
    description: "Close a terminal tab and end whatever runs in it.",
    properties: { terminalId },
    required: ["terminalId"],
    async run({ terminalId: id }, ctx, signal) {
      const result = await callTerminal<"terminal.close">(
        pi.events,
        { op: "terminal.close", sessionId: sessionOf(ctx), terminalId: id },
        signal,
      )
      const known = result.terminal ? subjectOf(result.terminal) : { terminalId: id }
      return {
        content: text(
          result.closed ? `Closed ${id}.` : `${id} is not open; it was already closed.`,
        ),
        details: {
          subject: { ...known, status: "closed", ...(result.closed ? {} : { missing: true }) },
        },
      }
    },
  })
}
