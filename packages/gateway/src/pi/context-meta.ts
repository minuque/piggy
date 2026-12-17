import { createRequire } from "node:module"
import { basename, dirname, extname, isAbsolute, relative, resolve } from "node:path"
import type { ContextItemSourceKind } from "@piggy/protocol"

const PIGGY_EXTENSIONS_ROOT = normalizePath(
  dirname(createRequire(import.meta.url).resolve("@piggy/extensions/package.json")),
)

const BUILTIN_SECTIONS = new Set([
  "prompt",
  "preamble",
  "tools",
  "rules",
  "docs",
  "addendum",
  "project_context",
  "skills",
  "model",
  "cwd",
  "codemode",
])

export type SourceMeta = {
  path?: string
  source?: string
  scope?: string
  origin?: string
}

export type ResolvedSource = {
  source?: ContextItemSourceKind | undefined
  sourceDetail?: string | undefined
}

function normalizePath(value: string): string {
  const cleaned = resolve(value).replaceAll("\\", "/")
  return process.platform === "win32" ? cleaned.toLowerCase() : cleaned
}

function isWithin(target: string, root: string): boolean {
  const a = normalizePath(target)
  const b = normalizePath(root)
  return a === b || a.startsWith(`${b}/`)
}

function extensionLabel(filePath: string): string {
  const file = basename(filePath)
  const stem = file.slice(0, file.length - extname(file).length)
  return stem === "index" ? basename(dirname(filePath)) : stem
}

export function compactText(value: string, maxLen = 88): string {
  const clean = value.replace(/\s+/g, " ").trim()
  if (clean.length <= maxLen) return clean
  return `${clean.slice(0, maxLen - 1).trimEnd()}…`
}

export function firstLineSummary(value: string | undefined, maxLen = 88): string | undefined {
  if (!value) return undefined
  for (const raw of value.split(/\r?\n/)) {
    const line = raw.replace(/^#+\s*/, "").trim()
    if (line) return compactText(line, maxLen)
  }
  return undefined
}

export function classifySourceInfo(info: SourceMeta | undefined, cwd?: string): ResolvedSource {
  if (!info) return {}
  const rawPath = info.path?.trim() ?? ""
  if (
    rawPath.startsWith("builtin:") ||
    rawPath.startsWith("<inline:") ||
    info.source === "builtin" ||
    info.source === "inline"
  ) {
    return { source: "builtin", sourceDetail: rawPath || "builtin" }
  }
  if (rawPath && isAbsolute(rawPath) && isWithin(rawPath, PIGGY_EXTENSIONS_ROOT)) {
    return { source: "piggy", sourceDetail: `@piggy/extensions/${extensionLabel(rawPath)}` }
  }
  if (info.origin === "package") {
    return { source: "package", sourceDetail: info.source || rawPath || undefined }
  }
  if (
    info.scope === "project" ||
    (cwd && rawPath && isAbsolute(rawPath) && isWithin(rawPath, cwd))
  ) {
    return { source: "project", sourceDetail: rawPath || info.source || undefined }
  }
  if (info.scope === "user") {
    return { source: "user", sourceDetail: rawPath || info.source || undefined }
  }
  if (rawPath || info.source) {
    return { source: "extension", sourceDetail: rawPath || info.source }
  }
  return {}
}

export function classifySectionSource(
  name: string,
  extensions: Array<{ path?: string; resolvedPath?: string; sourceInfo?: SourceMeta }>,
  cwd?: string,
): ResolvedSource {
  if (BUILTIN_SECTIONS.has(name)) return { source: "builtin" }
  const lower = name.toLowerCase()
  for (const ext of extensions) {
    const target = ext.resolvedPath || ext.path || ""
    if (!target) continue
    const label = extensionLabel(target).toLowerCase()
    if (lower === label || lower.includes(label)) {
      const resolved = classifySourceInfo(ext.sourceInfo ?? { path: target }, cwd)
      return resolved.source ? resolved : { source: "extension", sourceDetail: target }
    }
  }
  return { source: "extension" }
}

export function classifyMemoryMeta(
  filePath: string | undefined,
  cwd?: string,
): ResolvedSource & { subtitle?: string } {
  if (!filePath) return {}
  if (cwd && isAbsolute(filePath) && isWithin(filePath, cwd)) {
    const rel = relative(cwd, filePath).replaceAll("\\", "/")
    return {
      source: "project",
      sourceDetail: filePath,
      ...(rel && rel !== basename(filePath) ? { subtitle: rel } : {}),
    }
  }
  if (!isAbsolute(filePath)) {
    const norm = filePath.replaceAll("\\", "/")
    return {
      source: "project",
      sourceDetail: filePath,
      ...(norm !== basename(norm) ? { subtitle: norm } : {}),
    }
  }
  return { source: "user", sourceDetail: filePath }
}

export function classifySkillMeta(
  skillName: string | undefined,
  block: string,
  loadedSkills: Array<{
    name: string
    description?: string
    filePath?: string
    sourceInfo?: SourceMeta
  }>,
  cwd?: string,
): ResolvedSource & { subtitle?: string } {
  const matched = skillName ? loadedSkills.find((s) => s.name === skillName) : undefined
  const desc = matched?.description ?? /<description>([\s\S]*?)<\/description>/.exec(block)?.[1]
  const location = matched?.filePath ?? /<location>([^<]*)<\/location>/.exec(block)?.[1]?.trim()
  const subtitle = firstLineSummary(desc, 72)

  if (matched?.sourceInfo) {
    const resolved = classifySourceInfo(matched.sourceInfo, cwd)
    return { ...resolved, ...(subtitle ? { subtitle } : {}) }
  }
  if (location) {
    const resolved = classifySourceInfo({ path: location }, cwd)
    return {
      source: resolved.source ?? "user",
      sourceDetail: location,
      ...(subtitle ? { subtitle } : {}),
    }
  }
  return subtitle ? { subtitle } : {}
}

const ARG_SUMMARY_KEYS = [
  "path",
  "filePath",
  "file",
  "command",
  "cmd",
  "pattern",
  "query",
  "url",
  "target",
  "name",
  "prompt",
  "task",
  "description",
]

const WIDE_CHARS = /[\u1100-\u11ff\u2e80-\u9fff\uac00-\ud7af\uf900-\ufaff\uff00-\uffef]/g
const WIDE_CHAR_TOKENS = 0.6
const IMAGE_TOKENS = 1200
const IMAGE_PLACEHOLDER = "(image omitted: model does not support images)"

type Block = { type?: string; text?: string; mimeType?: string }

export function estimateText(value: unknown): number {
  if (!value) return 0
  const text = typeof value === "string" ? value : JSON.stringify(value)
  const wide = text.match(WIDE_CHARS)?.length ?? 0
  return Math.ceil((text.length - wide) / 4 + wide * WIDE_CHAR_TOKENS)
}

function contentBlocks(content: unknown): Block[] {
  if (Array.isArray(content)) return content as Block[]
  return typeof content === "string" && content ? [{ type: "text", text: content }] : []
}

export function estimateContent(content: unknown, images: boolean): number {
  let tokens = 0

  for (const block of contentBlocks(content)) {
    if (block.type !== "image") tokens += estimateText(block.text)
    else tokens += images ? IMAGE_TOKENS : estimateText(IMAGE_PLACEHOLDER)
  }

  return tokens
}

export function contentText(content: unknown, images: boolean): string {
  return contentBlocks(content)
    .map((block) =>
      block.type !== "image"
        ? (block.text ?? "")
        : images
          ? `[image ${block.mimeType ?? ""}]`.replace(" ]", "]")
          : IMAGE_PLACEHOLDER,
    )
    .join("\n")
}

export function summarizeToolArgs(args: unknown): string | undefined {
  if (!args || typeof args !== "object" || Array.isArray(args)) {
    return typeof args === "string" && args.trim() ? compactText(args, 72) : undefined
  }
  const record = args as Record<string, unknown>
  for (const key of ARG_SUMMARY_KEYS) {
    const val = record[key]
    if (typeof val === "string" && val.trim()) {
      return compactText(val, 72)
    }
  }
  for (const val of Object.values(record)) {
    if (typeof val === "string" && val.trim()) {
      return compactText(val, 72)
    }
  }
  return undefined
}
