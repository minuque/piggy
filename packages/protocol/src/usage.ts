export type UsageRange = "today" | "7d" | "30d" | "90d" | "all"
export type UsageCostMode = "dual" | "actual" | "calculate"
export type UsageCostSource = "actual" | "subscription_equiv" | "local_free" | "unpriced"
export type UsageOutcome = "answered" | "failed" | "canceled"
export type UsageCurrency = "USD" | "CNY"

export const USAGE_PROVIDER_SIGNAL_CHANNEL = "piggy:usage:provider_signal"

export interface UsageProviderSignal {
  provider: string
  status?: number
  headers?: Record<string, string>
  streamData?: unknown
  timestamp: number
}

export interface UsageModelPriceOverride {
  input: number
  output: number
  cacheRead?: number
  cacheWrite?: number
  free?: boolean
}

export interface UsageBalanceConfig {
  url: string
  path: string
  currency?: UsageCurrency
  headerName?: string
  headerPrefix?: string
}

export interface UsageSettingsView {
  currency: UsageCurrency
  cnyRate: number
  models: Record<string, UsageModelPriceOverride>
  balanceConfigs: Record<string, UsageBalanceConfig>
  modelsDevUpdatedAt?: number
}

export interface UsageQuotaWindow {
  id: string
  label: string
  usedPercent: number
  remainingPercent: number
  resetsAt?: number
  display?: string
  source: "header" | "stream" | "api" | "magpie"
}

export interface UsageBalanceView {
  amount: number
  currency: UsageCurrency
  display?: string
  updatedAt: number
}

export interface UsageProviderQuota {
  provider: string
  label: string
  kind: "subscription" | "balance" | "plan"
  windows: UsageQuotaWindow[]
  balance?: UsageBalanceView
  status: "ok" | "stale" | "rate_limited" | "error"
  updatedAt: number
  retryAfterMs?: number
  error?: string
  refreshable?: boolean
}

export interface UsageQuotasResponse {
  updatedAt: number
  quotas: UsageProviderQuota[]
}

export interface UsageTotals {
  requests: number
  answered: number
  failed: number
  canceled: number
  sessions: number
  turns: number
  activeSeconds: number
  activeDays: number
  streakDays: number
  inputTokens: number
  outputTokens: number
  cacheReadTokens: number
  cacheWriteTokens: number
  cacheWrite1hTokens: number
  reasoningTokens: number
  totalTokens: number
  cacheKnownPromptTokens: number
  cacheKnownReadTokens: number
  billedMicroUsd: number
  equivMicroUsd: number
  unpricedRequests: number
  medianTps?: number
}

export interface UsageBucket {
  key: string
  label: string
  requests: number
  inputTokens: number
  outputTokens: number
  cacheReadTokens: number
  cacheWriteTokens: number
  reasoningTokens: number
  billedMicroUsd: number
  equivMicroUsd: number
}

export interface UsageHeatDay {
  date: string
  tokens: number
  requests: number
  billedMicroUsd: number
  equivMicroUsd: number
  level: 0 | 1 | 2 | 3 | 4
}

export interface UsageGroupRow {
  key: string
  label: string
  sublabel?: string
  provider?: string
  costSource?: UsageCostSource
  requests: number
  sessions: number
  activeSeconds: number
  inputTokens: number
  outputTokens: number
  cacheReadTokens: number
  cacheWriteTokens: number
  reasoningTokens: number
  totalTokens: number
  cacheKnownPromptTokens: number
  cacheKnownReadTokens: number
  billedMicroUsd: number
  equivMicroUsd: number
  medianTps?: number
}

export interface UsageSessionRow {
  sessionId: string
  title: string
  projectCwd: string
  projectName: string
  primaryModel: string
  primaryProvider: string
  costSource: UsageCostSource
  turns: number
  requests: number
  subagentRequests: number
  inputTokens: number
  outputTokens: number
  cacheReadTokens: number
  cacheWriteTokens: number
  totalTokens: number
  billedMicroUsd: number
  equivMicroUsd: number
  lastActivityAt: number
}

export interface UsageFilterOption {
  value: string
  label: string
}

export interface UsageSummaryResponse {
  stamp: string
  range: UsageRange
  bucketUnit: "hour" | "day" | "week"
  costMode: UsageCostMode
  currency: UsageCurrency
  cnyRate: number
  priceOverrides: Record<string, UsageModelPriceOverride>
  modelsDevUpdatedAt?: number
  totals: UsageTotals
  series: UsageBucket[]
  heatmap: UsageHeatDay[]
  byModel: UsageGroupRow[]
  byProject: UsageGroupRow[]
  byProvider: UsageGroupRow[]
  topSessions: UsageSessionRow[]
  projects: UsageFilterOption[]
  providers: UsageFilterOption[]
  unpricedModels: string[]
}
