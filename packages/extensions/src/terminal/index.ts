import {
  type ExtensionAPI,
  type ExtensionContext,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  HOST_EVENT_CHANNEL,
  type HostCall,
  type HostCallEnvelope,
  type HostCallOutcome,
  type HostCallResultFor,
  type HostEvent,
  type TerminalSummary,
} from "@piggy/protocol/source"

const TERMINAL_MESSAGE = "piggy.terminal"
const DEFAULT_CALL_TIMEOUT_MS = 30_000
const DEFAULT_WAIT_TIMEOUT_S = 30
const MAX_WAIT_TIMEOUT_S = 300
const DEFAULT_READ_LINES = 80

type Ctx = Pick<ExtensionContext, "cwd" | "sessionManager">

function text(value: string, details: Record<string, unknown> = {}) {
  return { content: [{ type: "text" as const, text: value }], details }
}

function formatSummary(term: TerminalSummary): string {
  const parts = [`${term.id} (${term.title}): ${term.status}`]

  if (typeof term.exitCode === "number") parts.push(`exit ${term.exitCode}`)

  if (term.ports?.length) parts.push(`ports ${term.ports.map((port) => `:${port}`).join(", ")}`)

  if (term.cwd) parts.push(`cwd=${term.cwd}`)

  if (term.command) parts.push(`cmd=${term.command}`)
  return parts.join(" · ")
}

function callHost<Call extends HostCall>(
  pi: ExtensionAPI,
  call: Call,
  timeoutMs = DEFAULT_CALL_TIMEOUT_MS,
): Promise<HostCallOutcome<Call["op"]>> {
  return new Promise((resolve) => {
    let settled = false
    const finish = (outcome: HostCallOutcome) => {
      if (settled) return
      settled = true
      clearTimeout(timer)
      resolve(outcome as HostCallOutcome<Call["op"]>)
    }
    const timer = setTimeout(() => {
      finish({
        ok: false,
        error: {
          code: "unavailable",
          message:
            "Desktop terminal host did not respond. Ensure the piggy desktop app is connected.",
        },
      })
    }, timeoutMs + 2_000)

    timer.unref()
    const envelope: HostCallEnvelope = {
      call,
      timeoutMs,
      respond: finish,
    }

    pi.events.emit(HOST_CALL_CHANNEL, envelope)
  })
}

function formatFailure(outcome: Extract<HostCallOutcome, { ok: false }>): string {
  return `Terminal error (${outcome.error.code}): ${outcome.error.message}`
}

export function createTerminalExtension() {
  return function terminal(pi: ExtensionAPI) {
    let offHostEvent: (() => void) | undefined
    const sessionOf = (ctx: Ctx) => ctx.sessionManager.getSessionId()

    pi.on("session_start", (_event, ctx) => {
      const sessionId = sessionOf(ctx)

      offHostEvent?.()
      offHostEvent = pi.events.on(HOST_EVENT_CHANNEL, (data) => {
        const event = data as HostEvent

        if (
          !event ||
          event.type !== "terminal_exited" ||
          event.sessionId !== sessionId ||
          !event.byAgent ||
          event.exitCode === 0
        ) {
          return
        }

        const lines = [
          `Interactive terminal ${event.terminalId} (${event.title}) exited with code ${event.exitCode}.`,
          event.tail ? `Output (tail):\n${event.tail}` : "No output captured.",
        ]

        pi.sendMessage(
          {
            customType: TERMINAL_MESSAGE,
            content: lines.join("\n"),
            display: true,
            details: event,
          },
          { triggerTurn: true, deliverAs: "followUp" },
        )
      })
    })

    pi.on("session_shutdown", () => {
      offHostEvent?.()
      offHostEvent = undefined
    })

    const register = (definition: {
      name: string
      label: string
      description: string
      properties: Record<string, unknown>
      required: string[]
      run(params: Record<string, unknown>, ctx: Ctx): Promise<ReturnType<typeof text>>
    }) =>
      pi.registerTool({
        name: definition.name,
        label: definition.label,
        description: definition.description,
        parameters: {
          type: "object",
          properties: definition.properties,
          required: definition.required,
        } as never,
        execute: async (_id, params, _signal, _update, ctx) =>
          definition.run(params as Record<string, unknown>, ctx),
      } as ToolDefinition)

    register({
      name: "terminal_list",
      label: "List terminals",
      description:
        "List interactive terminal tabs open in this session, including running status, exit codes, working directories, and discovered local listening ports.",
      properties: {},
      required: [],
      async run(_params, ctx) {
        const outcome = await callHost(pi, {
          op: "terminal.list",
          sessionId: sessionOf(ctx),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const list = (outcome.result as HostCallResultFor<"terminal.list">).terminals

        if (list.length === 0)
          return text("No interactive terminals are open in this session.", { terminals: [] })
        return text(list.map(formatSummary).join("\n"), { terminals: list })
      },
    })

    register({
      name: "terminal_open",
      label: "Open terminal",
      description:
        "Open an interactive PTY terminal tab in the desktop workbench. Use for dev servers, watchers, interactive CLIs, or commands the user should see and interact with. The terminal stays in the background unless `reveal=true`; the user can open it from the Terminal tab in the top bar. Reuse an existing terminal tab instead of spawning duplicates.",
      properties: {
        command: {
          type: "string",
          description: "Optional shell command to run immediately inside the terminal",
        },
        title: {
          type: "string",
          description: "Short label shown on the terminal tab",
        },
        cwd: {
          type: "string",
          description: "Working directory for the terminal (defaults to the session cwd)",
        },
        reveal: {
          type: "boolean",
          description: "Switch the main area to the terminal and focus it (default false)",
        },
      },
      required: [],
      async run(params, ctx) {
        const cwd =
          typeof params.cwd === "string" && params.cwd.trim() ? params.cwd.trim() : ctx.cwd
        const title =
          typeof params.title === "string" && params.title.trim() ? params.title.trim() : undefined
        const command =
          typeof params.command === "string" && params.command.trim()
            ? params.command.trim()
            : undefined
        const reveal = typeof params.reveal === "boolean" ? params.reveal : false
        const outcome = await callHost(pi, {
          op: "terminal.open",
          sessionId: sessionOf(ctx),
          cwd,
          ...(title ? { title } : {}),
          ...(command ? { command } : {}),
          reveal,
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const term = (outcome.result as HostCallResultFor<"terminal.open">).terminal
        return text(`Opened terminal ${formatSummary(term)}`, { terminal: term })
      },
    })

    register({
      name: "terminal_send",
      label: "Send to terminal",
      description:
        "Send text or control characters (for example \\u0003 for Ctrl+C) to an open interactive terminal tab.",
      properties: {
        terminalId: {
          type: "string",
          description: "Terminal id returned by terminal_open or terminal_list",
        },
        data: {
          type: "string",
          description: "Text or escape sequence to write to the PTY",
        },
        enter: {
          type: "boolean",
          description: "Append a carriage return after data (default false)",
        },
      },
      required: ["terminalId", "data"],
      async run(params, ctx) {
        const outcome = await callHost(pi, {
          op: "terminal.send",
          sessionId: sessionOf(ctx),
          terminalId: String(params.terminalId),
          data: String(params.data),
          ...(typeof params.enter === "boolean" ? { enter: params.enter } : {}),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const term = (outcome.result as HostCallResultFor<"terminal.send">).terminal
        return text(`Sent input to ${formatSummary(term)}`, { terminal: term })
      },
    })

    register({
      name: "terminal_read",
      label: "Read terminal",
      description:
        "Read recent screen output from an interactive terminal tab, along with its status and discovered ports.",
      properties: {
        terminalId: {
          type: "string",
          description: "Terminal id returned by terminal_open or terminal_list",
        },
        lines: {
          type: "number",
          description: `Number of recent non-empty lines to return (default ${DEFAULT_READ_LINES})`,
        },
      },
      required: ["terminalId"],
      async run(params, ctx) {
        const lines =
          typeof params.lines === "number" && params.lines > 0
            ? Math.min(Math.floor(params.lines), 500)
            : DEFAULT_READ_LINES
        const outcome = await callHost(pi, {
          op: "terminal.read",
          sessionId: sessionOf(ctx),
          terminalId: String(params.terminalId),
          lines,
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const res = outcome.result as HostCallResultFor<"terminal.read">
        const body = res.output ? res.output : "(empty screen)"
        return text(`${formatSummary(res.terminal)}\n\n${body}`, {
          terminal: res.terminal,
          output: res.output,
        })
      },
    })

    register({
      name: "terminal_wait",
      label: "Wait for terminal",
      description:
        "Wait until an interactive terminal matches a text/regex pattern or exits, then return its status and latest output.",
      properties: {
        terminalId: {
          type: "string",
          description: "Terminal id returned by terminal_open or terminal_list",
        },
        pattern: {
          type: "string",
          description: "Optional substring or regex to wait for in the terminal screen",
        },
        forExit: {
          type: "boolean",
          description: "Wait until the terminal process exits",
        },
        timeout: {
          type: "number",
          description: `Seconds to wait before timing out (default ${DEFAULT_WAIT_TIMEOUT_S}, max ${MAX_WAIT_TIMEOUT_S})`,
        },
      },
      required: ["terminalId"],
      async run(params, ctx) {
        const timeoutS =
          typeof params.timeout === "number" && params.timeout > 0
            ? Math.min(params.timeout, MAX_WAIT_TIMEOUT_S)
            : DEFAULT_WAIT_TIMEOUT_S
        const timeoutMs = Math.round(timeoutS * 1_000)
        const pattern =
          typeof params.pattern === "string" && params.pattern.length > 0
            ? params.pattern
            : undefined
        const forExit = params.forExit === true
        const outcome = await callHost(
          pi,
          {
            op: "terminal.wait",
            sessionId: sessionOf(ctx),
            terminalId: String(params.terminalId),
            ...(pattern ? { pattern } : {}),
            ...(forExit ? { forExit: true } : {}),
            timeoutMs,
          },
          timeoutMs + 5_000,
        )

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const res = outcome.result as HostCallResultFor<"terminal.wait">
        const state = res.matched ? "matched" : res.exited ? "exited" : "timed out"
        const body = res.output ? res.output : "(empty screen)"
        return text(`${formatSummary(res.terminal)} [${state}]\n\n${body}`, {
          terminal: res.terminal,
          matched: res.matched,
          exited: res.exited,
          output: res.output,
        })
      },
    })

    register({
      name: "terminal_close",
      label: "Close terminal",
      description: "Close an interactive terminal tab that you no longer need.",
      properties: {
        terminalId: {
          type: "string",
          description: "Terminal id to close",
        },
      },
      required: ["terminalId"],
      async run(params, ctx) {
        const outcome = await callHost(pi, {
          op: "terminal.close",
          sessionId: sessionOf(ctx),
          terminalId: String(params.terminalId),
        })

        if (!outcome.ok) return text(formatFailure(outcome), { error: outcome.error })
        const closed = (outcome.result as HostCallResultFor<"terminal.close">).closed
        return text(
          closed
            ? `Closed terminal ${String(params.terminalId)}.`
            : `Terminal ${String(params.terminalId)} was not open.`,
          { closed },
        )
      },
    })
  }
}

export default createTerminalExtension()
