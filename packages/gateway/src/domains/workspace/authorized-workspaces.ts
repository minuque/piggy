import { mkdir, readFile, writeFile } from "node:fs/promises"
import { dirname } from "node:path"
import { piggyHomeFile } from "../../infra/piggy-file.js"

function authorizedWorkspacesFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("authorized-workspaces.json", sessionDir, piggyHome)
}

export async function loadAuthorizedWorkspaces(
  sessionDir?: string,
  piggyHome?: string,
): Promise<string[]> {
  try {
    const parsed: unknown = JSON.parse(
      await readFile(authorizedWorkspacesFile(sessionDir, piggyHome), "utf-8"),
    )

    if (!Array.isArray(parsed)) return []
    return parsed.filter((item): item is string => typeof item === "string" && item.length > 0)
  } catch {
    return []
  }
}

export async function saveAuthorizedWorkspaces(
  sessionDir: string | undefined,
  paths: Set<string>,
  piggyHome?: string,
) {
  const file = authorizedWorkspacesFile(sessionDir, piggyHome)

  await mkdir(dirname(file), { recursive: true })
  await writeFile(file, JSON.stringify([...paths]), "utf-8")
}
