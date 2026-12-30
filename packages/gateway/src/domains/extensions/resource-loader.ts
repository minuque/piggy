import {
  CONFIG_DIR_NAME,
  createCodemodeExtension,
  createMcpExtension,
  createToolSearchExtension,
  DefaultResourceLoader,
  getAgentDir,
  SettingsManager,
  type EventBus,
  type ExtensionFactory,
} from "@earendil-works/pi-coding-agent"
import { USAGE_PROVIDER_SIGNAL_CHANNEL, type UsageProviderSignal } from "@piggy/protocol"
import { existsSync, readFileSync } from "node:fs"
import { join, resolve } from "node:path"
import type { ExtensionAllowlist } from "../../store/extension-allowlist.js"
import { enabledExtensionPaths } from "./user-extensions.js"

export interface ResourceLoaderOptions {
  agentDir?: string
  piggyDir?: string
  allowlist?: ExtensionAllowlist
  mcp?: boolean
}

type ReloadOptions = Parameters<DefaultResourceLoader["reload"]>[0]

class PiggyResourceLoader extends DefaultResourceLoader {
  constructor(
    private readonly extensionPaths: string[],
    private readonly resolveExtensionPaths: () => Promise<string[]>,
    options: ConstructorParameters<typeof DefaultResourceLoader>[0],
  ) {
    super({ ...options, additionalExtensionPaths: extensionPaths })
  }

  override async reload(options?: ReloadOptions): Promise<void> {
    const next = await this.resolveExtensionPaths()
    this.extensionPaths.splice(0, this.extensionPaths.length, ...next)
    await super.reload(options)
  }
}

function createUsageSignalExtension(): ExtensionFactory {
  return (pi) => {
    pi.on("after_provider_response", (event, ctx) => {
      try {
        const provider = ctx.model?.provider
        if (!provider) return
        const payload: UsageProviderSignal = {
          provider: String(provider),
          status: event.status,
          headers: event.headers,
          timestamp: Date.now(),
        }
        pi.events.emit(USAGE_PROVIDER_SIGNAL_CHANNEL, payload)
      } catch {}
    })

    pi.on("provider_stream_event", (event) => {
      try {
        if (
          event.data &&
          typeof event.data === "object" &&
          !Array.isArray(event.data) &&
          (event.data as { type?: unknown }).type === "rate_limit_event"
        ) {
          const payload: UsageProviderSignal = {
            provider: String(event.provider),
            streamData: event.data,
            timestamp: Date.now(),
          }
          pi.events.emit(USAGE_PROVIDER_SIGNAL_CHANNEL, payload)
        }
      } catch {}
    })
  }
}

export async function createResourceLoader(
  cwd: string,
  options: ResourceLoaderOptions = {},
  eventBus?: EventBus,
): Promise<DefaultResourceLoader> {
  const agentDir = options.agentDir ?? getAgentDir()
  const loader = new PiggyResourceLoader(
    [],
    () =>
      enabledExtensionPaths(
        { agentDir, ...(options.piggyDir ? { piggyDir: options.piggyDir } : {}) },
        options.allowlist?.read(),
      ),
    {
      cwd,
      agentDir,
      settingsManager: settingsWithoutPackages(cwd, agentDir),
      ...(eventBus ? { eventBus } : {}),
      noExtensions: true,
      extensionFactories: [
        createCodemodeExtension(),
        createToolSearchExtension(),
        ...(options.mcp === false ? [] : [createMcpExtension()]),
        createUsageSignalExtension(),
      ],
    },
  )

  await loader.reload()
  return loader
}

export async function clearExtensionModuleCache(agentDir: string): Promise<void> {
  const loader = new DefaultResourceLoader({
    cwd: agentDir,
    agentDir,
    settingsManager: settingsWithoutPackages(agentDir, agentDir),
    noExtensions: true,
    noSkills: true,
    noPromptTemplates: true,
    noThemes: true,
    noContextFiles: true,
  })

  await loader.reload()
  await loader.reload()
}

function stripPackagesFromSettingsJson(raw: string | undefined): string | undefined {
  if (raw === undefined) return undefined

  try {
    const clean = raw.charCodeAt(0) === 0xfeff ? raw.slice(1) : raw
    const parsed: unknown = JSON.parse(clean)

    if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) return raw
    const { packages: _packages, ...rest } = parsed as Record<string, unknown>
    return JSON.stringify(rest)
  } catch {
    return raw
  }
}

export function settingsWithoutPackages(cwd: string, agentDir: string): SettingsManager {
  const globalPath = join(resolve(agentDir), "settings.json")
  const projectPath = join(resolve(cwd), CONFIG_DIR_NAME, "settings.json")
  const settings = SettingsManager.fromStorage({
    withLock(scope, fn) {
      const path = scope === "global" ? globalPath : projectPath
      const current = existsSync(path)
        ? stripPackagesFromSettingsJson(readFileSync(path, "utf-8"))
        : undefined

      fn(current)
    },
  })

  if (
    (settings.getGlobalSettings().packages?.length ?? 0) > 0 ||
    (settings.getProjectSettings().packages?.length ?? 0) > 0 ||
    settings.getPackages().length > 0
  ) {
    throw new Error("SettingsManager unexpectedly retained packages")
  }

  return settings
}
