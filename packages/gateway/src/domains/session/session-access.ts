import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import type { WorkspaceAccess } from "@piggy/protocol"

export const ACCESS_ENTRY = "piggy.access"

export function readSessionAccess(entries: readonly SessionEntry[]): WorkspaceAccess {
  for (let index = entries.length - 1; index >= 0; index -= 1) {
    const entry = entries[index]!

    if (entry.type !== "custom" || entry.customType !== ACCESS_ENTRY) continue
    return (entry.data as { access?: unknown } | undefined)?.access === "readonly"
      ? "readonly"
      : "write"
  }

  return "write"
}
