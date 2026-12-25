import { readSettingsLayers } from "../model-call.ts"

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

export const DEFAULT_CONFIG: AutoRenameConfig = {
  timing: "after_first_turn",
  model: "",
  thinking: "low",
  language: "auto",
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

export function loadAutoRenameConfig(cwd: string, agentDir?: string): AutoRenameConfig {
  return readSettingsLayers(EXTENSION_ID, cwd, agentDir).reduce(applyOverrides, DEFAULT_CONFIG)
}
