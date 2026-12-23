import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { mkdtemp } from "node:fs/promises"
import { createServer, type Server } from "node:http"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { UsageQuotasResponse, UsageSettingsView, UsageSummaryResponse } from "@piggy/protocol"
import { afterEach, describe, expect, it } from "vitest"
import {
  buildPriceCandidates,
  computeEventCost,
  evalBalanceExpr,
  isFreeModelName,
  loadModelsDevCache,
  loadPricingCatalog,
  parseAnthropicHeaders,
  parseAnthropicStreamEvent,
  parseCodexHeaders,
  parseMagpieQuotas,
  parseModelsDevPayload,
  parseRetryAfterMs,
  PricingStore,
  refreshModelsDevCatalog,
  stripSafeModelSuffixes,
  UsageService,
  UsageValidationError,
} from "../src/domains/usage/index.js"
import Gateway from "../src/index.js"

const tempDirs: string[] = []
const services: UsageService[] = []
const gateways: Gateway[] = []
const servers: Server[] = []

afterEach(async () => {
  for (const gw of gateways.splice(0)) await gw.stop()
  for (const svc of services.splice(0)) svc.close()
  for (const server of servers.splice(0)) {
    await new Promise<void>((resolve) => server.close(() => resolve()))
  }
  for (const dir of tempDirs.splice(0)) rmSync(dir, { recursive: true, force: true, maxRetries: 5 })
})

async function setup() {
  const root = await mkdtemp(join(tmpdir(), "piggy-usage-p2-"))
  const sessionDir = join(root, "sessions")
  const agentDir = join(root, "agent")
  mkdirSync(sessionDir, { recursive: true })
  mkdirSync(agentDir, { recursive: true })
  tempDirs.push(root)
  return { root, sessionDir, agentDir }
}

function jsonl(entries: readonly Record<string, unknown>[]): string {
  return `${entries.map((entry) => JSON.stringify(entry)).join("\n")}\n`
}

function mockJsonResponse(body: unknown, status = 200, headers: Record<string, string> = {}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json", ...headers },
  })
}

async function startMockServer(
  handler: (url: string, headers: Record<string, string>) => { status?: number; body: unknown },
) {
  const server = createServer((req, res) => {
    const hdrs: Record<string, string> = {}
    for (const [k, v] of Object.entries(req.headers)) {
      if (typeof v === "string") hdrs[k.toLowerCase()] = v
    }
    const result = handler(req.url ?? "/", hdrs)
    res.writeHead(result.status ?? 200, { "Content-Type": "application/json" })
    res.end(JSON.stringify(result.body))
  })
  servers.push(server)
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", () => resolve()))
  const address = server.address()
  if (!address || typeof address === "string") throw new Error("mock server has no port")
  return `http://127.0.0.1:${address.port}`
}

describe("Usage P2-1 pricing intelligence", () => {
  it("strips only safe suffixes and builds relay prefix candidates", () => {
    expect(stripSafeModelSuffixes("claude-sonnet-4-5-20250929-high")).toBe("claude-sonnet-4-5")
    expect(stripSafeModelSuffixes("claude-opus-4-2025-05-14[1m]")).toBe("claude-opus-4")
    expect(stripSafeModelSuffixes("deepseek-v3-latest")).toBe("deepseek-v3")
    expect(stripSafeModelSuffixes("claude-sonnet-4-v1:0")).toBe("claude-sonnet-4")
    expect(stripSafeModelSuffixes("gemini-2.5-flash-lite")).toBe("gemini-2.5-flash-lite")
    expect(stripSafeModelSuffixes("gpt-5-codex")).toBe("gpt-5-codex")

    const candidates = buildPriceCandidates(
      "magpie",
      "openrouter/anthropic/claude-sonnet-4-5-20250929",
    )
    expect(candidates).toContain("magpie/openrouter/anthropic/claude-sonnet-4-5-20250929")
    expect(candidates).toContain("openrouter/anthropic/claude-sonnet-4-5")
    expect(candidates).toContain("anthropic/claude-sonnet-4-5")

    const inferred = buildPriceCandidates("magpie", "opencode-go/deepseek-v3")
    expect(inferred).toContain("magpie/opencode-go/deepseek-v3")
    expect(inferred).toContain("opencode-go/deepseek-v3")
    expect(inferred).toContain("deepseek/deepseek-v3")
  })

  it("recognizes :free and -free models as local_free unless overridden", async () => {
    const { sessionDir, agentDir } = await setup()
    const pricingStore = new PricingStore(join(sessionDir, "usage-pricing.json"))
    expect(isFreeModelName("deepseek-v4.1-flash-free")).toBe(true)
    expect(isFreeModelName("muse-ember-1.1:free")).toBe(true)
    expect(isFreeModelName("gpt-5")).toBe(false)

    const catalog = loadPricingCatalog(agentDir, { pricingStore })
    const freeRes = computeEventCost(
      {
        provider: "openrouter",
        model: "muse-ember-1.1:free",
        inputTokens: 1000,
        outputTokens: 500,
        cacheRead: 0,
        cacheWrite: 0,
        cacheWrite1h: 0,
        rawCostUsd: null,
      },
      catalog,
    )
    expect(freeRes).toEqual({ costSource: "local_free", billedMicroUsd: 0, equivMicroUsd: 0 })

    const dashFree = computeEventCost(
      {
        provider: "magpie",
        model: "deepseek-v4.1-flash-free",
        inputTokens: 1000,
        outputTokens: 500,
        cacheRead: 0,
        cacheWrite: 0,
        cacheWrite1h: 0,
        rawCostUsd: null,
      },
      catalog,
    )
    expect(dashFree).toEqual({ costSource: "local_free", billedMicroUsd: 0, equivMicroUsd: 0 })

    await pricingStore.setModelPrice("magpie/deepseek-v4.1-flash-free", {
      input: 1,
      output: 2,
      free: false,
    })
    const overridden = loadPricingCatalog(agentDir, { pricingStore })
    const paidRes = computeEventCost(
      {
        provider: "magpie",
        model: "deepseek-v4.1-flash-free",
        inputTokens: 1_000_000,
        outputTokens: 500_000,
        cacheRead: 0,
        cacheWrite: 0,
        cacheWrite1h: 0,
        rawCostUsd: null,
      },
      overridden,
    )
    expect(paidRes).toEqual({ costSource: "actual", billedMicroUsd: 2_000_000, equivMicroUsd: 0 })
  })

  it("prevents loose prefix matching for flash-lite and codex variants", async () => {
    const { sessionDir, agentDir } = await setup()
    const cachePath = join(sessionDir, "models-dev-cache.json")
    writeFileSync(
      cachePath,
      JSON.stringify({
        updatedAt: Date.now(),
        models: {
          "google/gemini-9-flash": { input: 0.5, output: 1, cacheRead: 0, cacheWrite: 0 },
          "openai/gpt-9": { input: 2, output: 4, cacheRead: 0, cacheWrite: 0 },
        },
      }),
    )
    const catalog = loadPricingCatalog(agentDir, { modelsDevCachePath: cachePath })

    const liteRes = computeEventCost(
      {
        provider: "google",
        model: "gemini-9-flash-lite",
        inputTokens: 1000,
        outputTokens: 500,
        cacheRead: 0,
        cacheWrite: 0,
        cacheWrite1h: 0,
        rawCostUsd: null,
      },
      catalog,
    )
    expect(liteRes.costSource).toBe("unpriced")

    const codexRes = computeEventCost(
      {
        provider: "openai",
        model: "gpt-9-codex",
        inputTokens: 1000,
        outputTokens: 500,
        cacheRead: 0,
        cacheWrite: 0,
        cacheWrite1h: 0,
        rawCostUsd: null,
      },
      catalog,
    )
    expect(codexRes.costSource).toBe("unpriced")
  })

  it("applies cost.tiers when prompt tokens exceed inputTokensAbove", async () => {
    const { sessionDir, agentDir } = await setup()
    const cachePath = join(sessionDir, "models-dev-cache.json")
    const parsed = parseModelsDevPayload({
      anthropic: {
        models: {
          "claude-custom-tier": {
            cost: {
              input: 3,
              output: 15,
              cache_read: 0.3,
              cache_write: 3.75,
              tiers: [
                {
                  inputTokensAbove: 200_000,
                  input: 6,
                  output: 22.5,
                  cache_read: 0.6,
                  cache_write: 7.5,
                },
              ],
            },
          },
        },
      },
    })
    writeFileSync(cachePath, JSON.stringify({ updatedAt: Date.now(), models: parsed }))
    const catalog = loadPricingCatalog(agentDir, { modelsDevCachePath: cachePath })

    const low = computeEventCost(
      {
        provider: "anthropic",
        model: "claude-custom-tier",
        inputTokens: 100_000,
        outputTokens: 10_000,
        cacheRead: 100_000,
        cacheWrite: 0,
        cacheWrite1h: 0,
        rawCostUsd: null,
      },
      catalog,
    )
    expect(low.billedMicroUsd).toBe(480_000)

    const high = computeEventCost(
      {
        provider: "anthropic",
        model: "claude-custom-tier",
        inputTokens: 150_000,
        outputTokens: 10_000,
        cacheRead: 100_000,
        cacheWrite: 0,
        cacheWrite1h: 0,
        rawCostUsd: null,
      },
      catalog,
    )
    expect(high.billedMicroUsd).toBe(1_185_000)
  })

  it("enforces pricing priority, triggers repricing on override changes, and persists models.dev cache", async () => {
    const { sessionDir, agentDir } = await setup()
    const ts = Date.now()
    writeFileSync(
      join(sessionDir, "s1.jsonl"),
      jsonl([
        { type: "session", id: "s1", cwd: "/proj/p2", timestamp: ts },
        {
          type: "message",
          id: "m1",
          message: {
            role: "assistant",
            provider: "magpie",
            model: "custom/mystery-model",
            timestamp: ts,
            usage: { input: 1_000_000, output: 1_000_000, cacheRead: 0, cacheWrite: 0 },
          },
        },
      ]),
    )

    let shouldFail = false
    const mockFetch: typeof fetch = async () => {
      if (shouldFail) return mockJsonResponse({ error: "boom" }, 500)
      return mockJsonResponse({
        custom: {
          models: {
            "mystery-model": {
              cost: { input: 2, output: 3, cache_read: 0.2, cache_write: 0 },
            },
          },
        },
      })
    }

    const svc = new UsageService({ sessionDir, agentDir, fetchImpl: mockFetch, now: () => ts })
    services.push(svc)

    const initial = svc.query({ range: "7d" })
    expect(initial.totals.unpricedRequests).toBe(1)
    expect(initial.currency).toBe("USD")
    expect(initial.cnyRate).toBe(7.25)

    const refreshed = await svc.refreshPricing()
    expect(refreshed).toEqual({ ok: true, updatedAt: ts, modelCount: 1 })
    const afterModelsDev = svc.query({ range: "7d" })
    expect(afterModelsDev.totals.unpricedRequests).toBe(0)
    expect(afterModelsDev.totals.billedMicroUsd).toBe(5_000_000)
    expect(afterModelsDev.modelsDevUpdatedAt).toBe(ts)

    shouldFail = true
    await expect(
      refreshModelsDevCatalog(svc.modelsDevCachePath, mockFetch, ts + 1000),
    ).rejects.toThrow()
    expect(loadModelsDevCache(svc.modelsDevCachePath)?.updatedAt).toBe(ts)

    await svc.setModelPrice("magpie/custom/mystery-model", { input: 10, output: 20 })
    const afterOverride = svc.query({ range: "7d" })
    expect(afterOverride.totals.billedMicroUsd).toBe(30_000_000)

    await svc.setModelPrice("magpie/custom/mystery-model", { input: 0, output: 0, free: true })
    const afterFree = svc.query({ range: "7d" })
    expect(afterFree.totals.billedMicroUsd).toBe(0)
    expect(afterFree.byModel[0]?.costSource).toBe("local_free")

    await svc.setModelPrice("magpie/custom/mystery-model", null)
    const afterDelete = svc.query({ range: "7d" })
    expect(afterDelete.totals.billedMicroUsd).toBe(5_000_000)

    const patched = await svc.patchSettings({ currency: "CNY", cnyRate: 7.1 })
    expect(patched.currency).toBe("CNY")
    expect(patched.cnyRate).toBe(7.1)
    const withCurrency = svc.query({ range: "7d" })
    expect(withCurrency.currency).toBe("CNY")
    expect(withCurrency.cnyRate).toBe(7.1)

    await expect(svc.patchSettings({ cnyRate: -1 })).rejects.toThrow(UsageValidationError)
    await expect(svc.patchSettings({ currency: "EUR" })).rejects.toThrow(UsageValidationError)
  })
})

describe("Usage P2-2 quotas, passive capture, and balance probing", () => {
  it("evaluates balance expressions safely without eval", () => {
    const payload = {
      data: { total_available: 1_500_000, bonus: 500_000 },
      balance_infos: [{ total_balance: "42.50" }],
      nested: { "with-dash": 10 },
    }
    expect(evalBalanceExpr(payload, "$data.total_available / 500000")).toBe(3)
    expect(evalBalanceExpr(payload, "($data.total_available + $data.bonus) / 500000")).toBe(4)
    expect(evalBalanceExpr(payload, "$balance_infos[0].total_balance * 2")).toBe(85)
    expect(evalBalanceExpr(payload, "$nested['with-dash'] - 2")).toBe(8)
    expect(evalBalanceExpr(payload, "$data.total_available / 0")).toBeUndefined()
    expect(evalBalanceExpr(payload, "process.exit(1)")).toBeUndefined()
    expect(evalBalanceExpr(payload, "$missing.value")).toBeUndefined()
  })

  it("parses Codex headers, Anthropic headers, SSE rate_limit_event, retry-after, and Magpie quotas", () => {
    const ts = 1_700_000_000_000
    const codex = parseCodexHeaders(
      {
        "x-codex-primary-used-percent": "37.5",
        "x-codex-primary-reset-at": "1700003600",
        "x-codex-primary-window-minutes": "300",
        "x-codex-secondary-used-percent": "12",
        "x-codex-secondary-reset-at": "1700604800",
        "x-codex-secondary-window-minutes": "10080",
      },
      ts,
    )
    expect(codex).toHaveLength(2)
    expect(codex[0]).toMatchObject({
      id: "primary",
      label: "5h",
      usedPercent: 37.5,
      remainingPercent: 62.5,
      resetsAt: 1_700_003_600_000,
      source: "header",
    })
    expect(codex[1]?.label).toBe("7d")

    const anthropic = parseAnthropicHeaders(
      {
        "anthropic-ratelimit-unified-5h-utilization": "0.42",
        "anthropic-ratelimit-unified-5h-reset": "1700003600",
        "anthropic-ratelimit-unified-7d-utilization": "0.18",
        "anthropic-ratelimit-unified-7d-reset": "1700604800",
      },
      ts,
    )
    expect(anthropic[0]).toMatchObject({ id: "5h", usedPercent: 42, remainingPercent: 58 })
    expect(anthropic[1]).toMatchObject({ id: "7d", usedPercent: 18, remainingPercent: 82 })

    const sse = parseAnthropicStreamEvent(
      {
        type: "rate_limit_event",
        rate_limit_info: {
          rateLimitType: "five_hour",
          utilization: 0.65,
          resetsAt: 1700007200,
        },
      },
      ts,
    )
    expect(sse[0]).toMatchObject({
      id: "5h",
      label: "5h",
      usedPercent: 65,
      remainingPercent: 35,
      source: "stream",
    })

    expect(parseRetryAfterMs({ "Retry-After": "120" }, ts)).toBe(120_000)
    expect(parseRetryAfterMs({}, ts)).toBe(300_000)

    const magpie = parseMagpieQuotas(
      {
        quotas: [
          {
            provider: "claude-code",
            label: "Claude Code",
            kind: "subscription",
            windows: [{ id: "5h", label: "5h", usedPercent: 25 }],
          },
        ],
      },
      ts,
    )
    expect(magpie[0]?.windows[0]).toMatchObject({
      id: "5h",
      usedPercent: 25,
      remainingPercent: 75,
      source: "magpie",
    })

    const realMagpie = parseMagpieQuotas(
      {
        object: "list",
        data: [
          {
            provider: "claude",
            name: "Claude",
            user: "alice@example.com",
            kind: "subscription",
            windows: [
              {
                name: "5h",
                used: 38,
                remaining: 62,
                resetsAt: "2026-12-23T15:00:00Z",
              },
              {
                name: "Extra",
                used: 10,
                remaining: 90,
                aside: true,
              },
            ],
          },
          {
            provider: "claude",
            name: "Claude",
            user: "bob@example.com",
            kind: "subscription",
            windows: [{ name: "5h", used: 90, remaining: 10 }],
          },
          {
            provider: "deepseek",
            name: "DeepSeek",
            kind: "balance",
            windows: [],
            balance: "¥42.80",
          },
          {
            provider: "opencode-go",
            name: "OpenCode Go",
            kind: "plan",
            windows: [],
            error: "this key has no OpenCode Go subscription",
          },
          {
            provider: "empty-ghost",
            name: "Empty Ghost",
            kind: "subscription",
            windows: [],
          },
        ],
      },
      ts,
    )
    expect(realMagpie).toHaveLength(4)
    expect(realMagpie[0]).toMatchObject({
      provider: "claude",
      label: "Claude · alice@example.com",
      status: "ok",
    })
    expect(realMagpie[0]?.windows).toHaveLength(1)
    expect(realMagpie[0]?.windows[0]).toMatchObject({
      id: "5h",
      label: "5h",
      usedPercent: 38,
      remainingPercent: 62,
      resetsAt: Date.parse("2026-12-23T15:00:00Z"),
      source: "magpie",
    })
    expect(realMagpie[1]?.label).toBe("Claude · bob@example.com")
    expect(realMagpie[2]).toMatchObject({
      provider: "deepseek",
      label: "DeepSeek",
      kind: "balance",
      status: "ok",
      balance: { amount: 42.8, currency: "CNY", display: "¥42.80" },
    })
    expect(realMagpie[3]).toMatchObject({
      provider: "opencode-go",
      label: "OpenCode Go",
      status: "error",
      error: "this key has no OpenCode Go subscription",
    })
  })

  it("queries built-in balances, custom balance path, loopback magpie, and respects 429 backoff", async () => {
    const { sessionDir, agentDir } = await setup()
    let nowMs = 1_700_000_000_000
    const calls: string[] = []

    writeFileSync(
      join(agentDir, "auth.json"),
      JSON.stringify({
        openrouter: { type: "api_key", key: "sk-or-secret-test" },
        deepseek: { type: "api_key", key: "sk-ds-secret-test" },
        "my-relay": { type: "api_key", key: "sk-relay-secret" },
      }),
    )
    writeFileSync(
      join(agentDir, "models.json"),
      JSON.stringify({
        providers: {
          "local-magpie": { baseUrl: "http://127.0.0.1:43123/v1" },
        },
      }),
    )

    const mockFetch: typeof fetch = async (input) => {
      const url =
        typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url
      calls.push(url)

      if (url === "https://openrouter.ai/api/v1/credits") {
        return mockJsonResponse({ data: { total_credits: 20, total_usage: 5.5 } })
      }
      if (url === "https://api.deepseek.com/user/balance") {
        return mockJsonResponse({
          balance_infos: [{ currency: "CNY", total_balance: "88.25" }],
        })
      }
      if (url === "https://relay.example.com/api/balance") {
        return mockJsonResponse({ data: { total_available: 2_500_000 } })
      }
      if (url === "http://127.0.0.1:43123/v1/magpie/quotas") {
        return mockJsonResponse({
          quotas: [
            {
              provider: "magpie-codex",
              label: "Magpie Codex",
              kind: "subscription",
              windows: [{ id: "5h", label: "5h", usedPercent: 40 }],
            },
          ],
        })
      }
      return mockJsonResponse({ error: "unexpected" }, 404)
    }

    const svc = new UsageService({
      sessionDir,
      agentDir,
      fetchImpl: mockFetch,
      now: () => nowMs,
    })
    services.push(svc)

    await svc.patchSettings({
      balanceConfigs: {
        "my-relay": {
          url: "https://relay.example.com/api/balance",
          path: "$data.total_available / 500000",
          currency: "USD",
        },
      },
    })

    svc.ingestProviderSignal({
      provider: "anthropic",
      status: 200,
      headers: { "anthropic-ratelimit-unified-5h-utilization": "0.3" },
      timestamp: nowMs,
    })

    const quotas = await svc.getQuotas({ refresh: true })
    const byProvider = new Map(quotas.quotas.map((q) => [q.provider, q]))

    expect(byProvider.get("anthropic")?.windows[0]).toMatchObject({
      usedPercent: 30,
      remainingPercent: 70,
    })
    expect(byProvider.get("openrouter")?.balance).toMatchObject({ amount: 14.5, currency: "USD" })
    expect(byProvider.get("deepseek")?.balance).toMatchObject({ amount: 88.25, currency: "CNY" })
    expect(byProvider.get("my-relay")?.balance).toMatchObject({ amount: 5, currency: "USD" })
    expect(byProvider.get("magpie-codex")?.windows[0]).toMatchObject({
      usedPercent: 40,
      source: "magpie",
    })

    calls.length = 0
    svc.ingestProviderSignal({
      provider: "openrouter",
      status: 429,
      headers: { "retry-after": "180" },
      timestamp: nowMs,
    })
    const limited = await svc.getQuotas({ refresh: true })
    const orEntry = limited.quotas.find((q) => q.provider === "openrouter")
    expect(orEntry?.status).toBe("rate_limited")
    expect(orEntry?.retryAfterMs).toBe(180_000)
    expect(calls).not.toContain("https://openrouter.ai/api/v1/credits")
    expect(calls).toContain("https://api.deepseek.com/user/balance")

    const cacheContent = readFileSync(svc.quotas.cachePath, "utf-8")
    expect(cacheContent).not.toContain("sk-or-secret-test")
    expect(cacheContent).not.toContain("sk-ds-secret-test")
    expect(cacheContent).not.toContain("sk-relay-secret")

    nowMs += 181_000
    calls.length = 0
    const recovered = await svc.getQuotas({ refresh: true })
    expect(calls).toContain("https://openrouter.ai/api/v1/credits")
    expect(recovered.quotas.find((q) => q.provider === "openrouter")?.status).toBe("ok")
  })

  it("serves P2 HTTP routes end-to-end with validation errors", async () => {
    const { sessionDir, agentDir } = await setup()
    const relayUrl = await startMockServer((url, headers) => {
      if (url === "/balance" && headers.authorization === "Bearer sk-local-relay") {
        return { body: { quota: 1_000_000 } }
      }
      if (url === "/v1/magpie/quotas") {
        return {
          body: {
            quotas: [
              {
                provider: "local-sub",
                label: "Local Sub",
                kind: "subscription",
                windows: [{ id: "5h", label: "5h", usedPercent: 15 }],
              },
            ],
          },
        }
      }
      return { status: 404, body: { error: "not found" } }
    })

    writeFileSync(
      join(agentDir, "auth.json"),
      JSON.stringify({ "local-relay": { type: "api_key", key: "sk-local-relay" } }),
    )
    writeFileSync(
      join(agentDir, "models.json"),
      JSON.stringify({
        providers: { "local-relay": { baseUrl: `${relayUrl}/v1` } },
      }),
    )

    const gw = new Gateway({ sessionDir, agentDir, port: 0 })
    gateways.push(gw)
    const port = await gw.start()
    const base = `http://127.0.0.1:${port}`
    const authHeaders = {
      Authorization: gw.authorizationHeader(),
      "Content-Type": "application/json",
    }

    const badSettings = await fetch(`${base}/api/v1/platform/usage/settings`, {
      method: "PATCH",
      headers: authHeaders,
      body: JSON.stringify({ cnyRate: 0 }),
    })
    expect(badSettings.status).toBe(400)
    expect((await badSettings.json()) as { code: string }).toMatchObject({
      code: "INVALID_REQUEST",
    })

    const patchRes = await fetch(`${base}/api/v1/platform/usage/settings`, {
      method: "PATCH",
      headers: authHeaders,
      body: JSON.stringify({
        currency: "CNY",
        cnyRate: 7.3,
        balanceConfigs: {
          "local-relay": { url: `${relayUrl}/balance`, path: "$quota / 250000", currency: "USD" },
        },
      }),
    })
    expect(patchRes.status).toBe(200)
    const settings = (await patchRes.json()) as UsageSettingsView
    expect(settings.currency).toBe("CNY")
    expect(settings.cnyRate).toBe(7.3)

    const putPricing = await fetch(`${base}/api/v1/platform/usage/pricing`, {
      method: "PUT",
      headers: authHeaders,
      body: JSON.stringify({
        modelKey: "Magpie/Foo",
        price: { input: 1, output: 2, free: true },
      }),
    })
    expect(putPricing.status).toBe(200)
    const updatedSettings = (await putPricing.json()) as UsageSettingsView
    expect(updatedSettings.models["magpie/foo"]?.free).toBe(true)

    const summaryRes = await fetch(`${base}/api/v1/platform/usage?range=7d`, {
      headers: authHeaders,
    })
    expect(summaryRes.status).toBe(200)
    const summary = (await summaryRes.json()) as UsageSummaryResponse
    expect(summary.currency).toBe("CNY")
    expect(summary.cnyRate).toBe(7.3)
    expect(summary.priceOverrides["magpie/foo"]?.free).toBe(true)

    const quotasRes = await fetch(`${base}/api/v1/platform/usage/quotas?refresh=1`, {
      headers: authHeaders,
    })
    expect(quotasRes.status).toBe(200)
    const quotas = (await quotasRes.json()) as UsageQuotasResponse
    expect(quotas.quotas.find((q) => q.provider === "local-relay")?.balance?.amount).toBe(4)
    expect(quotas.quotas.find((q) => q.provider === "local-sub")?.windows[0]?.usedPercent).toBe(15)
  })
})
