import { readFileSync, statSync } from "node:fs"
import { join } from "node:path"
import { getBuiltinModels, getBuiltinProviders } from "@earendil-works/pi-ai/providers/all"
import type { UsageCostSource } from "@piggy/protocol"
import type { AuthKind, ModelPrice, PricingCatalog } from "./types.js"

const LOCAL_PROVIDERS = new Set(["ollama", "lmstudio", "local", "llama.cpp"])

let cachedBuiltinPrices: Map<string, ModelPrice> | undefined

function normalizeKey(provider: string, model: string): string {
  return `${provider.toLowerCase()}/${model.toLowerCase()}`
}

function finiteNumber(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value) && value >= 0 ? value : undefined
}

function parseCostObject(value: unknown, fallback?: ModelPrice): ModelPrice | undefined {
  if (!value || typeof value !== "object" || Array.isArray(value)) return undefined
  const raw = value as Record<string, unknown>
  const input = finiteNumber(raw.input) ?? fallback?.input ?? 0
  const output = finiteNumber(raw.output) ?? fallback?.output ?? 0
  const cacheRead = finiteNumber(raw.cacheRead) ?? fallback?.cacheRead ?? 0
  const cacheWrite = finiteNumber(raw.cacheWrite) ?? fallback?.cacheWrite ?? 0
  return { input, output, cacheRead, cacheWrite }
}

function builtinPrices(): Map<string, ModelPrice> {
  if (cachedBuiltinPrices) return cachedBuiltinPrices
  const map = new Map<string, ModelPrice>()

  for (const provider of getBuiltinProviders()) {
    for (const model of getBuiltinModels(provider)) {
      const price = parseCostObject(model.cost)

      if (
        price &&
        (price.input > 0 || price.output > 0 || price.cacheRead > 0 || price.cacheWrite > 0)
      ) {
        map.set(normalizeKey(model.provider, model.id), price)
      }
    }
  }

  cachedBuiltinPrices = map
  return map
}

function fileStamp(path: string): string {
  try {
    const info = statSync(path)
    return `${info.mtimeMs}:${info.size}`
  } catch {
    return "missing"
  }
}

function readJsonObject(path: string): Record<string, unknown> | undefined {
  try {
    const parsed: unknown = JSON.parse(readFileSync(path, "utf-8").replace(/^\uFEFF/, ""))
    return parsed && typeof parsed === "object" && !Array.isArray(parsed)
      ? (parsed as Record<string, unknown>)
      : undefined
  } catch {
    return undefined
  }
}

export function loadAuthKinds(agentDir: string): Map<string, AuthKind> {
  const result = new Map<string, AuthKind>()
  const raw = readJsonObject(join(agentDir, "auth.json"))

  if (!raw) return result

  for (const [provider, credential] of Object.entries(raw)) {
    const key = provider.toLowerCase()

    if (LOCAL_PROVIDERS.has(key)) {
      result.set(key, "local")
      continue
    }

    if (
      credential &&
      typeof credential === "object" &&
      !Array.isArray(credential) &&
      (credential as { type?: unknown }).type === "oauth"
    ) {
      result.set(key, "oauth")
    } else {
      result.set(key, "api_key")
    }
  }

  return result
}

function mergeModelsJson(prices: Map<string, ModelPrice>, agentDir: string): void {
  const raw = readJsonObject(join(agentDir, "models.json"))
  const providers = raw?.providers

  if (!providers || typeof providers !== "object" || Array.isArray(providers)) return

  for (const [providerId, providerConfig] of Object.entries(providers as Record<string, unknown>)) {
    if (!providerConfig || typeof providerConfig !== "object" || Array.isArray(providerConfig))
      continue
    const config = providerConfig as Record<string, unknown>

    if (Array.isArray(config.models)) {
      for (const item of config.models) {
        if (!item || typeof item !== "object" || Array.isArray(item)) continue
        const model = item as Record<string, unknown>

        if (typeof model.id !== "string" || !model.id) continue
        const key = normalizeKey(providerId, model.id)
        const price = parseCostObject(model.cost, prices.get(key))

        if (price) prices.set(key, price)
      }
    }

    if (
      config.modelOverrides &&
      typeof config.modelOverrides === "object" &&
      !Array.isArray(config.modelOverrides)
    ) {
      for (const [modelId, override] of Object.entries(
        config.modelOverrides as Record<string, unknown>,
      )) {
        if (!override || typeof override !== "object" || Array.isArray(override)) continue
        const key = normalizeKey(providerId, modelId)
        const price = parseCostObject((override as Record<string, unknown>).cost, prices.get(key))

        if (price) prices.set(key, price)
      }
    }
  }
}

export function loadPricingCatalog(agentDir: string): PricingCatalog {
  const authPath = join(agentDir, "auth.json")
  const modelsPath = join(agentDir, "models.json")
  const stamp = `${fileStamp(authPath)}|${fileStamp(modelsPath)}`
  const authKinds = loadAuthKinds(agentDir)
  const prices = new Map(builtinPrices())
  mergeModelsJson(prices, agentDir)
  return { stamp, authKinds, prices }
}

export interface CostInput {
  provider: string
  model: string
  inputTokens: number
  outputTokens: number
  cacheRead: number
  cacheWrite: number
  cacheWrite1h: number
  rawCostUsd: number | null
}

export interface ComputedCost {
  costSource: UsageCostSource
  billedMicroUsd: number | null
  equivMicroUsd: number | null
}

function estimateCostUsd(input: CostInput, catalog: PricingCatalog): number {
  if (input.rawCostUsd !== null && Number.isFinite(input.rawCostUsd) && input.rawCostUsd > 0) {
    return input.rawCostUsd
  }

  const price = catalog.prices.get(normalizeKey(input.provider, input.model))

  if (!price) return 0

  let cacheWriteCost = 0

  if (input.cacheWrite1h > 0) {
    if (input.cacheWrite >= input.cacheWrite1h) {
      const cacheWrite5m = input.cacheWrite - input.cacheWrite1h
      cacheWriteCost = cacheWrite5m * price.cacheWrite + input.cacheWrite1h * price.cacheWrite * 1.6
    } else {
      cacheWriteCost =
        input.cacheWrite * price.cacheWrite + input.cacheWrite1h * price.cacheWrite * 1.6
    }
  } else {
    cacheWriteCost = input.cacheWrite * price.cacheWrite
  }

  return (
    (input.inputTokens * price.input +
      input.outputTokens * price.output +
      input.cacheRead * price.cacheRead +
      cacheWriteCost) /
    1_000_000
  )
}

export function computeEventCost(input: CostInput, catalog: PricingCatalog): ComputedCost {
  const providerKey = input.provider.toLowerCase()

  if (LOCAL_PROVIDERS.has(providerKey)) {
    return { costSource: "local_free", billedMicroUsd: 0, equivMicroUsd: 0 }
  }

  const totalTokens = input.inputTokens + input.outputTokens + input.cacheRead + input.cacheWrite
  const usd = estimateCostUsd(input, catalog)
  const microUsd = usd > 0 ? Math.round(usd * 1_000_000) : 0
  const authKind = catalog.authKinds.get(providerKey) ?? "api_key"

  if (authKind === "oauth") {
    if (microUsd > 0) {
      return { costSource: "subscription_equiv", billedMicroUsd: null, equivMicroUsd: microUsd }
    }

    if (totalTokens > 0) {
      return { costSource: "unpriced", billedMicroUsd: null, equivMicroUsd: null }
    }

    return { costSource: "subscription_equiv", billedMicroUsd: null, equivMicroUsd: 0 }
  }

  if (microUsd > 0) {
    return { costSource: "actual", billedMicroUsd: microUsd, equivMicroUsd: 0 }
  }

  if (totalTokens > 0) {
    return { costSource: "unpriced", billedMicroUsd: null, equivMicroUsd: null }
  }

  return { costSource: "actual", billedMicroUsd: 0, equivMicroUsd: 0 }
}
