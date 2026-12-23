import type { ModelMetadata, ModelRef } from "@piggy/protocol"
import { GatewayError } from "../core/runtime-types.js"

const MODEL_NAME_MAX = 256
const invalid = (message: string) => new GatewayError("invalid_request", message)

export function resolveModel(
  value: unknown,
  models: readonly ModelMetadata[],
  preferredProvider?: string,
): ModelRef {
  const wanted = typeof value === "string" ? value.trim() : ""

  if (!wanted || wanted.length > MODEL_NAME_MAX)
    throw invalid(`model must have 1 to ${MODEL_NAME_MAX} characters`)
  const matches = models.filter(
    (item) => `${item.provider}/${item.id}` === wanted || item.id === wanted,
  )
  const match =
    matches.find((item) => `${item.provider}/${item.id}` === wanted) ??
    matches.find((item) => item.provider === preferredProvider) ??
    (matches.length === 1 ? matches[0] : undefined)

  if (match) return { provider: match.provider, id: match.id }
  throw invalid(
    matches.length
      ? `Model ${wanted} is offered by ${matches.map((item) => item.provider).join(", ")}; use provider/id`
      : `Model ${wanted} is not available`,
  )
}
