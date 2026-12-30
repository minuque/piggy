import { readFile } from "node:fs/promises"
import { join } from "node:path"
import { getAgentDir, SettingsManager } from "@earendil-works/pi-coding-agent"
import type {
  CustomProviderInput,
  DefaultModelPatch,
  DefaultModelView,
  ModelMetadata,
  ModelParamsPatch,
  ProviderListResponse,
  ProviderProbeInput,
  ProviderProbeResult,
  ProviderTestResult,
  ThinkingLevel,
} from "@piggy/protocol"

import { toModelMetadata } from "./model-metadata.js"
import { ModelsConfigError, ProviderConfigStore } from "./models-config.js"
import { hasAuthHeader, probeModels } from "./model-probe.js"
import { patchModelCompactionOverride, PI_SETTINGS_DEFAULTS } from "../extensions/index.js"
import {
  applyRequestConfig,
  applyToCustomModel,
  costInputOf,
  applyToOverrides,
  errorText,
  hasModelFields,
  isCustomConfig,
  keyHint,
  objectOf,
  validatePatch,
  type StoredCredential,
} from "./provider-config.js"
import { ProviderServiceError } from "./provider-error.js"
import { LoginSessions, type LoginEventView } from "./provider-login.js"
import {
  compactionContextOf,
  isThinkingLevel,
  modelFilter,
  projectProvider,
  toggleEnabledModel,
  type ModelRuntimeLike,
} from "./provider-view.js"

export { ProviderServiceError } from "./provider-error.js"

export type { LoginEvent, LoginEventView } from "./provider-login.js"

type AuthType = Parameters<ModelRuntimeLike["login"]>[1]

export interface ProviderServiceOptions {
  runtime: () => Promise<ModelRuntimeLike>
  onCatalogChange?: () => void
  agentDir?: string
  modelsPath?: string
  settings?: SettingsManager
}

export class ProviderService {
  readonly agentDir: string
  readonly modelsPath: string
  private readonly customStore: ProviderConfigStore
  private settingsPromise?: Promise<SettingsManager>
  private readonly logins = new LoginSessions()

  constructor(private readonly options: ProviderServiceOptions) {
    this.agentDir = options.agentDir ?? getAgentDir()
    this.modelsPath = options.modelsPath ?? join(this.agentDir, "models.json")
    this.customStore = new ProviderConfigStore(this.modelsPath)
  }

  async listProviders(): Promise<ProviderListResponse> {
    const runtime = await this.runtime()
    const settings = await this.settings()
    const thinkingLevels = settings.getAllModelThinkingLevels()
    const isEnabled = modelFilter(settings.getEnabledModels())
    const [stored, credentials] = await Promise.all([this.storedProviders(), this.credentials()])
    const { overrides: compactionOverrides, defaults: compactionDefaults } = compactionContextOf(
      settings,
      PI_SETTINGS_DEFAULTS.compaction,
    )

    const providers = runtime
      .getProviders()
      .map((provider) =>
        projectProvider(
          provider,
          runtime.getProviderAuthStatus(provider.id),
          provider.getModels(),
          thinkingLevels,
          isCustomConfig(objectOf(stored[provider.id])) ? "custom" : "builtin",
          keyHint(credentials[provider.id]),
          isEnabled,
          objectOf(stored[provider.id]),
          compactionOverrides,
        ),
      )
    return { providers, defaultModel: defaultModelOf(settings), compactionDefaults }
  }

  async refreshAll(): Promise<ProviderListResponse> {
    const runtime = await this.runtime()

    await runtime.refresh({ allowNetwork: true })
    const catalog = await this.listProviders()
    this.catalogChanged()
    return catalog
  }

  async listModels(): Promise<{
    models: ModelMetadata[]
    defaultModel: DefaultModelView | null
    scopedModels: boolean
  }> {
    const runtime = await this.runtime()
    const settings = await this.settings()
    const enabledModels = settings.getEnabledModels()
    const isEnabled = modelFilter(enabledModels)
    const models = await runtime.getAvailable()
    const visible = models
      .filter((model) => isEnabled(model.provider, model.id))
      .map((model) => toModelMetadata(model, runtime.hasConfiguredAuth(model.provider)))
    const configured = defaultModelOf(settings)
    return {
      models: visible,
      defaultModel:
        configured &&
        visible.some((m) => m.provider === configured.provider && m.id === configured.id)
          ? configured
          : null,
      scopedModels: enabledModels !== undefined,
    }
  }

  async login(providerId: string, type: AuthType): Promise<{ loginId: string }> {
    const runtime = await this.runtime()
    const provider = runtime.getProvider(providerId)

    if (!provider) throw new ProviderServiceError(404, "NOT_FOUND")

    const supported =
      type === "api_key" ? Boolean(provider.auth.apiKey?.login) : Boolean(provider.auth.oauth)

    if (!supported) throw new ProviderServiceError(400, "INVALID_REQUEST")

    if (this.logins.isActive(providerId)) throw new ProviderServiceError(409, "LOGIN_IN_PROGRESS")
    return {
      loginId: this.logins.start(providerId, type, runtime, () => this.refreshProvider(providerId)),
    }
  }

  async testConnection(providerId: string, modelId?: string): Promise<ProviderTestResult> {
    const runtime = await this.runtime()

    if (!runtime.getProvider(providerId)) throw new ProviderServiceError(404, "NOT_FOUND")

    if (!runtime.getProviderAuthStatus(providerId).configured) {
      throw new ProviderServiceError(409, "NOT_CONFIGURED")
    }

    const models = runtime.getModels(providerId)
    const model = modelId ? models.find((item) => item.id === modelId) : pickTestModel(models)

    if (!model) throw new ProviderServiceError(409, "NO_MODELS")

    const started = Date.now()
    const maxTokens =
      typeof model.maxTokens === "number" && model.maxTokens > 0 && model.maxTokens < 16
        ? model.maxTokens
        : 16

    try {
      const message = await runtime.completeSimple(
        model,
        { messages: [{ role: "user", content: "ping", timestamp: started }] },
        { maxTokens },
      )

      if (message.stopReason === "error" || message.stopReason === "aborted") {
        return {
          ok: false,
          message: errorText(message.errorMessage ?? message.stopReason),
        }
      }

      return { ok: true, latencyMs: Date.now() - started }
    } catch (error) {
      return { ok: false, message: errorText(error) }
    }
  }

  async probeModels(input: ProviderProbeInput): Promise<ProviderProbeResult> {
    const apiKey = input.apiKey?.trim() || (await this.savedKey(input))
    return probeModels({ ...input, ...(apiKey ? { apiKey } : {}) })
  }

  private async savedKey(input: ProviderProbeInput): Promise<string | undefined> {
    if (!input.providerId || hasAuthHeader(input.headers)) return undefined
    const runtime = await this.runtime()
    const trim = (url: string | undefined) => url?.trim().replace(/\/+$/, "")

    if (trim(runtime.getProvider(input.providerId)?.baseUrl) !== trim(input.baseUrl)) {
      return undefined
    }

    const resolved = await runtime.getAuth(input.providerId).catch(() => undefined)
    return resolved?.auth.apiKey
  }

  async updateModelParams(
    providerId: string,
    modelId: string,
    patch: ModelParamsPatch,
  ): Promise<void> {
    const runtime = await this.runtime()

    if (!runtime.getProvider(providerId)) throw new ProviderServiceError(404, "NOT_FOUND")
    validatePatch(patch)

    if (patch.thinkingLevel !== undefined) {
      const settings = await this.settings()

      if (patch.thinkingLevel === null) settings.removeModelThinkingLevel(providerId, modelId)
      else settings.setModelThinkingLevel(providerId, modelId, patch.thinkingLevel)
      await settings.flush()
    }

    if (hasModelFields(patch)) {
      const custom = await this.isCustomProvider(providerId)

      await this.mutateCustom((config) => {
        const providers = objectOf(config.providers)
        const provider = objectOf(providers[providerId])

        if (custom) applyToCustomModel(provider, modelId, patch)
        else applyToOverrides(provider, modelId, patch)
        providers[providerId] = provider
        config.providers = providers
      })
    }

    if (
      patch.compactionReserveTokens !== undefined ||
      patch.compactionKeepRecentTokens !== undefined
    ) {
      await patchModelCompactionOverride(this.agentDir, `${providerId}/${modelId}`, {
        ...(patch.compactionReserveTokens !== undefined
          ? { reserveTokens: patch.compactionReserveTokens }
          : {}),
        ...(patch.compactionKeepRecentTokens !== undefined
          ? { keepRecentTokens: patch.compactionKeepRecentTokens }
          : {}),
      })
      await this.reloadSettings()
    }

    await this.refreshProvider(providerId)
  }

  async setModelEnabled(providerId: string, modelId: string, enabled: boolean): Promise<void> {
    const runtime = await this.runtime()
    const provider = runtime.getProvider(providerId)

    if (!provider) throw new ProviderServiceError(404, "NOT_FOUND")

    const models = runtime.getModels()
    const target = models.find((model) => model.provider === providerId && model.id === modelId)

    if (!target) throw new ProviderServiceError(404, "MODEL_NOT_FOUND")

    const settings = await this.settings()
    const current = settings.getEnabledModels()
    const next = toggleEnabledModel(
      current,
      models.map((model) => ({ provider: model.provider, id: model.id })),
      providerId,
      modelId,
      enabled,
    )

    settings.setEnabledModels(next)
    await settings.flush()
    this.catalogChanged()
  }

  async saveCustom(input: CustomProviderInput): Promise<void> {
    await this.mutateCustom((config) => {
      const providers = objectOf(config.providers)
      const existing = objectOf(providers[input.id])
      const provider: Record<string, unknown> = {
        ...existing,
        name: input.name,
        api: input.api,
      }

      if (input.baseUrl) provider.baseUrl = input.baseUrl
      else delete provider.baseUrl

      if (input.apiKey) provider.apiKey = input.apiKey
      applyRequestConfig(provider, existing, input)

      const previous = new Map(
        (Array.isArray(existing.models) ? existing.models : []).flatMap((item) => {
          const model = objectOf(item)
          return typeof model.id === "string" ? [[model.id, model] as const] : []
        }),
      )

      provider.models = input.models.map((model) => {
        const before = previous.get(model.id)
        const merged: Record<string, unknown> = { ...before, ...model }

        if (model.name === null) delete merged.name
        if (model.contextWindow === null) delete merged.contextWindow
        if (model.maxTokens === null) delete merged.maxTokens
        if (model.reasoning === false) delete merged.reasoning
        const cost = costInputOf(model.cost, objectOf(before?.cost))

        if (model.cost === null) delete merged.cost
        else if (cost) merged.cost = cost
        else if (before && "cost" in before) merged.cost = before.cost
        else delete merged.cost
        return merged
      })
      providers[input.id] = provider
      config.providers = providers
    })
    await this.refreshProvider(input.id)
  }

  async setDefaultModel(
    patch: DefaultModelPatch,
  ): Promise<{ defaultModel: DefaultModelView | null }> {
    const settings = await this.settings()
    const choosesModel = patch.provider !== undefined || patch.modelId !== undefined

    if (!choosesModel && patch.thinkingLevel === undefined) {
      throw new ProviderServiceError(400, "INVALID_REQUEST")
    }

    if (patch.thinkingLevel !== undefined && !isThinkingLevel(patch.thinkingLevel)) {
      throw new ProviderServiceError(400, "INVALID_REQUEST")
    }

    if (choosesModel) {
      const provider = typeof patch.provider === "string" ? patch.provider.trim() : ""
      const modelId = typeof patch.modelId === "string" ? patch.modelId.trim() : ""

      if (!provider || !modelId) throw new ProviderServiceError(400, "INVALID_REQUEST")

      const runtime = await this.runtime()

      if (!runtime.getModel(provider, modelId)) {
        throw new ProviderServiceError(404, "MODEL_NOT_FOUND")
      }

      settings.setDefaultModelAndProvider(provider, modelId)
    }

    if (patch.thinkingLevel !== undefined) settings.setDefaultThinkingLevel(patch.thinkingLevel)
    await settings.flush()
    this.catalogChanged()
    return { defaultModel: defaultModelOf(settings) }
  }

  async deleteCustom(providerId: string): Promise<void> {
    await this.mutateCustom((config) => {
      const providers = objectOf(config.providers)

      if (!(providerId in providers)) throw new ProviderServiceError(404, "NOT_FOUND")
      delete providers[providerId]
      config.providers = providers
    })
    await this.refreshProvider(providerId)
  }

  async copyKey(providerId: string): Promise<{ key: string }> {
    const credential = (await this.credentials())[providerId]
    const key = credential?.type === "api_key" ? credential.key : undefined

    if (!key) throw new ProviderServiceError(404, "NOT_FOUND")
    return { key }
  }

  hasLogin(loginId: string): boolean {
    return this.logins.has(loginId)
  }

  async *loginEvents(
    loginId: string,
    after = 0,
    signal?: AbortSignal,
  ): AsyncGenerator<LoginEventView> {
    yield* this.logins.stream(loginId, after, signal)
  }

  respond(loginId: string, value: string): void {
    this.logins.respond(loginId, value)
  }

  cancelLogin(loginId: string): void {
    this.logins.cancel(loginId)
  }

  async logout(providerId: string): Promise<void> {
    const runtime = await this.runtime()

    if (!runtime.getProvider(providerId)) throw new ProviderServiceError(404, "NOT_FOUND")
    await runtime.logout(providerId, {})
    await runtime.refresh({ providers: [providerId] })
    this.catalogChanged()
  }

  dispose(): void {
    this.logins.dispose()
  }

  async reloadSettings(): Promise<void> {
    if (!this.settingsPromise && !this.options.settings) return
    const settings = await this.settings()
    await settings.reload?.()
  }

  protected runtime(): Promise<ModelRuntimeLike> {
    return this.options.runtime()
  }

  private settings(): Promise<SettingsManager> {
    return (this.settingsPromise ??= Promise.resolve(
      this.options.settings ?? SettingsManager.create(this.agentDir, this.agentDir),
    ))
  }

  private async storedProviders(): Promise<Record<string, unknown>> {
    const config = await this.customStore.read().catch(() => ({}) as Record<string, unknown>)
    return objectOf(config.providers)
  }

  private async isCustomProvider(providerId: string): Promise<boolean> {
    return isCustomConfig(objectOf((await this.storedProviders())[providerId]))
  }

  private async mutateCustom<T>(
    change: (config: Record<string, unknown>) => T | Promise<T>,
  ): Promise<T> {
    try {
      return await this.customStore.mutate(change)
    } catch (error) {
      if (error instanceof ModelsConfigError) {
        throw new ProviderServiceError(409, "INVALID_MODELS_JSON")
      }

      throw error
    }
  }

  private async refreshProvider(providerId: string): Promise<void> {
    const runtime = await this.runtime()

    await runtime.refresh({ providers: [providerId], allowNetwork: true })
    this.catalogChanged()
  }

  private catalogChanged(): void {
    this.options.onCatalogChange?.()
  }

  private async credentials(): Promise<Record<string, StoredCredential>> {
    try {
      const parsed: unknown = JSON.parse(await readFile(join(this.agentDir, "auth.json"), "utf-8"))
      return parsed && typeof parsed === "object"
        ? (parsed as Record<string, StoredCredential>)
        : {}
    } catch {
      return {}
    }
  }
}

function defaultModelOf(settings: {
  getDefaultProvider(): string | undefined
  getDefaultModel(): string | undefined
  getDefaultThinkingLevel(): ThinkingLevel | undefined
}): DefaultModelView | null {
  const provider = settings.getDefaultProvider()
  const id = settings.getDefaultModel()

  if (!provider || !id) return null
  const thinkingLevel = settings.getDefaultThinkingLevel()
  return { provider, id, ...(thinkingLevel ? { thinkingLevel } : {}) }
}

function isFreeTestModel(model: {
  id: string
  cost?: { input?: number; output?: number }
}): boolean {
  const lower = model.id.trim().toLowerCase()
  if (lower.endsWith(":free") || lower.endsWith("-free")) return true
  if (model.cost && model.cost.input === 0 && model.cost.output === 0) return true
  return false
}

function pickTestModel<
  T extends { id: string; reasoning?: boolean; cost?: { input?: number; output?: number } },
>(models: readonly T[]): T | undefined {
  if (models.length <= 1) return models[0]
  let best = models[0]
  if (!best) return undefined
  let bestScore = testModelScore(best)
  for (let i = 1; i < models.length; i++) {
    const candidate = models[i]
    if (!candidate) continue
    const score = testModelScore(candidate)
    if (score < bestScore) {
      best = candidate
      bestScore = score
    }
  }
  return best
}

function testModelScore(model: {
  id: string
  reasoning?: boolean
  cost?: { input?: number; output?: number }
}): number {
  let score = 0
  if (model.reasoning) score += 2
  if (!isFreeTestModel(model)) score += 1
  return score
}
