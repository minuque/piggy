const LARGE_LINE_BYTES = 4 * 1024
const HEAD_BYTES = 2 * 1024
const CLOSING_BRACE = 0x7d
const TOOL_RESULT_HEAD =
  /^\{"type":"message","id":"([ !#-[\]-~]+)","parentId":(?:"([ !#-[\]-~]+)"|null),"timestamp":"([ !#-[\]-~]+)","message":\{"role":"toolResult","toolCallId":"([ !#-[\]-~]+)","toolName":"([ !#-[\]-~]+)",/

export type RawEntry = Record<string, unknown>

export interface ToolResultHead {
  id: string
  parentId: string | null
  timestamp: string
  toolCallId: string
  toolName: string
}

export function parseEntryLine(line: string): RawEntry | undefined {
  if (!line.trim()) return undefined

  try {
    const value: unknown = JSON.parse(line)
    return value && typeof value === "object" ? (value as RawEntry) : undefined
  } catch {
    return undefined
  }
}

export function largeToolResultHead(line: Buffer): ToolResultHead | undefined {
  if (line.length < LARGE_LINE_BYTES || line.at(-1) !== CLOSING_BRACE) return undefined
  const found = TOOL_RESULT_HEAD.exec(line.toString("latin1", 0, HEAD_BYTES))

  if (!found) return undefined
  const [, id, parentId, timestamp, toolCallId, toolName] = found
  return {
    id: id!,
    parentId: parentId ?? null,
    timestamp: timestamp!,
    toolCallId: toolCallId!,
    toolName: toolName!,
  }
}
