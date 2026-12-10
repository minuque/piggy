export type HostCapability = "terminal" | "browser"

export type HostErrorCode =
  | "unavailable"
  | "unsupported"
  | "not_found"
  | "invalid_request"
  | "human_control"
  | "timeout"
  | "internal_error"

export interface HostError {
  code: HostErrorCode
  message: string
}

export type TerminalStatus = "running" | "exited"

export interface TerminalSummary {
  id: string
  sessionId: string
  title: string
  cwd: string
  status: TerminalStatus
  exitCode?: number
  command?: string
  byAgent?: boolean
  ports?: number[]
}

export type HostCall =
  | { op: "terminal.list"; sessionId: string }
  | {
      op: "terminal.open"
      sessionId: string
      cwd?: string
      title?: string
      command?: string
      reveal?: boolean
    }
  | {
      op: "terminal.send"
      sessionId: string
      terminalId: string
      data: string
      enter?: boolean
    }
  | {
      op: "terminal.read"
      sessionId: string
      terminalId: string
      lines?: number
    }
  | {
      op: "terminal.wait"
      sessionId: string
      terminalId: string
      pattern?: string
      forExit?: boolean
      timeoutMs?: number
    }
  | {
      op: "terminal.close"
      sessionId: string
      terminalId: string
    }

export type HostCallResult =
  | { op: "terminal.list"; terminals: TerminalSummary[] }
  | { op: "terminal.open"; terminal: TerminalSummary }
  | { op: "terminal.send"; terminal: TerminalSummary }
  | { op: "terminal.read"; terminal: TerminalSummary; output: string }
  | {
      op: "terminal.wait"
      terminal: TerminalSummary
      matched: boolean
      exited: boolean
      output: string
    }
  | { op: "terminal.close"; closed: boolean }

export type HostCallResultFor<Op extends HostCall["op"]> = Extract<HostCallResult, { op: Op }>

export type HostEvent =
  | {
      type: "terminal_exited"
      sessionId: string
      terminalId: string
      title: string
      exitCode: number
      byAgent: boolean
      tail: string
    }
  | {
      type: "terminal_ports"
      sessionId: string
      terminalId: string
      ports: number[]
    }

export type HostCallOutcome<Op extends HostCall["op"] = HostCall["op"]> =
  | { ok: true; result: HostCallResultFor<Op> }
  | { ok: false; error: HostError }

export interface HostCallEnvelope {
  call: HostCall
  timeoutMs?: number
  respond(outcome: HostCallOutcome): void
}

export const HOST_CALL_CHANNEL = "piggy:host:call"
export const HOST_EVENT_CHANNEL = "piggy:host:event"

export interface HostChannels {
  [HOST_CALL_CHANNEL]: HostCallEnvelope
  [HOST_EVENT_CHANNEL]: HostEvent
}

export function hostCallCapability(call: HostCall): HostCapability {
  return call.op.startsWith("terminal.") ? "terminal" : "browser"
}
