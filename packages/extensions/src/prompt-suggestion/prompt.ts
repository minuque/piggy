import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import { SUGGESTION_TEXT_MAX } from "@piggy/protocol/source"
import { extractMessageText } from "../model-call.ts"

const EARLIER_REQUESTS = 3
const EARLIER_CHARS = 300
const REQUEST_CHARS = 1200
const REPLY_CHARS = 2400
const NO_SUGGESTION = "NONE"

const RULES = [
  "Predict the single message the user is most likely to send next in this coding session.",
  "Write it in the user's own voice, language and tone, as something they could send unchanged.",
  "Keep it to one short sentence and make it a concrete next step that follows from the last reply.",
  "If the last reply asks the user to choose, or no next step is obvious, do not guess.",
  `In that case answer exactly ${NO_SUGGESTION}.`,
  "Do not call tools, continue the work, thank the assistant or explain yourself.",
  "Output only the message text, with no quotes, labels or markdown.",
].join(" ")

export const SUGGESTION_SYSTEM_PROMPT = RULES
export const SUGGESTION_INSTRUCTION = `This is an automated request, not a message from the user. ${RULES}`

function head(text: string, limit: number): string {
  return text.length > limit ? `${text.slice(0, limit)}…` : text
}

function tail(text: string, limit: number): string {
  return text.length > limit ? `…${text.slice(-limit)}` : text
}

export function recentTurn(branch: readonly SessionEntry[]): string | undefined {
  const requests: string[] = []
  let reply = ""

  for (const entry of branch) {
    if (entry.type !== "message") continue
    const { message } = entry

    if (message.role === "user") {
      const text = extractMessageText(message.content)

      if (text) requests.push(text)
    } else if (message.role === "assistant") {
      reply = extractMessageText(message.content)
    }
  }

  const request = requests.pop()

  if (!request || !reply) return undefined
  const earlier = requests.slice(-EARLIER_REQUESTS)
  return [
    ...(earlier.length > 0
      ? [
          `Earlier user messages:\n${earlier.map((text) => `- ${head(text, EARLIER_CHARS)}`).join("\n")}`,
        ]
      : []),
    `Last user message:\n${head(request, REQUEST_CHARS)}`,
    `Last assistant reply:\n${tail(reply, REPLY_CHARS)}`,
  ].join("\n\n")
}

export function cleanSuggestion(raw: string): string | undefined {
  const line = raw
    .split(/\r?\n/)
    .map((item) => item.trim())
    .find((item) => item.length > 0)

  if (!line) return undefined
  const text = line.replace(/^(?:"(.*)"|'(.*)'|“(.*)”|「(.*)」|`([^`]*)`)$/, "$1$2$3$4$5").trim()

  if (!/[\p{L}\p{N}]/u.test(text) || text.length > SUGGESTION_TEXT_MAX) return undefined
  return new RegExp(`^${NO_SUGGESTION}[.。]?$`, "i").test(text) ? undefined : text
}
