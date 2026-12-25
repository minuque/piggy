import type { GenuiText } from "@piggy/protocol/source"

import { named, requiredText, type DisplayComponent } from "../component.ts"

export const text: DisplayComponent<GenuiText> = {
  type: "text",
  category: "display",
  description: "Markdown text",
  properties: { text: { type: "string", description: "Markdown" } },
  required: ["text"],
  normalize: (raw, ctx) => ({ text: requiredText(raw, "text", ctx) }),
  summary: (element) => named("text", element.text),
}
