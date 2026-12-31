import type { BoardHostCall, BoardHostCallResult } from "./board.js"

export type HostCapability = "terminal" | "browser" | "board" | "svg"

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

export type TerminalWaitMode = "quiet" | "exit" | "none"

export type TerminalWaited = TerminalWaitMode | "match" | "timeout"

export interface TerminalWaitOptions {
  wait?: TerminalWaitMode
  match?: string
  ignoreCase?: boolean
  timeoutMs?: number
}

export interface TerminalOutput {
  terminal: TerminalSummary
  output: string
  skipped: number
  waited: TerminalWaited
}

export const TERMINAL_WAIT_MAX_MS = 120_000
export const TERMINAL_OUTPUT_MAX = 16_000
export const TERMINAL_SCROLLBACK_DEFAULT = 80
export const TERMINAL_SCROLLBACK_MAX = 400
export const TERMINAL_AGENT_MAX = 8

export interface BrowserTabSummary {
  id: string
  sessionId: string
  url: string
  title: string
  loading: boolean
  canGoBack: boolean
  canGoForward: boolean
  byAgent?: boolean
  humanControl: boolean
  epoch: number
  errorCount: number
}

export interface BrowserConsoleEntry {
  level: "error" | "warn" | "network"
  message: string
  timestamp: number
  source?: string
}

export type BrowserActAction = "click" | "type" | "fill" | "press" | "hover" | "scroll"

export type HostCall =
  | { op: "terminal.list"; sessionId: string }
  | ({
      op: "terminal.open"
      sessionId: string
      cwd?: string
      title?: string
      command?: string
      reveal?: boolean
    } & TerminalWaitOptions)
  | ({
      op: "terminal.send"
      sessionId: string
      terminalId: string
      data?: string
      keys?: string[]
      enter?: boolean
    } & TerminalWaitOptions)
  | ({
      op: "terminal.read"
      sessionId: string
      terminalId: string
    } & TerminalWaitOptions)
  | {
      op: "terminal.capture"
      sessionId: string
      terminalId: string
      scrollback?: number
    }
  | {
      op: "terminal.close"
      sessionId: string
      terminalId: string
    }
  | { op: "browser.list"; sessionId: string }
  | {
      op: "browser.open"
      sessionId: string
      url?: string
      port?: number
      reuseExisting?: boolean
      reveal?: boolean
    }
  | {
      op: "browser.navigate"
      sessionId: string
      tabId: string
      url?: string
      port?: number
      action?: "back" | "forward" | "reload"
    }
  | {
      op: "browser.snapshot"
      sessionId: string
      tabId: string
      selector?: string
      screenshot?: boolean
    }
  | {
      op: "browser.act"
      sessionId: string
      tabId: string
      action: BrowserActAction
      ref?: string
      selector?: string
      text?: string
      key?: string
      enter?: boolean
      deltaY?: number
      timeoutMs?: number
    }
  | {
      op: "browser.wait"
      sessionId: string
      tabId: string
      text?: string
      selector?: string
      ref?: string
      timeoutMs?: number
    }
  | {
      op: "browser.eval"
      sessionId: string
      tabId: string
      expression: string
      timeoutMs?: number
    }
  | {
      op: "browser.console"
      sessionId: string
      tabId: string
      clear?: boolean
    }
  | {
      op: "browser.close"
      sessionId: string
      tabId: string
    }
  | BoardHostCall
  | { op: "svg.check"; sessionId: string; svg: string }

export type HostCallResult =
  | { op: "terminal.list"; terminals: TerminalSummary[] }
  | ({ op: "terminal.open" } & TerminalOutput)
  | ({ op: "terminal.send" } & TerminalOutput)
  | ({ op: "terminal.read" } & TerminalOutput)
  | { op: "terminal.capture"; terminal: TerminalSummary; output: string; skipped: number }
  | { op: "terminal.close"; closed: boolean; terminal?: TerminalSummary }
  | { op: "browser.list"; tabs: BrowserTabSummary[] }
  | { op: "browser.open"; tab: BrowserTabSummary }
  | { op: "browser.navigate"; tab: BrowserTabSummary }
  | {
      op: "browser.snapshot"
      tab: BrowserTabSummary
      snapshot: string
      errors?: BrowserConsoleEntry[]
      screenshotBase64?: string
    }
  | { op: "browser.act"; tab: BrowserTabSummary; output?: string }
  | { op: "browser.wait"; tab: BrowserTabSummary; matched: boolean }
  | { op: "browser.eval"; tab: BrowserTabSummary; value: string }
  | { op: "browser.console"; tab: BrowserTabSummary; entries: BrowserConsoleEntry[] }
  | { op: "browser.close"; closed: boolean }
  | BoardHostCallResult
  | { op: "svg.check"; invalid?: string[]; layout?: string[] }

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
  | {
      type: "browser_control_changed"
      sessionId: string
      tabId: string
      humanControl: boolean
      epoch: number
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
  if (call.op.startsWith("terminal.")) return "terminal"
  if (call.op === "svg.check") return "svg"
  return call.op.startsWith("board.") ? "board" : "browser"
}
