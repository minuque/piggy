import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import { SIDECHAT_ENTRY, type SideChatSpec } from "@piggy/protocol"

export function parseSidechatEntry(data: unknown, sessionId: string): SideChatSpec | undefined {
  if (typeof data !== "object" || data === null) return undefined
  const spec = data as Partial<Record<keyof SideChatSpec, unknown>>

  if (spec.sessionId !== sessionId || typeof spec.parentSessionId !== "string") return undefined
  return {
    sessionId,
    parentSessionId: spec.parentSessionId,
    ...(typeof spec.forkedFromEntryId === "string"
      ? { forkedFromEntryId: spec.forkedFromEntryId }
      : {}),
  }
}

export function readSidechatSpec(
  entries: readonly SessionEntry[],
  sessionId: string,
): SideChatSpec | undefined {
  for (const entry of entries) {
    if (entry.type !== "custom" || entry.customType !== SIDECHAT_ENTRY) continue
    const spec = parseSidechatEntry(entry.data, sessionId)

    if (spec) return spec
  }

  return undefined
}
