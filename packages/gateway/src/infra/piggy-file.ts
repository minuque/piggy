import { randomUUID } from "node:crypto"
import { mkdir, rename, rm, writeFile } from "node:fs/promises"
import { dirname, join } from "node:path"
import { defaultPiggyHome } from "@piggy/environment"
import { canonicalizePath } from "./directory.js"

const RENAME_ATTEMPTS = 4

export function piggyHomeFile(filename: string, sessionDir?: string, piggyHome?: string): string {
  if (piggyHome) return join(piggyHome, filename)

  if (sessionDir) return join(sessionDir, filename)
  return join(defaultPiggyHome(), filename)
}

export function scratchDir(sessionDir?: string, piggyHome?: string): string {
  return canonicalizePath(piggyHomeFile("scratch", sessionDir, piggyHome))
}

export async function renameWhenFree(from: string, to: string): Promise<void> {
  for (let attempt = 0; ; attempt += 1) {
    try {
      await rename(from, to)
      return
    } catch (error) {
      const code = (error as NodeJS.ErrnoException).code

      if ((code !== "EPERM" && code !== "EBUSY") || attempt >= RENAME_ATTEMPTS) throw error
      await new Promise((resolve) => setTimeout(resolve, 15 * (attempt + 1)))
    }
  }
}

export async function writeTextAtomic(
  path: string,
  content: string,
  options: { mode?: number } = {},
): Promise<void> {
  const temp = `${path}.${randomUUID()}.tmp`

  await mkdir(dirname(path), { recursive: true })

  try {
    await writeFile(temp, content, options.mode === undefined ? undefined : { mode: options.mode })
    await renameWhenFree(temp, path)
  } catch (error) {
    await rm(temp, { force: true })
    throw error
  }
}

export async function writeJsonAtomic(path: string, data: unknown): Promise<void> {
  await writeTextAtomic(path, `${JSON.stringify(data, null, 2)}\n`, { mode: 0o600 })
}
