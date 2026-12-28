import { createHmac, randomBytes } from "node:crypto"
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
  DIRECT_QUOTA_ADAPTERS,
  formatBalanceAmount,
  type DirectQuotaAdapter,
} from "./quota-adapters.js"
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
const MAX_DIRECT_BODY_BYTES = 64 * 1024
const MAX_MAGPIE_BODY_BYTES = 256 * 1024
const FINGERPRINT_SALT = randomBytes(32)

interface CachedQuotaEntry {
  quota: UsageProviderQuota
  sourceKind: "passive" | "balance" | "magpie"
  origin?: string
  backoffUntil?: number
  fingerprint?: string
}

interface QuotaCacheFile {
  version: number
  updatedAt: number
  entries: Record<string, CachedQuotaEntry>
}

interface LoadedCredentials {
  apiKeys: Map<string, string>
  oauthRefreshTokens: Map<string, string>
  providerBaseOrigins: Map<string, string>
  loopbackOrigins: string[]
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

function extractOAuthRefresh(raw: unknown): string | undefined {
  if (!isRecord(raw) || raw.type !== "oauth") return undefined
  if (typeof raw.refresh !== "string") return undefined
  const trimmed = raw.refresh.trim()
  return trimmed || undefined
}

function loadProviderCredentials(agentDir: string): LoadedCredentials {
  const apiKeys = new Map<string, string>()
  const oauthRefreshTokens = new Map<string, string>()
  const providerBaseOrigins = new Map<string, string>()
  const origins = new Set<string>()
  const auth = readJsonObject(join(agentDir, "auth.json"))

  if (auth) {
    for (const [provider, value] of Object.entries(auth)) {
      const keyName = provider.trim().toLowerCase()
      const key = extractApiKey(value)
      if (key) apiKeys.set(keyName, key)
      const refresh = extractOAuthRefresh(value)
      if (refresh) oauthRefreshTokens.set(keyName, refresh)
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
          if (url.protocol === "http:" || url.protocol === "https:") {
            providerBaseOrigins.set(providerKey, url.origin.toLowerCase())
            const host = url.hostname.toLowerCase()
            if (
              host === "127.0.0.1" ||
              host === "localhost" ||
              host === "::1" ||
              host === "[::1]"
            ) {
              origins.add(url.origin)
            }
          }
        } catch {}
      }
    }
  }

  return {
    apiKeys,
    oauthRefreshTokens,
    providerBaseOrigins,
    loopbackOrigins: [...origins],
  }
}

function credentialFingerprint(provider: string, token: string | undefined): string | undefined {
  if (!token) return undefined
  return createHmac("sha256", FINGERPRINT_SALT).update(`${provider}\0${token}`).digest("hex")
}

function isOriginAllowed(
  provider: string,
  adapter: DirectQuotaAdapter,
  providerBaseOrigins: Map<string, string>,
): boolean {
  const configured = providerBaseOrigins.get(provider)
  if (!configured) return true
  return adapter.allowedOrigins.some((origin) => origin.toLowerCase() === configured)
}

function resolveAdapterToken(
  provider: string,
  adapter: DirectQuotaAdapter,
  creds: LoadedCredentials,
): string | undefined {
  if (!isOriginAllowed(provider, adapter, creds.providerBaseOrigins)) return undefined
  if (adapter.authKind === "oauth_refresh") {
    return creds.oauthRefreshTokens.get(provider)
  }
  return creds.apiKeys.get(provider)
}

function stripControlChars(input: string): string {
  let out = ""
  let i = 0
  while (i < input.length) {
    const code = input.charCodeAt(i)
    if (code === 0x1b && input[i + 1] === "[") {
      i += 2
      while (i < input.length) {
        const ch = input.charCodeAt(i)
        i++
        if (ch >= 0x40 && ch <= 0x7e) break
      }
      continue
    }
    if (code < 0x20 || code === 0x7f) {
      if (code === 0x09 || code === 0x0a || code === 0x0d) out += " "
      i++
      continue
    }
    out += input[i]
    i++
  }
  return out.replace(/\s+/g, " ").trim()
}

function scrubSecret(message: string, secret: string | undefined): string {
  let out = stripControlChars(message)
  if (secret && secret.length >= 4) {
    out = out.split(secret).join("[redacted]")
  }
  out = out.replace(/\bBearer\s+[A-Za-z0-9._~+/-]+=*/gi, "Bearer [redacted]")
  out = out.replace(
    /("(?:api_?key|access_?token|refresh_?token|token|authorization)"\s*:\s*")[^"]+(")/gi,
    "$1[redacted]$2",
  )
  return out
}

function providerDisplayLabel(provider: string): string {
  const adapter = DIRECT_QUOTA_ADAPTERS[provider.toLowerCase()]
  if (adapter) return adapter.label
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

async function readBoundedText(response: Response, maxBytes: number): Promise<string> {
  if (!response.body) {
    const text = await response.text()
    if (Buffer.byteLength(text, "utf8") > maxBytes) {
      throw new Error("Response exceeded size limit")
    }
    return text
  }
  const reader = response.body.getReader()
  const chunks: Uint8Array[] = []
  let total = 0
  try {
    for (;;) {
      const { done, value } = await reader.read()
      if (done) break
      if (!value) continue
      total += value.byteLength
      if (total > maxBytes) {
        await reader.cancel().catch(() => {})
        throw new Error("Response exceeded size limit")
      }
      chunks.push(value)
    }
  } finally {
    reader.releaseLock()
  }
  return Buffer.concat(chunks).toString("utf8")
}

async function fetchJsonWithTimeout(
  fetchImpl: typeof fetch,
  url: string,
  init: RequestInit,
  timeoutMs: number,
  maxBytes = MAX_DIRECT_BODY_BYTES,
): Promise<{ status: number; headers: Record<string, string>; ok: boolean; json?: unknown }> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeoutMs)

  try {
    const response = await fetchImpl(url, {
      ...init,
      redirect: "error",
      signal: controller.signal,
    })
    const headers = headersRecordFromResponse(response.headers)
    if (!response.ok) {
      return { status: response.status, headers, ok: false }
    }
    const text = await readBoundedText(response, maxBytes)
    const json: unknown = JSON.parse(text)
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
  private cacheLoaded = false
  private activeRefresh: Promise<void> | undefined
  private writeQueue: Promise<void> = Promise.resolve()
  private persistQueued = false
  private closed = false

  constructor(options: QuotaServiceOptions) {
    this.agentDir = options.agentDir
    this.pricingStore = options.pricingStore
    this.fetchImpl = options.fetchImpl ?? fetch
    this.nowFn = options.now ?? (() => Date.now())
    this.cachePath =
      options.cachePath ?? usageQuotasCacheFile(options.sessionDir, options.piggyHome)
  }

  private ensureCacheLoaded(): void {
    if (this.cacheLoaded) return
    this.cacheLoaded = true
    this.loadCache()
  }

  ingestProviderSignal(signal: UsageProviderSignal): void {
    if (this.closed || !signal || typeof signal.provider !== "string") return
    this.ensureCacheLoaded()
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

  async getQuotas(
    options: { refresh?: boolean; provider?: string | undefined } = {},
  ): Promise<UsageQuotasResponse> {
    this.ensureCacheLoaded()
    const now = this.nowFn()

    if (options.refresh) {
      if (options.provider) await this.refreshProvider(options.provider)
      else await this.refreshAll()
      return this.snapshot(this.nowFn())
    }

    const view = this.snapshot(now)
    if (this.needsBackgroundRefresh(now)) {
      setImmediate(() => {
        void this.refreshAll().catch(() => {})
      })
    }
    return view
  }

  async refreshAll(): Promise<void> {
    if (this.closed) return
    this.ensureCacheLoaded()
    if (this.activeRefresh) return this.activeRefresh

    const run = this.performRefresh().finally(() => {
      if (this.activeRefresh === run) this.activeRefresh = undefined
    })
    this.activeRefresh = run
    return run
  }

  private async refreshProvider(provider: string): Promise<void> {
    if (this.closed) return
    if (this.activeRefresh) return this.activeRefresh
    await this.performRefresh(provider.toLowerCase())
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
    if (this.closed || this.persistQueued) return
    this.persistQueued = true
    this.writeQueue = this.writeQueue
      .then(() => {
        this.persistQueued = false
        return writeJsonAtomic(this.cachePath, this.cacheContent())
      })
      .catch(() => {})
  }

  private cacheContent(): QuotaCacheFile {
    const entries = [...this.entries].map(([key, { fingerprint: _, ...entry }]) => [key, entry])
    return {
      version: QUOTA_CACHE_VERSION,
      updatedAt: this.updatedAt,
      entries: Object.fromEntries(entries),
    }
  }

  private isInBackoff(key: string, now: number): boolean {
    const entry = this.entries.get(key)
    return Boolean(entry?.backoffUntil && entry.backoffUntil > now)
  }

  private needsBackgroundRefresh(now: number): boolean {
    const creds = loadProviderCredentials(this.agentDir)
    const balanceConfigs = this.pricingStore.read().balanceConfigs
    const probeFingerprints = new Map<string, string | undefined>()

    for (const [provider, adapter] of Object.entries(DIRECT_QUOTA_ADAPTERS)) {
      if (balanceConfigs[provider]) continue
      const token = resolveAdapterToken(provider, adapter, creds)
      if (!token) continue
      probeFingerprints.set(provider, credentialFingerprint(provider, token))
    }

    for (const provider of Object.keys(balanceConfigs)) {
      probeFingerprints.set(provider, credentialFingerprint(provider, creds.apiKeys.get(provider)))
    }

    for (const [key, fp] of probeFingerprints) {
      if (this.isInBackoff(key, now)) continue
      const entry = this.entries.get(key)
      if (!entry) return true
      if (entry.fingerprint && fp && entry.fingerprint !== fp) return true
      if (now - entry.quota.updatedAt >= BALANCE_QUOTA_TTL_MS) return true
    }

    if (creds.loopbackOrigins.length > 0) {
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
        quotas.push({ ...entry.quota, refreshable: false })
        continue
      }

      if (entry.backoffUntil && entry.backoffUntil > now) {
        quotas.push({
          ...entry.quota,
          status: "rate_limited",
          retryAfterMs: Math.max(0, entry.backoffUntil - now),
          refreshable: false,
        })
        continue
      }

      if (entry.quota.status === "ok" && age >= BALANCE_QUOTA_TTL_MS) {
        quotas.push({ ...entry.quota, status: "stale", refreshable: true })
      } else {
        quotas.push({ ...entry.quota, refreshable: true })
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

  private async performRefresh(only?: string): Promise<void> {
    const now = this.nowFn()
    const creds = loadProviderCredentials(this.agentDir)
    const balanceConfigs = this.pricingStore.read().balanceConfigs
    const tasks: Promise<void>[] = []

    for (const [provider, config] of Object.entries(balanceConfigs)) {
      if (only && provider.toLowerCase() !== only) continue
      if (this.isInBackoff(provider, now)) continue
      const apiKey = creds.apiKeys.get(provider)
      const fp = credentialFingerprint(provider, apiKey)
      tasks.push(this.probeCustomBalance(provider, config, apiKey, fp, now))
    }

    for (const [provider, adapter] of Object.entries(DIRECT_QUOTA_ADAPTERS)) {
      if (only && provider !== only) continue
      if (balanceConfigs[provider]) continue
      const token = resolveAdapterToken(provider, adapter, creds)
      if (!token) {
        const existing = this.entries.get(provider)
        if (existing?.sourceKind === "balance") this.entries.delete(provider)
        continue
      }
      if (this.isInBackoff(provider, now)) continue
      const fp = credentialFingerprint(provider, token)
      tasks.push(this.probeDirectAdapter(provider, adapter, token, fp, now))
    }

    for (const origin of creds.loopbackOrigins) {
      if (only && !this.hasMagpieEntry(origin, only)) continue
      tasks.push(this.probeMagpie(origin, now))
    }

    await Promise.all(tasks)
    if (tasks.length > 0) {
      this.updatedAt = Math.max(this.updatedAt, this.nowFn())
      this.schedulePersist()
      await this.writeQueue
    }
  }

  private hasMagpieEntry(origin: string, provider: string): boolean {
    return [...this.entries.values()].some(
      (entry) =>
        entry.sourceKind === "magpie" &&
        (!entry.origin || entry.origin === origin) &&
        entry.quota.provider.toLowerCase() === provider,
    )
  }

  private credentialStillMatches(
    provider: string,
    adapter: DirectQuotaAdapter | undefined,
    expectedFp: string | undefined,
  ): boolean {
    if (!expectedFp) return true
    const latest = loadProviderCredentials(this.agentDir)
    const token = adapter
      ? resolveAdapterToken(provider, adapter, latest)
      : latest.apiKeys.get(provider)
    return credentialFingerprint(provider, token) === expectedFp
  }

  private recordProbeFailure(
    provider: string,
    label: string,
    status: number,
    headers: Record<string, string>,
    errorText: string,
    secret: string | undefined,
    fingerprint: string | undefined,
    now: number,
  ): void {
    const existing = this.entries.get(provider)
    const safeError = scrubSecret(errorText, secret)

    if (status === 429) {
      const retryAfterMs = parseRetryAfterMs(headers, now)
      this.entries.set(provider, {
        sourceKind: "balance",
        backoffUntil: now + retryAfterMs,
        ...(fingerprint ? { fingerprint } : {}),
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

    const hadData =
      Boolean(existing?.quota.balance) || Boolean(existing && existing.quota.windows.length > 0)
    this.entries.set(provider, {
      sourceKind: "balance",
      ...(fingerprint ? { fingerprint } : {}),
      quota: {
        provider,
        label,
        kind: existing?.quota.kind ?? "balance",
        windows: existing?.quota.windows ?? [],
        ...(existing?.quota.balance ? { balance: existing.quota.balance } : {}),
        status: hadData ? "stale" : "error",
        updatedAt: existing?.quota.updatedAt ?? now,
        error: safeError,
      },
    })
  }

  private async probeDirectAdapter(
    provider: string,
    adapter: DirectQuotaAdapter,
    token: string,
    fingerprint: string | undefined,
    now: number,
  ): Promise<void> {
    try {
      const req = adapter.buildRequest(token)
      const res = await fetchJsonWithTimeout(
        this.fetchImpl,
        req.url,
        { method: "GET", headers: req.headers },
        BALANCE_TIMEOUT_MS,
        MAX_DIRECT_BODY_BYTES,
      )

      if (!this.credentialStillMatches(provider, adapter, fingerprint)) return

      if (!res.ok) {
        this.recordProbeFailure(
          provider,
          adapter.label,
          res.status,
          res.headers,
          `HTTP ${res.status}`,
          token,
          fingerprint,
          now,
        )
        return
      }

      const parsed = adapter.parse(res.json, now)
      if (!parsed) {
        this.recordProbeFailure(
          provider,
          adapter.label,
          res.status,
          res.headers,
          "Invalid quota response",
          token,
          fingerprint,
          now,
        )
        return
      }

      const existing = this.entries.get(provider)
      const windows = parsed.windows ?? existing?.quota.windows ?? []
      this.entries.set(provider, {
        sourceKind: "balance",
        ...(fingerprint ? { fingerprint } : {}),
        quota: {
          provider,
          label: adapter.label,
          kind: parsed.kind,
          windows,
          ...(parsed.balance ? { balance: parsed.balance } : {}),
          status: "ok",
          updatedAt: now,
        },
      })
    } catch (error) {
      if (!this.credentialStillMatches(provider, adapter, fingerprint)) return
      const message = error instanceof Error ? error.message : "Quota request failed"
      this.recordProbeFailure(provider, adapter.label, 0, {}, message, token, fingerprint, now)
    }
  }

  private async probeCustomBalance(
    provider: string,
    config: UsageBalanceConfig,
    apiKey: string | undefined,
    fingerprint: string | undefined,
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
        MAX_DIRECT_BODY_BYTES,
      )

      if (!this.credentialStillMatches(provider, undefined, fingerprint)) return

      if (!res.ok) {
        this.recordProbeFailure(
          provider,
          label,
          res.status,
          res.headers,
          `HTTP ${res.status}`,
          apiKey,
          fingerprint,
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
          fingerprint,
          now,
        )
        return
      }

      const currency: UsageCurrency = config.currency ?? "USD"
      const balance: UsageBalanceView = {
        amount: Math.round(amount * 10_000) / 10_000,
        currency,
        display: formatBalanceAmount(amount, currency),
        updatedAt: now,
      }
      const existing = this.entries.get(provider)
      this.entries.set(provider, {
        sourceKind: "balance",
        ...(fingerprint ? { fingerprint } : {}),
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
      if (!this.credentialStillMatches(provider, undefined, fingerprint)) return
      const message = error instanceof Error ? error.message : "Balance request failed"
      this.recordProbeFailure(provider, label, 0, {}, message, apiKey, fingerprint, now)
    }
  }

  private async probeMagpie(origin: string, now: number): Promise<void> {
    try {
      const res = await fetchJsonWithTimeout(
        this.fetchImpl,
        `${origin}/v1/magpie/quotas`,
        { method: "GET", headers: { Accept: "application/json" } },
        MAGPIE_TIMEOUT_MS,
        MAX_MAGPIE_BODY_BYTES,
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
          quota: {
            ...quota,
            ...(quota.error ? { error: scrubSecret(quota.error, undefined) } : {}),
            updatedAt: now,
          },
        })
      }
    } catch {}
  }
}
