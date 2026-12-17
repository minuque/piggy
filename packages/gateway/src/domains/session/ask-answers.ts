import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import {
  ASK_ANSWERS_ENTRY,
  ASK_TOOL,
  type AskAnswer,
  type JsonValue,
  type TranscriptItem,
} from "@piggy/protocol"

export const ASK_DECLINED_TEXT =
  "The user closed these questions without answering. Do not assume an answer; continue only from their next message."

const KINDS = new Set<AskAnswer["kind"]>(["option", "custom", "multi"])

function parseAnswer(value: unknown): AskAnswer | undefined {
  if (!value || typeof value !== "object") return undefined
  const raw = value as Record<string, unknown>

  if (
    typeof raw.questionIndex !== "number" ||
    !Number.isInteger(raw.questionIndex) ||
    raw.questionIndex < 0 ||
    typeof raw.question !== "string" ||
    !KINDS.has(raw.kind as AskAnswer["kind"]) ||
    (raw.answer !== null && typeof raw.answer !== "string")
  )
    return undefined
  const selected = Array.isArray(raw.selected)
    ? raw.selected.filter((item): item is string => typeof item === "string")
    : undefined
  return {
    questionIndex: raw.questionIndex,
    question: raw.question,
    kind: raw.kind as AskAnswer["kind"],
    answer: raw.answer,
    ...(selected ? { selected } : {}),
  }
}

export function parseAskAnswers(value: unknown): AskAnswer[] | undefined {
  if (!Array.isArray(value) || value.length === 0) return undefined
  const answers = value.flatMap((item) => parseAnswer(item) ?? [])
  return answers.length === value.length ? answers : undefined
}

type AskOutcome = { answers: AskAnswer[]; cancelled: boolean }

function readAskAnswers(entries: readonly SessionEntry[]): Map<string, AskOutcome> {
  const found = new Map<string, AskOutcome>()

  for (const entry of entries) {
    if (entry.type !== "custom" || entry.customType !== ASK_ANSWERS_ENTRY) continue
    const data = entry.data as
      | { toolCallId?: unknown; answers?: unknown; cancelled?: unknown }
      | undefined

    if (typeof data?.toolCallId !== "string") continue
    if (data.cancelled === true) {
      found.set(data.toolCallId, { answers: [], cancelled: true })
      continue
    }
    const answers = parseAskAnswers(data.answers)

    if (answers) found.set(data.toolCallId, { answers, cancelled: false })
  }

  return found
}

export function withAskAnswers(
  items: TranscriptItem[],
  entries: readonly SessionEntry[],
): TranscriptItem[] {
  const recorded = readAskAnswers(entries)

  if (recorded.size === 0) return items
  return items.map((item) => {
    if (item.role !== "tool" || item.toolName !== ASK_TOOL) return item
    const outcome = recorded.get(item.toolCallId)

    if (!outcome || item.details !== undefined) return item
    return { ...item, details: outcome as unknown as JsonValue }
  })
}
