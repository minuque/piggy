import { GENUI_LIMITS, type GenuiChart, type GenuiChartSeries } from "@piggy/protocol/source"

import {
  count,
  named,
  optionalEnum,
  optionalFlag,
  optionalText,
  requiredList,
  requiredRecords,
  requiredText,
  requiredTexts,
  type DisplayComponent,
  type ElementContext,
} from "../component.ts"

const KINDS = ["bar", "line", "pie"] as const

function checkPie(
  labels: readonly string[],
  series: readonly GenuiChartSeries[],
  ctx: ElementContext,
): void {
  if (series.length !== GENUI_LIMITS.pieSeries)
    ctx.fail(
      "series",
      `must have exactly ${GENUI_LIMITS.pieSeries} item for a pie chart, got ${series.length}`,
    )
  if (labels.length > GENUI_LIMITS.pieSlices)
    ctx.fail(
      "labels",
      `must have at most ${GENUI_LIMITS.pieSlices} items for a pie chart, got ${labels.length}`,
    )
  const values = series[0]!.values

  values.forEach((value, index) => {
    if (value === null || value < 0)
      ctx.fail(`series[0].values[${index}]`, `must be zero or more in a pie chart, got ${value}`)
  })
  if (!values.some((value) => value !== null && value > 0))
    ctx.fail("series[0].values", "must add up to more than zero in a pie chart")
}

export const chart: DisplayComponent<GenuiChart> = {
  type: "chart",
  category: "display",
  description: `Bar, line or pie chart, at most ${GENUI_LIMITS.chartLabels} labels and ${GENUI_LIMITS.chartSeries} series; a pie takes 1 series and at most ${GENUI_LIMITS.pieSlices} slices`,
  properties: {
    kind: { type: "string", enum: KINDS },
    labels: {
      type: "array",
      minItems: 1,
      maxItems: GENUI_LIMITS.chartLabels,
      items: { type: "string" },
      description: "Categories on the x axis, or pie slices",
    },
    series: {
      type: "array",
      minItems: 1,
      maxItems: GENUI_LIMITS.chartSeries,
      items: {
        type: "object",
        properties: {
          name: { type: "string" },
          values: {
            type: "array",
            items: { type: ["number", "null"] },
            description: "One value per label; null leaves a gap",
          },
        },
        required: ["name", "values"],
      },
    },
    stacked: { type: "boolean", description: "Stack the series" },
    unit: { type: "string", description: 'Unit of the values, e.g. "ms"' },
  },
  required: ["kind", "labels", "series"],
  normalize(raw, ctx) {
    const kind =
      optionalEnum(raw, "kind", KINDS, ctx) ??
      ctx.fail("kind", `is required; use ${KINDS.join(", ")}`)
    const labels = requiredTexts(raw, "labels", { min: 1, max: GENUI_LIMITS.chartLabels }, ctx)
    const series = requiredRecords(
      raw,
      "series",
      { min: 1, max: GENUI_LIMITS.chartSeries, fields: ["name", "values"] },
      ctx,
    ).map((item) => {
      const values = requiredList(item.raw, "values", { min: 0 }, item.ctx).map((value, index) =>
        value === null || (typeof value === "number" && Number.isFinite(value))
          ? value
          : item.ctx.fail(`values[${index}]`, "must be a finite number or null"),
      )

      if (values.length !== labels.length)
        item.ctx.fail(
          "values",
          `has ${count(values.length, "value")} but there are ${count(labels.length, "label")}`,
        )
      return { name: requiredText(item.raw, "name", item.ctx), values }
    })
    const stacked = optionalFlag(raw, "stacked", ctx)
    const unit = optionalText(raw, "unit", ctx)

    if (kind === "pie") checkPie(labels, series, ctx)
    return {
      kind,
      labels,
      series,
      ...(stacked === undefined ? {} : { stacked }),
      ...(unit ? { unit } : {}),
    }
  },
  summary: ({ alt, kind, labels, series }) =>
    `${named(`${kind} chart`, alt)}: ${count(labels.length, "label")} × ${series.length} series`,
}
