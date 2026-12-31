import type { GenuiSvg } from "@piggy/protocol/source"

import { named, requiredText, type DisplayComponent } from "../component.ts"

const OPENING_TAG = /^<svg\b(?:[^>"']|"[^"]*"|'[^']*')*>/
const VIEW_BOX = /\sviewBox\s*=/

export const svg: DisplayComponent<GenuiSvg> = {
  type: "svg",
  category: "display",
  description:
    "Vector drawing for flows, structures and other pictures no other component covers; use chart for plain data. Its layout is checked and it may come back for a redraw",
  properties: {
    svg: {
      type: "string",
      description: [
        "One complete <svg> element.",
        'Start with <svg viewBox="0 0 680 H">: 680 is the width of the conversation, and H is as tall as the content needs.',
        "Text does not wrap: size every box to its text, about 1em per CJK character and 0.6em per Latin letter plus 12 on each side, or split it into <text> lines. Use font-size 14, never below 12.",
        "The page can be light or dark, so take every color from these variables: --background, --foreground, --muted (secondary text), --surface (box fill), --border, --accent, --accent-surface, --success, --warning, --danger. Fills default to --foreground; give lines fill=none.",
        "Leave the canvas without a background, title or frame. No scripts, HTML, filters, patterns, animation or bitmaps.",
      ].join(" "),
    },
    alt: { type: "string", description: "What the drawing shows, in a few words" },
  },
  required: ["svg", "alt"],
  normalize(raw, ctx) {
    requiredText(raw, "alt", ctx)
    const source = requiredText(raw, "svg", ctx).trim()
    const opening = OPENING_TAG.exec(source)?.[0]

    if (!opening || !source.endsWith("</svg>"))
      return ctx.fail("svg", "must be one complete <svg>...</svg> element and nothing else")
    if (!VIEW_BOX.test(opening)) return ctx.fail("svg", "needs a viewBox on its root element")
    return { svg: source }
  },
  summary: ({ alt }) => named("drawing", alt),
}
