import { GENUI_LIMITS, type GenuiCell, type GenuiTable } from "@piggy/protocol/source"

import {
  count,
  describe,
  named,
  optionalEnum,
  requiredList,
  requiredRecords,
  requiredText,
  type DisplayComponent,
} from "../component.ts"

const ALIGNS = ["start", "end"] as const

function isCell(value: unknown): value is GenuiCell {
  return (
    value === null ||
    typeof value === "string" ||
    typeof value === "boolean" ||
    (typeof value === "number" && Number.isFinite(value))
  )
}

export const table: DisplayComponent<GenuiTable> = {
  type: "table",
  category: "display",
  description: `Table, at most ${GENUI_LIMITS.tableColumns} columns and ${GENUI_LIMITS.tableRows} rows; the user can sort it`,
  properties: {
    columns: {
      type: "array",
      minItems: 1,
      maxItems: GENUI_LIMITS.tableColumns,
      items: {
        type: "object",
        properties: {
          label: { type: "string" },
          align: { type: "string", enum: ALIGNS, description: 'Use "end" for numbers' },
        },
        required: ["label"],
      },
    },
    rows: {
      type: "array",
      maxItems: GENUI_LIMITS.tableRows,
      description: "Each row has exactly one cell per column",
      items: { type: "array", items: { type: ["string", "number", "boolean", "null"] } },
    },
  },
  required: ["columns", "rows"],
  normalize(raw, ctx) {
    const columns = requiredRecords(
      raw,
      "columns",
      { min: 1, max: GENUI_LIMITS.tableColumns, fields: ["label", "align"] },
      ctx,
    ).map((column) => {
      const align = optionalEnum(column.raw, "align", ALIGNS, column.ctx)
      return { label: requiredText(column.raw, "label", column.ctx), ...(align ? { align } : {}) }
    })
    const rows = requiredList(raw, "rows", { min: 0, max: GENUI_LIMITS.tableRows }, ctx).map(
      (row, index) => {
        if (!Array.isArray(row))
          return ctx.fail(`rows[${index}]`, `must be an array, got ${describe(row)}`)
        if (row.length !== columns.length)
          return ctx.fail(
            `rows[${index}]`,
            `has ${count(row.length, "cell")} but there are ${count(columns.length, "column")}`,
          )
        return row.map((cell: unknown, at) =>
          isCell(cell)
            ? cell
            : ctx.fail(
                `rows[${index}][${at}]`,
                "must be a string, a finite number, a boolean or null",
              ),
        )
      },
    )

    return { columns, rows }
  },
  summary: ({ alt, columns, rows }) =>
    `${named("table", alt)}: ${count(columns.length, "column")} × ${count(rows.length, "row")}`,
}
