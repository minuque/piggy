import type { WorkspaceAccess, WorkspaceOccupant } from "@piggy/protocol"
import { canonicalizePath, isPathWithin } from "../../infra/directory.js"

export class WorkspaceOccupancy {
  private readonly sessions = new Map<string, { cwd: string; mode: WorkspaceAccess }>()

  enter(sessionId: string, cwd: string, mode: WorkspaceAccess): void {
    this.sessions.set(sessionId, { cwd: canonicalizePath(cwd), mode })
  }

  leave(sessionId: string): void {
    this.sessions.delete(sessionId)
  }

  at(cwd: string): WorkspaceOccupant[] {
    const key = canonicalizePath(cwd)
    return this.select((item) => item === key)
  }

  hasWriter(cwd: string): boolean {
    return this.at(cwd).some((item) => item.mode === "write")
  }

  readerCount(cwd: string): number {
    return this.at(cwd).filter((item) => item.mode === "readonly").length
  }

  overlapping(cwd: string, exceptSessionId?: string): WorkspaceOccupant[] {
    const key = canonicalizePath(cwd)
    return this.select((item) => isPathWithin(key, item) || isPathWithin(item, key)).filter(
      (item) => item.sessionId !== exceptSessionId,
    )
  }

  private select(matches: (cwd: string) => boolean): WorkspaceOccupant[] {
    return [...this.sessions].flatMap(([sessionId, { cwd, mode }]) =>
      matches(cwd) ? [{ sessionId, mode }] : [],
    )
  }
}
