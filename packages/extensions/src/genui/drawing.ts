import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import type { GenuiSurface, GenuiSvg } from "@piggy/protocol/source"

import { callHost } from "../host-call.ts"
import { elementContext } from "./component.ts"

const MAX_REDRAWS = 2

const HOST = { label: "Drawing check", unavailable: "The piggy desktop window is not connected" }

export interface Checked {
  surface: GenuiSurface
  redraw?: string
  notes: string[]
}

export function drawingChecker(events: ExtensionAPI["events"]) {
  let redraws = 0

  async function inspect(drawing: GenuiSvg, sessionId: string, signal: AbortSignal | undefined) {
    try {
      return await callHost<"svg.check">(
        events,
        { op: "svg.check", sessionId, svg: drawing.svg },
        { ...HOST, signal },
      )
    } catch (error) {
      signal?.throwIfAborted()
      if (error instanceof Error) return undefined
      throw error
    }
  }

  return {
    reset() {
      redraws = 0
    },
    async check(
      surface: GenuiSurface,
      sessionId: string,
      signal: AbortSignal | undefined,
    ): Promise<Checked> {
      const drawings = surface.elements.filter((element) => element.type === "svg")

      if (drawings.length === 0) return { surface, notes: [] }
      const reports = new Map(
        await Promise.all(
          drawings.map(
            async (drawing) => [drawing.id, await inspect(drawing, sessionId, signal)] as const,
          ),
        ),
      )
      const problems = drawings.flatMap(({ id }) =>
        (reports.get(id)?.layout ?? []).map((problem) => `- ${JSON.stringify(id)}: ${problem}`),
      )

      for (const { id } of drawings) {
        const invalid = reports.get(id)?.invalid ?? []

        if (invalid.length > 0)
          elementContext(`Element ${JSON.stringify(id)} (svg)`).fail(
            "svg",
            `cannot be drawn: ${invalid.join("; ")}`,
          )
      }
      if (problems.length > 0 && redraws < MAX_REDRAWS) {
        redraws += 1
        return { surface, redraw: problems.join("\n"), notes: [] }
      }
      redraws = 0
      return {
        surface: {
          ...surface,
          elements: surface.elements.map((element) => {
            if (element.type !== "svg") return element
            const report = reports.get(element.id)

            if (!report) return { ...element, check: "skipped" as const }
            return report.layout?.length ? { ...element, check: "failed" as const } : element
          }),
        },
        notes: [
          ...(problems.length > 0
            ? [`The drawing is shown with these layout problems left:\n${problems.join("\n")}`]
            : []),
          ...(drawings.some(({ id }) => !reports.get(id))
            ? ["The layout of the drawing could not be checked."]
            : []),
        ],
      }
    },
  }
}
