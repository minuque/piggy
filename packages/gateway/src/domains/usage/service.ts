import { getAgentDir } from "@earendil-works/pi-coding-agent"
import type {
  UsageCostSource,
  UsageProviderSignal,
  UsageQuotasResponse,
  UsageSettingsView,
  UsageSummaryResponse,
} from "@piggy/protocol"
import { aggregateUsageFromDb, parseUsageCostMode, parseUsageRange } from "./aggregate.js"
import { UsageDb, usageDbFile } from "./db.js"
import { loadModelsDevCache, modelsDevCacheFile, refreshModelsDevCatalog } from "./models-dev.js"
import { PricingStore, usagePricingFile } from "./pricing-store.js"
import { computeEventCost, ensureBuiltinPricesLoaded, loadPricingCatalog } from "./pricing.js"
import { QuotaService, usageQuotasCacheFile } from "./quotas.js"
import { localDateKey, scanUsageFiles } from "./scanner.js"
import type { UsageQueryOptions } from "./types.js"

const PRICING_META_KEY = "pricing_stamp"
const SUMMARY_CACHE_MAX = 8

export interface UsageServiceOptions {
  sessionDir?: string | undefined
  piggyHome?: string | undefined
  agentDir?: string | undefined
  dbPath?: string | undefined
  pricingPath?: string | undefined
  modelsDevCachePath?: string | undefined
  quotasCachePath?: string | undefined
  fetchImpl?: typeof fetch | undefined
  now?: (() => number) | undefined
}

export class UsageService {
  readonly pricing: PricingStore
  readonly quotas: QuotaService
  readonly modelsDevCachePath: string
  private readonly dbPath: string
  private db: UsageDb | undefined
  private readonly agentDir: string
  private readonly sessionDir: string | undefined
  private readonly fetchImpl: typeof fetch
  private readonly nowFn: () => number
  private readonly summaryCache = new Map<string, UsageSummaryResponse>()

  constructor(options: UsageServiceOptions = {}) {
    this.sessionDir = options.sessionDir
    this.agentDir = options.agentDir ?? getAgentDir()
    this.fetchImpl = options.fetchImpl ?? fetch
    this.nowFn = options.now ?? (() => Date.now())
    this.dbPath = options.dbPath ?? usageDbFile(options.sessionDir, options.piggyHome)
    this.pricing = new PricingStore(
      options.pricingPath ?? usagePricingFile(options.sessionDir, options.piggyHome),
    )
    this.modelsDevCachePath =
      options.modelsDevCachePath ?? modelsDevCacheFile(options.sessionDir, options.piggyHome)
    this.quotas = new QuotaService({
      agentDir: this.agentDir,
      sessionDir: options.sessionDir,
      piggyHome: options.piggyHome,
      cachePath:
        options.quotasCachePath ?? usageQuotasCacheFile(options.sessionDir, options.piggyHome),
      pricingStore: this.pricing,
      fetchImpl: this.fetchImpl,
      now: this.nowFn,
    })
  }

  get path(): string {
    return this.dbPath
  }

  private ensureDb(): UsageDb {
    if (!this.db) {
      this.db = new UsageDb(this.dbPath)
    }
    return this.db
  }

  async ensurePricingLoaded(): Promise<void> {
    await ensureBuiltinPricesLoaded()
  }

  query(options: UsageQueryOptions = {}): UsageSummaryResponse {
    const db = this.ensureDb()
    const catalog = loadPricingCatalog(this.agentDir, {
      pricingStore: this.pricing,
      modelsDevCachePath: this.modelsDevCachePath,
    })
    const scan = scanUsageFiles(db, catalog, {
      sessionDir: this.sessionDir,
      agentDir: this.agentDir,
    })

    if (db.getMeta(PRICING_META_KEY) !== catalog.stamp) {
      this.repriceEvents(db, catalog)
      db.setMeta(PRICING_META_KEY, catalog.stamp)
      this.summaryCache.clear()
    }

    const range = parseUsageRange(options.range)
    const costMode = parseUsageCostMode(options.costMode)
    const now = options.now ?? new Date()
    const today = localDateKey(now.getTime())
    const cacheKey = [
      scan.stamp,
      catalog.stamp,
      today,
      range,
      costMode,
      options.project?.trim() ?? "",
      options.provider?.trim() ?? "",
    ].join("|")

    const cached = this.summaryCache.get(cacheKey)
    if (cached) {
      this.summaryCache.delete(cacheKey)
      this.summaryCache.set(cacheKey, cached)
      return cached
    }

    const result = aggregateUsageFromDb({
      db,
      files: scan.files,
      range,
      costMode,
      currency: catalog.currency,
      cnyRate: catalog.cnyRate,
      priceOverrides: catalog.overrides,
      modelsDevUpdatedAt: catalog.modelsDevUpdatedAt,
      project: options.project,
      provider: options.provider,
      now,
      baseStamp: `${scan.stamp}:${catalog.stamp}`,
    })

    this.summaryCache.set(cacheKey, result)
    while (this.summaryCache.size > SUMMARY_CACHE_MAX) {
      const oldest = this.summaryCache.keys().next().value
      if (oldest === undefined) break
      this.summaryCache.delete(oldest)
    }

    return result
  }

  getSettings(): UsageSettingsView {
    const data = this.pricing.read()
    const cache = loadModelsDevCache(this.modelsDevCachePath)
    return {
      currency: data.currency,
      cnyRate: data.cnyRate,
      models: data.models,
      balanceConfigs: data.balanceConfigs,
      ...(cache ? { modelsDevUpdatedAt: cache.updatedAt } : {}),
    }
  }

  async setModelPrice(modelKey: string, price: unknown): Promise<UsageSettingsView> {
    await this.pricing.setModelPrice(modelKey, price)
    this.summaryCache.clear()
    return this.getSettings()
  }

  async patchSettings(patch: unknown): Promise<UsageSettingsView> {
    await this.pricing.patchSettings(patch)
    this.summaryCache.clear()
    return this.getSettings()
  }

  async refreshPricing(): Promise<{ ok: true; updatedAt: number; modelCount: number }> {
    const res = await refreshModelsDevCatalog(this.modelsDevCachePath, this.fetchImpl, this.nowFn())
    this.summaryCache.clear()
    return res
  }

  getQuotas(options?: { refresh?: boolean }): Promise<UsageQuotasResponse> {
    return this.quotas.getQuotas(options)
  }

  ingestProviderSignal(signal: UsageProviderSignal): void {
    this.quotas.ingestProviderSignal(signal)
  }

  close(): void {
    this.quotas.close()
    this.summaryCache.clear()
    this.db?.close()
    this.db = undefined
  }

  private repriceEvents(db: UsageDb, catalog: ReturnType<typeof loadPricingCatalog>): void {
    const updates: Array<{
      dedupKey: string
      billedMicroUsd: number | null
      equivMicroUsd: number | null
      costSource: UsageCostSource
    }> = []

    for (const event of db.iterateEvents()) {
      const next = computeEventCost(
        {
          provider: event.provider,
          model: event.model,
          inputTokens: event.inputTokens,
          outputTokens: event.outputTokens,
          cacheRead: event.cacheRead,
          cacheWrite: event.cacheWrite,
          cacheWrite1h: event.cacheWrite1h,
          rawCostUsd: event.rawCostUsd,
        },
        catalog,
      )

      if (
        next.costSource !== event.costSource ||
        next.billedMicroUsd !== event.billedMicroUsd ||
        next.equivMicroUsd !== event.equivMicroUsd
      ) {
        updates.push({
          dedupKey: event.dedupKey,
          billedMicroUsd: next.billedMicroUsd,
          equivMicroUsd: next.equivMicroUsd,
          costSource: next.costSource,
        })
      }
    }

    if (updates.length > 0) {
      db.runInTransaction(() => {
        db.updateEventCosts(updates)
      })
    }
  }
}
