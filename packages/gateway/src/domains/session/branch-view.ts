import type { SessionEntry, SessionManager } from "@earendil-works/pi-coding-agent"

export class BranchView {
  private entries: SessionEntry[] = []

  constructor(private readonly manager: Pick<SessionManager, "getLeafId" | "getEntry">) {}

  read(): readonly SessionEntry[] {
    const { manager } = this
    const known = this.entries.at(-1)?.id
    const leaf = manager.getLeafId() ?? undefined

    if (leaf === known) return this.entries
    const added: SessionEntry[] = []

    for (
      let entry = leaf ? manager.getEntry(leaf) : undefined;
      entry;
      entry = entry.parentId ? manager.getEntry(entry.parentId) : undefined
    ) {
      if (entry.id === known) {
        for (let index = added.length - 1; index >= 0; index -= 1) this.entries.push(added[index]!)
        return this.entries
      }

      added.push(entry)
    }

    this.entries = added.reverse()
    return this.entries
  }
}
