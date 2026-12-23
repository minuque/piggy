import { createHash } from "node:crypto"
import { readFileSync } from "node:fs"
import { piggyHomeFile, writeJsonAtomic } from "../../infra/piggy-file.js"
import type { ModelPrice, PriceTier } from "./types.js"

export const MODELS_DEV_URL = "https://models.dev/api.json"
export const MODELS_DEV_TTL_MS = 24 * 60 * 60 * 1000
export const MODELS_DEV_TIMEOUT_MS = 10_000

export interface ModelsDevCache {
  updatedAt: number
  models: Record<string, ModelPrice>
}

export const BUILTIN_FALLBACK_PRICES: Record<string, ModelPrice> = {
  "anthropic/claude-opus-4-6": { input: 5, output: 25, cacheRead: 0.5, cacheWrite: 6.25 },
  "anthropic/claude-opus-4-5": { input: 5, output: 25, cacheRead: 0.5, cacheWrite: 6.25 },
  "anthropic/claude-opus-4-1": { input: 15, output: 75, cacheRead: 1.5, cacheWrite: 18.75 },
  "anthropic/claude-opus-4": { input: 15, output: 75, cacheRead: 1.5, cacheWrite: 18.75 },
  "anthropic/claude-sonnet-4-6": { input: 3, output: 15, cacheRead: 0.3, cacheWrite: 3.75 },
  "anthropic/claude-sonnet-4-5": {
    input: 3,
    output: 15,
    cacheRead: 0.3,
    cacheWrite: 3.75,
    tiers: [
      { inputTokensAbove: 200_000, input: 6, output: 22.5, cacheRead: 0.6, cacheWrite: 7.5 },
    ],
  },
  "anthropic/claude-sonnet-4": {
    input: 3,
    output: 15,
    cacheRead: 0.3,
    cacheWrite: 3.75,
    tiers: [
      { inputTokensAbove: 200_000, input: 6, output: 22.5, cacheRead: 0.6, cacheWrite: 7.5 },
    ],
  },
  "anthropic/claude-3-7-sonnet": { input: 3, output: 15, cacheRead: 0.3, cacheWrite: 3.75 },
  "anthropic/claude-3-5-sonnet": { input: 3, output: 15, cacheRead: 0.3, cacheWrite: 3.75 },
  "anthropic/claude-haiku-4-5": { input: 1, output: 5, cacheRead: 0.1, cacheWrite: 1.25 },
  "anthropic/claude-3-5-haiku": { input: 0.8, output: 4, cacheRead: 0.08, cacheWrite: 1 },
  "openai/gpt-5": { input: 1.25, output: 10, cacheRead: 0.125, cacheWrite: 0 },
  "openai/gpt-5-mini": { input: 0.25, output: 2, cacheRead: 0.025, cacheWrite: 0 },
  "openai/gpt-5-nano": { input: 0.05, output: 0.4, cacheRead: 0.005, cacheWrite: 0 },
  "openai/gpt-4.1": { input: 2, output: 8, cacheRead: 0.5, cacheWrite: 0 },
  "openai/gpt-4.1-mini": { input: 0.4, output: 1.6, cacheRead: 0.1, cacheWrite: 0 },
  "openai/gpt-4.1-nano": { input: 0.1, output: 0.4, cacheRead: 0.025, cacheWrite: 0 },
  "openai/gpt-4o": { input: 2.5, output: 10, cacheRead: 1.25, cacheWrite: 0 },
  "openai/gpt-4o-mini": { input: 0.15, output: 0.6, cacheRead: 0.075, cacheWrite: 0 },
  "openai/o3": { input: 2, output: 8, cacheRead: 0.5, cacheWrite: 0 },
  "openai/o3-mini": { input: 1.1, output: 4.4, cacheRead: 0.55, cacheWrite: 0 },
  "openai/o4-mini": { input: 1.1, output: 4.4, cacheRead: 0.275, cacheWrite: 0 },
  "openai/o1": { input: 15, output: 60, cacheRead: 7.5, cacheWrite: 0 },
  "openai/codex-mini": { input: 1.5, output: 6, cacheRead: 0.375, cacheWrite: 0 },
  "google/gemini-2.5-pro": {
    input: 1.25,
    output: 10,
    cacheRead: 0.3125,
    cacheWrite: 0,
    tiers: [
      { inputTokensAbove: 200_000, input: 2.5, output: 15, cacheRead: 0.625, cacheWrite: 0 },
    ],
  },
  "google/gemini-2.5-flash": { input: 0.3, output: 2.5, cacheRead: 0.075, cacheWrite: 0 },
  "google/gemini-2.5-flash-lite": { input: 0.1, output: 0.4, cacheRead: 0.025, cacheWrite: 0 },
  "google/gemini-2.0-flash": { input: 0.1, output: 0.4, cacheRead: 0.025, cacheWrite: 0 },
  "google/gemini-3-pro": { input: 2, output: 12, cacheRead: 0.2, cacheWrite: 0 },
  "google/gemini-3-flash": { input: 0.5, output: 3, cacheRead: 0.05, cacheWrite: 0 },
  "deepseek/deepseek-chat": { input: 0.28, output: 0.42, cacheRead: 0.028, cacheWrite: 0 },
  "deepseek/deepseek-reasoner": { input: 0.28, output: 0.42, cacheRead: 0.028, cacheWrite: 0 },
  "deepseek/deepseek-v3": { input: 0.27, output: 1.1, cacheRead: 0.07, cacheWrite: 0 },
  "deepseek/deepseek-r1": { input: 0.55, output: 2.19, cacheRead: 0.14, cacheWrite: 0 },
  "qwen/qwen3-max": { input: 1.2, output: 6, cacheRead: 0.24, cacheWrite: 0 },
  "qwen/qwen3-coder-plus": { input: 1, output: 5, cacheRead: 0.2, cacheWrite: 0 },
  "qwen/qwen-max": { input: 1.6, output: 6.4, cacheRead: 0.32, cacheWrite: 0 },
  "qwen/qwen-plus": { input: 0.4, output: 1.2, cacheRead: 0.08, cacheWrite: 0 },
  "qwen/qwen-turbo": { input: 0.05, output: 0.2, cacheRead: 0.01, cacheWrite: 0 },
  "qwen/qwen2.5-coder-32b-instruct": { input: 0.18, output: 0.36, cacheRead: 0, cacheWrite: 0 },
  "kimi/kimi-k2": { input: 0.6, output: 2.5, cacheRead: 0.15, cacheWrite: 0 },
  "kimi/kimi-k2-thinking": { input: 0.6, output: 2.5, cacheRead: 0.15, cacheWrite: 0 },
  "kimi/moonshot-v1-8k": { input: 1.7, output: 1.7, cacheRead: 0, cacheWrite: 0 },
  "kimi/moonshot-v1-32k": { input: 3.4, output: 3.4, cacheRead: 0, cacheWrite: 0 },
  "kimi/moonshot-v1-128k": { input: 8.4, output: 8.4, cacheRead: 0, cacheWrite: 0 },
  "minimax/minimax-m2": { input: 0.3, output: 1.2, cacheRead: 0.03, cacheWrite: 0 },
  "minimax/minimax-m1": { input: 0.4, output: 2.2, cacheRead: 0.04, cacheWrite: 0 },
  "minimax/abab6.5s-chat": { input: 0.14, output: 0.14, cacheRead: 0, cacheWrite: 0 },
  "zhipu/glm-4.6": { input: 0.6, output: 2.2, cacheRead: 0.11, cacheWrite: 0 },
  "zhipu/glm-4.5": { input: 0.6, output: 2.2, cacheRead: 0.11, cacheWrite: 0 },
  "zhipu/glm-4.5-air": { input: 0.2, output: 1.1, cacheRead: 0.03, cacheWrite: 0 },
  "zhipu/glm-4-plus": { input: 0.7, output: 0.7, cacheRead: 0, cacheWrite: 0 },
  "zhipu/glm-4-flash": { input: 0.014, output: 0.014, cacheRead: 0, cacheWrite: 0 },
  "xai/grok-4": { input: 3, output: 15, cacheRead: 0.75, cacheWrite: 0 },
  "xai/grok-3": { input: 3, output: 15, cacheRead: 0.75, cacheWrite: 0 },
  "xai/grok-3-mini": { input: 0.3, output: 0.5, cacheRead: 0.075, cacheWrite: 0 },
}

export function modelsDevCacheFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("models-dev-cache.json", sessionDir, piggyHome)
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value)
}

function nonNegativeNumber(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value) && value >= 0 ? value : undefined
}

function hasPositiveCost(price: ModelPrice): boolean {
  if (price.input > 0 || price.output > 0 || price.cacheRead > 0 || price.cacheWrite > 0) {
    return true
  }
  return Boolean(
    price.tiers?.some(
      (tier) => tier.input > 0 || tier.output > 0 || tier.cacheRead > 0 || tier.cacheWrite > 0,
    ),
  )
}

function parseTier(raw: unknown, base: Omit<ModelPrice, "tiers" | "free">): PriceTier | undefined {
  if (!isRecord(raw)) return undefined
  const threshold =
    nonNegativeNumber(raw.inputTokensAbove) ??
    nonNegativeNumber(raw.input_tokens_above) ??
    nonNegativeNumber(raw.above)
  if (threshold === undefined) return undefined
  const input = nonNegativeNumber(raw.input) ?? base.input
  const output = nonNegativeNumber(raw.output) ?? base.output
  const cacheRead =
    nonNegativeNumber(raw.cacheRead) ?? nonNegativeNumber(raw.cache_read) ?? base.cacheRead
  const cacheWrite =
    nonNegativeNumber(raw.cacheWrite) ?? nonNegativeNumber(raw.cache_write) ?? base.cacheWrite
  return { inputTokensAbove: threshold, input, output, cacheRead, cacheWrite }
}

function parseCost(raw: unknown): ModelPrice | undefined {
  if (!isRecord(raw)) return undefined
  const input = nonNegativeNumber(raw.input) ?? 0
  const output = nonNegativeNumber(raw.output) ?? 0
  const cacheRead = nonNegativeNumber(raw.cache_read) ?? nonNegativeNumber(raw.cacheRead) ?? 0
  const cacheWrite = nonNegativeNumber(raw.cache_write) ?? nonNegativeNumber(raw.cacheWrite) ?? 0
  const base = { input, output, cacheRead, cacheWrite }
  const tiers: PriceTier[] = []

  if (Array.isArray(raw.tiers)) {
    for (const item of raw.tiers) {
      const tier = parseTier(item, base)
      if (tier) tiers.push(tier)
    }
    tiers.sort((a, b) => a.inputTokensAbove - b.inputTokensAbove)
  }

  const price: ModelPrice = tiers.length > 0 ? { ...base, tiers } : base
  return hasPositiveCost(price) ? price : undefined
}

export function parseModelsDevPayload(payload: unknown): Record<string, ModelPrice> {
  const models: Record<string, ModelPrice> = {}
  if (!isRecord(payload)) return models

  for (const [providerId, providerEntry] of Object.entries(payload)) {
    if (!isRecord(providerEntry) || !isRecord(providerEntry.models)) continue
    const providerKey = providerId.trim().toLowerCase()
    if (!providerKey) continue

    for (const [modelId, modelEntry] of Object.entries(providerEntry.models)) {
      if (!isRecord(modelEntry)) continue
      const modelKey = modelId.trim().toLowerCase()
      if (!modelKey) continue
      const price = parseCost(modelEntry.cost)
      if (!price) continue
      models[`${providerKey}/${modelKey}`] = price
    }
  }

  return models
}

function parseCacheFile(raw: unknown): ModelsDevCache | undefined {
  if (!isRecord(raw)) return undefined
  const updatedAt = nonNegativeNumber(raw.updatedAt)
  if (updatedAt === undefined || !isRecord(raw.models)) return undefined
  const models: Record<string, ModelPrice> = {}

  for (const [key, value] of Object.entries(raw.models)) {
    const price = parseCost(value)
    if (price) models[key.trim().toLowerCase()] = price
  }

  return { updatedAt, models }
}

export function loadModelsDevCache(cachePath: string): ModelsDevCache | undefined {
  try {
    const text = readFileSync(cachePath, "utf-8").replace(/^\uFEFF/, "")
    return parseCacheFile(JSON.parse(text))
  } catch {
    return undefined
  }
}

export function modelsDevFileStamp(cachePath: string): string {
  try {
    const content = readFileSync(cachePath)
    return createHash("sha1").update(content).digest("hex").slice(0, 16)
  } catch {
    return "missing"
  }
}

export function isModelsDevCacheFresh(
  cache: ModelsDevCache | undefined,
  now = Date.now(),
): boolean {
  if (!cache) return false
  return now - cache.updatedAt >= 0 && now - cache.updatedAt < MODELS_DEV_TTL_MS
}

export async function refreshModelsDevCatalog(
  cachePath: string,
  fetchImpl: typeof fetch = fetch,
  now = Date.now(),
): Promise<{ ok: true; updatedAt: number; modelCount: number }> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), MODELS_DEV_TIMEOUT_MS)

  try {
    const response = await fetchImpl(MODELS_DEV_URL, {
      method: "GET",
      signal: controller.signal,
      headers: { Accept: "application/json" },
    })

    if (!response.ok) {
      throw new Error(`models.dev request failed with status ${response.status}`)
    }

    const payload: unknown = await response.json()
    const models = parseModelsDevPayload(payload)
    const modelCount = Object.keys(models).length

    if (modelCount === 0) {
      throw new Error("models.dev payload contained no priced models")
    }

    const updatedAt = Math.round(now)
    const cache: ModelsDevCache = { updatedAt, models }
    await writeJsonAtomic(cachePath, cache)
    return { ok: true, updatedAt, modelCount }
  } finally {
    clearTimeout(timer)
  }
}
