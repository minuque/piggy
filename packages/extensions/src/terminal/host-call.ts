import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import type { HostCall, HostCallResultFor } from "@piggy/protocol/source"

import { callHost } from "../host-call.ts"

type TerminalCall = Extract<HostCall, { op: `terminal.${string}` }>

export function callTerminal<Op extends TerminalCall["op"]>(
  events: ExtensionAPI["events"],
  call: Extract<TerminalCall, { op: Op }>,
  signal?: AbortSignal,
): Promise<HostCallResultFor<Op>> {
  return callHost<Op>(events, call as Extract<HostCall, { op: Op }>, {
    label: "Terminal",
    unavailable:
      "The piggy desktop window is not connected. Use bash for one-shot commands meanwhile",
    signal,
    waitMs: "timeoutMs" in call ? (call.timeoutMs ?? 0) : 0,
  })
}
