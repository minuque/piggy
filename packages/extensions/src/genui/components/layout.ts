import {
  GENUI_LIMITS,
  type GenuiGroup,
  type GenuiRow,
  type GenuiTabs,
} from "@piggy/protocol/source"

import {
  count,
  named,
  optionalText,
  requiredRecords,
  requiredText,
  requiredTexts,
  type LayoutComponent,
} from "../component.ts"

const childrenSchema = {
  type: "array",
  minItems: 1,
  items: { type: "string" },
  description: "Ids of the elements inside, in order",
}

export const row: LayoutComponent<GenuiRow> = {
  type: "row",
  category: "layout",
  description: "Places its children side by side in equal widths",
  properties: { children: childrenSchema },
  required: ["children"],
  normalize: (raw, ctx) => ({ children: requiredTexts(raw, "children", { min: 1 }, ctx) }),
  children: (element) => element.children,
  summary: ({ children }) => `row: ${count(children.length, "element")}`,
}

export const group: LayoutComponent<GenuiGroup> = {
  type: "group",
  category: "layout",
  description: "Section with an optional title above its children",
  properties: { title: { type: "string" }, children: childrenSchema },
  required: ["children"],
  normalize(raw, ctx) {
    const title = optionalText(raw, "title", ctx)
    return {
      ...(title ? { title } : {}),
      children: requiredTexts(raw, "children", { min: 1 }, ctx),
    }
  },
  children: (element) => element.children,
  summary: ({ title, children }) =>
    `${named("group", title)}: ${count(children.length, "element")}`,
}

export const tabs: LayoutComponent<GenuiTabs> = {
  type: "tabs",
  category: "layout",
  description: `${GENUI_LIMITS.tabsMin}-${GENUI_LIMITS.tabsMax} tabs, each with its own children`,
  properties: {
    tabs: {
      type: "array",
      minItems: GENUI_LIMITS.tabsMin,
      maxItems: GENUI_LIMITS.tabsMax,
      items: {
        type: "object",
        properties: { label: { type: "string" }, children: childrenSchema },
        required: ["label", "children"],
      },
    },
  },
  required: ["tabs"],
  normalize: (raw, ctx) => ({
    tabs: requiredRecords(
      raw,
      "tabs",
      { min: GENUI_LIMITS.tabsMin, max: GENUI_LIMITS.tabsMax, fields: ["label", "children"] },
      ctx,
    ).map((tab) => ({
      label: requiredText(tab.raw, "label", tab.ctx),
      children: requiredTexts(tab.raw, "children", { min: 1 }, tab.ctx),
    })),
  }),
  children: (element) => element.tabs.flatMap((tab) => tab.children),
  summary: (element) => `tabs: ${element.tabs.map((tab) => tab.label).join(", ")}`,
}
