import {
  CONFIG_DIR_NAME,
  createCodemodeExtension,
  createMcpExtension,
  createToolSearchExtension,
  DefaultResourceLoader,
  getAgentDir,
  SettingsManager,
  type EventBus,
} from "@earendil-works/pi-coding-agent"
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
      ],
    },
  )

  await loader.reload()
  return loader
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
