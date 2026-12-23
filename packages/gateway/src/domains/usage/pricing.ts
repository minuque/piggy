import { readFileSync, statSync } from "node:fs"
import { join } from "node:path"
import type { UsageCostSource } from "@piggy/protocol"
import { BUILTIN_FALLBACK_PRICES, loadModelsDevCache, modelsDevFileStamp } from "./models-dev.js"
import { DEFAULT_CNY_RATE, DEFAULT_USAGE_CURRENCY, type PricingStore } from "./pricing-store.js"
import type { AuthKind, ModelPrice, PricingCatalog } from "./types.js"

const LOCAL_PROVIDERS = new Set(["ollama", "lmstudio", "local", "llama.cpp"])
const PRICING_LOGIC_VERSION = "v2"

let cachedFallbackPrices: Map<string, ModelPrice> | undefined
let cachedBuiltinPrices: Map<string, ModelPrice> | undefined
let builtinPricesLoad: Promise<void> | undefined

function normalizeKey(provider: string, model: string): string {
  return `${provider.trim().toLowerCase()}/${model.trim().toLowerCase()}`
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

function fallbackPrices(): Map<string, ModelPrice> {
  if (cachedFallbackPrices) return cachedFallbackPrices
  const map = new Map<string, ModelPrice>()
  for (const [key, price] of Object.entries(BUILTIN_FALLBACK_PRICES)) {
    map.set(key.toLowerCase(), price)
  }
  cachedFallbackPrices = map
  return map
}

export async function ensureBuiltinPricesLoaded(): Promise<void> {
  if (cachedBuiltinPrices) return
  if (builtinPricesLoad) return builtinPricesLoad
  builtinPricesLoad = import("@earendil-works/pi-ai/providers/all")
    .then(({ getBuiltinModels, getBuiltinProviders }) => {
      const map = new Map<string, ModelPrice>(fallbackPrices())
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
    })
    .catch(() => {})
    .finally(() => {
      builtinPricesLoad = undefined
    })
  return builtinPricesLoad
}

function builtinPrices(): Map<string, ModelPrice> {
  return cachedBuiltinPrices ?? fallbackPrices()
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

export function stripSafeModelSuffixes(modelId: string): string {
  let current = modelId.trim().toLowerCase()

  for (;;) {
    const next = current
      .replace(/\[1m\]$/i, "")
      .replace(/-\d{4}-\d{2}-\d{2}$/, "")
      .replace(/-\d{8}$/, "")
      .replace(/-(?:low|medium|high|xhigh|latest)$/i, "")
      .replace(/-v\d+:\d+$/i, "")

    if (next === current) return current
    current = next
  }
}

export function inferModelVendor(bareModel: string): string | undefined {
  const model = bareModel.trim().toLowerCase()
  if (!model) return undefined
  if (model.startsWith("claude-")) return "anthropic"
  if (
    model.startsWith("gpt-") ||
    model === "o1" ||
    model.startsWith("o1-") ||
    model === "o3" ||
    model.startsWith("o3-") ||
    model === "o4" ||
    model.startsWith("o4-") ||
    model === "codex" ||
    model.startsWith("codex-")
  ) {
    return "openai"
  }
  if (model.startsWith("gemini-")) return "google"
  if (model.startsWith("deepseek-")) return "deepseek"
  if (model.startsWith("qwen")) return "qwen"
  if (model.startsWith("glm-")) return "zhipu"
  if (model.startsWith("kimi-") || model.startsWith("moonshot")) return "kimi"
  if (model.startsWith("minimax")) return "minimax"
  if (model.startsWith("grok-")) return "xai"
  return undefined
}

export function isFreeModelName(model: string): boolean {
  const lower = model.trim().toLowerCase()
  if (lower.endsWith(":free") || lower.endsWith("-free")) return true
  const stripped = stripSafeModelSuffixes(lower)
  return stripped.endsWith(":free") || stripped.endsWith("-free")
}

export function buildPriceCandidates(provider: string, model: string): string[] {
  const full = `${provider.trim().toLowerCase()}/${model.trim().toLowerCase()}`
  const segments = full.split("/").filter(Boolean)
  if (segments.length === 0) return []

  const seen = new Set<string>()
  const out: string[] = []
  const push = (candidate: string) => {
    if (!candidate || seen.has(candidate)) return
    seen.add(candidate)
    out.push(candidate)
  }

  const last = segments[segments.length - 1] ?? ""
  const strippedLast = stripSafeModelSuffixes(last)

  if (segments.length >= 2) {
    for (let i = 0; i <= segments.length - 2; i += 1) {
      const prefix = segments.slice(i, -1).join("/")
      push(`${prefix}/${last}`)
      if (strippedLast !== last) push(`${prefix}/${strippedLast}`)
    }
  } else {
    push(last)
    if (strippedLast !== last) push(strippedLast)
  }

  const rawVendor = inferModelVendor(last)
  if (rawVendor) push(`${rawVendor}/${last}`)

  if (strippedLast !== last) {
    const strippedVendor = inferModelVendor(strippedLast)
    if (strippedVendor) push(`${strippedVendor}/${strippedLast}`)
  }

  return out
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

function loadModelsJsonPrices(
  agentDir: string,
  baseLookup: Map<string, ModelPrice>,
): Map<string, ModelPrice> {
  const prices = new Map<string, ModelPrice>()
  const raw = readJsonObject(join(agentDir, "models.json"))
  const providers = raw?.providers

  if (!providers || typeof providers !== "object" || Array.isArray(providers)) return prices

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
        const price = parseCostObject(model.cost, baseLookup.get(key))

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
        const price = parseCostObject(
          (override as Record<string, unknown>).cost,
          prices.get(key) ?? baseLookup.get(key),
        )

        if (price) prices.set(key, price)
      }
    }
  }

  return prices
}

export interface LoadPricingCatalogOptions {
  pricingStore?: PricingStore | undefined
  modelsDevCachePath?: string | undefined
}

let cachedCatalogKey: string | undefined
let cachedCatalogValue: PricingCatalog | undefined

export function loadPricingCatalog(
  agentDir: string,
  options: LoadPricingCatalogOptions = {},
): PricingCatalog {
  const authPath = join(agentDir, "auth.json")
  const modelsPath = join(agentDir, "models.json")
  const pricingStamp = options.pricingStore ? options.pricingStore.fileStamp() : "missing"
  const modelsDevStamp = options.modelsDevCachePath
    ? modelsDevFileStamp(options.modelsDevCachePath)
    : "missing"
  const stamp = [
    PRICING_LOGIC_VERSION,
    cachedBuiltinPrices ? "full" : "fallback",
    fileStamp(authPath),
    fileStamp(modelsPath),
    pricingStamp,
    modelsDevStamp,
  ].join("|")

  const cacheKey = `${agentDir}\0${options.pricingStore?.path ?? ""}\0${options.modelsDevCachePath ?? ""}\0${stamp}`
  if (cachedCatalogKey === cacheKey && cachedCatalogValue) {
    return cachedCatalogValue
  }

  const authKinds = loadAuthKinds(agentDir)
  const builtins = builtinPrices()
  const modelsDevCache = options.modelsDevCachePath
    ? loadModelsDevCache(options.modelsDevCachePath)
    : undefined
  const modelsDevPrices = new Map<string, ModelPrice>(
    modelsDevCache ? Object.entries(modelsDevCache.models) : [],
  )
  const baseLookup = new Map<string, ModelPrice>([...builtins, ...modelsDevPrices])
  const modelsJsonPrices = loadModelsJsonPrices(agentDir, baseLookup)
  const settings = options.pricingStore?.read()
  const overrides = settings?.models ?? {}
  const overridePrices = new Map<string, ModelPrice>()

  for (const [rawKey, override] of Object.entries(overrides)) {
    overridePrices.set(rawKey.toLowerCase(), {
      input: override.input,
      output: override.output,
      cacheRead: override.cacheRead ?? 0,
      cacheWrite: override.cacheWrite ?? 0,
      ...(override.free === true ? { free: true } : {}),
    })
  }

  const prices = new Map<string, ModelPrice>([
    ...builtins,
    ...modelsDevPrices,
    ...modelsJsonPrices,
    ...overridePrices,
  ])

  const catalog: PricingCatalog = {
    stamp,
    currency: settings?.currency ?? DEFAULT_USAGE_CURRENCY,
    cnyRate: settings?.cnyRate ?? DEFAULT_CNY_RATE,
    overrides,
    ...(modelsDevCache ? { modelsDevUpdatedAt: modelsDevCache.updatedAt } : {}),
    authKinds,
    overridePrices,
    modelsJsonPrices,
    modelsDevPrices,
    builtinPrices: builtins,
    prices,
  }
  cachedCatalogKey = cacheKey
  cachedCatalogValue = catalog
  return catalog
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

function findInMap(
  map: Map<string, ModelPrice>,
  candidates: readonly string[],
): ModelPrice | undefined {
  for (const key of candidates) {
    const found = map.get(key)
    if (found) return found
  }
  return undefined
}

function selectTierPrice(
  price: ModelPrice,
  promptTokens: number,
): Pick<ModelPrice, "input" | "output" | "cacheRead" | "cacheWrite"> {
  let active: Pick<ModelPrice, "input" | "output" | "cacheRead" | "cacheWrite"> = price

  if (price.tiers && price.tiers.length > 0) {
    for (const tier of price.tiers) {
      if (promptTokens > tier.inputTokensAbove) active = tier
    }
  }

  return active
}

function calculatePriceUsd(input: CostInput, price: ModelPrice): number {
  const promptTokens = input.inputTokens + input.cacheRead + input.cacheWrite
  const rate = selectTierPrice(price, promptTokens)
  let cacheWriteCost = 0

  if (input.cacheWrite1h > 0) {
    if (input.cacheWrite >= input.cacheWrite1h) {
      const cacheWrite5m = input.cacheWrite - input.cacheWrite1h
      cacheWriteCost = cacheWrite5m * rate.cacheWrite + input.cacheWrite1h * rate.cacheWrite * 1.6
    } else {
      cacheWriteCost =
        input.cacheWrite * rate.cacheWrite + input.cacheWrite1h * rate.cacheWrite * 1.6
    }
  } else {
    cacheWriteCost = input.cacheWrite * rate.cacheWrite
  }

  return (
    (input.inputTokens * rate.input +
      input.outputTokens * rate.output +
      input.cacheRead * rate.cacheRead +
      cacheWriteCost) /
    1_000_000
  )
}

function classifyPricedCost(
  microUsd: number,
  totalTokens: number,
  authKind: AuthKind,
): ComputedCost {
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

export function resolveModelPrice(
  provider: string,
  model: string,
  catalog: PricingCatalog,
):
  | { source: "override" | "models_json" | "models_dev" | "builtin"; price: ModelPrice }
  | undefined {
  const candidates = buildPriceCandidates(provider, model)
  const override = findInMap(catalog.overridePrices, candidates)
  if (override) return { source: "override", price: override }

  const modelsJson = findInMap(catalog.modelsJsonPrices, candidates)
  if (modelsJson) return { source: "models_json", price: modelsJson }

  const modelsDev = findInMap(catalog.modelsDevPrices, candidates)
  if (modelsDev) return { source: "models_dev", price: modelsDev }

  const builtin = findInMap(catalog.builtinPrices, candidates)
  if (builtin) return { source: "builtin", price: builtin }

  return undefined
}

export function computeEventCost(input: CostInput, catalog: PricingCatalog): ComputedCost {
  const providerKey = input.provider.trim().toLowerCase()
  const totalTokens = input.inputTokens + input.outputTokens + input.cacheRead + input.cacheWrite
  const authKind = catalog.authKinds.get(providerKey) ?? "api_key"
  const candidates = buildPriceCandidates(input.provider, input.model)
  const override = findInMap(catalog.overridePrices, candidates)

  if (override) {
    if (override.free === true) {
      return { costSource: "local_free", billedMicroUsd: 0, equivMicroUsd: 0 }
    }
    const usd = calculatePriceUsd(input, override)
    const microUsd = usd > 0 ? Math.round(usd * 1_000_000) : 0
    return classifyPricedCost(microUsd, totalTokens, authKind)
  }

  if (LOCAL_PROVIDERS.has(providerKey) || isFreeModelName(input.model)) {
    return { costSource: "local_free", billedMicroUsd: 0, equivMicroUsd: 0 }
  }

  if (input.rawCostUsd !== null && Number.isFinite(input.rawCostUsd) && input.rawCostUsd > 0) {
    return classifyPricedCost(Math.round(input.rawCostUsd * 1_000_000), totalTokens, authKind)
  }

  const price =
    findInMap(catalog.modelsJsonPrices, candidates) ??
    findInMap(catalog.modelsDevPrices, candidates) ??
    findInMap(catalog.builtinPrices, candidates)
  const usd = price ? calculatePriceUsd(input, price) : 0
  const microUsd = usd > 0 ? Math.round(usd * 1_000_000) : 0
  return classifyPricedCost(microUsd, totalTokens, authKind)
}
