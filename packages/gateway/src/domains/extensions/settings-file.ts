import { existsSync } from "node:fs"
import { readFile } from "node:fs/promises"
import { join } from "node:path"
import type { AgentConfigScope } from "@piggy/protocol"

import { writeTextAtomic } from "../../infra/piggy-file.js"
import { isRecord, PiSettingsError } from "./pi-settings-patch.js"

type Settings = Record<string, unknown>

const writeQueues = new Map<string, Promise<void>>()

export function piSettingsFile(agentDir: string, scope: AgentConfigScope = "global"): string {
  return scope === "global" ? join(agentDir, "settings.json") : join(scope, ".pi", "settings.json")
}

async function load(file: string): Promise<{ settings: Settings; indent: string }> {
  if (!existsSync(file)) return { settings: {}, indent: "  " }
  const text = (await readFile(file, "utf8")).replace(/^\uFEFF/, "")
  let settings: unknown

  try {
    settings = text.trim() ? JSON.parse(text) : {}
  } catch {
    throw new PiSettingsError(409, "INVALID_SETTINGS_JSON")
  }

  if (!isRecord(settings)) throw new PiSettingsError(409, "INVALID_SETTINGS_JSON")
  return { settings, indent: /^([ \t]+)\S/m.exec(text)?.[1] ?? "  " }
}

export async function readSettingsFile(file: string): Promise<Settings> {
  return (await load(file)).settings
}

export function updateSettingsFile(
  file: string,
  change: (settings: Settings) => Settings,
): Promise<Settings> {
  const previous = writeQueues.get(file) ?? Promise.resolve()
  const result = previous.then(async () => {
    const { settings, indent } = await load(file)
    const next = change(settings)

    if (existsSync(file) || Object.keys(next).length > 0)
      await writeTextAtomic(file, `${JSON.stringify(next, null, indent)}\n`)
    return next
  })
  const settled = result.then(
    () => undefined,
    () => undefined,
  )

  writeQueues.set(file, settled)
  void settled.then(() => {
    if (writeQueues.get(file) === settled) writeQueues.delete(file)
  })
  return result
}
