import {
  ASK_WITH_UI_TOOL,
  GENUI_LIMITS,
  GENUI_VERSION,
  type GenuiElement,
  type GenuiElementBase,
  type GenuiMediaElement,
  type GenuiSurface,
} from "@piggy/protocol/source"

import {
  describe,
  elementContext,
  isRecord,
  optionalText,
  rejectUnknownFields,
  requiredList,
  requiredText,
  type GenuiComponent,
  type Raw,
} from "./component.ts"
import { readMediaSource, verifyMedia } from "./media.ts"
import { componentProperties, type Registry } from "./registry.ts"

export type SurfaceMode = "show" | "ask"

export interface Placed {
  component: GenuiComponent
  element: GenuiElementBase
}

const owner = ({ id, type }: GenuiElementBase) => `Element ${JSON.stringify(id)} (${type})`

export function placed(surface: GenuiSurface, registry: Registry): Placed[] {
  return surface.elements.map((element) => ({ element, component: registry.get(element.type)! }))
}

function readElement(raw: unknown, index: number, registry: Registry, mode: SurfaceMode): Placed {
  const at = elementContext(`elements[${index}]`)

  if (!isRecord(raw)) throw new Error(`elements[${index}] must be an object, got ${describe(raw)}`)
  const id = optionalText(raw, "id", at) ?? `e${index}`
  const ctx = elementContext(`Element ${JSON.stringify(id)}`)
  const component = typeof raw.type === "string" ? registry.get(raw.type) : undefined

  if (!component)
    return ctx.fail(
      "type",
      `${describe(raw.type)} is not a known component; use ${[...registry.keys()].join(", ")}`,
    )
  const { type, category } = component

  if (mode === "show" && category === "input")
    return ctx.fail("type", `"${type}" asks the user for input; use ${ASK_WITH_UI_TOOL} instead`)
  const own = elementContext(owner({ id, type }))

  rejectUnknownFields(
    raw,
    ["type", "id", "alt", ...Object.keys(componentProperties(component))],
    own,
  )
  const alt = category === "media" ? requiredText(raw, "alt", own) : optionalText(raw, "alt", own)

  return {
    component,
    element: {
      id,
      type,
      ...(alt ? { alt } : {}),
      ...component.normalize(raw, own),
      ...(category === "media" ? { source: readMediaSource(raw, own) } : {}),
    },
  }
}

const childrenOf = ({ component, element }: Placed): readonly string[] =>
  component.category === "layout" ? component.children(element) : []

function checkTree(items: readonly Placed[]): void {
  const byId = new Map<string, Placed>()
  const parents = new Map<string, string>()

  for (const item of items) {
    const { id } = item.element

    if (byId.has(id))
      throw new Error(
        `Element id ${JSON.stringify(id)} is used more than once; ids must be unique, and an element without an id gets e<index>`,
      )
    byId.set(id, item)
  }

  for (const item of items)
    for (const child of childrenOf(item)) {
      const ctx = elementContext(owner(item.element))
      const parent = parents.get(child)

      if (!byId.has(child))
        ctx.fail("children", `refers to ${JSON.stringify(child)}, but no element has that id`)
      if (parent !== undefined)
        ctx.fail(
          "children",
          `refers to ${JSON.stringify(child)}, which is already inside ${JSON.stringify(parent)}; an element can be placed once`,
        )
      parents.set(child, item.element.id)
    }

  const reached = new Set<Placed>()
  let level = items.filter(({ element }) => !parents.has(element.id))

  for (let depth = 1; level.length > 0; depth += 1) {
    if (depth > GENUI_LIMITS.depth)
      elementContext(owner(level[0]!.element)).fail(
        "depth",
        `is ${depth}, over the nesting limit of ${GENUI_LIMITS.depth}`,
      )
    for (const item of level) reached.add(item)
    level = level.flatMap((item) => childrenOf(item).map((child) => byId.get(child)!))
  }
  const looped = items.find((item) => !reached.has(item))

  if (looped)
    elementContext(owner(looped.element)).fail(
      "children",
      "form a loop; containers cannot nest in themselves",
    )
}

function checkSize(surface: GenuiSurface): void {
  const bytes = Buffer.byteLength(JSON.stringify(surface))

  if (bytes > GENUI_LIMITS.surfaceBytes)
    throw new Error(
      `The interface is ${bytes} bytes of JSON, over the ${GENUI_LIMITS.surfaceBytes} byte limit; show less data`,
    )
}

export function readSurface(params: Raw, registry: Registry, mode: SurfaceMode): GenuiSurface {
  const ctx = elementContext("Arguments")
  const title = optionalText(params, "title", ctx)
  const question = mode === "ask" ? requiredText(params, "question", ctx) : undefined
  const submitLabel = mode === "ask" ? optionalText(params, "submitLabel", ctx) : undefined
  const items = requiredList(params, "elements", { min: 1, max: GENUI_LIMITS.elements }, ctx).map(
    (raw, index) => readElement(raw, index, registry, mode),
  )

  if (mode === "ask" && !items.some(({ component }) => component.category === "input"))
    ctx.fail(
      "elements",
      `must include at least one input component: ${[...registry.values()]
        .filter(({ category }) => category === "input")
        .map(({ type }) => type)
        .join(", ")}`,
    )
  checkTree(items)
  const surface: GenuiSurface = {
    version: GENUI_VERSION,
    ...(title ? { title } : {}),
    ...(question ? { question } : {}),
    ...(submitLabel ? { submitLabel } : {}),
    elements: items.map(({ element }) => element as GenuiElement),
  }

  checkSize(surface)
  return surface
}

export async function resolveMedia(
  surface: GenuiSurface,
  registry: Registry,
): Promise<GenuiSurface> {
  const elements = await Promise.all(
    placed(surface, registry).map(async ({ component, element }) => {
      if (component.category !== "media") return element
      const { source } = element as GenuiMediaElement

      return {
        ...element,
        source: await verifyMedia(source, component.media, elementContext(owner(element))),
      }
    }),
  )
  const resolved = { ...surface, elements: elements as GenuiElement[] }

  checkSize(resolved)
  return resolved
}

export function summarize(surface: GenuiSurface, registry: Registry): string {
  return placed(surface, registry)
    .map(({ component, element }) => `- ${component.summary(element as never)}`)
    .join("\n")
}
