import { readFileSync } from "node:fs"
import { join, resolve } from "node:path"
import { CONFIG_DIR_NAME, getAgentDir } from "@earendil-works/pi-coding-agent"

export type AutoRenameTiming = "after_first_turn" | "on_first_message"
export type AutoRenameLanguage = "auto" | "zh" | "en"
export type AutoRenameThinking = "off" | "minimal" | "low" | "medium" | "high" | "xhigh"

const THINKING_LEVELS: readonly AutoRenameThinking[] = [
  "off",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
]

export interface AutoRenameConfig {
  timing: AutoRenameTiming
  model: string
  thinking: AutoRenameThinking
  language: AutoRenameLanguage
}

export const EXTENSION_ID = "auto-rename"
const SETTINGS_FILE = "extension-settings.json"

export const DEFAULT_CONFIG: AutoRenameConfig = {
  timing: "after_first_turn",
  model: "",
  thinking: "low",
  language: "auto",
}

function readSection(file: string): Record<string, unknown> {
  try {
    const raw: unknown = JSON.parse(readFileSync(file, "utf8"))

    if (!raw || typeof raw !== "object" || Array.isArray(raw)) return {}
    const entry = (raw as Record<string, unknown>)[EXTENSION_ID]
    return entry && typeof entry === "object" && !Array.isArray(entry)
      ? (entry as Record<string, unknown>)
      : {}
  } catch {
    return {}
  }
}

function applyOverrides(base: AutoRenameConfig, raw: Record<string, unknown>): AutoRenameConfig {
  const next = { ...base }

  if (raw.timing === "after_first_turn" || raw.timing === "on_first_message") {
    next.timing = raw.timing
  }

  if (typeof raw.model === "string") {
    next.model = raw.model.trim()
  }

  if (THINKING_LEVELS.includes(raw.thinking as AutoRenameThinking)) {
    next.thinking = raw.thinking as AutoRenameThinking
  }

  if (raw.language === "auto" || raw.language === "zh" || raw.language === "en") {
    next.language = raw.language
  }

  return next
}

export function loadAutoRenameConfig(cwd: string, agentDir = getAgentDir()): AutoRenameConfig {
  const globalEntry = readSection(join(resolve(agentDir), SETTINGS_FILE))
  const projectEntry = cwd ? readSection(join(resolve(cwd), CONFIG_DIR_NAME, SETTINGS_FILE)) : {}
  return applyOverrides(applyOverrides(DEFAULT_CONFIG, globalEntry), projectEntry)
}

export function parseModelSpec(spec: string): { provider: string; id: string } | undefined {
  const trimmed = spec.trim()

  if (!trimmed) return undefined
  const slash = trimmed.indexOf("/")

  if (slash <= 0 || slash === trimmed.length - 1) return undefined
  return { provider: trimmed.slice(0, slash), id: trimmed.slice(slash + 1) }
}
