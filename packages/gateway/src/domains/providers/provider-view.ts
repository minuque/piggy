import type { ModelRuntime } from "@earendil-works/pi-coding-agent"
import type {
  CompactionDefaultsView,
  ModelCompactionOverride,
  ModelCostView,
  ProviderView,
  ThinkingLevel,
} from "@piggy/protocol"

export type ModelRuntimeLike = Awaited<ReturnType<typeof ModelRuntime.create>>

export type RuntimeProvider = ReturnType<ModelRuntimeLike["getProviders"]>[number]

export type RuntimeModel = ReturnType<ModelRuntimeLike["getModels"]>[number]

export type ProviderAuthStatus = ReturnType<ModelRuntimeLike["getProviderAuthStatus"]>

export const THINKING_LEVELS = [
  "off",
  "minimal",
  "low",
  "medium",
  "high",
  "xhigh",
  "max",
] as const satisfies readonly ThinkingLevel[]

export function projectProvider(
  provider: RuntimeProvider,
  status: ProviderAuthStatus,
  models: readonly RuntimeModel[],
  thinkingLevels: Readonly<Record<string, string>>,
  kind: ProviderView["kind"],
  hint: string | null = null,
  isEnabled: ModelFilter = () => true,
  storedConfig: Record<string, unknown> = {},
  compactionOverrides: Readonly<Record<string, ModelCompactionOverride>> = {},
): ProviderView {
  const apiKey = Boolean(provider.auth.apiKey?.login)
  const oauth = Boolean(provider.auth.oauth)
  const api = models[0]?.api
  const headers = stringMapOf(provider.headers) ?? stringMapOf(storedConfig.headers)
  const authHeader = booleanOf(recordOf(provider).authHeader) ?? booleanOf(storedConfig.authHeader)
  const thinkingFormat =
    thinkingFormatOf(recordOf(models[0]).compat) ?? thinkingFormatOf(storedConfig.compat)
  const storedCosts = new Map(
    (Array.isArray(storedConfig.models) ? storedConfig.models : [])
      .map(recordOf)
      .reverse()
      .map((item) => [item.id, item.cost]),
  )
  return {
    id: provider.id,
    name: provider.name,
    ...(provider.baseUrl ? { baseUrl: provider.baseUrl } : {}),
    ...(api ? { api } : {}),
    kind,
    ...(headers ? { headers } : {}),
    ...(authHeader !== undefined ? { authHeader } : {}),
    ...(thinkingFormat ? { compat: { thinkingFormat } } : {}),
    capabilities: {
      apiKey,
      oauth,
      ambient: Boolean(provider.auth.apiKey && !apiKey && !oauth),
    },
    status: {
      configured: status.configured,
      source: status.source ?? null,
      ...(status.source === "environment" && status.label ? { label: status.label } : {}),
      hint: status.configured ? hint : null,
    },
    models: models.map((model) => {
      const modelKey = `${provider.id}/${model.id}`
      const level = thinkingLevels[modelKey]
      const compactionOverride = compactionOverrides[modelKey]
      const cost = costOf(model.cost) ?? costOf(storedCosts.get(model.id))
      return {
        id: model.id,
        name: model.name,
        ...(model.input ? { input: [...model.input] } : {}),
        reasoning: Boolean(model.reasoning),
        contextWindow: model.contextWindow,
        maxTokens: model.maxTokens,
        ...(model.samplingParams ? { samplingParams: { ...model.samplingParams } } : {}),
        ...(isThinkingLevel(level) ? { thinkingLevel: level } : {}),
        ...(compactionOverride ? { compactionOverride } : {}),
        ...(cost ? { cost } : {}),
        enabled: isEnabled(provider.id, model.id),
      }
    }),
  }
}

export function extractCompactionOverrides(raw: unknown): Record<string, ModelCompactionOverride> {
  const result: Record<string, ModelCompactionOverride> = {}

  for (const [modelKey, value] of Object.entries(recordOf(raw))) {
    const entry = recordOf(value)
    const next: ModelCompactionOverride = {}

    if (
      typeof entry.reserveTokens === "number" &&
      Number.isSafeInteger(entry.reserveTokens) &&
      entry.reserveTokens >= 0
    ) {
      next.reserveTokens = entry.reserveTokens
    }

    if (
      typeof entry.keepRecentTokens === "number" &&
      Number.isSafeInteger(entry.keepRecentTokens) &&
      entry.keepRecentTokens >= 0
    ) {
      next.keepRecentTokens = entry.keepRecentTokens
    }

    if (next.reserveTokens !== undefined || next.keepRecentTokens !== undefined) {
      result[modelKey] = next
    }
  }

  return result
}

export function compactionContextOf(
  settings: {
    getGlobalSettings?: () => unknown
    getCompactionSettings?: () => CompactionDefaultsView
  },
  defaults: CompactionDefaultsView,
): { overrides: Record<string, ModelCompactionOverride>; defaults: CompactionDefaultsView } {
  const globalCompaction = recordOf(recordOf(settings.getGlobalSettings?.()).compaction)
  let resolvedDefaults = defaults

  try {
    const resolved = settings.getCompactionSettings?.()

    if (resolved) {
      resolvedDefaults = {
        reserveTokens: resolved.reserveTokens,
        keepRecentTokens: resolved.keepRecentTokens,
      }
    }
  } catch {}

  return {
    overrides: extractCompactionOverrides(globalCompaction.modelOverrides),
    defaults: resolvedDefaults,
  }
}

function recordOf(value: unknown): Record<string, unknown> {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {}
}

function booleanOf(value: unknown): boolean | undefined {
  return typeof value === "boolean" ? value : undefined
}

function stringMapOf(value: unknown): Record<string, string> | undefined {
  const entries = Object.entries(recordOf(value)).filter(
    (entry): entry is [string, string] => typeof entry[1] === "string",
  )
  return entries.length > 0 ? Object.fromEntries(entries) : undefined
}

function thinkingFormatOf(compat: unknown): string | undefined {
  const format = recordOf(compat).thinkingFormat
  return typeof format === "string" && format ? format : undefined
}

function costOf(value: unknown): ModelCostView | undefined {
  const cost = recordOf(value)

  if (typeof cost.input !== "number" || typeof cost.output !== "number") return undefined
  return {
    input: cost.input,
    output: cost.output,
    ...(typeof cost.cacheRead === "number" ? { cacheRead: cost.cacheRead } : {}),
    ...(typeof cost.cacheWrite === "number" ? { cacheWrite: cost.cacheWrite } : {}),
  }
}

export type ModelFilter = (providerId: string, modelId: string) => boolean

function splitThinkingSuffix(pattern: string): { ref: string; suffix: string } {
  const ref = pattern.toLowerCase()
  const colon = ref.lastIndexOf(":")
  return colon > 0 && isThinkingLevel(ref.slice(colon + 1))
    ? { ref: ref.slice(0, colon), suffix: ref.slice(colon) }
    : { ref, suffix: "" }
}

export function modelFilter(patterns: readonly string[] | undefined): ModelFilter {
  if (patterns === undefined) return () => true
  const refs = new Set(patterns.map((pattern) => splitThinkingSuffix(pattern).ref))
  return (providerId, modelId) => {
    const id = modelId.toLowerCase()
    return refs.has(`${providerId.toLowerCase()}/${id}`) || (!id.includes("/") && refs.has(id))
  }
}

function expandSharedRefs(
  patterns: readonly string[],
  allModels: readonly { provider: string; id: string }[],
  providerId: string,
  modelId: string,
): string[] {
  const next = new Set<string>()

  for (const pattern of patterns) {
    const matches = modelFilter([pattern])

    if (!matches(providerId, modelId)) {
      next.add(pattern)
      continue
    }

    const { suffix } = splitThinkingSuffix(pattern)

    for (const model of allModels) {
      if (model.provider === providerId && model.id === modelId) continue
      if (matches(model.provider, model.id)) next.add(`${model.provider}/${model.id}${suffix}`)
    }
  }

  return [...next]
}

export function toggleEnabledModel(
  enabledModels: readonly string[] | undefined,
  allModels: readonly { provider: string; id: string }[],
  providerId: string,
  modelId: string,
  enabled: boolean,
): string[] | undefined {
  const current =
    enabledModels === undefined
      ? allModels.map((model) => `${model.provider}/${model.id}`)
      : expandSharedRefs(enabledModels, allModels, providerId, modelId)
  const next = current.filter((pattern) => !modelFilter([pattern])(providerId, modelId))

  if (enabled) next.push(`${providerId}/${modelId}`)
  const isEnabled = modelFilter(next)
  return allModels.every((model) => isEnabled(model.provider, model.id)) ? undefined : next
}

export function isThinkingLevel(value: unknown): value is ThinkingLevel {
  return typeof value === "string" && (THINKING_LEVELS as readonly string[]).includes(value)
}
