import { getAgentDir } from "@earendil-works/pi-coding-agent"
import type {
  UsageCostSource,
  UsageProviderSignal,
  UsageQuotasResponse,
  UsageSettingsView,
  UsageSummaryResponse,
} from "@piggy/protocol"
import { aggregateUsage, parseUsageCostMode, parseUsageRange } from "./aggregate.js"
import { UsageDb, usageDbFile } from "./db.js"
import { loadModelsDevCache, modelsDevCacheFile, refreshModelsDevCatalog } from "./models-dev.js"
import { PricingStore, usagePricingFile } from "./pricing-store.js"
import { computeEventCost, loadPricingCatalog } from "./pricing.js"
import { QuotaService, usageQuotasCacheFile } from "./quotas.js"
import { scanUsageFiles } from "./scanner.js"
import type { UsageQueryOptions } from "./types.js"

const PRICING_META_KEY = "pricing_stamp"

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
  private readonly db: UsageDb
  private readonly agentDir: string
  private readonly sessionDir: string | undefined
  private readonly fetchImpl: typeof fetch
  private readonly nowFn: () => number

  constructor(options: UsageServiceOptions = {}) {
    this.sessionDir = options.sessionDir
    this.agentDir = options.agentDir ?? getAgentDir()
    this.fetchImpl = options.fetchImpl ?? fetch
    this.nowFn = options.now ?? (() => Date.now())
    const dbPath = options.dbPath ?? usageDbFile(options.sessionDir, options.piggyHome)
    this.db = new UsageDb(dbPath)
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
    return this.db.path
  }

  query(options: UsageQueryOptions = {}): UsageSummaryResponse {
    const catalog = loadPricingCatalog(this.agentDir, {
      pricingStore: this.pricing,
      modelsDevCachePath: this.modelsDevCachePath,
    })
    const scan = scanUsageFiles(this.db, catalog, {
      sessionDir: this.sessionDir,
      agentDir: this.agentDir,
    })

    if (this.db.getMeta(PRICING_META_KEY) !== catalog.stamp) {
      this.repriceEvents(catalog)
      this.db.setMeta(PRICING_META_KEY, catalog.stamp)
    }

    return aggregateUsage({
      events: this.db.listEvents(),
      activities: this.db.listActivities(),
      files: scan.files,
      range: parseUsageRange(options.range),
      costMode: parseUsageCostMode(options.costMode),
      currency: catalog.currency,
      cnyRate: catalog.cnyRate,
      priceOverrides: catalog.overrides,
      modelsDevUpdatedAt: catalog.modelsDevUpdatedAt,
      project: options.project,
      provider: options.provider,
      now: options.now,
      baseStamp: `${scan.stamp}:${catalog.stamp}`,
    })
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
    return this.getSettings()
  }

  async patchSettings(patch: unknown): Promise<UsageSettingsView> {
    await this.pricing.patchSettings(patch)
    return this.getSettings()
  }

  async refreshPricing(): Promise<{ ok: true; updatedAt: number; modelCount: number }> {
    return refreshModelsDevCatalog(this.modelsDevCachePath, this.fetchImpl, this.nowFn())
  }

  getQuotas(options?: { refresh?: boolean }): Promise<UsageQuotasResponse> {
    return this.quotas.getQuotas(options)
  }

  ingestProviderSignal(signal: UsageProviderSignal): void {
    this.quotas.ingestProviderSignal(signal)
  }

  close(): void {
    this.quotas.close()
    this.db.close()
  }

  private repriceEvents(catalog: ReturnType<typeof loadPricingCatalog>): void {
    const events = this.db.listEvents()
    const updates: Array<{
      dedupKey: string
      billedMicroUsd: number | null
      equivMicroUsd: number | null
      costSource: UsageCostSource
    }> = []

    for (const event of events) {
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
      this.db.runInTransaction(() => {
        this.db.updateEventCosts(updates)
      })
    }
  }
}
