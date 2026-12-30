import type { ProviderProbeInput, ProviderProbeResult } from "@piggy/protocol"

const PROBE_TIMEOUT_MS = 15_000
const PROBE_MAX_BYTES = 8 * 1024 * 1024
const AUTH_HEADERS = new Set(["authorization", "x-api-key", "x-goog-api-key", "api-key"])

type ProbeRequest = {
  url: URL
  headers: Headers
}

export type ProbeLimits = { timeoutMs?: number; maxBytes?: number }

export function hasAuthHeader(headers: ProviderProbeInput["headers"]): boolean {
  return Object.keys(headers ?? {}).some((name) => AUTH_HEADERS.has(name.trim().toLowerCase()))
}

export async function probeModels(
  input: ProviderProbeInput,
  limits: ProbeLimits = {},
): Promise<ProviderProbeResult> {
  if (!PROBE_APIS.has(input.api)) return { ok: false, reason: "unsupported" }

  try {
    const request = probeRequest(input)

    if (!request) return { ok: false, reason: "invalid_url" }

    const response = await fetch(request.url, {
      headers: request.headers,
      redirect: "error",
      signal: AbortSignal.timeout(limits.timeoutMs ?? PROBE_TIMEOUT_MS),
    })

    if (!response.ok) {
      await response.body?.cancel()
      const reason = response.status === 401 || response.status === 403 ? "auth" : "http"
      return { ok: false, reason, status: response.status }
    }

    const text = await readLimited(response, limits.maxBytes ?? PROBE_MAX_BYTES)

    if (text === undefined) return { ok: false, reason: "bad_response" }

    const models = modelIdsOf(JSON.parse(text), input.api === "google-generative-ai")
    return models ? { ok: true, models } : { ok: false, reason: "bad_response" }
  } catch (error) {
    const name = error instanceof Error ? error.name : ""

    if (name === "TimeoutError") return { ok: false, reason: "timeout" }
    if (name === "SyntaxError") return { ok: false, reason: "bad_response" }
    return { ok: false, reason: "network" }
  }
}

async function readLimited(response: Response, maxBytes: number): Promise<string | undefined> {
  if (!response.body) return ""
  const chunks: Uint8Array[] = []
  let size = 0

  for await (const chunk of response.body) {
    size += chunk.byteLength

    if (size > maxBytes) return undefined
    chunks.push(chunk)
  }

  return Buffer.concat(chunks).toString("utf-8")
}

const PROBE_APIS = new Set([
  "openai-completions",
  "openai-responses",
  "anthropic-messages",
  "google-generative-ai",
  "mistral-conversations",
])

function probeRequest(input: ProviderProbeInput): ProbeRequest | undefined {
  let url: URL

  try {
    url = new URL(input.baseUrl.trim())
  } catch {
    return undefined
  }

  if ((url.protocol !== "http:" && url.protocol !== "https:") || url.username || url.password) {
    return undefined
  }

  const anthropic = input.api === "anthropic-messages"
  const google = input.api === "google-generative-ai"
  const path = url.pathname.replace(/\/+$/, "")
  const needsVersion =
    (anthropic || input.api === "mistral-conversations") && !/\/v1$/.test(path)
  url.pathname = `${path}${needsVersion ? "/v1" : ""}/models`

  const headers = new Headers({ accept: "application/json" })
  const key = input.apiKey?.trim()

  if (anthropic) {
    headers.set("anthropic-version", "2023-06-01")
    url.searchParams.set("limit", "1000")
  }

  if (google) url.searchParams.set("pageSize", "1000")

  if (key) {
    if (google) headers.set("x-goog-api-key", key)
    else if (anthropic) headers.set("x-api-key", key)

    if (input.authHeader || (!anthropic && !google)) headers.set("authorization", `Bearer ${key}`)
  }

  if (hasAuthHeader(input.headers)) {
    for (const name of AUTH_HEADERS) headers.delete(name)
  }

  for (const [name, value] of Object.entries(input.headers ?? {})) headers.set(name, value)

  return { url, headers }
}

function modelIdsOf(payload: unknown, google: boolean): string[] | undefined {
  const record = (payload ?? {}) as { data?: unknown; models?: unknown }
  const list = Array.isArray(record.data)
    ? record.data
    : Array.isArray(record.models)
      ? record.models
      : undefined

  if (!list) return undefined

  const ids = list.flatMap((item: unknown) => {
    const { id, name } = (item ?? {}) as { id?: unknown; name?: unknown }
    const value = (typeof id === "string" ? id : typeof name === "string" ? name : "").trim()
    const trimmed = google ? value.replace(/^models\//, "") : value
    return trimmed ? [trimmed] : []
  })

  return [...new Set(ids)].sort()
}
