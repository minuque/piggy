import type { GenuiStat, GenuiTone } from "@piggy/protocol/source"

import {
  named,
  optionalEnum,
  optionalText,
  requiredText,
  type DisplayComponent,
} from "../component.ts"

const TONES: readonly GenuiTone[] = ["default", "info", "success", "warning", "danger"]

export const stat: DisplayComponent<GenuiStat> = {
  type: "stat",
  category: "display",
  description: "One key number with a label; put several in a row",
  properties: {
    label: { type: "string" },
    value: { type: "string", description: 'Formatted value, e.g. "128 ms"' },
    delta: { type: "string", description: 'Change against a baseline, e.g. "-12%"' },
    tone: { type: "string", enum: TONES },
  },
  required: ["label", "value"],
  normalize(raw, ctx) {
    const delta = optionalText(raw, "delta", ctx)
    const tone = optionalEnum(raw, "tone", TONES, ctx)

    return {
      label: requiredText(raw, "label", ctx),
      value: requiredText(raw, "value", ctx),
      ...(delta ? { delta } : {}),
      ...(tone ? { tone } : {}),
    }
  },
  summary: ({ label, value }) => `${named("stat", label)}: ${value}`,
}
