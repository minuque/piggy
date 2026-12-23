const LIST_ITEM = /^\s*(?:[-*+]|\d{1,9}[.)])\s/
const LINE_START = /^\s*(?:[-*+]\s|\d{1,9}[.)]\s|#{1,6}\s|>|\|)/
const PREFIX = /^\s*(?:>\s*)*(?:(?:[-*+]|\d{1,9}[.)])\s+)?(?:\[[ xX]\](?:\s+|$))?(?:#{1,6}\s+)?/
const FENCE = /^\s*(?:>\s*)*(?:(?:[-*+]|\d{1,9}[.)])\s+)?(`{3,}|~{3,})/
const TODO = /^(\s*(?:>\s*)*(?:[-*+]|\d{1,9}[.)])\s+\[)([ xX])(\](?:\s+(.*))?)$/
const SESSION_LINK = /\s*\[[^\]]*\]\(piggy:\/\/session\/[^)]*\)/g
const PREVIEW_MAX = 120
const SNIPPET_MAX = 160
const SNIPPETS = 3

interface Line {
  text: string
  start: number
  code: boolean
  fence: boolean
}

export interface TodoItem {
  start: number
  mark: number
  end: number
  text: string
  done: boolean
}

export interface Segment {
  start: number
  end: number
  text: string
}

function lines(content: string): Line[] {
  let start = 0
  let open: string | undefined

  return content.split("\n").map((text) => {
    const marker = FENCE.exec(text)?.[1]
    const closes = open !== undefined && marker?.startsWith(open) && /^[\s>]*[`~]+\s*$/.test(text)
    const line = { text, start, code: open !== undefined, fence: false }

    if (open === undefined && marker) {
      open = marker
      line.fence = true
    } else if (closes) {
      open = undefined
      line.fence = true
    }
    start += text.length + 1
    return line
  })
}

export function normalizeMarkdown(text: string): string {
  return text.replace(/^\uFEFF/, "").replace(/\r\n?/g, "\n")
}

export function segments(content: string): Segment[] {
  const found: Segment[] = []
  let open = false

  for (const { text, start, code, fence } of lines(content)) {
    if (fence || !text.trim()) {
      open = false
      continue
    }
    const end = start + text.length

    if (open && !code && !LINE_START.test(text)) {
      const last = found.at(-1)!

      last.end = end
      last.text += `\n${text}`
      continue
    }
    found.push({ start, end, text })
    open = !code && !/^\s*(?:#{1,6}\s|\|)/.test(text)
  }

  return found
}

export function fingerprint(markdown: string): string {
  return markdown
    .split("\n")
    .filter((line) => !FENCE.test(line))
    .map((line) => line.replace(PREFIX, ""))
    .join("")
    .normalize("NFKC")
    .replace(/[^\p{L}\p{N}]+/gu, "")
}

export function todos(content: string): TodoItem[] {
  return lines(content).flatMap(({ text, start, code, fence }) => {
    const match = code || fence ? null : TODO.exec(text)

    if (!match) return []
    return [
      {
        start,
        mark: start + match[1]!.length,
        end: start + text.length,
        text: (match[4] ?? "").trim(),
        done: match[2] !== " ",
      },
    ]
  })
}

export const todoText = (text: string): string => text.replace(SESSION_LINK, "").trim()

export function appendMarkdown(content: string, addition: string): string {
  const added = `${addition.replace(/^(?:[ \t]*\n)+/, "").trimEnd()}\n`
  const kept = content.trimEnd()

  if (!kept) return added
  const last = lines(kept).at(-1)!
  const joins = !last.code && !last.fence && LIST_ITEM.test(last.text) && LIST_ITEM.test(added)
  return `${kept}${joins ? "\n" : "\n\n"}${added}`
}

export function preview(content: string): string {
  const line = lines(content).find(
    ({ text, fence }) => !fence && /[\p{L}\p{N}]/u.test(text.replace(PREFIX, "")),
  )
  return line ? line.text.replace(PREFIX, "").trim().slice(0, PREVIEW_MAX) : ""
}

function cut(line: string, at: number): string {
  const text = line.trim()

  if (text.length <= SNIPPET_MAX) return text
  const start = Math.max(0, Math.min(at - SNIPPET_MAX / 3, text.length - SNIPPET_MAX))
  const from = Math.floor(start)
  const body = text.slice(from, from + SNIPPET_MAX)
  return `${from > 0 ? "…" : ""}${body}${from + SNIPPET_MAX < text.length ? "…" : ""}`
}

const fold = (text: string) => text.normalize("NFKC").toLowerCase()

export function searchSnippets(content: string, query: string): string[] {
  const terms = fold(query).split(/\s+/).filter(Boolean)
  const whole = fold(content)

  if (!terms.length || !terms.every((term) => whole.includes(term))) return []
  return content
    .split("\n")
    .flatMap((line) => {
      const text = fold(line.trim())
      const at = terms.map((term) => text.indexOf(term)).filter((index) => index >= 0)
      return at.length ? [cut(line, Math.min(...at))] : []
    })
    .slice(0, SNIPPETS)
}
