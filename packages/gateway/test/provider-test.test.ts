import { describe, expect, it, vi } from "vitest"
import { ProviderService } from "../src/domains/providers/index.js"

const model = { id: "claude-sonnet", name: "Claude Sonnet", provider: "anthropic" }

function testRuntime(
  options: { configured?: boolean; fail?: boolean; errorMessage?: string } = {},
) {
  const completeSimple = vi.fn(async () => {
    if (options.fail) throw new Error("401 invalid api key")
    return {
      stopReason: options.errorMessage ? "error" : "stop",
      ...(options.errorMessage ? { errorMessage: options.errorMessage } : {}),
    }
  })
  const provider = {
    id: "anthropic",
    name: "Anthropic",
    auth: { apiKey: { login: async () => undefined } },
    getModels: () => [model],
  }
  return {
    completeSimple,
    getAvailable: async () => [model],
    getProvider: (id: string) => (id === "anthropic" ? provider : undefined),
    getProviderAuthStatus: () => ({ configured: options.configured ?? true, source: "stored" }),
    getModels: (id?: string) => (id === "anthropic" ? [model] : []),
  }
}

const service = (runtime: unknown) => new ProviderService({ runtime: async () => runtime as never })

describe("ProviderService.testConnection", () => {
  it("未指定模型时优先选非推理/免费模型，指定 modelId 时按指定测试", async () => {
    const heavy = {
      id: "claude-opus-thinking",
      name: "Opus",
      provider: "anthropic",
      reasoning: true,
    }
    const free = {
      id: "fast-model:free",
      name: "Fast Free",
      provider: "anthropic",
      reasoning: false,
    }
    const runtime = testRuntime()
    runtime.getModels = (id?: string) => (id === "anthropic" ? [heavy, free] : [])

    const autoRes = await service(runtime).testConnection("anthropic")
    expect(autoRes.ok).toBe(true)
    expect(runtime.completeSimple).toHaveBeenLastCalledWith(free, expect.anything(), {
      maxTokens: 16,
    })

    const explicitRes = await service(runtime).testConnection("anthropic", heavy.id)
    expect(explicitRes.ok).toBe(true)
    expect(runtime.completeSimple).toHaveBeenLastCalledWith(heavy, expect.anything(), {
      maxTokens: 16,
    })
  })

  it("上游抛错时返回原文", async () => {
    const result = await service(testRuntime({ fail: true })).testConnection("anthropic")

    expect(result).toEqual({ ok: false, message: "401 invalid api key" })
  })

  it("stopReason 为 error 时返回错误消息并截断到 500 字", async () => {
    const result = await service(testRuntime({ errorMessage: "x".repeat(600) })).testConnection(
      "anthropic",
    )

    expect(result.ok).toBe(false)
    expect(result.message).toHaveLength(500)
  })

  it("未知供应商 404，未配置或没有模型 409", async () => {
    await expect(service(testRuntime()).testConnection("missing")).rejects.toMatchObject({
      status: 404,
    })
    await expect(
      service(testRuntime({ configured: false })).testConnection("anthropic"),
    ).rejects.toMatchObject({ status: 409 })
    await expect(
      service(testRuntime()).testConnection("anthropic", "missing-model"),
    ).rejects.toMatchObject({ status: 409 })
  })
})
