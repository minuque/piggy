import type {
  GenuiElementBase,
  GenuiInputElementBase,
  GenuiMediaElement,
  GenuiValue,
} from "@piggy/protocol/source"

export type Raw = Readonly<Record<string, unknown>>

export interface ElementContext {
  fail(field: string, reason: string): never
  within(prefix: string): ElementContext
}

export interface MediaRule {
  types: Readonly<Record<string, (head: Buffer) => boolean>>
  maxBytes: number
}

export type Fields<E extends GenuiElementBase> = Omit<E, keyof GenuiElementBase>

interface ComponentBase<E extends GenuiElementBase> {
  type: E["type"]
  description: string
  properties: Readonly<Record<string, unknown>>
  required: readonly string[]
  summary(element: E): string
}

export interface DisplayComponent<
  E extends GenuiElementBase = GenuiElementBase,
> extends ComponentBase<E> {
  category: "display"
  normalize(raw: Raw, ctx: ElementContext): Fields<E>
}

export interface MediaComponent<
  E extends GenuiMediaElement = GenuiMediaElement,
> extends ComponentBase<E> {
  category: "media"
  media: MediaRule
  normalize(raw: Raw, ctx: ElementContext): Omit<Fields<E>, "source">
}

export interface LayoutComponent<
  E extends GenuiElementBase = GenuiElementBase,
> extends ComponentBase<E> {
  category: "layout"
  normalize(raw: Raw, ctx: ElementContext): Fields<E>
  children(element: E): readonly string[]
}

export interface InputComponent<
  E extends GenuiInputElementBase = GenuiInputElementBase,
> extends ComponentBase<E> {
  category: "input"
  normalize(raw: Raw, ctx: ElementContext): Fields<E>
  accept(element: E, value: Raw): GenuiValue | undefined
  answer(value: GenuiValue): string
}

export type GenuiComponent = DisplayComponent | MediaComponent | LayoutComponent | InputComponent

export function isRecord(value: unknown): value is Raw {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

export function elementContext(owner: string, prefix = ""): ElementContext {
  return {
    fail(field, reason) {
      throw new Error(`${owner}: ${prefix}${field} ${reason}`)
    },
    within: (inner) => elementContext(owner, `${prefix}${inner}.`),
  }
}

export function optionalText(raw: Raw, key: string, ctx: ElementContext): string | undefined {
  const value = raw[key]

  if (value === undefined || value === null) return undefined
  if (typeof value !== "string") return ctx.fail(key, `must be a string, got ${describe(value)}`)
  return value.trim() ? value : undefined
}

export function requiredText(raw: Raw, key: string, ctx: ElementContext): string {
  return optionalText(raw, key, ctx) ?? ctx.fail(key, "is required and must be a non-empty string")
}

export function optionalFlag(raw: Raw, key: string, ctx: ElementContext): boolean | undefined {
  const value = raw[key]

  if (value === undefined || value === null) return undefined
  return typeof value === "boolean"
    ? value
    : ctx.fail(key, `must be true or false, got ${describe(value)}`)
}

export function optionalEnum<T extends string>(
  raw: Raw,
  key: string,
  allowed: readonly T[],
  ctx: ElementContext,
): T | undefined {
  const value = raw[key]

  if (value === undefined || value === null) return undefined
  return (
    allowed.find((item) => item === value) ??
    ctx.fail(key, `must be one of ${allowed.join(", ")}, got ${describe(value)}`)
  )
}

export function requiredList(
  raw: Raw,
  key: string,
  { min, max }: { min: number; max?: number },
  ctx: ElementContext,
): readonly unknown[] {
  const value = raw[key]

  if (!Array.isArray(value)) return ctx.fail(key, `must be an array, got ${describe(value)}`)
  if (value.length < min || (max !== undefined && value.length > max))
    return ctx.fail(
      key,
      `must have ${max === undefined ? `at least ${min}` : `${min}-${max}`} items, got ${value.length}`,
    )
  return value
}

export function requiredRecords(
  raw: Raw,
  key: string,
  limits: { min: number; max: number; fields: readonly string[] },
  ctx: ElementContext,
): { raw: Raw; ctx: ElementContext }[] {
  return requiredList(raw, key, limits, ctx).map((item, index) => {
    const at = `${key}[${index}]`

    if (!isRecord(item)) return ctx.fail(at, `must be an object, got ${describe(item)}`)
    const inner = ctx.within(at)

    rejectUnknownFields(item, limits.fields, inner)
    return { raw: item, ctx: inner }
  })
}

export function requiredTexts(
  raw: Raw,
  key: string,
  limits: { min: number; max?: number },
  ctx: ElementContext,
): string[] {
  return requiredList(raw, key, limits, ctx).map((item, index) =>
    typeof item === "string" && item.trim()
      ? item
      : ctx.fail(`${key}[${index}]`, `must be a non-empty string, got ${describe(item)}`),
  )
}

export function rejectUnknownFields(
  raw: Raw,
  fields: readonly string[],
  ctx: ElementContext,
): void {
  for (const key of Object.keys(raw))
    if (!fields.includes(key) && raw[key] !== undefined && raw[key] !== null)
      ctx.fail(key, `is not a known field; use ${fields.join(", ")}`)
}

export function describe(value: unknown): string {
  if (Array.isArray(value)) return "an array"
  if (typeof value === "object" && value !== null) return "an object"
  return value === undefined ? "nothing" : (JSON.stringify(value) ?? typeof value)
}

export function named(kind: string, name: string | undefined): string {
  return name ? `${kind} ${JSON.stringify(excerpt(name))}` : kind
}

export function count(amount: number, noun: string): string {
  return `${amount} ${amount === 1 ? noun : `${noun}s`}`
}

function excerpt(text: string): string {
  const line = text.replace(/\s+/g, " ").trim()
  return line.length > 60 ? `${line.slice(0, 59)}…` : line
}
