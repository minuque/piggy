import { readFileSync } from "node:fs"
import { join } from "node:path"
import type {
  UsageBalanceConfig,
  UsageBalanceView,
  UsageCurrency,
  UsageProviderQuota,
  UsageProviderSignal,
  UsageQuotasResponse,
  UsageQuotaWindow,
} from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic } from "../../infra/piggy-file.js"
import { evalBalanceExpr } from "./balance-expr.js"
import type { PricingStore } from "./pricing-store.js"
import {
  mergeQuotaWindows,
  parseAnthropicHeaders,
  parseAnthropicStreamEvent,
  parseCodexHeaders,
  parseMagpieQuotas,
  parseRetryAfterMs,
} from "./quota-parsers.js"

export const PASSIVE_QUOTA_TTL_MS = 60 * 60 * 1000
export const BALANCE_QUOTA_TTL_MS = 3 * 60 * 1000
export const BALANCE_TIMEOUT_MS = 4_000
export const MAGPIE_TIMEOUT_MS = 6_000
const QUOTA_CACHE_VERSION = 2

interface CachedQuotaEntry {
  quota: UsageProviderQuota
  sourceKind: "passive" | "balance" | "magpie"
  origin?: string
  backoffUntil?: number
}

interface QuotaCacheFile {
  version: number
  updatedAt: number
  entries: Record<string, CachedQuotaEntry>
}

interface BuiltinBalanceSpec {
  label: string
  url: string
  defaultCurrency: UsageCurrency
  extract(payload: unknown): { amount: number; currency?: UsageCurrency } | undefined
}

const BUILTIN_BALANCE_SPECS: Record<string, BuiltinBalanceSpec> = {
  openrouter: {
    label: "OpenRouter",
    url: "https://openrouter.ai/api/v1/credits",
    defaultCurrency: "USD",
    extract(payload) {
      const amount = evalBalanceExpr(payload, "$data.total_credits - $data.total_usage")
      if (amount === undefined) return undefined
      return { amount, currency: "USD" }
    },
  },
  deepseek: {
    label: "DeepSeek",
    url: "https://api.deepseek.com/user/balance",
    defaultCurrency: "CNY",
    extract(payload) {
      if (isRecord(payload) && Array.isArray(payload.balance_infos)) {
        const infos = payload.balance_infos.filter(isRecord)
        const preferred =
          infos.find((item) => item.currency === "CNY") ??
          infos.find((item) => item.currency === "USD") ??
          infos[0]
        if (preferred) {
          const amount = evalBalanceExpr(preferred, "$total_balance")
          if (amount !== undefined) {
            const currency: UsageCurrency = preferred.currency === "CNY" ? "CNY" : "USD"
            return { amount, currency }
          }
        }
      }
      const fallback = evalBalanceExpr(payload, "$balance_infos[0].total_balance")
      return fallback !== undefined ? { amount: fallback, currency: "CNY" } : undefined
    },
  },
  moonshot: {
    label: "Moonshot",
    url: "https://api.moonshot.cn/v1/users/me/balance",
    defaultCurrency: "CNY",
    extract(payload) {
      const amount = evalBalanceExpr(payload, "$data.available_balance")
      return amount !== undefined ? { amount, currency: "CNY" } : undefined
    },
  },
  kimi: {
    label: "Kimi",
    url: "https://api.moonshot.cn/v1/users/me/balance",
    defaultCurrency: "CNY",
    extract(payload) {
      const amount = evalBalanceExpr(payload, "$data.available_balance")
      return amount !== undefined ? { amount, currency: "CNY" } : undefined
    },
  },
  siliconflow: {
    label: "SiliconFlow",
    url: "https://api.siliconflow.cn/v1/user/info",
    defaultCurrency: "CNY",
    extract(payload) {
      const amount =
        evalBalanceExpr(payload, "$data.totalBalance") ?? evalBalanceExpr(payload, "$data.balance")
      return amount !== undefined ? { amount, currency: "CNY" } : undefined
    },
  },
}

export function usageQuotasCacheFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("usage-quotas-cache.json", sessionDir, piggyHome)
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value)
}

function readJsonObject(path: string): Record<string, unknown> | undefined {
  try {
    const parsed: unknown = JSON.parse(readFileSync(path, "utf-8").replace(/^\uFEFF/, ""))
    return isRecord(parsed) ? parsed : undefined
  } catch {
    return undefined
  }
}

function extractApiKey(raw: unknown): string | undefined {
  let candidate: string | undefined

  if (typeof raw === "string") {
    candidate = raw
  } else if (isRecord(raw)) {
    if (raw.type === "oauth") return undefined
    for (const field of ["key", "apiKey", "token"]) {
      if (typeof raw[field] === "string") {
        candidate = raw[field]
        break
      }
    }
  }

  if (!candidate) return undefined
  const trimmed = candidate.trim()
  if (!trimmed || trimmed.startsWith("!")) return undefined
  return trimmed
}

function loadProviderCredentials(agentDir: string): {
  apiKeys: Map<string, string>
  loopbackOrigins: string[]
} {
  const apiKeys = new Map<string, string>()
  const origins = new Set<string>()
  const auth = readJsonObject(join(agentDir, "auth.json"))

  if (auth) {
    for (const [provider, value] of Object.entries(auth)) {
      const key = extractApiKey(value)
      if (key) apiKeys.set(provider.trim().toLowerCase(), key)
    }
  }

  const models = readJsonObject(join(agentDir, "models.json"))
  const providers = isRecord(models?.providers) ? models.providers : undefined

  if (providers) {
    for (const [provider, rawConfig] of Object.entries(providers)) {
      if (!isRecord(rawConfig)) continue
      const providerKey = provider.trim().toLowerCase()
      const key = extractApiKey(rawConfig.apiKey)
      if (key && !apiKeys.has(providerKey)) apiKeys.set(providerKey, key)

      if (typeof rawConfig.baseUrl === "string" && rawConfig.baseUrl.trim()) {
        try {
          const url = new URL(rawConfig.baseUrl.trim())
          const host = url.hostname.toLowerCase()
          if (
            (url.protocol === "http:" || url.protocol === "https:") &&
            (host === "127.0.0.1" || host === "localhost" || host === "::1" || host === "[::1]")
          ) {
            origins.add(url.origin)
          }
        } catch {}
      }
    }
  }

  return { apiKeys, loopbackOrigins: [...origins] }
}

function scrubSecret(message: string, secret: string | undefined): string {
  if (!secret || secret.length < 4) return message
  return message.split(secret).join("[redacted]")
}

function formatBalance(amount: number, currency: UsageCurrency): string {
  const rounded = Math.round(amount * 100) / 100
  const symbol = currency === "CNY" ? "¥" : "$"
  return `${symbol}${rounded.toFixed(2)}`
}

function providerDisplayLabel(provider: string): string {
  const spec = BUILTIN_BALANCE_SPECS[provider.toLowerCase()]
  if (spec) return spec.label
  const lower = provider.toLowerCase()
  if (lower.includes("anthropic")) return "Anthropic"
  if (lower.includes("codex")) return "OpenAI Codex"
  if (lower.includes("openai")) return "OpenAI"
  return provider
}

function headersRecordFromResponse(headers: Headers): Record<string, string> {
  const record: Record<string, string> = {}
  headers.forEach((value, key) => {
    record[key.toLowerCase()] = value
  })
  return record
}

async function fetchJsonWithTimeout(
  fetchImpl: typeof fetch,
  url: string,
  init: RequestInit,
  timeoutMs: number,
): Promise<{ status: number; headers: Record<string, string>; ok: boolean; json?: unknown }> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeoutMs)

  try {
    const response = await fetchImpl(url, { ...init, signal: controller.signal })
    const headers = headersRecordFromResponse(response.headers)
    if (!response.ok) {
      return { status: response.status, headers, ok: false }
    }
    const json: unknown = await response.json()
    return { status: response.status, headers, ok: true, json }
  } finally {
    clearTimeout(timer)
  }
}

export interface QuotaServiceOptions {
  agentDir: string
  sessionDir?: string | undefined
  piggyHome?: string | undefined
  cachePath?: string | undefined
  pricingStore: PricingStore
  fetchImpl?: typeof fetch | undefined
  now?: (() => number) | undefined
}

export class QuotaService {
  readonly cachePath: string
  private readonly agentDir: string
  private readonly pricingStore: PricingStore
  private readonly fetchImpl: typeof fetch
  private readonly nowFn: () => number
  private readonly entries = new Map<string, CachedQuotaEntry>()
  private updatedAt = 0
  private activeRefresh: Promise<void> | undefined
  private writeQueue: Promise<void> = Promise.resolve()
  private closed = false

  constructor(options: QuotaServiceOptions) {
    this.agentDir = options.agentDir
    this.pricingStore = options.pricingStore
    this.fetchImpl = options.fetchImpl ?? fetch
    this.nowFn = options.now ?? (() => Date.now())
    this.cachePath =
      options.cachePath ?? usageQuotasCacheFile(options.sessionDir, options.piggyHome)
    this.loadCache()
  }

  ingestProviderSignal(signal: UsageProviderSignal): void {
    if (this.closed || !signal || typeof signal.provider !== "string") return
    const provider = signal.provider.trim().toLowerCase()
    if (!provider) return
    const timestamp =
      typeof signal.timestamp === "number" && Number.isFinite(signal.timestamp)
        ? Math.round(signal.timestamp)
        : this.nowFn()

    const incomingWindows: UsageQuotaWindow[] = [
      ...parseCodexHeaders(signal.headers, timestamp),
      ...parseAnthropicHeaders(signal.headers, timestamp),
      ...parseAnthropicStreamEvent(signal.streamData, timestamp),
    ]
    const isRateLimited = signal.status === 429

    if (incomingWindows.length === 0 && !isRateLimited) return

    const existing = this.entries.get(provider)
    const mergedWindows =
      incomingWindows.length > 0
        ? mergeQuotaWindows(existing?.quota.windows ?? [], incomingWindows)
        : (existing?.quota.windows ?? [])

    if (isRateLimited) {
      const retryAfterMs = parseRetryAfterMs(signal.headers, timestamp)
      const nextQuota: UsageProviderQuota = {
        provider,
        label: existing?.quota.label ?? providerDisplayLabel(provider),
        kind: existing?.quota.kind ?? "subscription",
        windows: mergedWindows,
        ...(existing?.quota.balance ? { balance: existing.quota.balance } : {}),
        status: "rate_limited",
        updatedAt: timestamp,
        retryAfterMs,
      }
      this.entries.set(provider, {
        quota: nextQuota,
        sourceKind: existing?.sourceKind ?? "passive",
        backoffUntil: timestamp + retryAfterMs,
      })
    } else {
      const nextQuota: UsageProviderQuota = {
        provider,
        label: existing?.quota.label ?? providerDisplayLabel(provider),
        kind: existing?.quota.kind ?? "subscription",
        windows: mergedWindows,
        ...(existing?.quota.balance ? { balance: existing.quota.balance } : {}),
        status: "ok",
        updatedAt: timestamp,
      }
      this.entries.set(provider, {
        quota: nextQuota,
        sourceKind: existing?.sourceKind ?? "passive",
      })
    }

    this.updatedAt = Math.max(this.updatedAt, timestamp)
    this.schedulePersist()
  }

  async getQuotas(options: { refresh?: boolean } = {}): Promise<UsageQuotasResponse> {
    const now = this.nowFn()

    if (options.refresh) {
      await this.refreshAll()
      return this.snapshot(this.nowFn())
    }

    const view = this.snapshot(now)
    if (this.needsBackgroundRefresh(now)) {
      void this.refreshAll().catch(() => {})
    }
    return view
  }

  async refreshAll(): Promise<void> {
    if (this.closed) return
    if (this.activeRefresh) return this.activeRefresh

    const run = this.performRefresh().finally(() => {
      if (this.activeRefresh === run) this.activeRefresh = undefined
    })
    this.activeRefresh = run
    return run
  }

  close(): void {
    this.closed = true
  }

  private loadCache(): void {
    const raw = readJsonObject(this.cachePath)
    if (!raw || raw.version !== QUOTA_CACHE_VERSION || !isRecord(raw.entries)) return
    if (typeof raw.updatedAt === "number" && Number.isFinite(raw.updatedAt)) {
      this.updatedAt = Math.round(raw.updatedAt)
    }

    for (const [key, value] of Object.entries(raw.entries)) {
      if (!isRecord(value) || !isRecord(value.quota)) continue
      const sourceKind: CachedQuotaEntry["sourceKind"] =
        value.sourceKind === "balance" || value.sourceKind === "magpie"
          ? value.sourceKind
          : "passive"
      const origin = typeof value.origin === "string" ? value.origin : undefined
      const backoffUntil =
        typeof value.backoffUntil === "number" && Number.isFinite(value.backoffUntil)
          ? Math.round(value.backoffUntil)
          : undefined
      this.entries.set(key.toLowerCase(), {
        quota: value.quota as unknown as UsageProviderQuota,
        sourceKind,
        ...(origin !== undefined ? { origin } : {}),
        ...(backoffUntil !== undefined ? { backoffUntil } : {}),
      })
    }
  }

  private schedulePersist(): void {
    if (this.closed) return
    const payload: QuotaCacheFile = {
      version: QUOTA_CACHE_VERSION,
      updatedAt: this.updatedAt,
      entries: Object.fromEntries(this.entries.entries()),
    }
    this.writeQueue = this.writeQueue
      .then(() => writeJsonAtomic(this.cachePath, payload))
      .catch(() => {})
  }

  private isInBackoff(key: string, now: number): boolean {
    const entry = this.entries.get(key)
    return Boolean(entry?.backoffUntil && entry.backoffUntil > now)
  }

  private needsBackgroundRefresh(now: number): boolean {
    const { apiKeys, loopbackOrigins } = loadProviderCredentials(this.agentDir)
    const balanceConfigs = this.pricingStore.read().balanceConfigs
    const probeKeys = new Set<string>()

    for (const provider of Object.keys(BUILTIN_BALANCE_SPECS)) {
      if (apiKeys.has(provider) && !balanceConfigs[provider]) probeKeys.add(provider)
    }

    for (const provider of Object.keys(balanceConfigs)) {
      probeKeys.add(provider)
    }

    for (const key of probeKeys) {
      if (this.isInBackoff(key, now)) continue
      const entry = this.entries.get(key)
      if (!entry || now - entry.quota.updatedAt >= BALANCE_QUOTA_TTL_MS) return true
    }

    if (loopbackOrigins.length > 0) {
      const magpieEntries = [...this.entries.values()].filter(
        (entry) => entry.sourceKind === "magpie",
      )
      if (magpieEntries.length === 0) return true
      if (magpieEntries.some((entry) => now - entry.quota.updatedAt >= BALANCE_QUOTA_TTL_MS)) {
        return true
      }
    }

    return false
  }

  private snapshot(now: number): UsageQuotasResponse {
    const quotas: UsageProviderQuota[] = []

    for (const [key, entry] of this.entries) {
      const age = now - entry.quota.updatedAt

      if (entry.sourceKind === "passive") {
        if (age > PASSIVE_QUOTA_TTL_MS && !(entry.backoffUntil && entry.backoffUntil > now)) {
          this.entries.delete(key)
          continue
        }
        quotas.push(entry.quota)
        continue
      }

      if (entry.backoffUntil && entry.backoffUntil > now) {
        quotas.push({
          ...entry.quota,
          status: "rate_limited",
          retryAfterMs: Math.max(0, entry.backoffUntil - now),
        })
        continue
      }

      if (entry.quota.status === "ok" && age >= BALANCE_QUOTA_TTL_MS) {
        quotas.push({ ...entry.quota, status: "stale" })
      } else {
        quotas.push(entry.quota)
      }
    }

    quotas.sort((a, b) => {
      const aHasData = a.windows.length > 0 || a.balance !== undefined
      const bHasData = b.windows.length > 0 || b.balance !== undefined
      if (aHasData !== bHasData) return aHasData ? -1 : 1
      return a.label.localeCompare(b.label) || a.provider.localeCompare(b.provider)
    })
    return { updatedAt: this.updatedAt || now, quotas }
  }

  private async performRefresh(): Promise<void> {
    const now = this.nowFn()
    const { apiKeys, loopbackOrigins } = loadProviderCredentials(this.agentDir)
    const balanceConfigs = this.pricingStore.read().balanceConfigs
    const tasks: Promise<void>[] = []

    for (const [provider, config] of Object.entries(balanceConfigs)) {
      if (this.isInBackoff(provider, now)) continue
      tasks.push(this.probeCustomBalance(provider, config, apiKeys.get(provider), now))
    }

    for (const [provider, spec] of Object.entries(BUILTIN_BALANCE_SPECS)) {
      if (balanceConfigs[provider]) continue
      const apiKey = apiKeys.get(provider)
      if (!apiKey || this.isInBackoff(provider, now)) continue
      tasks.push(this.probeBuiltinBalance(provider, spec, apiKey, now))
    }

    for (const origin of loopbackOrigins) {
      tasks.push(this.probeMagpie(origin, now))
    }

    await Promise.all(tasks)
    if (tasks.length > 0) {
      this.updatedAt = Math.max(this.updatedAt, this.nowFn())
      this.schedulePersist()
      await this.writeQueue
    }
  }

  private recordProbeFailure(
    provider: string,
    label: string,
    status: number,
    headers: Record<string, string>,
    errorText: string,
    apiKey: string | undefined,
    now: number,
  ): void {
    const existing = this.entries.get(provider)
    const safeError = scrubSecret(errorText, apiKey)

    if (status === 429) {
      const retryAfterMs = parseRetryAfterMs(headers, now)
      this.entries.set(provider, {
        sourceKind: "balance",
        backoffUntil: now + retryAfterMs,
        quota: {
          provider,
          label,
          kind: existing?.quota.kind ?? "balance",
          windows: existing?.quota.windows ?? [],
          ...(existing?.quota.balance ? { balance: existing.quota.balance } : {}),
          status: "rate_limited",
          updatedAt: now,
          retryAfterMs,
          error: safeError,
        },
      })
      return
    }

    this.entries.set(provider, {
      sourceKind: "balance",
      quota: {
        provider,
        label,
        kind: existing?.quota.kind ?? "balance",
        windows: existing?.quota.windows ?? [],
        ...(existing?.quota.balance ? { balance: existing.quota.balance } : {}),
        status: existing?.quota.balance ? "stale" : "error",
        updatedAt: existing?.quota.updatedAt ?? now,
        error: safeError,
      },
    })
  }

  private async probeBuiltinBalance(
    provider: string,
    spec: BuiltinBalanceSpec,
    apiKey: string,
    now: number,
  ): Promise<void> {
    try {
      const res = await fetchJsonWithTimeout(
        this.fetchImpl,
        spec.url,
        {
          method: "GET",
          headers: {
            Accept: "application/json",
            Authorization: `Bearer ${apiKey}`,
          },
        },
        BALANCE_TIMEOUT_MS,
      )

      if (!res.ok) {
        this.recordProbeFailure(
          provider,
          spec.label,
          res.status,
          res.headers,
          `HTTP ${res.status}`,
          apiKey,
          now,
        )
        return
      }

      const extracted = spec.extract(res.json)
      if (!extracted) {
        this.recordProbeFailure(
          provider,
          spec.label,
          res.status,
          res.headers,
          "Invalid balance response",
          apiKey,
          now,
        )
        return
      }

      const currency = extracted.currency ?? spec.defaultCurrency
      const balance: UsageBalanceView = {
        amount: Math.round(extracted.amount * 10_000) / 10_000,
        currency,
        display: formatBalance(extracted.amount, currency),
        updatedAt: now,
      }
      const existing = this.entries.get(provider)
      this.entries.set(provider, {
        sourceKind: "balance",
        quota: {
          provider,
          label: spec.label,
          kind: "balance",
          windows: existing?.quota.windows ?? [],
          balance,
          status: "ok",
          updatedAt: now,
        },
      })
    } catch (error) {
      const message = error instanceof Error ? error.message : "Balance request failed"
      this.recordProbeFailure(provider, spec.label, 0, {}, message, apiKey, now)
    }
  }

  private async probeCustomBalance(
    provider: string,
    config: UsageBalanceConfig,
    apiKey: string | undefined,
    now: number,
  ): Promise<void> {
    const label = providerDisplayLabel(provider)
    const headers: Record<string, string> = { Accept: "application/json" }

    if (apiKey) {
      const headerName = config.headerName ?? "Authorization"
      const prefix = config.headerPrefix ?? "Bearer "
      headers[headerName] = `${prefix}${apiKey}`
    }

    try {
      const res = await fetchJsonWithTimeout(
        this.fetchImpl,
        config.url,
        { method: "GET", headers },
        BALANCE_TIMEOUT_MS,
      )

      if (!res.ok) {
        this.recordProbeFailure(
          provider,
          label,
          res.status,
          res.headers,
          `HTTP ${res.status}`,
          apiKey,
          now,
        )
        return
      }

      const amount = evalBalanceExpr(res.json, config.path)
      if (amount === undefined) {
        this.recordProbeFailure(
          provider,
          label,
          res.status,
          res.headers,
          "Balance expression returned no number",
          apiKey,
          now,
        )
        return
      }

      const currency: UsageCurrency = config.currency ?? "USD"
      const balance: UsageBalanceView = {
        amount: Math.round(amount * 10_000) / 10_000,
        currency,
        display: formatBalance(amount, currency),
        updatedAt: now,
      }
      const existing = this.entries.get(provider)
      this.entries.set(provider, {
        sourceKind: "balance",
        quota: {
          provider,
          label,
          kind: "balance",
          windows: existing?.quota.windows ?? [],
          balance,
          status: "ok",
          updatedAt: now,
        },
      })
    } catch (error) {
      const message = error instanceof Error ? error.message : "Balance request failed"
      this.recordProbeFailure(provider, label, 0, {}, message, apiKey, now)
    }
  }

  private async probeMagpie(origin: string, now: number): Promise<void> {
    try {
      const res = await fetchJsonWithTimeout(
        this.fetchImpl,
        `${origin}/v1/magpie/quotas`,
        { method: "GET", headers: { Accept: "application/json" } },
        MAGPIE_TIMEOUT_MS,
      )
      if (!res.ok) return
      const parsed = parseMagpieQuotas(res.json, now)

      for (const [key, entry] of this.entries) {
        if (entry.sourceKind === "magpie" && (!entry.origin || entry.origin === origin)) {
          this.entries.delete(key)
        }
      }

      for (let i = 0; i < parsed.length; i++) {
        const quota = parsed[i]
        if (!quota) continue
        const providerKey = quota.provider.toLowerCase()
        const direct = this.entries.get(providerKey)
        if (direct && direct.sourceKind !== "magpie" && direct.quota.status === "ok") {
          continue
        }
        const entryKey = `magpie:${origin}:${providerKey}#${i}`
        if (this.isInBackoff(entryKey, now)) continue
        this.entries.set(entryKey, {
          sourceKind: "magpie",
          origin,
          quota: { ...quota, updatedAt: now },
        })
      }
    } catch {}
  }
}
