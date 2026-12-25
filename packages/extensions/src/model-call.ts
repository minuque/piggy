import { readFileSync } from "node:fs"
import { join, resolve } from "node:path"
import {
  CONFIG_DIR_NAME,
  getAgentDir,
  type ExtensionContext,
} from "@earendil-works/pi-coding-agent"

const SETTINGS_FILE = "extension-settings.json"

type Model = NonNullable<ExtensionContext["model"]>
type ContentBlock = { type?: unknown; text?: unknown }

function readSection(file: string, extensionId: string): Record<string, unknown> {
  try {
    const raw: unknown = JSON.parse(readFileSync(file, "utf8"))

    if (!raw || typeof raw !== "object" || Array.isArray(raw)) return {}
    const entry = (raw as Record<string, unknown>)[extensionId]
    return entry && typeof entry === "object" && !Array.isArray(entry)
      ? (entry as Record<string, unknown>)
      : {}
  } catch {
    return {}
  }
}

export function readSettingsLayers(
  extensionId: string,
  cwd: string,
  agentDir = getAgentDir(),
): Record<string, unknown>[] {
  const files = [join(resolve(agentDir), SETTINGS_FILE)]

  if (cwd) files.push(join(resolve(cwd), CONFIG_DIR_NAME, SETTINGS_FILE))
  return files.map((file) => readSection(file, extensionId))
}

function parseModelSpec(spec: string): { provider: string; id: string } | undefined {
  const trimmed = spec.trim()

  if (!trimmed) return undefined
  const slash = trimmed.indexOf("/")

  if (slash <= 0 || slash === trimmed.length - 1) return undefined
  return { provider: trimmed.slice(0, slash), id: trimmed.slice(slash + 1) }
}

export function usableModel(
  ctx: ExtensionContext,
  provider: string | undefined,
  id: string | undefined,
): Model | undefined {
  if (!provider || !id) return undefined
  const found = ctx.modelRegistry.find(provider, id)
  return found && ctx.modelRegistry.hasConfiguredAuth(found) ? found : undefined
}

export function configuredModel(ctx: ExtensionContext, spec: string): Model | undefined {
  const parsed = parseModelSpec(spec)
  return usableModel(ctx, parsed?.provider, parsed?.id)
}

export function extractMessageText(content: unknown): string {
  if (typeof content === "string") return content.replace(/\s+/g, " ").trim()

  if (!Array.isArray(content)) return ""
  const parts: string[] = []

  for (const block of content as ContentBlock[]) {
    if (block && block.type === "text" && typeof block.text === "string") {
      parts.push(block.text)
    }
  }

  return parts.join(" ").replace(/\s+/g, " ").trim()
}
