import type { BoardElement } from "@piggy/protocol"

export type Point = [x: number, y: number]

export interface Box {
  x: number
  y: number
  width: number
  height: number
}

export const LINE_HEIGHT = 1.25
const TEXT_PADDING = 5
const ARROW_GAP = 4
const LOOP_REACH = 60
const WIDE =
  /[\u1100-\u115f\u2e80-\u303e\u3041-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe6f\uff00-\uff60\uffe0-\uffe6]|\p{Extended_Pictographic}/u

export const round = (value: number) => Math.round(value * 100) / 100

function charWidth(char: string): number {
  if (WIDE.test(char)) return 1
  if (/[iljtfrI.,:;'|!()[\]\s]/.test(char)) return 0.36
  if (/[mwMW@%]/.test(char)) return 0.86
  return /[A-Z0-9]/.test(char) ? 0.66 : 0.56
}

export function lineWidth(line: string, fontSize: number): number {
  let width = 0

  for (const char of line) width += charWidth(char)
  return width * fontSize
}

export function wrapText(text: string, fontSize: number, maxWidth: number): string {
  const wrapped: string[] = []

  for (const paragraph of text.split("\n")) {
    let line = ""

    for (const word of paragraph.match(/\s+|[!-~]+|[^\s!-~]/gu) ?? []) {
      if (lineWidth(line + word.trimEnd(), fontSize) <= maxWidth) {
        line += word
        continue
      }
      if (line.trim()) wrapped.push(line.trimEnd())
      line = word.trimStart()
      while (lineWidth(line, fontSize) > maxWidth && line.length > 1) {
        let end = 1

        while (end < line.length && lineWidth(line.slice(0, end + 1), fontSize) <= maxWidth)
          end += 1
        wrapped.push(line.slice(0, end))
        line = line.slice(end)
      }
    }
    wrapped.push(line.trimEnd())
  }
  return wrapped.join("\n")
}

export function textSize(text: string, fontSize: number): { width: number; height: number } {
  const lines = text.split("\n")

  return {
    width: Math.max(...lines.map((line) => lineWidth(line, fontSize)), fontSize / 2),
    height: lines.length * fontSize * LINE_HEIGHT,
  }
}

export function labelRoom(type: string, width: number): number {
  const factor = type === "ellipse" ? Math.SQRT1_2 : type === "diamond" ? 0.5 : 1
  return Math.max(width * factor - TEXT_PADDING * 2, 1)
}

export function containerSpan(type: string, content: number): number {
  const factor = type === "ellipse" ? Math.SQRT2 : type === "diamond" ? 2 : 1
  return Math.ceil((content + TEXT_PADDING * 2) * factor)
}

export const centerOf = ({ x, y, width, height }: Box): Point => [x + width / 2, y + height / 2]

export function edgePoint(shape: Box & { type: string }, toward: Point): Point {
  const [cx, cy] = centerOf(shape)
  const dx = toward[0] - cx
  const dy = toward[1] - cy
  const a = shape.width / 2 + ARROW_GAP
  const b = shape.height / 2 + ARROW_GAP

  if (dx === 0 && dy === 0) return [cx, cy]
  const reach =
    shape.type === "ellipse"
      ? Math.hypot(dx / a, dy / b)
      : shape.type === "diamond"
        ? Math.abs(dx) / a + Math.abs(dy) / b
        : Math.max(Math.abs(dx) / a, Math.abs(dy) / b)

  return [cx + dx / reach, cy + dy / reach]
}

export function selfLoop(shape: Box): Point[] {
  const [cx, cy] = centerOf(shape)
  const right = shape.x + shape.width + ARROW_GAP
  const top = shape.y - ARROW_GAP

  return [
    [right, cy],
    [right + LOOP_REACH, cy],
    [right + LOOP_REACH, top - LOOP_REACH],
    [cx, top - LOOP_REACH],
    [cx, top],
  ]
}

export function midpoint(points: Point[]): Point {
  const lengths = points
    .slice(1)
    .map((point, i) => Math.hypot(point[0] - points[i]![0], point[1] - points[i]![1]))
  let left = lengths.reduce((sum, length) => sum + length, 0) / 2

  for (const [i, length] of lengths.entries()) {
    if (left <= length && length > 0) {
      const from = points[i]!
      const to = points[i + 1]!
      const part = left / length
      return [from[0] + (to[0] - from[0]) * part, from[1] + (to[1] - from[1]) * part]
    }
    left -= length
  }
  return points[0]!
}

export function pointsOf(element: BoardElement): Point[] | undefined {
  const { points } = element

  return Array.isArray(points) && points.length > 0
    ? (points as Point[]).map(([x, y]) => [element.x + x, element.y + y])
    : undefined
}

export function boundsOf(elements: readonly BoardElement[]): Box | undefined {
  if (elements.length === 0) return undefined
  let [left, top, right, bottom] = [Infinity, Infinity, -Infinity, -Infinity]

  for (const element of elements) {
    const corners: Point[] = pointsOf(element) ?? [
      [element.x, element.y],
      [element.x + element.width, element.y + element.height],
    ]

    for (const [x, y] of corners) {
      left = Math.min(left, x)
      top = Math.min(top, y)
      right = Math.max(right, x)
      bottom = Math.max(bottom, y)
    }
  }
  return { x: left, y: top, width: right - left, height: bottom - top }
}
