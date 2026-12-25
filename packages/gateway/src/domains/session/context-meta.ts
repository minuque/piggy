import { createRequire } from "node:module"
import { basename, dirname, extname, isAbsolute, relative, resolve } from "node:path"
import type {
  ContextBucket,
  ContextCompactionView,
  ContextItemSourceKind,
  ContextResponseView,
  ContextSessionStats,
  ContextUsageEstimate,
} from "@piggy/protocol"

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
  "command",
  "cmd",
  "pattern",
  "query",
  "url",
  "urls",
  "path",
  "filePath",
  "file",
  "paths",
  "files",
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

const textWeights = new WeakMap<object, { source: unknown; weight: number }>()

function weigh(text: string): number {
  const wide = text.match(WIDE_CHARS)?.length ?? 0
  return Math.ceil((text.length - wide) / 4 + wide * WIDE_CHAR_TOKENS)
}

export function estimateText(value: unknown): number {
  if (!value) return 0
  return weigh(typeof value === "string" ? value : JSON.stringify(value))
}

export function estimateField(owner: object, source: unknown): number {
  const known = textWeights.get(owner)

  if (known && known.source === source) return known.weight
  const weight = estimateText(source)

  textWeights.set(owner, { source, weight })
  return weight
}

function contentBlocks(content: unknown): Block[] {
  if (Array.isArray(content)) return content as Block[]
  return typeof content === "string" && content ? [{ type: "text", text: content }] : []
}

export function estimateContent(content: unknown, images: boolean): number {
  let tokens = 0

  for (const block of contentBlocks(content)) {
    if (block.type !== "image") tokens += estimateField(block, block.text)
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

function firstStringValue(val: unknown): string | undefined {
  if (typeof val === "string") {
    const trimmed = val.trim()
    return trimmed ? compactText(trimmed, 72) : undefined
  }
  if (Array.isArray(val)) {
    const strings = val
      .filter((item): item is string => typeof item === "string" && item.trim().length > 0)
      .map((item) => item.trim())
    if (strings.length === 0) return undefined
    const head = compactText(strings[0]!, strings.length > 1 ? 64 : 72)
    return strings.length > 1 ? `${head} (+${strings.length - 1})` : head
  }
  return undefined
}

export function summarizeToolArgs(args: unknown): string | undefined {
  if (!args || typeof args !== "object" || Array.isArray(args)) {
    return firstStringValue(args)
  }
  const record = args as Record<string, unknown>
  for (const key of ARG_SUMMARY_KEYS) {
    const found = firstStringValue(record[key])
    if (found) return found
  }
  if (Array.isArray(record.questions)) {
    for (const entry of record.questions) {
      if (entry && typeof entry === "object" && !Array.isArray(entry)) {
        const q = firstStringValue((entry as Record<string, unknown>).question)
        if (q) return q
      }
    }
  }
  for (const val of Object.values(record)) {
    const found = firstStringValue(val)
    if (found) return found
  }
  return undefined
}

export function mcpServerFromToolName(name: string): string | undefined {
  if (!name.startsWith("mcp__")) return undefined
  const rest = name.slice("mcp__".length)
  const sep = rest.indexOf("__")
  const server = (sep > 0 ? rest.slice(0, sep) : rest).trim()
  return server || undefined
}

export type ContextSegments = Omit<ContextUsageEstimate["segments"], "idle">

export function calibrateSegments(raw: ContextSegments, used: number): ContextSegments {
  const keys = Object.keys(raw) as Array<keyof ContextSegments>
  const known = keys.reduce((sum, key) => sum + raw[key], 0)

  if (known === 0) return { ...raw, conversation: used }
  const scaled = keys.map((key) => ({ key, exact: (raw[key] / known) * used }))
  const out = Object.fromEntries(
    scaled.map(({ key, exact }) => [key, Math.floor(exact)]),
  ) as ContextSegments
  let rest = used - keys.reduce((sum, key) => sum + out[key], 0)

  for (const { key } of [...scaled].sort(
    (a, b) => b.exact - Math.floor(b.exact) - (a.exact - Math.floor(a.exact)),
  )) {
    if (rest <= 0) break
    out[key] += 1
    rest -= 1
  }

  return out
}

export function distributeBucketTokens<T extends { bucket: ContextBucket; tokens: number }>(
  items: T[],
  totals: ContextSegments,
): Map<T, number> {
  const result = new Map<T, number>()
  const byBucket = new Map<ContextBucket, T[]>()
  for (const item of items) {
    const group = byBucket.get(item.bucket) ?? []
    group.push(item)
    byBucket.set(item.bucket, group)
  }
  for (const [bucket, group] of byBucket) {
    const target = totals[bucket]
    const sum = group.reduce((acc, item) => acc + item.tokens, 0)
    if (sum <= 0 || target <= 0) {
      for (const item of group) result.set(item, 0)
      continue
    }
    const scaled = group.map((item) => ({ item, exact: (item.tokens / sum) * target }))
    let rest = target
    for (const entry of scaled) {
      const floor = Math.floor(entry.exact)
      result.set(entry.item, floor)
      rest -= floor
    }
    if (rest > 0) {
      const ordered = [...scaled].sort(
        (a, b) => b.exact - Math.floor(b.exact) - (a.exact - Math.floor(a.exact)),
      )
      for (const { item } of ordered) {
        if (rest <= 0) break
        result.set(item, (result.get(item) ?? 0) + 1)
        rest -= 1
      }
    }
  }
  return result
}

export function lastCompactionOf(entries: unknown[]): ContextCompactionView | undefined {
  for (let i = entries.length - 1; i >= 0; i--) {
    const entry = entries[i] as { type?: string; tokensBefore?: number }

    if (entry.type === "message" || entry.type === "custom_message") return undefined
    if (entry.type !== "compaction") continue
    return { tokensBefore: Math.max(0, Math.round(entry.tokensBefore ?? 0)) }
  }

  return undefined
}

type ResponseEntry = {
  type?: string
  message?: {
    role?: string
    stopReason?: string
    timestamp?: number
    durationMs?: number
    usage?: { input?: number; output?: number; cacheRead?: number; cacheWrite?: number }
  }
}

export function sessionStatsOf(
  entries: unknown[],
  firstTokenMs?: (timestamp: number) => number | undefined,
): ContextSessionStats | undefined {
  let turns = 0
  let steps = 0
  let totalOutput = 0
  let totalDecodeMs = 0

  for (const raw of entries) {
    const { type, message } = raw as ResponseEntry
    if (type !== "message" || !message) continue
    if (message.role === "user") {
      turns += 1
      continue
    }
    if (
      message.role !== "assistant" ||
      !message.usage ||
      message.stopReason === "aborted" ||
      message.stopReason === "error"
    ) {
      continue
    }
    const input = Number.isFinite(message.usage.input) ? Math.max(0, message.usage.input ?? 0) : 0
    const output = Number.isFinite(message.usage.output)
      ? Math.max(0, message.usage.output ?? 0)
      : 0
    const cacheRead = Number.isFinite(message.usage.cacheRead)
      ? Math.max(0, message.usage.cacheRead ?? 0)
      : 0
    const cacheWrite = Number.isFinite(message.usage.cacheWrite)
      ? Math.max(0, message.usage.cacheWrite ?? 0)
      : 0
    if (input + output + cacheRead + cacheWrite === 0) continue
    steps += 1
    if (output > 0 && Number.isFinite(message.durationMs) && (message.durationMs as number) > 0) {
      const durationMs = message.durationMs as number
      const ttft =
        typeof message.timestamp === "number" ? firstTokenMs?.(message.timestamp) : undefined
      const decodeMs = ttft !== undefined && durationMs > ttft ? durationMs - ttft : durationMs
      totalOutput += output
      totalDecodeMs += decodeMs
    }
  }

  if (turns === 0 && steps === 0) return undefined
  const tps =
    totalOutput > 0 && totalDecodeMs > 0
      ? Math.round(totalOutput / (totalDecodeMs / 1000))
      : undefined
  return { turns, steps, ...(tps !== undefined && tps > 0 ? { tps } : {}) }
}

export function lastResponseOf(
  entries: unknown[],
  firstTokenMs?: (timestamp: number) => number | undefined,
): ContextResponseView | undefined {
  const count = (value: number | undefined) =>
    Number.isFinite(value) ? Math.max(0, Math.round(value as number)) : 0

  for (let i = entries.length - 1; i >= 0; i--) {
    const { type, message } = entries[i] as ResponseEntry

    if (
      type !== "message" ||
      message?.role !== "assistant" ||
      !message.usage ||
      message.stopReason === "aborted" ||
      message.stopReason === "error"
    ) {
      continue
    }
    const { usage, timestamp, durationMs } = message
    const view: ContextResponseView = {
      input: count(usage.input),
      output: count(usage.output),
      cacheRead: count(usage.cacheRead),
      cacheWrite: count(usage.cacheWrite),
    }

    if (view.input + view.output + view.cacheRead + view.cacheWrite === 0) continue
    const ttft = typeof timestamp === "number" ? firstTokenMs?.(timestamp) : undefined

    if (Number.isFinite(durationMs)) view.durationMs = count(durationMs)

    if (ttft !== undefined) view.ttftMs = count(ttft)
    return view
  }

  return undefined
}
