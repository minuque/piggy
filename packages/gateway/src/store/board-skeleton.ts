import { randomInt, randomUUID } from "node:crypto"
import {
  BOARD_BATCH_MAX,
  BOARD_ELEMENTS_MAX,
  BOARD_FILL_STYLES,
  BOARD_SHAPES,
  BOARD_STROKE_STYLES,
  BOARD_TEXT_MAX,
  type BoardElement,
  type BoardPatch,
  type BoardSkeleton,
  type BoardSlimElement,
  type BoardStyle,
} from "@piggy/protocol"
import {
  boundsOf,
  centerOf,
  containerSpan,
  edgePoint,
  labelRoom,
  LINE_HEIGHT,
  midpoint,
  pointsOf,
  round,
  selfLoop,
  textSize,
  wrapText,
  type Box,
  type Point,
} from "./board-geometry.js"

const FONT_FAMILY = 5
const FONT_SIZE = 20
const STROKE_COLOR = "#1e1e1e"
const SHAPE_WIDTH = 160
const SHAPE_HEIGHT = 80
const LABEL_SPACE = 24
const ARROW_LENGTH = 100
const AUTO_GAP = 80
const FRAME_PADDING = 30
const COORDINATE_MAX = 1_000_000
const COLOR = /^(?:#[0-9a-f]{3,8}|[a-z]{3,30})$/i
const ID = /^[A-Za-z0-9_.:-]{1,64}$/
const BASE62 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
const CONTAINERS = new Set(["rectangle", "ellipse", "diamond"])
const LINEAR = new Set(["arrow", "line"])
const BINDABLE = new Set([...CONTAINERS, "text", "image", "frame"])

type ErrorCode = "INVALID_REQUEST" | "NOT_FOUND" | "BOARD_CORRUPTED"

export class BoardError extends Error {
  constructor(
    readonly code: ErrorCode,
    message: string,
  ) {
    super(message)
  }
}

export const invalidBoard = (message: string) => new BoardError("INVALID_REQUEST", message)

interface Binding {
  elementId: string
  focus: number
  gap: number
}

type End = "startBinding" | "endBinding"

const newId = () => randomUUID().replaceAll("-", "").slice(0, 10)
const seed = () => randomInt(1, 2 ** 31)
const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value)

function indexKey(at: number): string {
  let rest = at
  let digits = 1

  while (rest >= 62 ** digits) {
    rest -= 62 ** digits
    digits += 1
  }
  let key = ""

  for (let i = 0; i < digits; i += 1) {
    key = BASE62[rest % 62]! + key
    rest = Math.floor(rest / 62)
  }
  return String.fromCharCode("a".charCodeAt(0) + digits - 1) + key
}

function readNumber(value: unknown, name: string): number | undefined {
  if (value === undefined || value === null) return undefined
  if (typeof value !== "number" || !Number.isFinite(value) || Math.abs(value) > COORDINATE_MAX)
    throw invalidBoard(`${name} must be a number within ±${COORDINATE_MAX}`)
  return value
}

function readSize(value: unknown, name: string): number | undefined {
  const size = readNumber(value, name)

  if (size !== undefined && size <= 0) throw invalidBoard(`${name} must be greater than 0`)
  return size
}

function readText(value: unknown, name: string): string | undefined {
  if (value === undefined || value === null) return undefined
  if (typeof value !== "string" || value.length > BOARD_TEXT_MAX)
    throw invalidBoard(`${name} must be a string of at most ${BOARD_TEXT_MAX} characters`)
  return value.replaceAll("\r\n", "\n")
}

function readChoice<T extends string>(
  value: unknown,
  allowed: readonly T[],
  name: string,
): T | undefined {
  if (value === undefined || value === null) return undefined
  if (!allowed.includes(value as T))
    throw invalidBoard(`${name} must be one of ${allowed.join(", ")}`)
  return value as T
}

function readId(value: unknown, name: string): string | undefined {
  if (value === undefined || value === null) return undefined
  if (typeof value !== "string" || !ID.test(value))
    throw invalidBoard(`${name} must be a short id made of letters, digits, _ . : or -`)
  return value
}

function readColor(value: unknown, name: string): string | undefined {
  if (value === undefined || value === null) return undefined
  if (typeof value !== "string" || !COLOR.test(value))
    throw invalidBoard(`${name} must be a hex color such as #1971c2, or transparent`)
  return value
}

function readStyle(input: BoardStyle, at: string): Record<string, unknown> {
  const roughness = readNumber(input.roughness, `${at}.roughness`)

  if (roughness !== undefined && (roughness < 0 || roughness > 2))
    throw invalidBoard(`${at}.roughness must be 0, 1 or 2`)
  const style = {
    strokeColor: readColor(input.strokeColor, `${at}.strokeColor`),
    backgroundColor: readColor(input.backgroundColor, `${at}.backgroundColor`),
    fillStyle: readChoice(input.fillStyle, BOARD_FILL_STYLES, `${at}.fillStyle`),
    strokeStyle: readChoice(input.strokeStyle, BOARD_STROKE_STYLES, `${at}.strokeStyle`),
    roughness,
  }

  return Object.fromEntries(Object.entries(style).filter(([, value]) => value !== undefined))
}

function readFontSize(value: unknown, at: string): number | undefined {
  const size = readSize(value, `${at}.fontSize`)

  if (size !== undefined && (size < 4 || size > 400))
    throw invalidBoard(`${at}.fontSize must be between 4 and 400`)
  return size
}

function readPoints(value: unknown, at: string): Point[] | undefined {
  if (value === undefined || value === null) return undefined
  if (!Array.isArray(value) || value.length < 2 || value.length > 200)
    throw invalidBoard(`${at}.points must list 2 to 200 [x, y] pairs`)
  return value.map((point, i) => {
    if (!Array.isArray(point) || point.length !== 2)
      throw invalidBoard(`${at}.points[${i}] must be [x, y]`)
    return [readNumber(point[0], `${at}.points`) ?? 0, readNumber(point[1], `${at}.points`) ?? 0]
  })
}

const bindingOf = (element: BoardElement, end: End): string | undefined => {
  const id = (element[end] as Binding | null | undefined)?.elementId
  return typeof id === "string" ? id : undefined
}

const boundOf = (element: BoardElement): { type: string; id: string }[] =>
  Array.isArray(element.boundElements)
    ? (element.boundElements as { type: string; id: string }[])
    : []

const labelIn = (element: BoardElement, find: (id: string) => BoardElement | undefined) =>
  boundOf(element)
    .filter((item) => item.type === "text")
    .map((item) => find(item.id))
    .find((item) => item !== undefined)

export function readElements(value: unknown): BoardElement[] {
  if (!Array.isArray(value) || value.length > BOARD_ELEMENTS_MAX)
    throw invalidBoard(`elements must be a list of at most ${BOARD_ELEMENTS_MAX} elements`)
  const seen = new Set<string>()
  const elements: BoardElement[] = []

  for (const [i, item] of value.entries()) {
    if (!isRecord(item) || typeof item.id !== "string" || !item.id || typeof item.type !== "string")
      throw invalidBoard(`elements[${i}] is not an Excalidraw element`)
    if (item.isDeleted === true) continue
    if (seen.has(item.id)) throw invalidBoard(`Duplicate element id: ${item.id}`)
    seen.add(item.id)
    const numbers = Object.fromEntries(
      (["x", "y", "width", "height"] as const).map((name) => [
        name,
        readNumber(item[name], `elements[${i}].${name}`) ?? 0,
      ]),
    ) as unknown as Box

    elements.push({
      ...item,
      ...numbers,
      id: item.id,
      type: item.type,
      version: typeof item.version === "number" ? item.version : 1,
      versionNonce: typeof item.versionNonce === "number" ? item.versionNonce : seed(),
    })
  }
  return elements
}

export function slimElements(
  elements: readonly BoardElement[],
  only?: readonly string[],
): BoardSlimElement[] {
  const byId = new Map(elements.map((element) => [element.id, element]))
  const find = (id: string) => byId.get(id)
  const holder = (element: BoardElement) =>
    typeof element.containerId === "string" ? find(element.containerId) : undefined
  const wanted =
    only &&
    new Set(
      only.flatMap((id) => {
        const element = find(id)
        return element ? [holder(element)?.id ?? id] : []
      }),
    )

  return elements.flatMap((element) => {
    if (holder(element) || (wanted && !wanted.has(element.id))) return []
    const label = element.type === "text" ? element : labelIn(element, find)
    const text = label ? (label.originalText ?? label.text) : element.name
    const box = LINEAR.has(element.type) ? (boundsOf([element]) ?? element) : element
    const fromId = bindingOf(element, "startBinding")
    const toId = bindingOf(element, "endBinding")
    const { strokeColor, backgroundColor, groupIds } = element

    return [
      {
        id: element.id,
        type: element.type,
        x: Math.round(box.x),
        y: Math.round(box.y),
        width: Math.round(box.width),
        height: Math.round(box.height),
        ...(typeof text === "string" && text ? { text } : {}),
        ...(fromId ? { fromId } : {}),
        ...(toId ? { toId } : {}),
        ...(typeof strokeColor === "string" && strokeColor !== STROKE_COLOR ? { strokeColor } : {}),
        ...(typeof backgroundColor === "string" && backgroundColor !== "transparent"
          ? { backgroundColor }
          : {}),
        ...(Array.isArray(groupIds) && groupIds.length ? { groupIds: groupIds as string[] } : {}),
      },
    ]
  })
}

export class BoardScene {
  private items: BoardElement[]
  private readonly touched = new Set<string>()

  constructor(elements: readonly BoardElement[]) {
    this.items = elements.map((element) => ({ ...element }))
  }

  finish(): BoardElement[] {
    if (this.items.length > BOARD_ELEMENTS_MAX)
      throw invalidBoard(`A board holds at most ${BOARD_ELEMENTS_MAX} elements`)
    return this.items.map((element, i) => ({
      ...element,
      index: indexKey(i),
      ...(this.touched.has(element.id)
        ? { version: element.version + 1, versionNonce: seed(), updated: Date.now() }
        : {}),
    }))
  }

  add(skeletons: unknown): { ids: string[]; idMap: Record<string, string> } {
    const list = this.batch<BoardSkeleton>(skeletons, "elements")
    const idMap: Record<string, string> = {}
    const planned = list.map((input, i) => {
      const at = `elements[${i}]`
      const alias = readId(input.id, `${at}.id`)
      const type = readChoice(input.type, BOARD_SHAPES, `${at}.type`)

      if (!type) throw invalidBoard(`${at}.type is required`)
      if (alias && Object.hasOwn(idMap, alias)) throw invalidBoard(`Duplicate id: ${alias}`)
      const id = alias && !this.find(alias) ? alias : newId()

      if (alias) idMap[alias] = id
      return { input, type, id, at }
    })
    const target = (value: unknown, name: string) => {
      const id = readId(value, name)
      return id === undefined ? undefined : Object.hasOwn(idMap, id) ? idMap[id] : id
    }

    for (const { input, type, id, at } of planned) {
      if (CONTAINERS.has(type)) this.addShape(input, type, id, at)
      else if (type === "text") this.addText(input, id, at)
    }
    for (const { input, type, id, at } of planned) {
      if (LINEAR.has(type))
        this.addLine(
          input,
          type,
          id,
          at,
          target(input.fromId, `${at}.fromId`),
          target(input.toId, `${at}.toId`),
        )
    }
    for (const { input, type, id, at } of planned) {
      if (type !== "frame") continue
      if (input.children !== undefined && !Array.isArray(input.children))
        throw invalidBoard(`${at}.children must be a list of ids`)
      this.addFrame(
        input,
        id,
        at,
        (input.children ?? []).map((child) => target(child, `${at}.children`)!),
      )
    }
    return { ids: planned.map((item) => item.id), idMap }
  }

  update(patches: unknown): string[] {
    const list = this.batch<BoardPatch>(patches, "patches")
    const updated = new Set<string>()

    for (const [i, patch] of list.entries()) {
      const at = `patches[${i}]`
      const named = this.need(readId(patch.id, `${at}.id`), `${at}.id`)
      const element =
        typeof named.containerId === "string" ? (this.find(named.containerId) ?? named) : named

      this.patch(element, patch, at)
      updated.add(element.id)
    }
    return [...updated]
  }

  remove(ids: unknown, clear = false): string[] {
    if (clear) {
      const removed = this.items.map((item) => item.id)
      this.items = []
      return removed
    }
    if (!Array.isArray(ids) || ids.length === 0)
      throw invalidBoard("Pass ids to remove, or clear: true to empty the board")
    const gone = new Set<string>()
    const removed = new Set<string>()

    for (const id of ids) {
      const element = this.need(id, "ids")
      const label = this.label(element)

      removed.add(element.id)
      gone.add(element.id)
      if (label) gone.add(label.id)
    }
    this.items = this.items.filter((item) => !gone.has(item.id))
    for (const item of this.items) {
      const bound = boundOf(item)

      if (bound.some((entry) => gone.has(entry.id)))
        this.set(item, { boundElements: bound.filter((entry) => !gone.has(entry.id)) })
      for (const end of ["startBinding", "endBinding"] as const)
        if (gone.has(bindingOf(item, end) ?? "")) this.set(item, { [end]: null })
      if (gone.has(String(item.frameId ?? ""))) this.set(item, { frameId: null })
    }
    return [...removed]
  }

  apply(value: unknown, replace = false): string[] {
    const incoming = readElements(value)

    if (incoming.length === 0) throw invalidBoard("There are no elements to add")
    if (replace) this.items = []
    const taken = new Set(this.items.flatMap((item) => [item.id, ...this.groups(item)]))
    const renamed = new Map<string, string>()
    const rename = (id: string) => {
      if (!taken.has(id)) return id
      if (!renamed.has(id)) renamed.set(id, newId())
      return renamed.get(id)!
    }
    const existing = boundsOf(this.items)
    const added = boundsOf(incoming)!
    const dx = existing ? existing.x + existing.width + AUTO_GAP - added.x : 0
    const dy = existing ? existing.y - added.y : 0
    const rebind = (binding: unknown) =>
      isRecord(binding) && typeof binding.elementId === "string"
        ? { ...binding, elementId: rename(binding.elementId) }
        : null
    const elements = incoming.map((item) => ({
      ...item,
      id: rename(item.id),
      x: round(item.x + dx),
      y: round(item.y + dy),
      groupIds: this.groups(item).map(rename),
      boundElements: boundOf(item).map((entry) => ({ ...entry, id: rename(entry.id) })),
      ...(typeof item.containerId === "string" ? { containerId: rename(item.containerId) } : {}),
      ...(typeof item.frameId === "string" ? { frameId: rename(item.frameId) } : {}),
      ...(LINEAR.has(item.type)
        ? { startBinding: rebind(item.startBinding), endBinding: rebind(item.endBinding) }
        : {}),
    }))

    this.items.push(...elements)
    return elements.map((item) => item.id)
  }

  private batch<T>(value: unknown, name: string): T[] {
    if (!Array.isArray(value) || value.length === 0 || value.length > BOARD_BATCH_MAX)
      throw invalidBoard(`${name} must list 1 to ${BOARD_BATCH_MAX} items`)
    if (!value.every(isRecord)) throw invalidBoard(`${name} must be a list of objects`)
    return value as T[]
  }

  private groups(element: BoardElement): string[] {
    return Array.isArray(element.groupIds) ? (element.groupIds as string[]) : []
  }

  private find(id: string): BoardElement | undefined {
    return this.items.find((item) => item.id === id)
  }

  private need(id: unknown, name: string): BoardElement {
    const found = typeof id === "string" ? this.find(id) : undefined

    if (!found)
      throw new BoardError("NOT_FOUND", `${name}: no element ${JSON.stringify(id)} on the board`)
    return found
  }

  private label(element: BoardElement): BoardElement | undefined {
    return labelIn(element, (id) => this.find(id))
  }

  private set(element: BoardElement, fields: Record<string, unknown>): void {
    Object.assign(element, fields)
    this.touched.add(element.id)
  }

  private bind(element: BoardElement, type: string, id: string): void {
    const bound = boundOf(element)

    if (!bound.some((item) => item.id === id))
      this.set(element, { boundElements: [...bound, { type, id }] })
  }

  private create(
    id: string,
    type: string,
    box: Box,
    fields: Record<string, unknown>,
    groupIds: string[] = [],
  ): BoardElement {
    const element: BoardElement = {
      id,
      type,
      x: round(box.x),
      y: round(box.y),
      width: round(box.width),
      height: round(box.height),
      angle: 0,
      strokeColor: STROKE_COLOR,
      backgroundColor: "transparent",
      fillStyle: "solid",
      strokeWidth: 2,
      strokeStyle: "solid",
      roughness: 1,
      opacity: 100,
      groupIds,
      frameId: null,
      index: null,
      roundness: null,
      seed: seed(),
      version: 1,
      versionNonce: seed(),
      isDeleted: false,
      boundElements: [],
      updated: Date.now(),
      link: null,
      locked: false,
      ...fields,
    }

    this.items.push(element)
    return element
  }

  private place(input: BoardSkeleton, at: string): Point {
    const x = readNumber(input.x, `${at}.x`)
    const y = readNumber(input.y, `${at}.y`)
    const bounds = boundsOf(this.items)

    return [
      x ?? (bounds && y === undefined ? bounds.x + bounds.width + AUTO_GAP : (bounds?.x ?? 0)),
      y ?? (bounds && x !== undefined ? bounds.y + bounds.height + AUTO_GAP : (bounds?.y ?? 0)),
    ]
  }

  private groupOf(input: BoardSkeleton, at: string): string[] {
    const group = readId(input.groupId, `${at}.groupId`)
    return group ? [group] : []
  }

  private addShape(input: BoardSkeleton, type: string, id: string, at: string): void {
    const label = readText(input.label ?? input.text, `${at}.label`)?.trim()
    const fontSize = readFontSize(input.fontSize, at) ?? FONT_SIZE
    const natural = label ? textSize(label, fontSize) : undefined
    const width =
      readSize(input.width, `${at}.width`) ??
      Math.max(SHAPE_WIDTH, natural ? containerSpan(type, natural.width) + LABEL_SPACE : 0)
    const height = readSize(input.height, `${at}.height`) ?? SHAPE_HEIGHT
    const [x, y] = this.place(input, at)
    const element = this.create(
      id,
      type,
      { x, y, width, height },
      {
        ...readStyle(input, at),
        roundness: type === "rectangle" ? { type: 3 } : type === "diamond" ? { type: 2 } : null,
      },
      this.groupOf(input, at),
    )

    if (label) this.setLabel(element, label, fontSize)
  }

  private addText(input: BoardSkeleton, id: string, at: string): void {
    const text = readText(input.text ?? input.label, `${at}.text`)

    if (!text?.trim()) throw invalidBoard(`${at}.text is required`)
    const fontSize = readFontSize(input.fontSize, at) ?? FONT_SIZE
    const [x, y] = this.place(input, at)
    const element = this.create(
      id,
      "text",
      { x, y, width: 1, height: 1 },
      { ...readStyle(input, at), ...this.textFields(text, fontSize), textAlign: "left" },
      this.groupOf(input, at),
    )

    this.fitText(element, readSize(input.width, `${at}.width`))
  }

  private addLine(
    input: BoardSkeleton,
    type: string,
    id: string,
    at: string,
    fromId: string | undefined,
    toId: string | undefined,
  ): void {
    if (type === "line" && (fromId || toId))
      throw invalidBoard(`${at}: only an arrow takes fromId and toId`)
    const from = fromId ? this.bindable(fromId, `${at}.fromId`) : undefined
    const to = toId ? this.bindable(toId, `${at}.toId`) : undefined
    const path = this.freePath(input, at, from, to)
    const label = readText(input.label ?? input.text, `${at}.label`)?.trim()

    if (label && type === "line") throw invalidBoard(`${at}: a line has no label; use an arrow`)
    const element = this.create(
      id,
      type,
      { x: 0, y: 0, width: 0, height: 0 },
      {
        ...readStyle(input, at),
        points: [],
        lastCommittedPoint: null,
        startBinding: from ? { elementId: from.id, focus: 0, gap: 4 } : null,
        endBinding: to ? { elementId: to.id, focus: 0, gap: 4 } : null,
        startArrowhead: null,
        endArrowhead: type === "arrow" ? "arrow" : null,
        ...(type === "arrow" ? { elbowed: false } : {}),
      },
      this.groupOf(input, at),
    )

    if (from) this.bind(from, "arrow", id)
    if (to) this.bind(to, "arrow", id)
    this.route(element, path)
    if (label) this.setLabel(element, label, readFontSize(input.fontSize, at) ?? FONT_SIZE)
  }

  private addFrame(input: BoardSkeleton, id: string, at: string, children: string[]): void {
    const members = children.map((child) => this.need(child, `${at}.children`))
    const inside = boundsOf(members)
    const x = readNumber(input.x, `${at}.x`)
    const y = readNumber(input.y, `${at}.y`)
    const auto = inside
      ? {
          x: inside.x - FRAME_PADDING,
          y: inside.y - FRAME_PADDING,
          width: inside.width + FRAME_PADDING * 2,
          height: inside.height + FRAME_PADDING * 2,
        }
      : { x: this.place(input, at)[0], y: this.place(input, at)[1], width: 400, height: 300 }

    this.create(
      id,
      "frame",
      {
        x: x ?? auto.x,
        y: y ?? auto.y,
        width: readSize(input.width, `${at}.width`) ?? auto.width,
        height: readSize(input.height, `${at}.height`) ?? auto.height,
      },
      {
        ...readStyle(input, at),
        strokeColor: "#bbb",
        name: readText(input.label ?? input.text, `${at}.label`)?.trim() || null,
      },
    )
    for (const member of members) {
      const label = this.label(member)

      if (member.type === "frame") throw invalidBoard(`${at}.children: a frame cannot hold a frame`)
      this.set(member, { frameId: id })
      if (label) this.set(label, { frameId: id })
    }
  }

  private bindable(id: string, name: string): BoardElement {
    const element = this.need(id, name)

    if (!BINDABLE.has(element.type))
      throw invalidBoard(`${name}: an arrow cannot attach to a ${element.type}`)
    return element
  }

  private freePath(
    input: BoardSkeleton,
    at: string,
    from: BoardElement | undefined,
    to: BoardElement | undefined,
  ): Point[] {
    const points = readPoints(input.points, at)
    const x = readNumber(input.x, `${at}.x`)
    const y = readNumber(input.y, `${at}.y`)

    if (points) {
      const [left, top] =
        x === undefined && y === undefined && (from || to) ? [0, 0] : this.place(input, at)
      return points.map((point) => [left + point[0], top + point[1]])
    }
    if (from && to) return [centerOf(from), centerOf(to)]
    if (from) {
      const [cx, cy] = centerOf(from)
      return [
        [cx, cy],
        [x ?? from.x + from.width + ARROW_LENGTH, y ?? cy],
      ]
    }
    if (to) {
      const [cx, cy] = centerOf(to)
      return [
        [x ?? to.x - ARROW_LENGTH, y ?? cy],
        [cx, cy],
      ]
    }
    const [left, top] = this.place(input, at)
    const dx = readNumber(input.width, `${at}.width`)
    const dy = readNumber(input.height, `${at}.height`)
    return [
      [left, top],
      [left + (dx ?? (dy === undefined ? ARROW_LENGTH : 0)), top + (dy ?? 0)],
    ]
  }

  private route(element: BoardElement, path = pointsOf(element) ?? []): void {
    const from = this.find(bindingOf(element, "startBinding") ?? "")
    const to = this.find(bindingOf(element, "endBinding") ?? "")
    const inner = element.elbowed ? [] : path.slice(1, -1)
    let points: Point[]

    if (from && from === to) points = inner.length ? path : selfLoop(from)
    else {
      const start = path[0] ?? [element.x, element.y]
      const end = path.at(-1) ?? start
      const head = from ? centerOf(from) : start
      const tail = to ? centerOf(to) : end

      points = [
        from ? edgePoint(from, inner[0] ?? tail) : start,
        ...inner,
        to ? edgePoint(to, inner.at(-1) ?? head) : end,
      ]
    }
    this.setPath(element, points)
  }

  private setPath(element: BoardElement, points: Point[]): void {
    const [x, y] = points[0]!
    const xs = points.map((point) => point[0])
    const ys = points.map((point) => point[1])

    this.set(element, {
      x: round(x),
      y: round(y),
      width: round(Math.max(...xs) - Math.min(...xs)),
      height: round(Math.max(...ys) - Math.min(...ys)),
      points: points.map((point) => [round(point[0] - x), round(point[1] - y)]),
      ...(element.elbowed ? { elbowed: false, fixedSegments: null } : {}),
    })
    const label = this.label(element)

    if (label) this.centerLabel(element, label)
  }

  private textFields(text: string, fontSize: number): Record<string, unknown> {
    return {
      text,
      originalText: text,
      fontSize,
      fontFamily: FONT_FAMILY,
      textAlign: "center",
      verticalAlign: "top",
      containerId: null,
      autoResize: true,
      lineHeight: LINE_HEIGHT,
    }
  }

  private fitText(element: BoardElement, width?: number): void {
    const source = String(element.originalText ?? element.text ?? "")
    const fontSize = Number(element.fontSize ?? FONT_SIZE)
    const limit = width ?? (element.autoResize === false ? element.width : undefined)
    const text = limit === undefined ? source : wrapText(source, fontSize, limit)
    const size = textSize(text, fontSize)

    this.set(element, {
      text,
      width: round(limit ?? size.width),
      height: round(size.height),
      autoResize: limit === undefined,
    })
  }

  private setLabel(element: BoardElement, text: string, fontSize?: number): void {
    const existing = this.label(element)
    const size = fontSize ?? Number(existing?.fontSize ?? FONT_SIZE)

    if (existing) this.set(existing, { originalText: text, fontSize: size })
    const label =
      existing ??
      this.create(
        newId(),
        "text",
        { x: 0, y: 0, width: 1, height: 1 },
        {
          ...this.textFields(text, size),
          verticalAlign: "middle",
          containerId: element.id,
          frameId: element.frameId ?? null,
        },
        this.groups(element),
      )

    this.bind(element, "text", label.id)
    this.fitLabel(element, label)
  }

  private fitLabel(element: BoardElement, label: BoardElement): void {
    const fontSize = Number(label.fontSize ?? FONT_SIZE)
    const linear = LINEAR.has(element.type)
    const path = boundsOf([element])!
    const room = linear
      ? Math.max(Math.hypot(path.width, path.height) * 0.7, fontSize * 6)
      : labelRoom(element.type, element.width)
    const text = wrapText(String(label.originalText ?? label.text ?? ""), fontSize, room)
    const size = textSize(text, fontSize)

    this.set(label, { text, width: round(size.width), height: round(size.height) })
    if (!linear) {
      const height = containerSpan(element.type, size.height)

      if (height > element.height) this.set(element, { height })
    }
    this.centerLabel(element, label)
  }

  private centerLabel(element: BoardElement, label: BoardElement): void {
    const [x, y] = LINEAR.has(element.type)
      ? midpoint(pointsOf(element) ?? [[element.x, element.y]])
      : centerOf(element)

    this.set(label, { x: round(x - label.width / 2), y: round(y - label.height / 2) })
  }

  private patch(element: BoardElement, patch: BoardPatch, at: string): void {
    const style = readStyle(patch, at)
    const fontSize = readFontSize(patch.fontSize, at)
    const text = readText(patch.text, `${at}.text`)
    const x = readNumber(patch.x, `${at}.x`)
    const y = readNumber(patch.y, `${at}.y`)
    const width = readSize(patch.width, `${at}.width`)
    const height = readSize(patch.height, `${at}.height`)

    if (Object.keys(style).length) this.set(element, style)
    if (LINEAR.has(element.type)) this.reshape(element, { x, y, width, height }, at)
    else {
      if (element.type === "freedraw" && (width ?? height) !== undefined)
        throw invalidBoard(`${at}: a freehand drawing cannot be resized`)
      const dx = (x ?? element.x) - element.x
      const dy = (y ?? element.y) - element.y

      if (dx || dy) this.move(element, dx, dy)
      if (element.type !== "text" && (width ?? height) !== undefined)
        this.set(element, { width: width ?? element.width, height: height ?? element.height })
    }
    if (element.type === "text") {
      if (text !== undefined && !text.trim())
        throw invalidBoard(`${at}.text cannot be empty; remove the element instead`)
      if (text !== undefined) this.set(element, { originalText: text })
      if (fontSize !== undefined) this.set(element, { fontSize })
      if ((text ?? fontSize ?? width) !== undefined) this.fitText(element, width)
    } else if (element.type === "frame") {
      if (text !== undefined) this.set(element, { name: text.trim() || null })
    } else this.relabel(element, text, fontSize, at)
    this.follow([element.id])
  }

  private relabel(
    element: BoardElement,
    text: string | undefined,
    fontSize: number | undefined,
    at: string,
  ): void {
    const label = this.label(element)

    if (text !== undefined && !CONTAINERS.has(element.type) && element.type !== "arrow")
      throw invalidBoard(`${at}: a ${element.type} has no text`)
    if (text?.trim()) this.setLabel(element, text.trim(), fontSize)
    else if (label && text !== undefined) this.remove([label.id])
    else if (label) {
      if (fontSize !== undefined) this.set(label, { fontSize })
      this.fitLabel(element, label)
    }
  }

  private reshape(
    element: BoardElement,
    to: { [K in keyof Box]: number | undefined },
    at: string,
  ): void {
    if ((to.x ?? to.y ?? to.width ?? to.height) === undefined) return
    if (bindingOf(element, "startBinding") || bindingOf(element, "endBinding"))
      throw invalidBoard(`${at}: this arrow follows the shapes it connects; move those instead`)
    const points = pointsOf(element) ?? []
    const from = boundsOf([element])!
    const scale = (size: number | undefined, now: number) =>
      size === undefined || now === 0 ? 1 : size / now
    const [sx, sy] = [scale(to.width, from.width), scale(to.height, from.height)]

    this.setPath(
      element,
      points.map((point) => [
        (to.x ?? from.x) + (point[0] - from.x) * sx,
        (to.y ?? from.y) + (point[1] - from.y) * sy,
      ]),
    )
  }

  private move(element: BoardElement, dx: number, dy: number): void {
    const moved = [element]
    const label = this.label(element)

    if (label) moved.push(label)
    if (element.type === "frame")
      moved.push(...this.items.filter((item) => item.frameId === element.id))
    for (const item of new Set(moved))
      this.set(item, { x: round(item.x + dx), y: round(item.y + dy) })
    if (element.type === "frame") this.follow(moved.map((item) => item.id))
  }

  private follow(ids: string[]): void {
    const moved = new Set(ids)

    for (const item of this.items) {
      if (!LINEAR.has(item.type)) continue
      if (
        [bindingOf(item, "startBinding"), bindingOf(item, "endBinding")].some(
          (id) => id !== undefined && moved.has(id),
        )
      )
        this.route(item)
    }
  }
}
