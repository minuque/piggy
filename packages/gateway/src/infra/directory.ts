import { realpath } from "node:fs/promises"
import { isAbsolute, relative, resolve } from "node:path"
import { canonicalizeWorkspacePath } from "@piggy/protocol"

export interface DirectoryPort {
  validateDirectory(path: string): Promise<string>
}

export function canonicalizePath(path: string): string {
  return canonicalizeWorkspacePath(resolve(path), {
    caseInsensitive: process.platform === "win32",
  })
}

export function isPathWithin(root: string, path: string): boolean {
  const rest = relative(root, path)
  return rest === "" || (rest !== ".." && !/^\.\.[\\/]/.test(rest) && !isAbsolute(rest))
}

export const defaultDirectoryPort: DirectoryPort = {
  validateDirectory: async (path) => canonicalizePath(await realpath(path)),
}
