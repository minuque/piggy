import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import { ASK_ANSWERS_ENTRY, type AskAnswer } from "@piggy/protocol"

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

export type AskOutcome = { answers: AskAnswer[]; cancelled: boolean }

export function readAskOutcome(
  entry: SessionEntry,
): { toolCallId: string; outcome: AskOutcome } | undefined {
  if (entry.type !== "custom" || entry.customType !== ASK_ANSWERS_ENTRY) return undefined
  const data = entry.data as
    | { toolCallId?: unknown; answers?: unknown; cancelled?: unknown }
    | undefined

  if (typeof data?.toolCallId !== "string") return undefined
  const { toolCallId } = data

  if (data.cancelled === true) return { toolCallId, outcome: { answers: [], cancelled: true } }
  const answers = parseAskAnswers(data.answers)
  return answers && { toolCallId, outcome: { answers, cancelled: false } }
}
