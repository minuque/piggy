import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import type { ModelRef } from "@piggy/protocol"

export function modelFromBranch(entries: readonly SessionEntry[]): ModelRef | undefined {
  for (let index = entries.length - 1; index >= 0; index -= 1) {
    const entry = entries[index]!

    if (entry.type === "model_change") return { provider: entry.provider, id: entry.modelId }
  }

  return undefined
}
