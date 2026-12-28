import { setImmediate as nextTurn } from "node:timers/promises"
import { UsageDb } from "./db.js"
import { computeEventCost, modelRate } from "./pricing.js"
import { resolveRootSessionMap, scanUsageFiles } from "./scanner.js"
import type { PricingCatalog } from "./types.js"
import { modelKey, UsageIndex } from "./usage-index.js"

const STAMP_KEY = "pricing_stamp"
const RATES_KEY = "pricing_rates"
const SLICE_ROWS = 4_000

interface PricedRates {
  stamp: string
  rates: Record<string, string>
}

export class UsageLedger {
  readonly index: UsageIndex
  private readonly db: UsageDb
  private readonly closing = new AbortController()
  private loaded = false
  private priced: PricedRates | undefined

  constructor(
    path: string,
    private readonly source: { sessionDir?: string | undefined; agentDir?: string | undefined },
    scratchDir?: string,
  ) {
    this.index = new UsageIndex(scratchDir)
    this.db = new UsageDb(path)
  }

  get stamp(): string {
    let totalSize = 0
    let maxMtime = 0

    for (const { size, mtimeMs } of this.index.files.values()) {
      totalSize += size
      if (mtimeMs > maxMtime) maxMtime = mtimeMs
    }

    return `${this.index.files.size}:${totalSize}:${Math.round(maxMtime)}`
  }

  async refresh(catalog: PricingCatalog): Promise<void> {
    await this.load()
    await this.reprice(catalog)
    await scanUsageFiles(this.db, this.index, catalog, {
      ...this.source,
      signal: this.closing.signal,
    })
    this.recordRates(catalog)
  }

  close(): void {
    this.closing.abort()
    this.db.close()
  }

  private async load(): Promise<void> {
    if (this.loaded) return
    const { db, index } = this

    for (const file of db.listScannedFiles()) index.setFile(file)
    index.setRoots(resolveRootSessionMap(index.files.values()))

    let rows = 0
    for (const path of index.files.keys()) {
      index.loadFile(db.fileEvents(path), db.fileActivities(path))
      if (index.events.length + index.activities.length - rows < SLICE_ROWS) continue
      rows = index.events.length + index.activities.length
      await this.pause()
    }

    this.priced = this.readRates()
    this.loaded = true
  }

  private async pause(): Promise<void> {
    await nextTurn()
    this.closing.signal.throwIfAborted()
  }

  private async reprice(catalog: PricingCatalog): Promise<void> {
    const { db, index, priced } = this
    if (priced?.stamp === catalog.stamp) return
    const rates = this.currentRates(catalog)
    const stale = Object.keys(rates).filter((key) => priced?.rates[key] !== rates[key])

    if (stale.length > 0) {
      index.dropModels(stale)
      let after = 0

      for (;;) {
        const events = db.modelEvents(stale, after, SLICE_ROWS)

        db.transaction(() => {
          for (const event of events) {
            const cost = computeEventCost(event, catalog)
            const changed =
              cost.costSource !== event.costSource ||
              cost.billedMicroUsd !== event.billedMicroUsd ||
              cost.equivMicroUsd !== event.equivMicroUsd

            if (changed) db.updateEventCost(event.rowid, cost)
            index.addEvent(changed ? { ...event, ...cost } : event)
          }
        })
        if (events.length < SLICE_ROWS) break
        after = events.at(-1)!.rowid
        await this.pause()
      }
    }

    this.writeRates({ stamp: catalog.stamp, rates })
  }

  private recordRates(catalog: PricingCatalog): void {
    const known = this.priced!.rates
    const { values } = this.index.models
    if (values.every(({ provider, model }) => modelKey(provider, model) in known)) return
    this.writeRates({ stamp: catalog.stamp, rates: this.currentRates(catalog) })
  }

  private currentRates(catalog: PricingCatalog): Record<string, string> {
    return Object.fromEntries(
      this.index.models.values.map(({ provider, model }) => [
        modelKey(provider, model),
        JSON.stringify(modelRate(provider, model, catalog)),
      ]),
    )
  }

  private readRates(): PricedRates | undefined {
    const stamp = this.db.getMeta(STAMP_KEY)
    if (stamp === undefined) return undefined

    try {
      const saved = JSON.parse(this.db.getMeta(RATES_KEY) ?? "") as PricedRates
      if (saved.stamp === stamp) return saved
    } catch {}

    return { stamp, rates: {} }
  }

  private writeRates(priced: PricedRates): void {
    this.db.transaction(() => {
      this.db.setMeta(STAMP_KEY, priced.stamp)
      this.db.setMeta(RATES_KEY, JSON.stringify(priced))
    })
    this.priced = priced
  }
}
