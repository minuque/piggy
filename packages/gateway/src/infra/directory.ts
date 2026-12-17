import { realpath } from "node:fs/promises"
import { resolve } from "node:path"
import { canonicalizeWorkspacePath } from "@piggy/protocol"

export interface DirectoryPort {
  validateDirectory(path: string): Promise<string>
}

export function canonicalizePath(path: string): string {
  return canonicalizeWorkspacePath(resolve(path), {
    caseInsensitive: process.platform === "win32",
  })
}

export const defaultDirectoryPort: DirectoryPort = {
  validateDirectory: async (path) => canonicalizePath(await realpath(path)),
}
