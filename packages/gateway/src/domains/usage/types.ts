import type {
  UsageCostSource,
  UsageCurrency,
  UsageModelPriceOverride,
  UsageOutcome,
} from "@piggy/protocol"

export interface ScannedFileRow {
  path: string
  inode: string
  size: number
  mtimeMs: number
  parsedOffset: number
  sessionId: string
  parentSessionPath: string | null
  projectCwd: string
  sessionName: string | null
  firstMessage: string | null
  isSubagent: boolean
  lastProvider: string | null
  lastModel: string | null
}

export interface UsageEventRow {
  dedupKey: string
  filePath: string
  sessionId: string
  rootSessionId: string
  isSubagent: boolean
  entryKind: string
  tsMs: number
  dateLocal: string
  projectCwd: string
  provider: string
  model: string
  outcome: UsageOutcome
  inputTokens: number
  outputTokens: number
  cacheRead: number
  cacheWrite: number
  cacheWrite1h: number
  reasoningTokens: number
  cacheKnown: boolean
  durationMs: number | null
  ttftMs: number | null
  rawCostUsd: number | null
  billedMicroUsd: number | null
  equivMicroUsd: number | null
  costSource: UsageCostSource
}

export interface SessionActivityRow {
  dedupKey: string
  filePath: string
  sessionId: string
  rootSessionId: string
  isSubagent: boolean
  dateLocal: string
  tsMs: number
  kind: string
}

export interface FileRoot {
  rootSessionId: string
  isSubagent: boolean
}

export interface ComputedCost {
  costSource: UsageCostSource
  billedMicroUsd: number | null
  equivMicroUsd: number | null
}

export interface PriceTier {
  inputTokensAbove: number
  input: number
  output: number
  cacheRead: number
  cacheWrite: number
}

export interface ModelPrice {
  input: number
  output: number
  cacheRead: number
  cacheWrite: number
  free?: boolean
  tiers?: PriceTier[]
}

export type AuthKind = "oauth" | "api_key" | "local"

export interface ModelRate {
  authKind: AuthKind
  free: boolean
  fixed: boolean
  price?: ModelPrice
}

export interface PricingCatalog {
  stamp: string
  currency: UsageCurrency
  cnyRate: number
  overrides: Record<string, UsageModelPriceOverride>
  modelsDevUpdatedAt?: number
  authKinds: Map<string, AuthKind>
  overridePrices: Map<string, ModelPrice>
  modelsJsonPrices: Map<string, ModelPrice>
  modelsDevPrices: Map<string, ModelPrice>
  builtinPrices: Map<string, ModelPrice>
}

export interface UsageQueryOptions {
  range?: string | undefined
  project?: string | undefined
  provider?: string | undefined
  costMode?: string | undefined
  now?: Date | undefined
}
