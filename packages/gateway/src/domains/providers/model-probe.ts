import type { ProviderProbeInput, ProviderProbeResult } from "@piggy/protocol"

const PROBE_TIMEOUT_MS = 15_000

type ProbeRequest = {
  url: URL
  headers: Record<string, string>
}

export async function probeModels(input: ProviderProbeInput): Promise<ProviderProbeResult> {
  if (!PROBE_APIS.has(input.api)) return { ok: false, reason: "unsupported" }

  const request = probeRequest(input)

  if (!request) return { ok: false, reason: "invalid_url" }

  try {
    const response = await fetch(request.url, {
      headers: request.headers,
      redirect: "error",
      signal: AbortSignal.timeout(PROBE_TIMEOUT_MS),
    })

    if (!response.ok) {
      await response.body?.cancel()
      const reason = response.status === 401 || response.status === 403 ? "auth" : "http"
      return { ok: false, reason, status: response.status }
    }

    const models = modelIdsOf(await response.json())
    return models ? { ok: true, models } : { ok: false, reason: "bad_response" }
  } catch (error) {
    const name = error instanceof Error ? error.name : ""

    if (name === "TimeoutError") return { ok: false, reason: "timeout" }
    if (name === "SyntaxError") return { ok: false, reason: "bad_response" }
    return { ok: false, reason: "network" }
  }
}

const PROBE_APIS = new Set([
  "openai-completions",
  "openai-responses",
  "anthropic-messages",
  "google-generative-ai",
  "mistral-conversations",
])

function probeRequest(input: ProviderProbeInput): ProbeRequest | undefined {
  const base = input.baseUrl.trim().replace(/\/+$/, "")
  const anthropic = input.api === "anthropic-messages"
  const versioned = /\/v1$/.test(base)
  const needsVersion = anthropic || (input.api === "mistral-conversations" && !versioned)
  let url: URL

  try {
    url = new URL(`${base}${needsVersion && !versioned ? "/v1" : ""}/models`)
  } catch {
    return undefined
  }

  if ((url.protocol !== "http:" && url.protocol !== "https:") || url.username || url.password) {
    return undefined
  }

  const headers: Record<string, string> = { accept: "application/json" }
  const key = input.apiKey?.trim()

  if (anthropic) {
    headers["anthropic-version"] = "2023-06-01"
    url.searchParams.set("limit", "1000")
  }

  if (input.api === "google-generative-ai") url.searchParams.set("pageSize", "1000")

  if (key) {
    if (input.api === "google-generative-ai") headers["x-goog-api-key"] = key
    else if (anthropic) headers["x-api-key"] = key

    if (input.authHeader || (!anthropic && input.api !== "google-generative-ai")) {
      headers.authorization = `Bearer ${key}`
    }
  }

  return { url, headers: { ...headers, ...input.headers } }
}

function modelIdsOf(payload: unknown): string[] | undefined {
  const record = (payload ?? {}) as { data?: unknown; models?: unknown }
  const list = Array.isArray(record.data)
    ? record.data
    : Array.isArray(record.models)
      ? record.models
      : undefined

  if (!list) return undefined

  const ids = list.flatMap((item: unknown) => {
    const { id, name } = (item ?? {}) as { id?: unknown; name?: unknown }
    const value = typeof id === "string" ? id : typeof name === "string" ? name : ""
    const trimmed = value.replace(/^models\//, "").trim()
    return trimmed ? [trimmed] : []
  })

  return [...new Set(ids)].sort()
}
