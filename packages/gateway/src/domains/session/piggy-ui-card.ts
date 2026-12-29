import { stripVTControlCharacters } from "node:util"
import type {
  PiggyUiCard,
  PiggyUiDiffFile,
  PiggyUiKvItem,
  PiggyUiTone,
  PiggyUiTurnArtifact,
  PiggyUiTurnArtifactKind,
} from "@piggy/protocol"

const TONES = new Set<PiggyUiTone>(["default", "info", "success", "warning", "danger"])
const ARTIFACT_KINDS = new Set<PiggyUiTurnArtifactKind>(["file", "image", "board"])
const CONTROL_CHARS = /[\u0000-\u0008\u000b-\u001f\u007f]/g
const TITLE_LIMIT = 140
const BADGE_LIMIT = 40
const LABEL_LIMIT = 60
const ARTIFACT_LABEL_LIMIT = 140
const VALUE_LIMIT = 140
const DETAIL_LIMIT = 800
const BODY_LIMIT = 1200
const PATH_LIMIT = 240
const MAX_KV_ITEMS = 12
const MAX_DIFF_FILES = 30
const MAX_ARTIFACTS = 30

function asRecord(value: unknown): Record<string, unknown> | undefined {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : undefined
}

function cleanLine(value: unknown, limit: number): string | undefined {
  if (typeof value !== "string") return undefined
  const clean = stripVTControlCharacters(value)
    .replace(/\r?\n/g, " ")
    .replace(CONTROL_CHARS, "")
    .trim()
  if (!clean) return undefined
  return clean.length > limit ? `${clean.slice(0, limit - 1)}…` : clean
}

function cleanBlock(value: unknown, limit: number): string | undefined {
  if (typeof value !== "string") return undefined
  const clean = stripVTControlCharacters(value)
    .replace(/\r\n/g, "\n")
    .replace(CONTROL_CHARS, "")
    .trim()
  if (!clean) return undefined
  return clean.length > limit ? `${clean.slice(0, limit - 1)}…` : clean
}

function parseTone(value: unknown): PiggyUiTone | undefined {
  return typeof value === "string" && TONES.has(value as PiggyUiTone)
    ? (value as PiggyUiTone)
    : undefined
}

function nonNegInt(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value) && value >= 0
    ? Math.trunc(value)
    : undefined
}

function parseKvItems(raw: unknown): PiggyUiKvItem[] | undefined {
  if (!Array.isArray(raw) || raw.length === 0) return undefined
  const items: PiggyUiKvItem[] = []

  for (const entry of raw.slice(0, MAX_KV_ITEMS)) {
    const rec = asRecord(entry)
    if (!rec) continue
    const label = cleanLine(rec.label, LABEL_LIMIT)
    const value = cleanLine(rec.value, VALUE_LIMIT)
    if (!label || !value) continue
    const tone = parseTone(rec.tone)
    items.push({ label, value, ...(tone ? { tone } : {}) })
  }

  return items.length > 0 ? items : undefined
}

function parseDiffFiles(raw: unknown): PiggyUiDiffFile[] | undefined {
  if (!Array.isArray(raw) || raw.length === 0) return undefined
  const files: PiggyUiDiffFile[] = []

  for (const entry of raw.slice(0, MAX_DIFF_FILES)) {
    const rec = asRecord(entry)
    if (!rec) continue
    const path = cleanLine(rec.path, PATH_LIMIT)
    const add = nonNegInt(rec.add)
    const del = nonNegInt(rec.del)
    if (!path || add === undefined || del === undefined) continue
    files.push({ path, add, del })
  }

  return files.length > 0 ? files : undefined
}

function parseArtifacts(raw: unknown): PiggyUiTurnArtifact[] | undefined {
  if (!Array.isArray(raw) || raw.length === 0) return undefined
  const artifacts: PiggyUiTurnArtifact[] = []

  for (const entry of raw.slice(0, MAX_ARTIFACTS)) {
    const rec = asRecord(entry)
    if (!rec) continue
    const kind =
      typeof rec.kind === "string" && ARTIFACT_KINDS.has(rec.kind as PiggyUiTurnArtifactKind)
        ? (rec.kind as PiggyUiTurnArtifactKind)
        : undefined
    const label = cleanLine(rec.label, ARTIFACT_LABEL_LIMIT)
    const target = cleanLine(rec.target, PATH_LIMIT)
    if (!kind || !label || !target) continue
    artifacts.push({ kind, label, target })
  }

  return artifacts.length > 0 ? artifacts : undefined
}

export function parsePiggyUiCard(details: unknown): PiggyUiCard | undefined {
  const raw = asRecord(asRecord(details)?.piggyUi)
  if (!raw || raw.version !== 1) return undefined
  const title = cleanLine(raw.title, TITLE_LIMIT)
  if (!title) return undefined

  switch (raw.kind) {
    case "kv_card": {
      const items = parseKvItems(raw.items)
      if (!items) return undefined
      const badge = cleanLine(raw.badge, BADGE_LIMIT)
      const tone = parseTone(raw.tone)
      const detail = cleanBlock(raw.detail, DETAIL_LIMIT)
      return {
        version: 1,
        kind: "kv_card",
        title,
        ...(badge ? { badge } : {}),
        ...(tone ? { tone } : {}),
        items,
        ...(detail ? { detail } : {}),
      }
    }

    case "diff_summary": {
      const files = parseDiffFiles(raw.files) ?? []
      const artifacts = parseArtifacts(raw.artifacts)
      if (files.length === 0 && !artifacts) return undefined
      const detail = cleanBlock(raw.detail, DETAIL_LIMIT)
      return {
        version: 1,
        kind: "diff_summary",
        title,
        files,
        ...(artifacts ? { artifacts } : {}),
        ...(detail ? { detail } : {}),
      }
    }

    case "notice_card": {
      const body = cleanBlock(raw.body, BODY_LIMIT)
      if (!body) return undefined
      const tone = parseTone(raw.tone)
      return {
        version: 1,
        kind: "notice_card",
        title,
        body,
        ...(tone ? { tone } : {}),
      }
    }

    default:
      return undefined
  }
}
