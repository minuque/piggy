import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { SettingsManager } from "@earendil-works/pi-coding-agent"
import { afterEach, describe, expect, it, vi } from "vitest"
import { ProviderService } from "../src/domains/providers/index.js"

function fakeSettings() {
  const levels = new Map<string, string>()
  return {
    levels,
    setModelThinkingLevel: vi.fn((provider: string, model: string, level: string) => {
      levels.set(`${provider}/${model}`, level)
    }),
    removeModelThinkingLevel: vi.fn((provider: string, model: string) => {
      levels.delete(`${provider}/${model}`)
    }),
    flush: vi.fn(async () => undefined),
    getAllModelThinkingLevels: () => Object.fromEntries(levels),
    getDefaultProvider: () => undefined,
    getDefaultModel: () => undefined,
  }
}

function paramRuntime() {
  const refresh = vi.fn(async () => ({ aborted: false, errors: new Map() }))
  const providers = ["anthropic", "ollama"].map((id) => ({
    id,
    name: id,
    auth: { apiKey: { login: async () => undefined } },
  }))
  return {
    refresh,
    getAvailable: async () => [],
    getProvider: (id: string) => providers.find((provider) => provider.id === id),
    getProviders: () => providers,
  }
}

let tempDir: string | undefined

afterEach(async () => {
  if (tempDir) await rm(tempDir, { recursive: true, force: true, maxRetries: 5 })
  tempDir = undefined
})

async function serviceWith(models: Record<string, unknown>) {
  tempDir = await mkdtemp(join(tmpdir(), "piggy-params-"))
  const agentDir = join(tempDir, "agent")
  const modelsPath = join(agentDir, "models.json")
  const settings = fakeSettings()
  const runtime = paramRuntime()

  await mkdir(agentDir, { recursive: true })
  await writeFile(modelsPath, JSON.stringify(models))

  const providers = new ProviderService({
    runtime: async () => runtime as never,
    agentDir,
    settings: settings as never,
  })
  return { providers, modelsPath, settings, runtime }
}

async function saved(modelsPath: string) {
  return JSON.parse(await readFile(modelsPath, "utf-8")) as {
    providers: Record<string, Record<string, unknown>>
  }
}

describe("updateModelParams", () => {
  it("内置供应商写 modelOverrides，不新增 models", async () => {
    const { providers, modelsPath, runtime } = await serviceWith({ providers: {} })

    await providers.updateModelParams("anthropic", "claude-sonnet", {
      maxTokens: 8192,
      contextWindow: 400_000,
      samplingParams: { temperature: 0.3 },
    })

    const body = await saved(modelsPath)

    expect(body.providers.anthropic?.modelOverrides).toEqual({
      "claude-sonnet": {
        maxTokens: 8192,
        contextWindow: 400_000,
        samplingParams: { temperature: 0.3 },
      },
    })
    expect(body.providers.anthropic?.models).toBeUndefined()
    expect(runtime.refresh).toHaveBeenCalledWith({ providers: ["anthropic"], allowNetwork: true })
  })

  it("带 baseUrl 的内置覆盖仍按内置处理", async () => {
    const { providers, modelsPath } = await serviceWith({
      providers: { anthropic: { baseUrl: "https://proxy.example/v1" } },
    })

    await providers.updateModelParams("anthropic", "claude-sonnet", { maxTokens: 1024 })

    const body = await saved(modelsPath)

    expect(body.providers.anthropic?.models).toBeUndefined()
    expect(body.providers.anthropic?.modelOverrides).toEqual({
      "claude-sonnet": { maxTokens: 1024 },
    })
  })

  it("自定义供应商写进对应 models 条目", async () => {
    const { providers, modelsPath } = await serviceWith({
      providers: { ollama: { name: "Ollama", models: [{ id: "llama3", name: "Llama 3" }] } },
    })

    await providers.updateModelParams("ollama", "llama3", { maxTokens: 4096 })

    const body = await saved(modelsPath)

    expect(body.providers.ollama?.models).toEqual([
      { id: "llama3", name: "Llama 3", maxTokens: 4096 },
    ])
    expect(body.providers.ollama?.modelOverrides).toBeUndefined()
  })

  it("null 删除键，清空后去掉整个覆盖条目", async () => {
    const { providers, modelsPath } = await serviceWith({
      providers: {
        anthropic: {
          modelOverrides: { "claude-sonnet": { maxTokens: 8192, contextWindow: 200_000 } },
        },
      },
    })

    await providers.updateModelParams("anthropic", "claude-sonnet", {
      maxTokens: null,
      contextWindow: null,
      samplingParams: null,
    })

    const body = await saved(modelsPath)

    expect(body.providers.anthropic?.modelOverrides).toEqual({})
  })

  it("thinking 经 SettingsManager 写入并 flush，null 删除", async () => {
    const { providers, settings } = await serviceWith({ providers: {} })

    await providers.updateModelParams("anthropic", "claude-sonnet", { thinkingLevel: "high" })

    expect(settings.levels.get("anthropic/claude-sonnet")).toBe("high")
    expect(settings.flush).toHaveBeenCalledTimes(1)

    await providers.updateModelParams("anthropic", "claude-sonnet", { thinkingLevel: null })

    expect(settings.levels.has("anthropic/claude-sonnet")).toBe(false)
    expect(settings.flush).toHaveBeenCalledTimes(2)
  })

  it("超出规格范围与非法取值拒绝为 400", async () => {
    const { providers } = await serviceWith({ providers: {} })

    for (const params of [
      { maxTokens: -1 },
      { maxTokens: 1_000_001 },
      { contextWindow: 999 },
      { thinkingLevel: "bogus" as never },
      { samplingParams: [1] as never },
      { samplingParams: { temperature: { value: 1 } } },
    ]) {
      await expect(
        providers.updateModelParams("anthropic", "claude-sonnet", params),
      ).rejects.toMatchObject({ status: 400 })
    }
  })
})

describe("model compactionOverride", () => {
  it("updateModelParams 写入与清空 settings.json 单模型压缩覆盖，listProviders 暴露默认值与覆盖", async () => {
    tempDir = await mkdtemp(join(tmpdir(), "piggy-compaction-override-"))
    const agentDir = join(tempDir, "agent")

    await mkdir(agentDir, { recursive: true })
    await writeFile(join(agentDir, "models.json"), JSON.stringify({ providers: {} }))
    await writeFile(
      join(agentDir, "settings.json"),
      JSON.stringify({ compaction: { reserveTokens: 12_000, keepRecentTokens: 18_000 } }),
    )

    const settings = SettingsManager.create(tempDir, agentDir)
    const model = {
      id: "claude-sonnet",
      name: "Claude Sonnet",
      provider: "anthropic",
      api: "anthropic-messages",
      reasoning: true,
      input: ["text"],
      contextWindow: 200_000,
      maxTokens: 8192,
      cost: { input: 3, output: 15, cacheRead: 0.3, cacheWrite: 3.75 },
    }
    const providersList = [
      {
        id: "anthropic",
        name: "Anthropic",
        baseUrl: "https://api.anthropic.com",
        auth: { apiKey: { login: async () => undefined } },
        getModels: () => [model],
      },
    ]
    const runtime = {
      refresh: vi.fn(async () => ({ aborted: false, errors: new Map() })),
      getAvailable: async () => [model],
      getProvider: (id: string) => providersList.find((provider) => provider.id === id),
      getProviders: () => providersList,
      getProviderAuthStatus: () => ({ configured: true, source: "environment" }),
      hasConfiguredAuth: () => true,
    }
    const service = new ProviderService({
      runtime: async () => runtime as never,
      agentDir,
      settings: settings as never,
    })

    await expect(
      service.updateModelParams("anthropic", "claude-sonnet", {
        compactionReserveTokens: -1,
      }),
    ).rejects.toMatchObject({ status: 400 })
    await expect(
      service.updateModelParams("anthropic", "claude-sonnet", {
        compactionKeepRecentTokens: 1.5,
      }),
    ).rejects.toMatchObject({ status: 400 })

    await service.updateModelParams("anthropic", "claude-sonnet", {
      compactionReserveTokens: 9_000,
      compactionKeepRecentTokens: 14_000,
    })

    const savedSettings = JSON.parse(await readFile(join(agentDir, "settings.json"), "utf8")) as {
      compaction?: Record<string, unknown>
    }

    expect(savedSettings.compaction).toEqual({
      reserveTokens: 12_000,
      keepRecentTokens: 18_000,
      modelOverrides: {
        "anthropic/claude-sonnet": { reserveTokens: 9_000, keepRecentTokens: 14_000 },
      },
    })

    const catalog = await service.listProviders()

    expect(catalog.compactionDefaults).toEqual({ reserveTokens: 12_000, keepRecentTokens: 18_000 })
    expect(catalog.providers[0]?.models[0]?.compactionOverride).toEqual({
      reserveTokens: 9_000,
      keepRecentTokens: 14_000,
    })

    await service.updateModelParams("anthropic", "claude-sonnet", {
      compactionReserveTokens: null,
      compactionKeepRecentTokens: null,
    })

    const resetCatalog = await service.listProviders()

    expect(resetCatalog.providers[0]?.models[0]?.compactionOverride).toBeUndefined()
  })
})
