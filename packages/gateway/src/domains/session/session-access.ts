import type { SessionEntry, SessionManager } from "@earendil-works/pi-coding-agent"
import type { WorkspaceAccess } from "@piggy/protocol"

export const ACCESS_ENTRY = "piggy.access"

function accessOf(entry: SessionEntry): WorkspaceAccess | undefined {
  if (entry.type !== "custom" || entry.customType !== ACCESS_ENTRY) return undefined
  return (entry.data as { access?: unknown } | undefined)?.access === "readonly"
    ? "readonly"
    : "write"
}

export function readSessionAccess(entries: readonly SessionEntry[]): WorkspaceAccess {
  for (let index = entries.length - 1; index >= 0; index -= 1) {
    const access = accessOf(entries[index]!)

    if (access) return access
  }

  return "write"
}

export function recordAccess(manager: SessionManager, access: WorkspaceAccess): void {
  if (readSessionAccess(manager.getEntries()) !== access)
    manager.appendCustomEntry(ACCESS_ENTRY, { access })
}

export interface RecordedLoadout {
  access: WorkspaceAccess
  writable?: string[]
}

export function readRecordedLoadout(
  manager: Pick<SessionManager, "getEntries" | "getBranch">,
): RecordedLoadout | undefined {
  const accessAt = new Map<string, WorkspaceAccess>()
  let access: WorkspaceAccess = "write"

  for (const entry of manager.getEntries()) {
    access = accessOf(entry) ?? access
    accessAt.set(entry.id, access)
  }

  const active = new Set<string>()
  let recorded: RecordedLoadout | undefined

  for (const entry of manager.getBranch()) {
    if (entry.type !== "message" || entry.message.role !== "system") continue
    for (const tool of entry.message.toolsRemoved ?? []) active.delete(tool.name)
    for (const tool of entry.message.toolsAdded ?? []) active.add(tool.name)
    const writable = accessAt.get(entry.id) === "write" ? [...active] : recorded?.writable

    recorded = {
      access: accessAt.get(entry.id) ?? "write",
      ...(writable ? { writable } : {}),
    }
  }

  return recorded
}
