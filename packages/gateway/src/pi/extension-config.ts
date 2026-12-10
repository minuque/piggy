import { existsSync } from "node:fs"
import { mkdir, readFile, writeFile } from "node:fs/promises"
import { join, resolve } from "node:path"
import { CONFIG_DIR_NAME } from "@earendil-works/pi-coding-agent"
import type {
  AgentConfigScope,
  ExtensionSettingField,
  ExtensionSettingOption,
  ExtensionSettingType,
} from "@piggy/protocol"
import { writeJsonAtomic } from "../system/piggy-file.js"

const MANIFEST_FILE = "piggy.extension.json"
const SETTINGS_FILE = "extension-settings.json"
const SETTING_TYPES = new Set<ExtensionSettingType>([
  "boolean",
  "select",
  "string",
  "number",
  "model",
])
const NAME_PATTERN = /^[a-z0-9][a-z0-9-]{0,63}$/

type LocalizedText = string | { zh?: string; en?: string }

interface RawOption {
  value?: unknown
  label?: LocalizedText
}

interface RawField {
  key?: unknown
  type?: unknown
  title?: LocalizedText
  description?: LocalizedText
  default?: unknown
  options?: unknown
  placeholder?: LocalizedText
}

interface RawManifest {
  displayName?: LocalizedText
  description?: LocalizedText
  settings?: unknown
}

export interface ExtensionManifest {
  displayName?: string
  description?: string
  settings: ExtensionSettingField[]
}

export interface ExtensionConfigSnapshot {
  config: Record<string, unknown>
  inheritedConfig: Record<string, unknown>
  overridden: string[]
  configFile: string
}

function pickText(value: unknown, locale: string): string | undefined {
  if (typeof value === "string") return value.trim() || undefined

  if (!value || typeof value !== "object" || Array.isArray(value)) return undefined
  const record = value as Record<string, unknown>
  const primary = locale.startsWith("en") ? record.en : record.zh
  const fallback = locale.startsWith("en") ? record.zh : record.en

  if (typeof primary === "string" && primary.trim()) return primary.trim()

  if (typeof fallback === "string" && fallback.trim()) return fallback.trim()
  return undefined
}

function parseOptions(raw: unknown, locale: string): ExtensionSettingOption[] | undefined {
  if (!Array.isArray(raw)) return undefined
  const options: ExtensionSettingOption[] = []

  for (const item of raw) {
    if (!item || typeof item !== "object" || Array.isArray(item)) continue
    const opt = item as RawOption

    if (typeof opt.value !== "string") continue
    const label = pickText(opt.label, locale) ?? opt.value
    options.push({ value: opt.value, label })
  }

  return options.length > 0 ? options : undefined
}

function parseField(raw: unknown, locale: string): ExtensionSettingField | undefined {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return undefined
  const item = raw as RawField

  if (typeof item.key !== "string" || !item.key.trim()) return undefined

  if (typeof item.type !== "string" || !SETTING_TYPES.has(item.type as ExtensionSettingType))
    return undefined
  const type = item.type as ExtensionSettingType
  const title = pickText(item.title, locale) ?? item.key.trim()
  const description = pickText(item.description, locale)
  const placeholder = pickText(item.placeholder, locale)
  const options = type === "select" ? parseOptions(item.options, locale) : undefined

  if (type === "select" && !options) return undefined
  const def =
    typeof item.default === "boolean" ||
    typeof item.default === "string" ||
    (typeof item.default === "number" && Number.isFinite(item.default))
      ? item.default
      : undefined

  return {
    key: item.key.trim(),
    type,
    title,
    ...(description ? { description } : {}),
    ...(def !== undefined ? { default: def } : {}),
    ...(options ? { options } : {}),
    ...(placeholder ? { placeholder } : {}),
  }
}

export async function readExtensionManifest(
  root: string,
  locale: string,
): Promise<ExtensionManifest> {
  try {
    const raw = JSON.parse(await readFile(join(root, MANIFEST_FILE), "utf8")) as RawManifest

    if (!raw || typeof raw !== "object" || Array.isArray(raw)) return { settings: [] }
    const displayName = pickText(raw.displayName, locale)
    const description = pickText(raw.description, locale)
    const settings = Array.isArray(raw.settings)
      ? raw.settings
          .map((item) => parseField(item, locale))
          .filter((item): item is ExtensionSettingField => item !== undefined)
      : []

    return {
      ...(displayName ? { displayName } : {}),
      ...(description ? { description } : {}),
      settings,
    }
  } catch {
    return { settings: [] }
  }
}

export function extensionScopeDir(agentDir: string, scope: AgentConfigScope): string {
  return scope === "global"
    ? join(resolve(agentDir), "extensions")
    : join(resolve(scope), CONFIG_DIR_NAME, "extensions")
}

export function extensionSettingsFile(agentDir: string, scope: AgentConfigScope): string {
  return scope === "global"
    ? join(resolve(agentDir), SETTINGS_FILE)
    : join(resolve(scope), CONFIG_DIR_NAME, SETTINGS_FILE)
}

async function readSettingsMap(file: string): Promise<Record<string, Record<string, unknown>>> {
  try {
    const raw: unknown = JSON.parse(await readFile(file, "utf8"))

    if (!raw || typeof raw !== "object" || Array.isArray(raw)) return {}
    const out: Record<string, Record<string, unknown>> = {}

    for (const [k, v] of Object.entries(raw as Record<string, unknown>)) {
      if (v && typeof v === "object" && !Array.isArray(v)) {
        out[k] = { ...(v as Record<string, unknown>) }
      }
    }

    return out
  } catch {
    return {}
  }
}

function defaultsOf(fields: readonly ExtensionSettingField[]): Record<string, unknown> {
  const out: Record<string, unknown> = {}

  for (const field of fields) {
    if (field.default !== undefined) out[field.key] = field.default
    else if (field.type === "boolean") out[field.key] = false
    else if (field.type === "number") out[field.key] = 0
    else out[field.key] = ""
  }

  return out
}

function coerceValue(field: ExtensionSettingField, value: unknown): unknown {
  if (value === null) return null

  switch (field.type) {
    case "boolean":
      return typeof value === "boolean" ? value : undefined
    case "number":
      return typeof value === "number" && Number.isFinite(value) ? value : undefined
    case "select":
      return typeof value === "string" && field.options?.some((opt) => opt.value === value)
        ? value
        : undefined
    case "string":
    case "model":
      return typeof value === "string" ? value : undefined
  }
}

export async function readExtensionConfig(
  agentDir: string,
  scope: AgentConfigScope,
  extensionName: string,
  fields: readonly ExtensionSettingField[],
): Promise<ExtensionConfigSnapshot> {
  const defaults = defaultsOf(fields)
  const globalFile = extensionSettingsFile(agentDir, "global")
  const globalEntry = (await readSettingsMap(globalFile))[extensionName] ?? {}

  if (scope === "global") {
    const config: Record<string, unknown> = { ...defaults }
    const overridden: string[] = []

    for (const field of fields) {
      if (Object.hasOwn(globalEntry, field.key)) {
        const coerced = coerceValue(field, globalEntry[field.key])

        if (coerced !== undefined && coerced !== null) {
          config[field.key] = coerced

          if (coerced !== defaults[field.key]) overridden.push(field.key)
        }
      }
    }

    return { config, inheritedConfig: defaults, overridden, configFile: globalFile }
  }

  const inheritedConfig: Record<string, unknown> = { ...defaults }

  for (const field of fields) {
    if (Object.hasOwn(globalEntry, field.key)) {
      const coerced = coerceValue(field, globalEntry[field.key])

      if (coerced !== undefined && coerced !== null) inheritedConfig[field.key] = coerced
    }
  }

  const projectFile = extensionSettingsFile(agentDir, scope)
  const projectEntry = (await readSettingsMap(projectFile))[extensionName] ?? {}
  const config: Record<string, unknown> = { ...inheritedConfig }
  const overridden: string[] = []

  for (const field of fields) {
    if (Object.hasOwn(projectEntry, field.key)) {
      const coerced = coerceValue(field, projectEntry[field.key])

      if (coerced !== undefined && coerced !== null) {
        config[field.key] = coerced
        overridden.push(field.key)
      }
    }
  }

  return { config, inheritedConfig, overridden, configFile: projectFile }
}

export async function patchExtensionConfig(
  agentDir: string,
  scope: AgentConfigScope,
  extensionName: string,
  patch: Record<string, unknown>,
  fields: readonly ExtensionSettingField[],
): Promise<ExtensionConfigSnapshot> {
  const fieldMap = new Map(fields.map((field) => [field.key, field]))
  const file = extensionSettingsFile(agentDir, scope)
  const all = await readSettingsMap(file)
  const current = { ...(all[extensionName] ?? {}) }

  for (const [key, rawValue] of Object.entries(patch)) {
    const field = fieldMap.get(key)

    if (!field) continue
    const coerced = coerceValue(field, rawValue)

    if (coerced === undefined) continue

    if (coerced === null) {
      delete current[key]
    } else {
      current[key] = coerced
    }
  }

  if (Object.keys(current).length === 0) {
    delete all[extensionName]
  } else {
    all[extensionName] = current
  }

  await writeJsonAtomic(file, all)
  return readExtensionConfig(agentDir, scope, extensionName, fields)
}

export async function createLocalExtension(
  agentDir: string,
  scope: AgentConfigScope,
  rawName: string,
): Promise<{ path: string; dir: string; name: string }> {
  const name = rawName.trim().toLowerCase()

  if (!NAME_PATTERN.test(name)) {
    throw new Error("扩展名称仅支持小写字母、数字和连字符，且须以字母或数字开头")
  }

  const baseDir = extensionScopeDir(agentDir, scope)
  const dir = join(baseDir, name)
  const entry = join(dir, "index.ts")

  if (existsSync(dir)) {
    throw new Error(`扩展 "${name}" 已存在`)
  }

  await mkdir(dir, { recursive: true })
  await writeFile(
    entry,
    `import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"\n\nexport default function (pi: ExtensionAPI) {\n  pi.registerCommand("${name}", {\n    description: "Run ${name}",\n    handler: async (_args, ctx) => {\n      ctx.ui.notify("${name} ready", "info")\n    },\n  })\n}\n`,
    "utf8",
  )
  await writeFile(
    join(dir, MANIFEST_FILE),
    `${JSON.stringify(
      {
        displayName: name,
        description: {
          zh: "自定义扩展",
          en: "Custom extension",
        },
        settings: [],
      },
      null,
      2,
    )}\n`,
    "utf8",
  )
  await writeFile(join(dir, "README.md"), `# ${name}\n\n自定义 Pi 扩展。\n`, "utf8")

  return { path: entry, dir, name }
}
