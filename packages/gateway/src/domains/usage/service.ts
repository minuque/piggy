import { getAgentDir } from "@earendil-works/pi-coding-agent"
import type {
  UsageProviderSignal,
  UsageQuotasResponse,
  UsageSettingsView,
  UsageSummaryResponse,
} from "@piggy/protocol"
import { scratchDir } from "../../infra/piggy-file.js"
import { aggregateUsage, parseUsageCostMode, parseUsageRange } from "./aggregate.js"
import { usageDbFile } from "./db.js"
import { UsageLedger } from "./ledger.js"
import { loadModelsDevCache, modelsDevCacheFile, refreshModelsDevCatalog } from "./models-dev.js"
import { PricingStore, usagePricingFile } from "./pricing-store.js"
import { ensureBuiltinPricesLoaded, loadPricingCatalog } from "./pricing.js"
import { QuotaService, usageQuotasCacheFile } from "./quotas.js"
import { localDateKey } from "./date-keys.js"
import type { UsageQueryOptions } from "./types.js"

const SUMMARY_CACHE_MAX = 8
const LEDGER_IDLE_MS = 5 * 60 * 1000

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
  private ledger: UsageLedger | undefined
  private idleTimer: NodeJS.Timeout | undefined
  private queue: Promise<void> = Promise.resolve()
  private closed = false
  private readonly agentDir: string
  private readonly sessionDir: string | undefined
  private readonly scratchDir: string
  private readonly fetchImpl: typeof fetch
  private readonly nowFn: () => number
  private readonly summaryCache = new Map<string, UsageSummaryResponse>()

  constructor(options: UsageServiceOptions = {}) {
    this.sessionDir = options.sessionDir
    this.scratchDir = scratchDir(options.sessionDir, options.piggyHome)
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

  async ensurePricingLoaded(): Promise<void> {
    await ensureBuiltinPricesLoaded()
  }

  query(options: UsageQueryOptions = {}): Promise<UsageSummaryResponse> {
    const result = this.queue.then(() => this.summarize(options))
    this.queue = result.then(
      () => undefined,
      () => undefined,
    )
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

  getQuotas(options?: {
    refresh?: boolean
    provider?: string | undefined
  }): Promise<UsageQuotasResponse> {
    return this.quotas.getQuotas(options)
  }

  ingestProviderSignal(signal: UsageProviderSignal): void {
    this.quotas.ingestProviderSignal(signal)
  }

  close(): void {
    this.closed = true
    this.quotas.close()
    this.summaryCache.clear()
    this.release()
  }

  private release(): void {
    clearTimeout(this.idleTimer)
    this.ledger?.close()
    this.ledger = undefined
  }

  private async summarize(options: UsageQueryOptions): Promise<UsageSummaryResponse> {
    if (this.closed) throw new Error("Usage service is closed")
    clearTimeout(this.idleTimer)
    const ledger = (this.ledger ??= new UsageLedger(
      this.dbPath,
      { sessionDir: this.sessionDir, agentDir: this.agentDir },
      this.scratchDir,
    ))
    const catalog = loadPricingCatalog(this.agentDir, {
      pricingStore: this.pricing,
      modelsDevCachePath: this.modelsDevCachePath,
    })

    try {
      await ledger.refresh(catalog)
    } catch (error) {
      if (this.ledger === ledger) this.release()
      throw error
    }

    this.idleTimer = setTimeout(() => this.release(), LEDGER_IDLE_MS).unref()

    const range = parseUsageRange(options.range)
    const costMode = parseUsageCostMode(options.costMode)
    const now = options.now ?? new Date()
    const baseStamp = `${ledger.stamp}:${catalog.stamp}`
    const cacheKey = [
      baseStamp,
      localDateKey(now.getTime()),
      range,
      costMode,
      options.project?.trim() ?? "",
      options.provider?.trim() ?? "",
    ].join("|")
    const cached = this.summaryCache.get(cacheKey)
    const result =
      cached ??
      aggregateUsage({
        index: ledger.index,
        range,
        costMode,
        currency: catalog.currency,
        cnyRate: catalog.cnyRate,
        priceOverrides: catalog.overrides,
        modelsDevUpdatedAt: catalog.modelsDevUpdatedAt,
        project: options.project,
        provider: options.provider,
        now,
        baseStamp,
      })

    this.summaryCache.delete(cacheKey)
    this.summaryCache.set(cacheKey, result)
    if (this.summaryCache.size > SUMMARY_CACHE_MAX)
      this.summaryCache.delete(this.summaryCache.keys().next().value!)
    return result
  }
}
