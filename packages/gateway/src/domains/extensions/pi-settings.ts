import { getShellConfig } from "@earendil-works/pi-coding-agent"
import type { AgentConfigScope, PiSettingsView, PiTimeoutSetting } from "@piggy/protocol"

import {
  applyModelCompactionOverride,
  applyPiSettingsPatch,
  CACHE_WARMING_MODES,
  CODEMODE_MODES,
  isRecord,
  STEERING_MODES,
  THINKING_LEVELS,
  TRANSPORTS,
  validatePiSettingsPatch,
} from "./pi-settings-patch.js"
import { piSettingsFile, readSettingsFile, updateSettingsFile } from "./settings-file.js"

export const PI_SETTINGS_DEFAULTS: Omit<PiSettingsView, "file" | "defaultShellPath"> = {
  defaultProvider: "",
  defaultModel: "",
  defaultThinkingLevel: "",
  compaction: {
    enabled: true,
    reserveTokens: 16_384,
    keepRecentTokens: 20_000,
  },
  steeringMode: "one-at-a-time",
  followUpMode: "one-at-a-time",
  cacheWarming: "idle",
  transport: "auto",
  httpProxy: "",
  httpIdleTimeoutMs: 300_000,
  websocketConnectTimeoutMs: 15_000,
  images: {
    autoResize: true,
    blockImages: false,
  },
  retry: {
    enabled: true,
    maxRetries: 3,
    baseDelayMs: 2_000,
    maxAgentDelayMs: 60_000,
    provider: {
      timeoutMs: null,
      maxRetries: null,
      maxRetryDelayMs: 60_000,
    },
  },
  shellPath: "",
  shellCommandPrefix: "",
  thinkingBudgets: {
    minimal: null,
    low: null,
    medium: null,
    high: null,
  },
  defaultTools: null,
  codemode: {
    mode: "on",
    inlineBudget: 3_000,
  },
  hideThinkingBlock: false,
}

let cachedDefaultShellPath: string | null | undefined

export function resolveDefaultShellPath(): string | null {
  if (cachedDefaultShellPath !== undefined) return cachedDefaultShellPath

  try {
    cachedDefaultShellPath = getShellConfig().shell
  } catch {
    cachedDefaultShellPath = null
  }

  return cachedDefaultShellPath
}

function enumOf<T extends string>(value: unknown, allowed: ReadonlySet<T>, fallback: T): T {
  return typeof value === "string" && allowed.has(value as T) ? (value as T) : fallback
}

function boolOf(value: unknown, fallback: boolean): boolean {
  return typeof value === "boolean" ? value : fallback
}

function nonNegIntOf(value: unknown): number | null {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0 ? value : null
}

function nonNegIntOrDefault(value: unknown, fallback: number): number {
  return nonNegIntOf(value) ?? fallback
}

function timeoutOf(value: unknown, fallback: number): PiTimeoutSetting {
  if (typeof value === "string" && value.trim().toLowerCase() === "disabled") return "disabled"

  if (value === 0) return "disabled"

  if (typeof value === "number" && Number.isFinite(value) && value > 0) return Math.floor(value)
  return fallback
}

function toolsOf(value: unknown): string[] | null {
  if (!Array.isArray(value)) return null
  return value
    .filter((item): item is string => typeof item === "string" && item.trim().length > 0)
    .map((item) => item.trim())
}

function projectPiSettings(file: string, raw: Record<string, unknown>): PiSettingsView {
  const compaction = isRecord(raw.compaction) ? raw.compaction : {}
  const images = isRecord(raw.images) ? raw.images : {}
  const retry = isRecord(raw.retry) ? raw.retry : {}
  const providerRetry = isRecord(retry.provider) ? retry.provider : {}
  const budgets = isRecord(raw.thinkingBudgets) ? raw.thinkingBudgets : {}
  const codemode = isRecord(raw.codemode) ? raw.codemode : {}
  const defaults = PI_SETTINGS_DEFAULTS

  return {
    file,
    defaultShellPath: resolveDefaultShellPath(),
    defaultProvider:
      typeof raw.defaultProvider === "string"
        ? raw.defaultProvider.trim()
        : defaults.defaultProvider,
    defaultModel:
      typeof raw.defaultModel === "string" ? raw.defaultModel.trim() : defaults.defaultModel,
    defaultThinkingLevel:
      typeof raw.defaultThinkingLevel === "string" && THINKING_LEVELS.has(raw.defaultThinkingLevel)
        ? raw.defaultThinkingLevel
        : defaults.defaultThinkingLevel,
    compaction: {
      enabled: boolOf(compaction.enabled, defaults.compaction.enabled),
      reserveTokens: nonNegIntOrDefault(
        compaction.reserveTokens,
        defaults.compaction.reserveTokens,
      ),
      keepRecentTokens: nonNegIntOrDefault(
        compaction.keepRecentTokens,
        defaults.compaction.keepRecentTokens,
      ),
    },
    steeringMode: enumOf(raw.steeringMode, STEERING_MODES, defaults.steeringMode),
    followUpMode: enumOf(raw.followUpMode, STEERING_MODES, defaults.followUpMode),
    cacheWarming: enumOf(raw.cacheWarming, CACHE_WARMING_MODES, defaults.cacheWarming),
    transport: enumOf(raw.transport, TRANSPORTS, defaults.transport),
    httpProxy: typeof raw.httpProxy === "string" ? raw.httpProxy.trim() : defaults.httpProxy,
    httpIdleTimeoutMs: timeoutOf(raw.httpIdleTimeoutMs, defaults.httpIdleTimeoutMs as number),
    websocketConnectTimeoutMs: timeoutOf(
      raw.websocketConnectTimeoutMs,
      defaults.websocketConnectTimeoutMs as number,
    ),
    images: {
      autoResize: boolOf(images.autoResize, defaults.images.autoResize),
      blockImages: boolOf(images.blockImages, defaults.images.blockImages),
    },
    retry: {
      enabled: boolOf(retry.enabled, defaults.retry.enabled),
      maxRetries: nonNegIntOrDefault(retry.maxRetries, defaults.retry.maxRetries),
      baseDelayMs: nonNegIntOrDefault(retry.baseDelayMs, defaults.retry.baseDelayMs),
      maxAgentDelayMs: nonNegIntOrDefault(retry.maxAgentDelayMs, defaults.retry.maxAgentDelayMs),
      provider: {
        timeoutMs: nonNegIntOf(providerRetry.timeoutMs),
        maxRetries: nonNegIntOf(providerRetry.maxRetries),
        maxRetryDelayMs: nonNegIntOrDefault(
          providerRetry.maxRetryDelayMs,
          defaults.retry.provider.maxRetryDelayMs,
        ),
      },
    },
    shellPath: typeof raw.shellPath === "string" ? raw.shellPath.trim() : defaults.shellPath,
    shellCommandPrefix:
      typeof raw.shellCommandPrefix === "string" && raw.shellCommandPrefix.trim().length > 0
        ? raw.shellCommandPrefix
        : defaults.shellCommandPrefix,
    thinkingBudgets: {
      minimal: nonNegIntOf(budgets.minimal),
      low: nonNegIntOf(budgets.low),
      medium: nonNegIntOf(budgets.medium),
      high: nonNegIntOf(budgets.high),
    },
    defaultTools: toolsOf(raw.defaultTools),
    codemode: {
      mode: enumOf(codemode.mode, CODEMODE_MODES, defaults.codemode.mode),
      inlineBudget: nonNegIntOrDefault(codemode.inlineBudget, defaults.codemode.inlineBudget),
    },
    hideThinkingBlock: boolOf(raw.hideThinkingBlock, defaults.hideThinkingBlock),
  }
}

function mergeSettingsRaw(
  globalRaw: Record<string, unknown>,
  projectRaw: Record<string, unknown>,
): Record<string, unknown> {
  const merged: Record<string, unknown> = { ...globalRaw }

  for (const [key, value] of Object.entries(projectRaw)) {
    if (key === "httpProxy" || key === "cacheWarming") continue

    if (isRecord(value) && isRecord(merged[key])) {
      const nested: Record<string, unknown> = { ...merged[key], ...value }

      if (key === "retry" && isRecord(value.provider) && isRecord(merged[key].provider)) {
        nested.provider = { ...merged[key].provider, ...value.provider }
      }

      merged[key] = nested
    } else {
      merged[key] = value
    }
  }

  return merged
}

function collectOverriddenKeys(raw: Record<string, unknown>): string[] {
  const keys: string[] = []

  for (const [key, value] of Object.entries(raw)) {
    if (value === undefined) continue

    if (isRecord(value)) {
      for (const nestedKey of Object.keys(value)) {
        keys.push(`${key}.${nestedKey}`)
      }
    } else {
      keys.push(key)
    }
  }

  return keys
}

export async function readPiSettings(agentDir: string): Promise<PiSettingsView> {
  return readScopedPiSettings(agentDir, "global")
}

export async function readScopedPiSettings(
  agentDir: string,
  scope: AgentConfigScope,
): Promise<PiSettingsView> {
  return scopedView(agentDir, scope, await readSettingsFile(piSettingsFile(agentDir, scope)))
}

async function scopedView(
  agentDir: string,
  scope: AgentConfigScope,
  raw: Record<string, unknown>,
): Promise<PiSettingsView> {
  const file = piSettingsFile(agentDir, scope)
  if (scope === "global") return projectPiSettings(file, raw)
  const globalRaw = await readSettingsFile(piSettingsFile(agentDir))
  return {
    ...projectPiSettings(file, mergeSettingsRaw(globalRaw, raw)),
    overridden: collectOverriddenKeys(raw),
    projectTools: toolsOf(raw.defaultTools),
  }
}

export async function patchPiSettings(
  agentDir: string,
  rawPatch: unknown,
): Promise<PiSettingsView> {
  return patchScopedPiSettings(agentDir, "global", rawPatch)
}

export async function patchScopedPiSettings(
  agentDir: string,
  scope: AgentConfigScope,
  rawPatch: unknown,
): Promise<PiSettingsView> {
  const patch = validatePiSettingsPatch(rawPatch, { projectScope: scope !== "global" })
  const next = await updateSettingsFile(piSettingsFile(agentDir, scope), (settings) =>
    applyPiSettingsPatch(settings, patch),
  )
  return scopedView(agentDir, scope, next)
}

export async function patchModelCompactionOverride(
  agentDir: string,
  modelKey: string,
  patch: { reserveTokens?: number | null; keepRecentTokens?: number | null },
): Promise<void> {
  await updateSettingsFile(piSettingsFile(agentDir), (settings) =>
    applyModelCompactionOverride(settings, modelKey, patch),
  )
}
