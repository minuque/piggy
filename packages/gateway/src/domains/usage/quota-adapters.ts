import type {
  UsageBalanceView,
  UsageCurrency,
  UsageProviderQuota,
  UsageQuotaWindow,
} from "@piggy/protocol"
import { evalBalanceExpr } from "./balance-expr.js"

export interface DirectQuotaParseResult {
  kind: UsageProviderQuota["kind"]
  windows?: UsageQuotaWindow[]
  balance?: UsageBalanceView
}

export interface DirectQuotaAdapter {
  label: string
  authKind: "api_key" | "oauth_refresh"
  allowedOrigins: readonly string[]
  buildRequest(token: string): { url: string; headers: Record<string, string> }
  parse(payload: unknown, now: number): DirectQuotaParseResult | undefined
}

const FIXED_POINT_UNITS_PER_CENT = 1_000_000

function isRecord(value: unknown): value is Record<string, unknown> {
  return Boolean(value) && typeof value === "object" && !Array.isArray(value)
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

function roundPercent(value: number): number {
  const clamped = Math.max(0, Math.min(100, value))
  return Math.round(clamped * 100) / 100
}

function makeWindow(input: {
  id: string
  label: string
  usedPercent: number
  resetsAt?: number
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
    source: "api",
  }
}

export function formatBalanceAmount(amount: number, currency: UsageCurrency): string {
  const rounded = Math.round(amount * 100) / 100
  const symbol = currency === "CNY" ? "¥" : "$"
  return `${symbol}${rounded.toFixed(2)}`
}

function makeBalance(amount: number, currency: UsageCurrency, now: number): UsageBalanceView {
  return {
    amount: Math.round(amount * 10_000) / 10_000,
    currency,
    display: formatBalanceAmount(amount, currency),
    updatedAt: now,
  }
}

function bearerHeaders(token: string, extra: Record<string, string> = {}): Record<string, string> {
  return {
    Accept: "application/json",
    Authorization: `Bearer ${token}`,
    ...extra,
  }
}

function stripBearerPrefix(token: string): string {
  return token.trim().replace(/^bearer\s+/i, "")
}

function parseMiniMaxBalance(
  payload: unknown,
  currency: UsageCurrency,
  now: number,
): DirectQuotaParseResult | undefined {
  const amount =
    evalBalanceExpr(payload, "$cash_balance") ??
    evalBalanceExpr(payload, "$data.cash_balance") ??
    evalBalanceExpr(payload, "$balance") ??
    evalBalanceExpr(payload, "$data.balance")
  if (amount === undefined) return undefined
  return { kind: "balance", balance: makeBalance(amount, currency, now) }
}

function parseMiniMaxTokenPlan(payload: unknown, now: number): DirectQuotaParseResult | undefined {
  const root = isRecord(payload) && isRecord(payload.data) ? payload.data : payload
  if (!isRecord(root)) return undefined
  const rawList = Array.isArray(root.model_remains)
    ? root.model_remains
    : Array.isArray(root.remains)
      ? root.remains
      : undefined
  if (!rawList || rawList.length === 0) return undefined

  const first = rawList.find(isRecord)
  if (!first) return undefined

  if (first.status === 3) {
    return {
      kind: "plan",
      windows: [makeWindow({ id: "plan", label: "Plan", usedPercent: 0, display: "Unlimited" })],
    }
  }

  const windows: UsageQuotaWindow[] = []
  const slots: Array<{
    id: string
    label: string
    totalKey: string
    usageKey: string
    remainKey: string
    resetKey: string
    remainsTimeKey: string
  }> = [
    {
      id: "5h",
      label: "5h",
      totalKey: "current_interval_total_count",
      usageKey: "current_interval_usage_count",
      remainKey: "current_interval_remaining_count",
      resetKey: "end_time",
      remainsTimeKey: "remains_time",
    },
    {
      id: "7d",
      label: "7d",
      totalKey: "current_weekly_total_count",
      usageKey: "current_weekly_usage_count",
      remainKey: "current_weekly_remaining_count",
      resetKey: "weekly_end_time",
      remainsTimeKey: "weekly_remains_time",
    },
  ]

  for (const slot of slots) {
    const total = parseFinite(first[slot.totalKey])
    if (total === undefined || total <= 0) continue
    const remainingCount = parseFinite(first[slot.remainKey])
    const usageCount = parseFinite(first[slot.usageKey])
    let usedPercent: number | undefined
    if (remainingCount !== undefined) {
      usedPercent = ((total - remainingCount) / total) * 100
    } else if (usageCount !== undefined) {
      usedPercent = ((total - usageCount) / total) * 100
      if (usageCount <= total && first.usage_is_consumed === true) {
        usedPercent = (usageCount / total) * 100
      }
    }
    if (usedPercent === undefined) continue

    let resetsAt = parseTimestampMs(first[slot.resetKey])
    if (resetsAt === undefined) {
      const remTime = parseFinite(first[slot.remainsTimeKey])
      if (remTime !== undefined && remTime > 0) {
        resetsAt = now + (remTime > 86_400 * 14 ? Math.round(remTime) : Math.round(remTime * 1000))
      }
    }
    windows.push(
      makeWindow({
        id: slot.id,
        label: slot.label,
        usedPercent,
        ...(resetsAt !== undefined ? { resetsAt } : {}),
      }),
    )
  }

  if (windows.length === 0) return undefined
  return { kind: "plan", windows }
}

function makeMiniMaxAdapter(
  label: string,
  origin: string,
  currency: UsageCurrency,
): DirectQuotaAdapter {
  return {
    label,
    authKind: "api_key",
    allowedOrigins: [origin],
    buildRequest(token) {
      const isPayg = token.trim().startsWith("sk-api-")
      return {
        url: isPayg ? `${origin}/account/query_balance` : `${origin}/v1/token_plan/remains`,
        headers: bearerHeaders(token),
      }
    },
    parse(payload, now) {
      return parseMiniMaxBalance(payload, currency, now) ?? parseMiniMaxTokenPlan(payload, now)
    },
  }
}

function parseZaiQuota(payload: unknown): DirectQuotaParseResult | undefined {
  const root = isRecord(payload) && isRecord(payload.data) ? payload.data : payload
  if (!isRecord(root) || !Array.isArray(root.limits)) return undefined

  const windows: UsageQuotaWindow[] = []
  for (const item of root.limits) {
    if (!isRecord(item)) continue
    const type = typeof item.type === "string" ? item.type.toUpperCase() : ""
    const pct = parseFinite(item.percentage)
    if (pct === undefined) continue
    const unit = parseFinite(item.unit)
    const num = parseFinite(item.number) ?? 1
    const resetsAt = parseTimestampMs(item.nextResetTime)

    let id = type.toLowerCase() || "quota"
    let label = "Quota"
    if (type === "TIME_LIMIT") {
      id = "mcp"
      label = "MCP"
    } else if (unit === 3) {
      id = `${Math.round(num)}h`
      label = `${Math.round(num)}h`
    } else if (unit === 6) {
      id = num === 1 ? "7d" : `${Math.round(num)}w`
      label = num === 1 ? "7d" : `${Math.round(num)}w`
    } else if (unit === 5) {
      id = "month"
      label = "Month"
    }

    const cur = parseFinite(item.currentValue)
    const maxVal = parseFinite(item.usage)
    const display =
      type === "TIME_LIMIT" && cur !== undefined && maxVal !== undefined && maxVal > 0
        ? `${Math.round(cur)} / ${Math.round(maxVal)}`
        : undefined

    windows.push(
      makeWindow({
        id,
        label,
        usedPercent: pct,
        ...(resetsAt !== undefined ? { resetsAt } : {}),
        ...(display !== undefined ? { display } : {}),
      }),
    )
  }

  if (windows.length === 0) return undefined
  return { kind: "plan", windows }
}

function makeZaiAdapter(label: string, origin: string): DirectQuotaAdapter {
  return {
    label,
    authKind: "api_key",
    allowedOrigins: [origin],
    buildRequest(token) {
      return {
        url: `${origin}/api/monitor/usage/quota/limit`,
        headers: {
          Accept: "application/json",
          Authorization: stripBearerPrefix(token),
        },
      }
    },
    parse(payload) {
      return parseZaiQuota(payload)
    },
  }
}

function formatKimiWindowLabel(duration: number | undefined, unit: unknown): string {
  const n = duration !== undefined && duration > 0 ? Math.round(duration) : 0
  const rawUnit = typeof unit === "string" ? unit.toUpperCase() : ""
  if (rawUnit.includes("MINUTE")) {
    if (n >= 1440 && n % 1440 === 0) return `${n / 1440}d`
    if (n >= 60 && n % 60 === 0) return `${n / 60}h`
    return n > 0 ? `${n}m` : "Window"
  }
  if (rawUnit.includes("HOUR")) return n > 0 ? `${n}h` : "5h"
  if (rawUnit.includes("DAY")) return n > 0 ? `${n}d` : "7d"
  return n > 0 ? `${n}h` : "Window"
}

function parseKimiWindowRatio(detail: Record<string, unknown>): number | undefined {
  const limit = parseFinite(detail.limit)
  const used = parseFinite(detail.used)
  const remaining = parseFinite(detail.remaining)
  if (limit !== undefined && limit > 0) {
    if (used !== undefined) return (used / limit) * 100
    if (remaining !== undefined) return ((limit - remaining) / limit) * 100
  }
  const ratio = parseFinite(detail.ratio ?? detail.usedPercent ?? detail.used_percent)
  if (ratio !== undefined) return ratio <= 1 ? ratio * 100 : ratio
  return undefined
}

function parseKimiCodingQuota(payload: unknown, now: number): DirectQuotaParseResult | undefined {
  if (!isRecord(payload)) return undefined
  const windows: UsageQuotaWindow[] = []

  if (isRecord(payload.usage)) {
    const usedPercent = parseKimiWindowRatio(payload.usage)
    if (usedPercent !== undefined) {
      const resetsAt = parseTimestampMs(payload.usage.resetTime ?? payload.usage.resetsAt)
      windows.push(
        makeWindow({
          id: "7d",
          label: "7d",
          usedPercent,
          ...(resetsAt !== undefined ? { resetsAt } : {}),
        }),
      )
    }
  }

  if (Array.isArray(payload.limits)) {
    for (let i = 0; i < payload.limits.length; i++) {
      const entry = payload.limits[i]
      if (!isRecord(entry)) continue
      const detail = isRecord(entry.detail) ? entry.detail : entry
      const usedPercent = parseKimiWindowRatio(detail)
      if (usedPercent === undefined) continue
      const win = isRecord(entry.window) ? entry.window : undefined
      const label = formatKimiWindowLabel(parseFinite(win?.duration), win?.timeUnit)
      const resetsAt = parseTimestampMs(detail.resetTime ?? detail.resetsAt)
      windows.push(
        makeWindow({
          id: `${label.toLowerCase()}_${i}`,
          label,
          usedPercent,
          ...(resetsAt !== undefined ? { resetsAt } : {}),
        }),
      )
    }
  }

  let balance: UsageBalanceView | undefined
  if (isRecord(payload.boosterWallet)) {
    const rawAmount = parseFinite(
      payload.boosterWallet.balance ?? payload.boosterWallet.availableBalance,
    )
    if (rawAmount !== undefined) {
      const cents = rawAmount / FIXED_POINT_UNITS_PER_CENT
      const currency: UsageCurrency = payload.boosterWallet.currency === "USD" ? "USD" : "CNY"
      balance = makeBalance(cents / 100, currency, now)
    }
  }

  if (windows.length === 0 && !balance) return undefined
  return {
    kind: windows.length > 0 ? "plan" : "balance",
    ...(windows.length > 0 ? { windows } : {}),
    ...(balance ? { balance } : {}),
  }
}

function parseCopilotQuota(payload: unknown): DirectQuotaParseResult | undefined {
  if (!isRecord(payload)) return undefined
  const windows: UsageQuotaWindow[] = []
  const resetAt = parseTimestampMs(
    payload.quota_reset_date_utc ?? payload.quota_reset_date ?? payload.limited_user_reset_date,
  )

  const snapshots = isRecord(payload.quota_snapshots) ? payload.quota_snapshots : undefined
  if (snapshots) {
    for (const [key, id, label] of [
      ["premium_interactions", "premium", "Premium"],
      ["chat", "chat", "Chat"],
    ] as const) {
      const snap = snapshots[key]
      if (!isRecord(snap)) continue
      if (snap.unlimited === true) {
        if (key === "premium_interactions") {
          windows.push(makeWindow({ id, label, usedPercent: 0, display: "Unlimited" }))
        }
        continue
      }
      const remPct = parseFinite(snap.percent_remaining)
      const ent = parseFinite(snap.entitlement)
      const rem = parseFinite(snap.remaining)
      let usedPercent: number | undefined
      if (remPct !== undefined) {
        usedPercent = 100 - remPct
      } else if (ent !== undefined && ent > 0 && rem !== undefined) {
        usedPercent = ((ent - rem) / ent) * 100
      }
      if (usedPercent === undefined) continue
      const display =
        ent !== undefined && ent > 0 && rem !== undefined
          ? `${Math.max(0, Math.round(ent - rem))} / ${Math.round(ent)}`
          : undefined
      windows.push(
        makeWindow({
          id,
          label,
          usedPercent,
          ...(resetAt !== undefined ? { resetsAt: resetAt } : {}),
          ...(display !== undefined ? { display } : {}),
        }),
      )
    }
  }

  if (windows.length === 0) return undefined
  return { kind: "subscription", windows }
}

function parseOpenCodeGoQuota(payload: unknown): DirectQuotaParseResult | undefined {
  if (!isRecord(payload) || !isRecord(payload.usage)) return undefined
  const windows: UsageQuotaWindow[] = []
  for (const [key, id, label] of [
    ["rolling", "5h", "5h"],
    ["weekly", "7d", "7d"],
    ["monthly", "month", "Month"],
  ] as const) {
    const slot = payload.usage[key]
    if (!isRecord(slot)) continue
    const percent = parseFinite(slot.percent)
    if (percent === undefined) continue
    const resetsAt = percent > 0 ? parseTimestampMs(slot.resetsAt) : undefined
    windows.push(
      makeWindow({
        id,
        label,
        usedPercent: percent,
        ...(resetsAt !== undefined ? { resetsAt } : {}),
      }),
    )
  }
  if (windows.length === 0) return undefined
  return { kind: "plan", windows }
}

export const DIRECT_QUOTA_ADAPTERS: Record<string, DirectQuotaAdapter> = {
  openrouter: {
    label: "OpenRouter",
    authKind: "api_key",
    allowedOrigins: ["https://openrouter.ai"],
    buildRequest(token) {
      return { url: "https://openrouter.ai/api/v1/credits", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
      const amount = evalBalanceExpr(payload, "$data.total_credits - $data.total_usage")
      if (amount === undefined) return undefined
      return { kind: "balance", balance: makeBalance(amount, "USD", now) }
    },
  },
  deepseek: {
    label: "DeepSeek",
    authKind: "api_key",
    allowedOrigins: ["https://api.deepseek.com"],
    buildRequest(token) {
      return { url: "https://api.deepseek.com/user/balance", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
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
            return { kind: "balance", balance: makeBalance(amount, currency, now) }
          }
        }
      }
      const fallback = evalBalanceExpr(payload, "$balance_infos[0].total_balance")
      return fallback !== undefined
        ? { kind: "balance", balance: makeBalance(fallback, "CNY", now) }
        : undefined
    },
  },
  moonshot: {
    label: "Moonshot",
    authKind: "api_key",
    allowedOrigins: ["https://api.moonshot.cn"],
    buildRequest(token) {
      return { url: "https://api.moonshot.cn/v1/users/me/balance", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
      const amount = evalBalanceExpr(payload, "$data.available_balance")
      return amount !== undefined
        ? { kind: "balance", balance: makeBalance(amount, "CNY", now) }
        : undefined
    },
  },
  "moonshotai-cn": {
    label: "Moonshot CN",
    authKind: "api_key",
    allowedOrigins: ["https://api.moonshot.cn"],
    buildRequest(token) {
      return { url: "https://api.moonshot.cn/v1/users/me/balance", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
      const amount = evalBalanceExpr(payload, "$data.available_balance")
      return amount !== undefined
        ? { kind: "balance", balance: makeBalance(amount, "CNY", now) }
        : undefined
    },
  },
  moonshotai: {
    label: "Moonshot AI",
    authKind: "api_key",
    allowedOrigins: ["https://api.moonshot.ai"],
    buildRequest(token) {
      return { url: "https://api.moonshot.ai/v1/users/me/balance", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
      const amount = evalBalanceExpr(payload, "$data.available_balance")
      return amount !== undefined
        ? { kind: "balance", balance: makeBalance(amount, "USD", now) }
        : undefined
    },
  },
  kimi: {
    label: "Kimi",
    authKind: "api_key",
    allowedOrigins: ["https://api.moonshot.cn"],
    buildRequest(token) {
      return { url: "https://api.moonshot.cn/v1/users/me/balance", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
      const amount = evalBalanceExpr(payload, "$data.available_balance")
      return amount !== undefined
        ? { kind: "balance", balance: makeBalance(amount, "CNY", now) }
        : undefined
    },
  },
  "kimi-coding": {
    label: "Kimi Coding",
    authKind: "api_key",
    allowedOrigins: ["https://api.kimi.com"],
    buildRequest(token) {
      return { url: "https://api.kimi.com/coding/v1/usages", headers: bearerHeaders(token) }
    },
    parse: parseKimiCodingQuota,
  },
  "kimi-for-coding": {
    label: "Kimi Coding",
    authKind: "api_key",
    allowedOrigins: ["https://api.kimi.com"],
    buildRequest(token) {
      return { url: "https://api.kimi.com/coding/v1/usages", headers: bearerHeaders(token) }
    },
    parse: parseKimiCodingQuota,
  },
  siliconflow: {
    label: "SiliconFlow",
    authKind: "api_key",
    allowedOrigins: ["https://api.siliconflow.cn"],
    buildRequest(token) {
      return { url: "https://api.siliconflow.cn/v1/user/info", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
      const amount =
        evalBalanceExpr(payload, "$data.totalBalance") ?? evalBalanceExpr(payload, "$data.balance")
      return amount !== undefined
        ? { kind: "balance", balance: makeBalance(amount, "CNY", now) }
        : undefined
    },
  },
  minimax: makeMiniMaxAdapter("MiniMax", "https://api.minimax.io", "USD"),
  "minimax-cn": makeMiniMaxAdapter("MiniMax CN", "https://api.minimaxi.com", "CNY"),
  zai: makeZaiAdapter("Z.AI", "https://api.z.ai"),
  "zai-coding-cn": makeZaiAdapter("GLM Coding", "https://open.bigmodel.cn"),
  zhipu: makeZaiAdapter("Zhipu GLM", "https://open.bigmodel.cn"),
  "github-copilot": {
    label: "GitHub Copilot",
    authKind: "oauth_refresh",
    allowedOrigins: ["https://api.github.com", "https://api.individual.githubcopilot.com"],
    buildRequest(token) {
      return {
        url: "https://api.github.com/copilot_internal/user",
        headers: bearerHeaders(token, { "X-GitHub-Api-Version": "2025-05-01" }),
      }
    },
    parse(payload) {
      return parseCopilotQuota(payload)
    },
  },
  "opencode-go": {
    label: "OpenCode Go",
    authKind: "api_key",
    allowedOrigins: ["https://opencode.ai"],
    buildRequest(token) {
      return { url: "https://opencode.ai/zen/go/v1/usage", headers: bearerHeaders(token) }
    },
    parse(payload) {
      return parseOpenCodeGoQuota(payload)
    },
  },
  "vercel-ai-gateway": {
    label: "Vercel AI Gateway",
    authKind: "api_key",
    allowedOrigins: ["https://ai-gateway.vercel.sh"],
    buildRequest(token) {
      return { url: "https://ai-gateway.vercel.sh/v1/credits", headers: bearerHeaders(token) }
    },
    parse(payload, now) {
      const amount = evalBalanceExpr(payload, "$balance")
      return amount !== undefined
        ? { kind: "balance", balance: makeBalance(amount, "USD", now) }
        : undefined
    },
  },
}
