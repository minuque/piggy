import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import { DISPATCHER_ENTRY } from "@piggy/protocol"

export function isDispatcherSession(entries: readonly SessionEntry[], sessionId: string): boolean {
  return entries.some(
    (entry) =>
      entry.type === "custom" &&
      entry.customType === DISPATCHER_ENTRY &&
      (entry.data as { sessionId?: unknown } | undefined)?.sessionId === sessionId,
  )
}
