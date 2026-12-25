import { GENUI_LIMITS, type GenuiChoice } from "@piggy/protocol/source"

import {
  count,
  named,
  optionalFlag,
  optionalText,
  requiredRecords,
  requiredText,
  type InputComponent,
} from "../component.ts"

export const choice: InputComponent<GenuiChoice> = {
  type: "choice",
  category: "input",
  description: `Pick one of ${GENUI_LIMITS.choiceOptionsMin}-${GENUI_LIMITS.choiceOptionsMax} options, or several with multiple; required unless required is false`,
  properties: {
    label: { type: "string", description: "What is being chosen" },
    options: {
      type: "array",
      minItems: GENUI_LIMITS.choiceOptionsMin,
      maxItems: GENUI_LIMITS.choiceOptionsMax,
      items: {
        type: "object",
        properties: {
          label: { type: "string", description: "Short and unique in this choice" },
          description: { type: "string" },
        },
        required: ["label"],
      },
    },
    multiple: { type: "boolean" },
    required: { type: "boolean", description: "Defaults to true" },
  },
  required: ["label", "options"],
  normalize(raw, ctx) {
    const seen = new Set<string>()
    const options = requiredRecords(
      raw,
      "options",
      {
        min: GENUI_LIMITS.choiceOptionsMin,
        max: GENUI_LIMITS.choiceOptionsMax,
        fields: ["label", "description"],
      },
      ctx,
    ).map((option) => {
      const label = requiredText(option.raw, "label", option.ctx)
      const description = optionalText(option.raw, "description", option.ctx)

      if (seen.has(label))
        option.ctx.fail("label", `${JSON.stringify(label)} is used by more than one option`)
      seen.add(label)
      return { label, ...(description ? { description } : {}) }
    })
    const multiple = optionalFlag(raw, "multiple", ctx)

    return {
      label: requiredText(raw, "label", ctx),
      options,
      ...(multiple === undefined ? {} : { multiple }),
      required: optionalFlag(raw, "required", ctx) ?? true,
    }
  },
  accept({ options, multiple }, value) {
    if (value.kind !== "choice" || !Array.isArray(value.selected)) return undefined
    const known = new Set(options.map((option) => option.label))
    const selected = [...new Set(value.selected as unknown[])].filter(
      (item): item is string => typeof item === "string" && known.has(item),
    )

    if (!selected.length) return undefined
    return { kind: "choice", selected: multiple ? selected : selected.slice(0, 1) }
  },
  answer: (value) => (value.kind === "choice" ? value.selected.join(", ") : ""),
  summary: ({ label, options }) => `${named("choice", label)}: ${count(options.length, "option")}`,
}
