import { readFile } from "node:fs/promises"
import { join } from "node:path"
import type {
  ExtensionOverview,
  ExtensionOverviewArchitecture,
  ExtensionOverviewEdge,
  ExtensionOverviewHighlight,
  ExtensionOverviewInteractive,
  ExtensionOverviewNode,
  ExtensionOverviewPreview,
  ExtensionOverviewPreviewLine,
  ExtensionOverviewSandbox,
  ExtensionOverviewSandboxOption,
  ExtensionOverviewStep,
  ExtensionOverviewTone,
} from "@piggy/protocol"

const OVERVIEW_FILE = "overview.json"
const OVERVIEW_TONES = new Set<ExtensionOverviewTone>([
  "neutral",
  "accent",
  "cyan",
  "success",
  "warning",
  "danger",
])
const INTERACTIVE_KINDS = new Set<ExtensionOverviewInteractive["kind"]>(["flow", "walkthrough"])
const PREVIEW_KINDS = new Set<ExtensionOverviewPreview["kind"]>([
  "chat",
  "board",
  "doc",
  "terminal",
])
const SANDBOX_KINDS = new Set<ExtensionOverviewSandbox["kind"]>(["choice", "actions"])

function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value)
}

function pickId(value: unknown): string | undefined {
  return typeof value === "string" && value.trim() ? value.trim() : undefined
}

function pickText(value: unknown, locale: string): string | undefined {
  if (typeof value === "string") return value.trim() || undefined

  if (!isRecord(value)) return undefined
  const primary = locale.startsWith("en") ? value.en : value.zh
  const fallback = locale.startsWith("en") ? value.zh : value.en

  if (typeof primary === "string" && primary.trim()) return primary.trim()

  if (typeof fallback === "string" && fallback.trim()) return fallback.trim()
  return undefined
}

function pickTone(value: unknown): ExtensionOverviewTone | undefined {
  return typeof value === "string" && OVERVIEW_TONES.has(value as ExtensionOverviewTone)
    ? (value as ExtensionOverviewTone)
    : undefined
}

function pickFiniteNumber(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value) ? value : undefined
}

function pickStringList(value: unknown): string[] | undefined {
  if (!Array.isArray(value)) return undefined
  const list = value.map(pickId).filter((item): item is string => item !== undefined)
  return list.length > 0 ? list : undefined
}

function pickIndexList(value: unknown): number[] | undefined {
  if (!Array.isArray(value)) return undefined
  const list = value.filter(
    (item): item is number => typeof item === "number" && Number.isInteger(item) && item >= 0,
  )
  return list.length > 0 ? list : undefined
}

function parseList<T>(
  raw: unknown,
  parseItem: (item: unknown, locale: string) => T | undefined,
  locale: string,
): T[] {
  if (!Array.isArray(raw)) return []
  return raw.map((item) => parseItem(item, locale)).filter((item): item is T => item !== undefined)
}

function parseHighlight(raw: unknown, locale: string): ExtensionOverviewHighlight | undefined {
  if (!isRecord(raw)) return undefined
  const kicker = pickText(raw.kicker, locale)
  const title = pickText(raw.title, locale)
  const description = pickText(raw.description, locale)

  if (!kicker || !title || !description) return undefined
  return { kicker, title, description }
}

function parseNode(raw: unknown, locale: string): ExtensionOverviewNode | undefined {
  if (!isRecord(raw)) return undefined
  const id = pickId(raw.id)
  const col = pickFiniteNumber(raw.col)
  const row = pickFiniteNumber(raw.row)
  const title = pickText(raw.title, locale)
  const detail = pickText(raw.detail, locale)

  if (!id || col === undefined || row === undefined || !title || !detail) return undefined
  const subtitle = pickText(raw.subtitle, locale)
  const badge = pickText(raw.badge, locale)
  const tone = pickTone(raw.tone)

  return {
    id,
    col,
    row,
    title,
    ...(subtitle ? { subtitle } : {}),
    ...(badge ? { badge } : {}),
    ...(tone ? { tone } : {}),
    detail,
  }
}

function parseEdge(raw: unknown, locale: string): ExtensionOverviewEdge | undefined {
  if (!isRecord(raw)) return undefined
  const from = pickId(raw.from)
  const to = pickId(raw.to)

  if (!from || !to) return undefined
  const label = pickText(raw.label, locale)
  const tone = pickTone(raw.tone)
  const dashed = typeof raw.dashed === "boolean" ? raw.dashed : undefined

  return {
    from,
    to,
    ...(label ? { label } : {}),
    ...(tone ? { tone } : {}),
    ...(dashed !== undefined ? { dashed } : {}),
  }
}

function parsePreviewLine(raw: unknown, locale: string): ExtensionOverviewPreviewLine | undefined {
  if (!isRecord(raw)) return undefined
  const text = pickText(raw.text, locale)

  if (!text) return undefined
  const meta = pickText(raw.meta, locale)
  const tone = pickTone(raw.tone)
  const selected = typeof raw.selected === "boolean" ? raw.selected : undefined

  return {
    text,
    ...(meta ? { meta } : {}),
    ...(tone ? { tone } : {}),
    ...(selected !== undefined ? { selected } : {}),
  }
}

function parsePreview(raw: unknown, locale: string): ExtensionOverviewPreview | undefined {
  if (!isRecord(raw)) return undefined

  if (
    typeof raw.kind !== "string" ||
    !PREVIEW_KINDS.has(raw.kind as ExtensionOverviewPreview["kind"])
  )
    return undefined
  const header = pickText(raw.header, locale)

  if (!header) return undefined
  const badge = pickText(raw.badge, locale)
  const badgeTone = pickTone(raw.badgeTone)
  const lines = parseList(raw.lines, parsePreviewLine, locale)
  const actionHint = pickText(raw.actionHint, locale)

  return {
    kind: raw.kind as ExtensionOverviewPreview["kind"],
    header,
    ...(badge ? { badge } : {}),
    ...(badgeTone ? { badgeTone } : {}),
    lines,
    ...(actionHint ? { actionHint } : {}),
  }
}

function parseStep(raw: unknown, locale: string): ExtensionOverviewStep | undefined {
  if (!isRecord(raw)) return undefined
  const id = pickId(raw.id)
  const label = pickText(raw.label, locale)
  const title = pickText(raw.title, locale)
  const description = pickText(raw.description, locale)

  if (!id || !label || !title || !description) return undefined
  const activeNodes = pickStringList(raw.activeNodes)
  const activeEdges = pickIndexList(raw.activeEdges)
  const preview = parsePreview(raw.preview, locale)

  return {
    id,
    label,
    title,
    description,
    ...(activeNodes ? { activeNodes } : {}),
    ...(activeEdges ? { activeEdges } : {}),
    ...(preview ? { preview } : {}),
  }
}

function parseSandboxOption(
  raw: unknown,
  locale: string,
): ExtensionOverviewSandboxOption | undefined {
  if (!isRecord(raw)) return undefined
  const id = pickId(raw.id)
  const label = pickText(raw.label, locale)
  const resultTitle = pickText(raw.resultTitle, locale)
  const resultText = pickText(raw.resultText, locale)

  if (!id || !label || !resultTitle || !resultText) return undefined
  const description = pickText(raw.description, locale)
  const resultTone = pickTone(raw.resultTone)
  const previewLines = parseList(raw.previewLines, parsePreviewLine, locale)

  return {
    id,
    label,
    ...(description ? { description } : {}),
    resultTitle,
    resultText,
    ...(resultTone ? { resultTone } : {}),
    ...(previewLines.length > 0 ? { previewLines } : {}),
  }
}

function parseSandbox(raw: unknown, locale: string): ExtensionOverviewSandbox | undefined {
  if (!isRecord(raw)) return undefined

  if (
    typeof raw.kind !== "string" ||
    !SANDBOX_KINDS.has(raw.kind as ExtensionOverviewSandbox["kind"])
  )
    return undefined
  const prompt = pickText(raw.prompt, locale)
  const options = parseList(raw.options, parseSandboxOption, locale)

  if (!prompt || options.length === 0) return undefined
  const header = pickText(raw.header, locale)
  const allowCustom = typeof raw.allowCustom === "boolean" ? raw.allowCustom : undefined
  const customPlaceholder = pickText(raw.customPlaceholder, locale)

  return {
    kind: raw.kind as ExtensionOverviewSandbox["kind"],
    prompt,
    ...(header ? { header } : {}),
    options,
    ...(allowCustom !== undefined ? { allowCustom } : {}),
    ...(customPlaceholder ? { customPlaceholder } : {}),
  }
}

function parseInteractive(raw: unknown, locale: string): ExtensionOverviewInteractive | undefined {
  if (!isRecord(raw)) return undefined

  if (
    typeof raw.kind !== "string" ||
    !INTERACTIVE_KINDS.has(raw.kind as ExtensionOverviewInteractive["kind"])
  )
    return undefined
  const steps = parseList(raw.steps, parseStep, locale)

  if (steps.length === 0) return undefined
  const nodes = parseList(raw.nodes, parseNode, locale)
  const edges = parseList(raw.edges, parseEdge, locale)
  const sandbox = parseSandbox(raw.sandbox, locale)

  return {
    kind: raw.kind as ExtensionOverviewInteractive["kind"],
    ...(nodes.length > 0 ? { nodes } : {}),
    ...(edges.length > 0 ? { edges } : {}),
    steps,
    ...(sandbox ? { sandbox } : {}),
  }
}

function parseArchitecture(
  raw: unknown,
  locale: string,
): ExtensionOverviewArchitecture | undefined {
  if (!isRecord(raw)) return undefined
  const mermaid = pickText(raw.mermaid, locale)

  if (!mermaid) return undefined
  const title = pickText(raw.title, locale)
  const caption = pickText(raw.caption, locale)

  return {
    ...(title ? { title } : {}),
    ...(caption ? { caption } : {}),
    mermaid,
  }
}

export async function readExtensionOverview(
  root: string,
  locale: string,
): Promise<ExtensionOverview | undefined> {
  try {
    const raw: unknown = JSON.parse(await readFile(join(root, OVERVIEW_FILE), "utf8"))

    if (!isRecord(raw)) return undefined
    const summary = pickText(raw.summary, locale)
    const interactive = parseInteractive(raw.interactive, locale)
    const architecture = parseArchitecture(raw.architecture, locale)
    const highlights = parseList(raw.highlights, parseHighlight, locale)

    if (!summary && !interactive && !architecture && highlights.length === 0) return undefined

    return {
      ...(summary ? { summary } : {}),
      ...(interactive ? { interactive } : {}),
      ...(architecture ? { architecture } : {}),
      ...(highlights.length > 0 ? { highlights } : {}),
    }
  } catch {
    return undefined
  }
}
