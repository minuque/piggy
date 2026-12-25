import type { GenuiInput } from "@piggy/protocol/source"

import {
  named,
  optionalFlag,
  optionalText,
  requiredText,
  type InputComponent,
} from "../component.ts"

export const input: InputComponent<GenuiInput> = {
  type: "input",
  category: "input",
  description: "Free text field; optional unless required is true",
  properties: {
    label: { type: "string" },
    placeholder: { type: "string" },
    multiline: { type: "boolean" },
    required: { type: "boolean", description: "Defaults to false" },
  },
  required: ["label"],
  normalize(raw, ctx) {
    const placeholder = optionalText(raw, "placeholder", ctx)
    const multiline = optionalFlag(raw, "multiline", ctx)

    return {
      label: requiredText(raw, "label", ctx),
      ...(placeholder ? { placeholder } : {}),
      ...(multiline === undefined ? {} : { multiline }),
      required: optionalFlag(raw, "required", ctx) ?? false,
    }
  },
  accept: (_element, value) =>
    value.kind === "text" && typeof value.text === "string" && value.text.trim()
      ? { kind: "text", text: value.text }
      : undefined,
  answer: (value) => (value.kind === "text" ? value.text : ""),
  summary: ({ label }) => named("input", label),
}
