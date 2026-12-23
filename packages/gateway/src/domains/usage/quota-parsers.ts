import type {
  UsageBalanceView,
  UsageCurrency,
  UsageProviderQuota,
  UsageQuotaWindow,
} from "@piggy/protocol"

export const DEFAULT_RETRY_AFTER_MS = 300_000

function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value)
}

function roundPercent(value: number): number {
  const clamped = Math.max(0, Math.min(100, value))
  return Math.round(clamped * 100) / 100
}

function getHeader(headers: Record<string, string> | undefined, name: string): string | undefined {
  if (!headers) return undefined
  const target = name.toLowerCase()

  for (const [key, value] of Object.entries(headers)) {
    if (key.toLowerCase() === target && typeof value === "string") {
      return value.trim()
    }
  }

  return undefined
}

function parseFinite(raw: unknown): number | undefined {
  if (typeof raw === "number") return Number.isFinite(raw) ? raw : undefined
  if (typeof raw === "string") {
    const trimmed = raw.trim()
    if (!trimmed) return undefined
    const parsed = Number(trimmed)
    return Number.isFinite(parsed) ? parsed : undefined
  }
  return undefined
}

function parseTimestampMs(raw: unknown): number | undefined {
  const num = parseFinite(raw)
  if (num !== undefined) {
    if (num <= 0) return undefined
    return num < 1_000_000_000_000 ? Math.round(num * 1000) : Math.round(num)
  }
  if (typeof raw === "string" && raw.trim()) {
    const parsed = Date.parse(raw.trim())
    if (!Number.isNaN(parsed) && parsed > 0) return Math.round(parsed)
  }
  return undefined
}

function formatWindowMinutes(minutes: number | undefined, fallback: string): string {
  if (minutes === undefined || !Number.isFinite(minutes) || minutes <= 0) return fallback
  const rounded = Math.round(minutes)
  if (rounded >= 1440 && rounded % 1440 === 0) return `${rounded / 1440}d`
  if (rounded >= 60 && rounded % 60 === 0) return `${rounded / 60}h`
  return `${rounded}m`
}

function normalizeUtilization(raw: unknown): number | undefined {
  const num = parseFinite(raw)
  if (num === undefined || num < 0) return undefined
  if (num <= 1) return roundPercent(num * 100)
  return roundPercent(num)
}

function makeWindow(input: {
  id: string
  label: string
  usedPercent: number
  resetsAt?: number
  source: UsageQuotaWindow["source"]
  display?: string
}): UsageQuotaWindow {
  const usedPercent = roundPercent(input.usedPercent)
  const remainingPercent = roundPercent(100 - usedPercent)
  return {
    id: input.id,
    label: input.label,
    usedPercent,
    remainingPercent,
    ...(input.resetsAt !== undefined ? { resetsAt: input.resetsAt } : {}),
    ...(input.display !== undefined ? { display: input.display } : {}),
    source: input.source,
  }
}

export function parseRetryAfterMs(
  headers: Record<string, string> | undefined,
  now = Date.now(),
): number {
  const raw = getHeader(headers, "retry-after")
  if (!raw) return DEFAULT_RETRY_AFTER_MS

  const seconds = parseFinite(raw)
  if (seconds !== undefined && seconds > 0) {
    return Math.round(seconds * 1000)
  }

  const parsedDate = Date.parse(raw)
  if (!Number.isNaN(parsedDate)) {
    const diff = parsedDate - now
    if (diff > 0) return Math.round(diff)
  }

  return DEFAULT_RETRY_AFTER_MS
}

export function parseCodexHeaders(
  headers: Record<string, string> | undefined,
  _timestamp = Date.now(),
): UsageQuotaWindow[] {
  if (!headers) return []
  const windows: UsageQuotaWindow[] = []

  const slots: Array<{
    id: string
    fallbackLabel: string
    usedHeader: string
    resetHeader: string
    windowHeader: string
  }> = [
    {
      id: "primary",
      fallbackLabel: "Primary",
      usedHeader: "x-codex-primary-used-percent",
      resetHeader: "x-codex-primary-reset-at",
      windowHeader: "x-codex-primary-window-minutes",
    },
    {
      id: "secondary",
      fallbackLabel: "Secondary",
      usedHeader: "x-codex-secondary-used-percent",
      resetHeader: "x-codex-secondary-reset-at",
      windowHeader: "x-codex-secondary-window-minutes",
    },
  ]

  for (const slot of slots) {
    const used = parseFinite(getHeader(headers, slot.usedHeader))
    if (used === undefined) continue
    const resetsAt = parseTimestampMs(getHeader(headers, slot.resetHeader))
    const minutes = parseFinite(getHeader(headers, slot.windowHeader))
    const label = formatWindowMinutes(minutes, slot.fallbackLabel)
    windows.push(
      makeWindow({
        id: slot.id,
        label,
        usedPercent: used,
        ...(resetsAt !== undefined ? { resetsAt } : {}),
        source: "header",
      }),
    )
  }

  return windows
}

export function parseAnthropicHeaders(
  headers: Record<string, string> | undefined,
  _timestamp = Date.now(),
): UsageQuotaWindow[] {
  if (!headers) return []
  const windows: UsageQuotaWindow[] = []

  const slots: Array<{
    id: string
    label: string
    utilHeader: string
    resetHeader: string
  }> = [
    {
      id: "5h",
      label: "5h",
      utilHeader: "anthropic-ratelimit-unified-5h-utilization",
      resetHeader: "anthropic-ratelimit-unified-5h-reset",
    },
    {
      id: "7d",
      label: "7d",
      utilHeader: "anthropic-ratelimit-unified-7d-utilization",
      resetHeader: "anthropic-ratelimit-unified-7d-reset",
    },
  ]

  for (const slot of slots) {
    const used = normalizeUtilization(getHeader(headers, slot.utilHeader))
    if (used === undefined) continue
    const resetsAt = parseTimestampMs(getHeader(headers, slot.resetHeader))
    windows.push(
      makeWindow({
        id: slot.id,
        label: slot.label,
        usedPercent: used,
        ...(resetsAt !== undefined ? { resetsAt } : {}),
        source: "header",
      }),
    )
  }

  return windows
}

function mapRateLimitWindowId(raw: unknown): { id: string; label: string } {
  if (typeof raw !== "string") return { id: "limit", label: "Limit" }
  const key = raw.trim().toLowerCase()
  if (key === "five_hour" || key === "5h") return { id: "5h", label: "5h" }
  if (key === "seven_day" || key === "7d") return { id: "7d", label: "7d" }
  if (key === "seven_day_sonnet") return { id: "7d_sonnet", label: "7d Sonnet" }
  if (key === "seven_day_opus") return { id: "7d_opus", label: "7d Opus" }
  return key ? { id: key, label: raw.trim() } : { id: "limit", label: "Limit" }
}

function parseSingleRateLimitInfo(
  info: Record<string, unknown>,
  fallbackId?: string,
  fallbackLabel?: string,
): UsageQuotaWindow | undefined {
  const mapped =
    fallbackId && fallbackLabel
      ? { id: fallbackId, label: fallbackLabel }
      : mapRateLimitWindowId(info.rateLimitType ?? info.rate_limit_type ?? info.window ?? info.id)
  const used =
    normalizeUtilization(info.utilization) ??
    parseFinite(info.usedPercent ?? info.used_percent) ??
    (info.status === "rejected" ? 100 : undefined)
  if (used === undefined) return undefined
  const resetsAt = parseTimestampMs(info.resetsAt ?? info.resets_at ?? info.reset)
  const display = typeof info.display === "string" ? info.display : undefined
  return makeWindow({
    id: mapped.id,
    label: mapped.label,
    usedPercent: used,
    ...(resetsAt !== undefined ? { resetsAt } : {}),
    ...(display !== undefined ? { display } : {}),
    source: "stream",
  })
}

export function parseAnthropicStreamEvent(
  streamData: unknown,
  _timestamp = Date.now(),
): UsageQuotaWindow[] {
  if (!isRecord(streamData) || streamData.type !== "rate_limit_event") return []
  const info = streamData.rate_limit_info
  if (!isRecord(info)) return []

  const windows: UsageQuotaWindow[] = []

  if (Array.isArray(info.windows)) {
    for (const item of info.windows) {
      if (!isRecord(item)) continue
      const parsed = parseSingleRateLimitInfo(item)
      if (parsed) windows.push(parsed)
    }
  }

  for (const [field, id, label] of [
    ["five_hour", "5h", "5h"],
    ["seven_day", "7d", "7d"],
  ] as const) {
    const nested = info[field]
    if (!isRecord(nested)) continue
    const parsed = parseSingleRateLimitInfo(nested, id, label)
    if (parsed) windows.push(parsed)
  }

  if (windows.length === 0) {
    const single = parseSingleRateLimitInfo(info)
    if (single) windows.push(single)
  }

  return windows
}

function parseCurrency(raw: unknown): UsageCurrency {
  if (typeof raw === "string") {
    const upper = raw.trim().toUpperCase()
    if (upper === "CNY" || upper === "RMB" || upper.includes("¥") || upper.includes("￥")) {
      return "CNY"
    }
  }
  return "USD"
}

function parseBalanceString(raw: string, fallbackTimestamp: number): UsageBalanceView | undefined {
  const trimmed = raw.trim()
  if (!trimmed) return undefined
  const currency: UsageCurrency =
    trimmed.includes("¥") || trimmed.includes("￥") || /\b(CNY|RMB)\b/i.test(trimmed)
      ? "CNY"
      : "USD"
  const match = /-?\d+(?:,\d{3})*(?:\.\d+)?/.exec(trimmed)
  const amount = match ? Number(match[0].replace(/,/g, "")) : 0
  return {
    amount: Number.isFinite(amount) ? amount : 0,
    currency,
    display: trimmed,
    updatedAt: fallbackTimestamp,
  }
}

function parseBalanceView(raw: unknown, fallbackTimestamp: number): UsageBalanceView | undefined {
  if (typeof raw === "string") return parseBalanceString(raw, fallbackTimestamp)
  if (!isRecord(raw)) return undefined
  const amount = parseFinite(raw.amount)
  if (amount === undefined) return undefined
  const currency = parseCurrency(raw.currency)
  const updatedAt = parseTimestampMs(raw.updatedAt ?? raw.updated_at) ?? fallbackTimestamp
  const display = typeof raw.display === "string" ? raw.display : undefined
  return {
    amount,
    currency,
    ...(display !== undefined ? { display } : {}),
    updatedAt,
  }
}

function isRateLimitError(message: string): boolean {
  return /\b429\b|rate[\s_-]?limit|too many requests/i.test(message)
}

function nonEmptyString(raw: unknown): string | undefined {
  if (typeof raw !== "string") return undefined
  const trimmed = raw.trim()
  return trimmed ? trimmed : undefined
}

function parseMagpieWindow(
  rawWin: Record<string, unknown>,
  fallbackTimestamp: number,
): { window?: UsageQuotaWindow; walletBalance?: UsageBalanceView } {
  const id = nonEmptyString(rawWin.id) ?? nonEmptyString(rawWin.name) ?? "window"
  const winLabel = nonEmptyString(rawWin.label) ?? nonEmptyString(rawWin.name) ?? id
  const resetsAt = parseTimestampMs(rawWin.resetsAt ?? rawWin.resets_at ?? rawWin.reset)
  const display = nonEmptyString(rawWin.display) ?? nonEmptyString(rawWin.balanceText)

  if (rawWin.balance !== undefined || rawWin.balanceText !== undefined) {
    const balanceText = nonEmptyString(rawWin.balanceText)
    const numericBalance = parseFinite(rawWin.balance)
    if (balanceText) {
      const parsed = parseBalanceString(balanceText, fallbackTimestamp)
      if (parsed) return { walletBalance: parsed }
    } else if (numericBalance !== undefined) {
      const unit = nonEmptyString(rawWin.unit)
      const currency = parseCurrency(unit)
      return {
        walletBalance: {
          amount: numericBalance,
          currency,
          ...(unit && currency === "USD" && !unit.includes("$")
            ? { display: `${numericBalance} ${unit}` }
            : {}),
          updatedAt: fallbackTimestamp,
        },
      }
    }
  }

  if (rawWin.unlimited === true) {
    return {
      window: makeWindow({
        id,
        label: winLabel,
        usedPercent: 0,
        ...(resetsAt !== undefined ? { resetsAt } : {}),
        display: display ?? "Unlimited",
        source: "magpie",
      }),
    }
  }

  if (rawWin.text === true && display) {
    return {
      window: {
        id,
        label: winLabel,
        usedPercent: 0,
        remainingPercent: 0,
        ...(resetsAt !== undefined ? { resetsAt } : {}),
        display,
        source: "magpie",
      },
    }
  }

  const usedRaw =
    parseFinite(rawWin.usedPercent ?? rawWin.used_percent ?? rawWin.used) ??
    normalizeUtilization(rawWin.utilization)
  const remainingRaw = parseFinite(
    rawWin.remainingPercent ?? rawWin.remaining_percent ?? rawWin.remaining,
  )
  const usedPercent =
    usedRaw !== undefined ? usedRaw : remainingRaw !== undefined ? 100 - remainingRaw : undefined
  if (usedPercent === undefined) return {}

  return {
    window: makeWindow({
      id,
      label: winLabel,
      usedPercent,
      ...(resetsAt !== undefined ? { resetsAt } : {}),
      ...(display !== undefined ? { display } : {}),
      source: "magpie",
    }),
  }
}

export function parseMagpieQuotas(
  payload: unknown,
  fallbackTimestamp = Date.now(),
): UsageProviderQuota[] {
  const list = Array.isArray(payload)
    ? payload
    : isRecord(payload) && Array.isArray(payload.quotas)
      ? payload.quotas
      : isRecord(payload) && Array.isArray(payload.data)
        ? payload.data
        : undefined
  if (!list) return []

  const providerCounts = new Map<string, number>()
  for (const item of list) {
    if (!isRecord(item)) continue
    const provider = nonEmptyString(item.provider)?.toLowerCase()
    if (!provider) continue
    providerCounts.set(provider, (providerCounts.get(provider) ?? 0) + 1)
  }

  const quotas: UsageProviderQuota[] = []

  for (const item of list) {
    if (!isRecord(item)) continue
    const provider = nonEmptyString(item.provider)
    if (!provider) continue
    const baseLabel =
      nonEmptyString(item.alias) ??
      nonEmptyString(item.label) ??
      nonEmptyString(item.name) ??
      provider
    const user = nonEmptyString(item.user)
    const multi = (providerCounts.get(provider.toLowerCase()) ?? 0) > 1
    const label =
      multi && user && !baseLabel.toLowerCase().includes(user.toLowerCase())
        ? `${baseLabel} · ${user}`
        : baseLabel
    const kind: UsageProviderQuota["kind"] =
      item.kind === "balance" || item.kind === "plan" ? item.kind : "subscription"
    const updatedAt =
      parseTimestampMs(item.updatedAt ?? item.updated_at ?? item.readAt ?? item.asOf) ??
      fallbackTimestamp

    const primaryWindows: UsageQuotaWindow[] = []
    const asideWindows: UsageQuotaWindow[] = []
    let balance = parseBalanceView(item.balance, updatedAt)

    if (Array.isArray(item.windows)) {
      for (const rawWin of item.windows) {
        if (!isRecord(rawWin)) continue
        const parsed = parseMagpieWindow(rawWin, updatedAt)
        if (parsed.walletBalance && !balance) {
          balance = parsed.walletBalance
        }
        if (parsed.window) {
          if (rawWin.aside === true) asideWindows.push(parsed.window)
          else primaryWindows.push(parsed.window)
        }
      }
    }

    const windows = primaryWindows.length > 0 ? primaryWindows : asideWindows
    const retryAfterMs = parseFinite(item.retryAfterMs ?? item.retry_after_ms)
    const rawError = nonEmptyString(item.error)
    const readError = nonEmptyString(item.readError)
    const error = rawError ?? readError

    if (windows.length === 0 && !balance && !error) continue

    let status: UsageProviderQuota["status"]
    if (item.status === "stale" || item.status === "rate_limited" || item.status === "error") {
      status = item.status
    } else if (rawError && windows.length === 0 && !balance) {
      status = isRateLimitError(rawError) ? "rate_limited" : "error"
    } else if (readError) {
      status = "stale"
    } else {
      status = "ok"
    }

    quotas.push({
      provider,
      label,
      kind,
      windows,
      ...(balance ? { balance } : {}),
      status,
      updatedAt,
      ...(retryAfterMs !== undefined && retryAfterMs > 0 ? { retryAfterMs } : {}),
      ...(error !== undefined ? { error } : {}),
    })
  }

  return quotas
}

export function mergeQuotaWindows(
  existing: readonly UsageQuotaWindow[],
  incoming: readonly UsageQuotaWindow[],
): UsageQuotaWindow[] {
  const map = new Map<string, UsageQuotaWindow>()
  for (const win of existing) map.set(win.id, win)
  for (const win of incoming) map.set(win.id, win)
  return [...map.values()]
}
