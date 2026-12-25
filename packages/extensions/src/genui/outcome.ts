import type { GenuiOutcome, GenuiReply, GenuiSurface, GenuiValue } from "@piggy/protocol/source"

import { isRecord } from "./component.ts"
import type { Registry } from "./registry.ts"
import { placed } from "./surface.ts"

const NO_ANSWER = "Do not assume an answer, and do not treat this as approval."

function inputs(surface: GenuiSurface, registry: Registry) {
  return placed(surface, registry).flatMap(({ component, element }) =>
    component.category === "input"
      ? [{ component, element: element as Parameters<typeof component.accept>[0] }]
      : [],
  )
}

export function cleanOutcome(
  outcome: GenuiReply,
  surface: GenuiSurface,
  registry: Registry,
): GenuiReply {
  if (outcome.status !== "submitted") return outcome
  const given = new Map(Object.entries(outcome.values))
  const values = inputs(surface, registry).flatMap(
    ({ component, element }): [string, GenuiValue][] => {
      const value = given.get(element.id)
      const accepted = isRecord(value) ? component.accept(element, value) : undefined
      return accepted ? [[element.id, accepted]] : []
    },
  )

  return { status: "submitted", values: Object.fromEntries(values) }
}

export function outcomeText(
  outcome: GenuiOutcome,
  surface: GenuiSurface,
  registry: Registry,
): string {
  switch (outcome.status) {
    case "submitted": {
      const values = new Map(Object.entries(outcome.values))
      return inputs(surface, registry)
        .map(({ component, element }) => {
          const value = values.get(element.id)
          return `${element.label}: ${value ? component.answer(value) : "(not answered)"}`
        })
        .join("\n")
    }
    case "declined":
      return `The user skipped this form without answering. ${NO_ANSWER}`
    case "interrupted":
      return `This form was interrupted before the user answered. ${NO_ANSWER}`
    case "replied":
      return `The user did not submit the form and replied with this message instead:\n\n${outcome.text}`
  }
}
