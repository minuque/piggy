import type { UsageBalanceConfig, UsageCurrency } from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic } from "../../infra/piggy-file.js"
import { FileMemo } from "./file-memo.js"

export const DEFAULT_USAGE_CURRENCY: UsageCurrency = "USD"
export const DEFAULT_CNY_RATE = 7.25

export interface UsagePricingData {
  currency: UsageCurrency
  cnyRate: number
  balanceConfigs: Record<string, UsageBalanceConfig>
}

export class UsageValidationError extends Error {
  constructor(message: string) {
    super(message)
    this.name = "UsageValidationError"
  }
}

export function usagePricingFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("usage-pricing.json", sessionDir, piggyHome)
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value)
}

function emptyPricingData(): UsagePricingData {
  return {
    currency: DEFAULT_USAGE_CURRENCY,
    cnyRate: DEFAULT_CNY_RATE,
    balanceConfigs: {},
  }
}

export function normalizePricingKey(raw: unknown, label = "modelKey"): string {
  if (typeof raw !== "string") throw new UsageValidationError(`${label} must be a string`)
  const key = raw.trim().toLowerCase()
  if (!key) throw new UsageValidationError(`${label} is required`)
  if (key.length > 256) throw new UsageValidationError(`${label} is too long`)
  return key
}

export function validateCurrency(raw: unknown): UsageCurrency {
  if (raw === "USD" || raw === "CNY") return raw
  throw new UsageValidationError("currency must be USD or CNY")
}

export function validateCnyRate(raw: unknown): number {
  if (typeof raw !== "number" || !Number.isFinite(raw) || raw <= 0) {
    throw new UsageValidationError("cnyRate must be a positive finite number")
  }
  return raw
}

export function validateBalanceConfig(raw: unknown): UsageBalanceConfig {
  if (!isRecord(raw)) throw new UsageValidationError("balanceConfig must be an object")
  if (typeof raw.url !== "string" || !raw.url.trim()) {
    throw new UsageValidationError("balanceConfig.url is required")
  }
  const urlText = raw.url.trim()
  let parsed: URL

  try {
    parsed = new URL(urlText)
  } catch {
    throw new UsageValidationError("balanceConfig.url must be a valid URL")
  }

  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new UsageValidationError("balanceConfig.url must use http or https")
  }

  if (typeof raw.path !== "string" || !raw.path.trim()) {
    throw new UsageValidationError("balanceConfig.path is required")
  }

  const config: UsageBalanceConfig = {
    url: urlText,
    path: raw.path.trim(),
  }

  if (raw.currency !== undefined) {
    config.currency = validateCurrency(raw.currency)
  }

  if (raw.headerName !== undefined) {
    if (typeof raw.headerName !== "string" || !raw.headerName.trim()) {
      throw new UsageValidationError("balanceConfig.headerName must be a non-empty string")
    }
    config.headerName = raw.headerName.trim()
  }

  if (raw.headerPrefix !== undefined) {
    if (typeof raw.headerPrefix !== "string") {
      throw new UsageValidationError("balanceConfig.headerPrefix must be a string")
    }
    config.headerPrefix = raw.headerPrefix
  }

  return config
}

function parsePersistedData(raw: unknown): UsagePricingData {
  if (!isRecord(raw)) return emptyPricingData()
  let currency: UsageCurrency = DEFAULT_USAGE_CURRENCY
  let cnyRate = DEFAULT_CNY_RATE

  try {
    if (raw.currency !== undefined) currency = validateCurrency(raw.currency)
  } catch {}

  try {
    if (raw.cnyRate !== undefined) cnyRate = validateCnyRate(raw.cnyRate)
  } catch {}

  const balanceConfigs: Record<string, UsageBalanceConfig> = {}
  if (isRecord(raw.balanceConfigs)) {
    for (const [key, value] of Object.entries(raw.balanceConfigs)) {
      try {
        balanceConfigs[normalizePricingKey(key, "provider")] = validateBalanceConfig(value)
      } catch {}
    }
  }

  return { currency, cnyRate, balanceConfigs }
}

function parsePricingFile(text: string | undefined): UsagePricingData {
  if (text === undefined) return emptyPricingData()

  try {
    return parsePersistedData(JSON.parse(text))
  } catch {
    return emptyPricingData()
  }
}

export class PricingStore {
  private readonly file = new FileMemo(parsePricingFile)

  constructor(readonly path: string) {}

  read(): UsagePricingData {
    return this.file.read(this.path).value
  }

  fileStamp(): string {
    return this.file.read(this.path).stamp
  }

  async patchSettings(patch: unknown): Promise<UsagePricingData> {
    if (!isRecord(patch)) throw new UsageValidationError("body must be an object")
    const current = this.read()
    const next: UsagePricingData = {
      currency: patch.currency === undefined ? current.currency : validateCurrency(patch.currency),
      cnyRate: patch.cnyRate === undefined ? current.cnyRate : validateCnyRate(patch.cnyRate),
      balanceConfigs: { ...current.balanceConfigs },
    }

    if (patch.balanceConfigs !== undefined) {
      if (!isRecord(patch.balanceConfigs)) {
        throw new UsageValidationError("balanceConfigs must be an object")
      }

      for (const [rawKey, value] of Object.entries(patch.balanceConfigs)) {
        const key = normalizePricingKey(rawKey, "provider")
        if (value === null) {
          delete next.balanceConfigs[key]
        } else {
          next.balanceConfigs[key] = validateBalanceConfig(value)
        }
      }
    }

    await writeJsonAtomic(this.path, next)
    return next
  }
}
