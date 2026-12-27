import { describe, expect, it } from "vitest"

import { projectProvider, modelFilter, toggleEnabledModel } from "../src/domains/providers/index.js"

type Auth = Record<string, unknown>

const provider = (auth: Auth, id = "anthropic") =>
  ({
    id,
    name: id,
    baseUrl: "https://api.example.com",
    auth,
  }) as never
const model = (id: string, extra: Record<string, unknown> = {}) => ({
  id,
  name: id,
  reasoning: true,
  contextWindow: 200_000,
  maxTokens: 32_000,
  cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 },
  input: ["text"],
  api: "anthropic-messages",
  provider: "anthropic",
  ...extra,
})

describe("projectProvider", () => {
  it("区分可填 Key、可订阅登录与只能走环境变量", () => {
    const apiKeyOnly = projectProvider(
      provider({ apiKey: { login: async () => undefined } }),
      { configured: false },
      [],
      {},
      "builtin",
    )
    const oauthOnly = projectProvider(
      provider({ oauth: { login: async () => undefined } }),
      { configured: false },
      [],
      {},
      "builtin",
    )
    const ambientOnly = projectProvider(
      provider({ apiKey: { resolve: async () => undefined } }),
      { configured: false },
      [],
      {},
      "builtin",
    )
    const both = projectProvider(
      provider({
        apiKey: { login: async () => undefined },
        oauth: { login: async () => undefined },
      }),
      { configured: false },
      [],
      {},
      "builtin",
    )

    expect(apiKeyOnly.capabilities).toEqual({ apiKey: true, oauth: false, ambient: false })
    expect(oauthOnly.capabilities).toEqual({ apiKey: false, oauth: true, ambient: false })
    expect(ambientOnly.capabilities).toEqual({ apiKey: false, oauth: false, ambient: true })
    expect(both.capabilities).toEqual({ apiKey: true, oauth: true, ambient: false })
  })
})

describe("enabledModels", () => {
  const models = [
    { provider: "anthropic", id: "opus" },
    { provider: "anthropic", id: "sonnet" },
  ]

  it("支持 provider/model、裸 id 与 thinking 后缀", () => {
    expect(modelFilter(undefined)("anthropic", "opus")).toBe(true)
    expect(modelFilter(["anthropic/opus"])("anthropic", "opus")).toBe(true)
    expect(modelFilter(["opus"])("anthropic", "opus")).toBe(true)
    expect(modelFilter(["anthropic/opus:high"])("anthropic", "opus")).toBe(true)
    expect(modelFilter(["anthropic/sonnet"])("anthropic", "opus")).toBe(false)
    expect(modelFilter([])("anthropic", "opus")).toBe(false)
  })

  it("关闭一个模型写入其余模型，重新打开全部后清空", () => {
    expect(toggleEnabledModel(undefined, models, "anthropic", "opus", false)).toEqual([
      "anthropic/sonnet",
    ])
    expect(
      toggleEnabledModel(["anthropic/sonnet"], models, "anthropic", "opus", true),
    ).toBeUndefined()
    expect(toggleEnabledModel(undefined, models, "anthropic", "opus", true)).toBeUndefined()
  })

  it("含 / 的引用按供应商解析，不把其他供应商的引用当裸 id", () => {
    const enabled = ["deepseek/deepseek-flash", "openrouter/meta/muse-ember-1.1:free"]
    expect(modelFilter(enabled)("deepseek", "deepseek-flash")).toBe(true)
    expect(modelFilter(enabled)("magpie", "deepseek/deepseek-flash")).toBe(false)
    expect(modelFilter(enabled)("openrouter", "meta/muse-ember-1.1:free")).toBe(true)
    expect(modelFilter(enabled)("magpie", "openrouter/meta/muse-ember-1.1:free")).toBe(false)
    expect(
      modelFilter(["magpie/deepseek/deepseek-flash"])("magpie", "deepseek/deepseek-flash"),
    ).toBe(true)
    expect(modelFilter(["magpie/deepseek/deepseek-flash"])("deepseek", "deepseek-flash")).toBe(
      false,
    )
  })

  it("供应商下模型 id 含 / 时开关不被其他供应商引用打开", () => {
    const view = projectProvider(
      provider({}, "magpie"),
      { configured: true, source: "stored" },
      [model("deepseek/deepseek-flash") as never],
      {},
      "custom",
      null,
      modelFilter(["deepseek/deepseek-flash"]),
    )
    expect(view.models.map((item) => item.enabled)).toEqual([false])
  })

  it("关闭一个供应商的同名模型不关其他供应商，裸 id 也一样", () => {
    const twins = [
      { provider: "anthropic", id: "opus" },
      { provider: "other", id: "opus" },
      { provider: "anthropic", id: "sonnet" },
    ]
    expect(
      toggleEnabledModel(
        ["anthropic/opus", "other/opus", "anthropic/sonnet"],
        twins,
        "anthropic",
        "opus",
        false,
      ),
    ).toEqual(["other/opus", "anthropic/sonnet"])
    expect(toggleEnabledModel(["opus"], twins, "anthropic", "opus", false)).toEqual(["other/opus"])
    expect(toggleEnabledModel(["opus"], twins, "anthropic", "opus", true)).toEqual([
      "other/opus",
      "anthropic/opus",
    ])
  })

  it("开关含 / 的模型 id 只动自己供应商的引用", () => {
    const routed = [
      { provider: "deepseek", id: "deepseek-flash" },
      { provider: "magpie", id: "deepseek/deepseek-flash" },
      { provider: "anthropic", id: "sonnet" },
    ]
    expect(
      toggleEnabledModel(
        ["deepseek/deepseek-flash"],
        routed,
        "magpie",
        "deepseek/deepseek-flash",
        false,
      ),
    ).toEqual(["deepseek/deepseek-flash"])
    expect(
      toggleEnabledModel(
        ["deepseek/deepseek-flash"],
        routed,
        "magpie",
        "deepseek/deepseek-flash",
        true,
      ),
    ).toEqual(["deepseek/deepseek-flash", "magpie/deepseek/deepseek-flash"])
    expect(
      toggleEnabledModel(
        ["deepseek/deepseek-flash", "magpie/deepseek/deepseek-flash"],
        routed,
        "deepseek",
        "deepseek-flash",
        false,
      ),
    ).toEqual(["magpie/deepseek/deepseek-flash"])
  })

  it("关闭最后一个模型得到空列表，再从空列表只打开一个", () => {
    expect(toggleEnabledModel(["anthropic/opus"], models, "anthropic", "opus", false)).toEqual([])
    expect(toggleEnabledModel([], models, "anthropic", "sonnet", true)).toEqual([
      "anthropic/sonnet",
    ])
  })
})
