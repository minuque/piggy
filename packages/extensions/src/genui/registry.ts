import { GENUI_LIMITS } from "@piggy/protocol/source"

import type { GenuiComponent } from "./component.ts"
import { chart } from "./components/chart.ts"
import { choice } from "./components/choice.ts"
import { image } from "./components/image.ts"
import { input } from "./components/input.ts"
import { group, row, tabs } from "./components/layout.ts"
import { stat } from "./components/stat.ts"
import { svg } from "./components/svg.ts"
import { table } from "./components/table.ts"
import { text } from "./components/text.ts"
import { mediaSourceSchema } from "./media.ts"

export const COMPONENTS: readonly GenuiComponent[] = [
  text,
  stat,
  table,
  chart,
  image,
  svg,
  row,
  group,
  tabs,
  choice,
  input,
]

export type Registry = ReadonlyMap<string, GenuiComponent>

export function createRegistry(components: readonly GenuiComponent[]): Registry {
  return new Map(components.map((component) => [component.type, component]))
}

export function componentProperties(component: GenuiComponent): Record<string, unknown> {
  return {
    ...component.properties,
    ...(component.category === "media" ? { source: mediaSourceSchema } : {}),
  }
}

function elementSchema(component: GenuiComponent) {
  const media = component.category === "media"

  return {
    type: "object",
    description: component.description,
    properties: {
      type: { type: "string", enum: [component.type] },
      id: { type: "string", description: "Needed when a container or an answer refers to it" },
      alt: { type: "string", description: "Short name of the content, for text-only readers" },
      ...componentProperties(component),
    },
    required: ["type", ...(media ? ["alt", "source"] : []), ...component.required],
  }
}

export function elementsSchema(components: readonly GenuiComponent[]) {
  return {
    type: "array",
    minItems: 1,
    maxItems: GENUI_LIMITS.elements,
    description:
      "Flat list. Containers name their children by id; every other element is stacked in order.",
    items: { anyOf: components.map(elementSchema) },
  }
}

export function componentList(components: readonly GenuiComponent[]): string {
  return components
    .map(({ type, category, description }) => `- ${type} (${category}): ${description}`)
    .join("\n")
}
