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
import type { ExtensionAllowlist } from "../system/extension-allowlist.js"
import {
  BUILTIN_EXTENSIONS,
  enabledBuiltinExtensions,
  enabledExtensionPaths,
} from "./user-extensions.js"

export interface ResourceLoaderOptions {
  agentDir?: string
  allowlist?: ExtensionAllowlist
}

export async function createResourceLoader(
  cwd: string,
  options: ResourceLoaderOptions = {},
  eventBus?: EventBus,
): Promise<DefaultResourceLoader> {
  const agentDir = options.agentDir ?? getAgentDir()
  const settingsManager = settingsWithoutPackages(cwd, agentDir)
  const toggles = options.allowlist?.read()
  const builtin = toggles ? enabledBuiltinExtensions(toggles.disabled) : BUILTIN_EXTENSIONS
  const userExtensions = toggles ? await enabledExtensionPaths(cwd, agentDir, toggles.enabled) : []
  const loader = new DefaultResourceLoader({
    cwd,
    agentDir,
    settingsManager,
    ...(eventBus ? { eventBus } : {}),
    noExtensions: true,
    additionalExtensionPaths: [...builtin, ...userExtensions],
    extensionFactories: [
      createCodemodeExtension(),
      createToolSearchExtension(),
      createMcpExtension(),
    ],
  })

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
