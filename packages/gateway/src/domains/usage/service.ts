import { getAgentDir } from "@earendil-works/pi-coding-agent"
import type { UsageCostSource, UsageSummaryResponse } from "@piggy/protocol"
import { aggregateUsage, parseUsageCostMode, parseUsageRange } from "./aggregate.js"
import { UsageDb, usageDbFile } from "./db.js"
import { computeEventCost, loadPricingCatalog } from "./pricing.js"
import { scanUsageFiles } from "./scanner.js"
import type { UsageQueryOptions } from "./types.js"

const PRICING_META_KEY = "pricing_stamp"

export interface UsageServiceOptions {
  sessionDir?: string | undefined
  piggyHome?: string | undefined
  agentDir?: string | undefined
  dbPath?: string | undefined
}

export class UsageService {
  private readonly db: UsageDb
  private readonly agentDir: string
  private readonly sessionDir: string | undefined

  constructor(options: UsageServiceOptions = {}) {
    this.sessionDir = options.sessionDir
    this.agentDir = options.agentDir ?? getAgentDir()
    const dbPath = options.dbPath ?? usageDbFile(options.sessionDir, options.piggyHome)
    this.db = new UsageDb(dbPath)
  }

  get path(): string {
    return this.db.path
  }

  query(options: UsageQueryOptions = {}): UsageSummaryResponse {
    const catalog = loadPricingCatalog(this.agentDir)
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
      project: options.project,
      provider: options.provider,
      now: options.now,
      baseStamp: `${scan.stamp}:${catalog.stamp}`,
    })
  }

  close(): void {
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
