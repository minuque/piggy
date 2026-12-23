import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import { HOST_EVENT_CHANNEL, type HostEvent, type TerminalSummary } from "@piggy/protocol/source"

type TerminalExit = Extract<HostEvent, { type: "terminal_exited" }>

const EXIT_MESSAGE = "piggy.terminal"

export interface ExitWake {
  track<T>(run: () => Promise<T>): Promise<T>
  seen(terminal: TerminalSummary): void
}

export function registerExitWake(pi: ExtensionAPI): ExitWake {
  const reported = new Set<string>()
  let held: TerminalExit[] = []
  let running = 0
  let off: (() => void) | undefined

  const stop = () => {
    off?.()
    off = undefined
    held = []
    reported.clear()
  }

  const wake = (event: TerminalExit) => {
    if (reported.delete(event.terminalId)) return
    pi.sendMessage(
      {
        customType: EXIT_MESSAGE,
        content: [
          `Terminal ${event.terminalId} "${event.title}" exited with code ${event.exitCode}.`,
          event.tail ? `Last output:\n${event.tail}` : "It printed nothing.",
        ].join("\n"),
        display: true,
        details: {
          subject: {
            terminalId: event.terminalId,
            title: event.title,
            status: "exited",
            exitCode: event.exitCode,
          },
        },
      },
      { triggerTurn: true, deliverAs: "followUp" },
    )
  }

  pi.on("session_start", (_event, ctx) => {
    const sessionId = ctx.sessionManager.getSessionId()

    stop()
    off = pi.events.on(HOST_EVENT_CHANNEL, (data) => {
      const event = data as HostEvent | undefined

      if (event?.type !== "terminal_exited" || event.sessionId !== sessionId) return

      if (!event.byAgent || event.exitCode === 0) return

      if (running > 0) held.push(event)
      else wake(event)
    })
  })
  pi.on("session_shutdown", stop)

  return {
    async track(run) {
      running += 1

      try {
        return await run()
      } finally {
        running -= 1

        if (running === 0) {
          const events = held
          held = []
          events.forEach(wake)
        }
      }
    },
    seen(terminal) {
      if (off && terminal.status === "exited" && terminal.exitCode !== 0) reported.add(terminal.id)
    },
  }
}
