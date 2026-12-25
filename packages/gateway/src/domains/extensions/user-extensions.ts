import { existsSync, readdirSync } from "node:fs"
import { readFile } from "node:fs/promises"
import { createRequire } from "node:module"
import { basename, dirname, extname, join, resolve } from "node:path"
import {
  DefaultPackageManager,
  SettingsManager,
  type ResolvedResource,
} from "@earendil-works/pi-coding-agent"
import type { ExtensionScopeView, ExtensionView } from "@piggy/protocol"
import { extensionKey, type ExtensionToggles } from "../../store/extension-allowlist.js"
import { readExtensionSummary } from "./extension-detail.js"
import type { ExtensionDirs, ExtensionSource, LoadedCapabilities } from "./extension-types.js"

export type { ExtensionDirs, ExtensionSource, LoadedCapabilities } from "./extension-types.js"

const BUILTIN_PACKAGE = dirname(
  createRequire(import.meta.url).resolve("@piggy/extensions/package.json"),
)

function resolveBuiltinEntry(name: string): string {
  const compiled = join(BUILTIN_PACKAGE, "dist", name, "index.js")
  return existsSync(compiled) ? compiled : join(BUILTIN_PACKAGE, "src", name, "index.ts")
}

export const CORE_EXTENSIONS = ["file-mentions", "context-references", "ask"].map(
  resolveBuiltinEntry,
)

export const OPTIONAL_BUILTIN_EXTENSIONS = ["auto-rename", "model-tools", "board", "genui"].map(
  resolveBuiltinEntry,
)

export const OPT_IN_EXTENSIONS = ["prompt-suggestion"].map(resolveBuiltinEntry)

export const EXPERIMENTAL_EXTENSIONS = [
  "terminal",
  "subagent",
  "agent-to-agent",
  "dispatcher",
  "daily-notes",
].map(resolveBuiltinEntry)

const optInKeys = new Set(OPT_IN_EXTENSIONS.map(extensionKey))
const experimentalKeys = new Set(EXPERIMENTAL_EXTENSIONS.map(extensionKey))

function startsOn(key: string, toggles: ExtensionToggles): boolean {
  return !optInKeys.has(key) && (!experimentalKeys.has(key) || toggles.experimental)
}

export function onByDefault(view: ExtensionView, toggles: ExtensionToggles): boolean {
  return view.origin !== "pi" && startsOn(extensionKey(view.path), toggles)
}

function toggledOn(path: string, toggles: ExtensionToggles): boolean {
  const key = extensionKey(path)
  return startsOn(key, toggles) ? !toggles.disabled.has(key) : toggles.enabled.has(key)
}

function piExtensionsDir(agentDir: string): string {
  return join(resolve(agentDir), "extensions")
}

function isExtensionFile(name: string): boolean {
  return name.endsWith(".ts") || name.endsWith(".js")
}

export function discoverPiggyExtensions(dir: string): string[] {
  if (!existsSync(dir)) return []
  const found: string[] = []

  try {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const full = join(dir, entry.name)

      if ((entry.isFile() || entry.isSymbolicLink()) && isExtensionFile(entry.name)) {
        found.push(full)
        continue
      }

      if (!entry.isDirectory() && !entry.isSymbolicLink()) continue
      const index = ["index.ts", "index.js"].map((name) => join(full, name)).find(existsSync)

      if (index) found.push(index)
    }
  } catch {
    return []
  }

  return found.sort((a, b) => a.localeCompare(b))
}

async function resolvePiExtensions(agentDir: string): Promise<ResolvedResource[]> {
  const settingsManager = SettingsManager.create(agentDir, agentDir)
  const manager = new DefaultPackageManager({
    cwd: agentDir,
    agentDir,
    settingsManager,
    commandOutput: "capture",
  })
  const resolved = await manager.resolve(async () => "skip")
  return resolved.extensions.filter((item) => item.metadata.scope === "user")
}

function extensionName(path: string): string {
  const file = basename(path)
  const stem = file.slice(0, file.length - extname(file).length)
  return stem === "index" ? basename(dirname(path)) : stem
}

function isEntryFile(path: string): boolean {
  return basename(path).startsWith("index.")
}

function piSource(resource: ResolvedResource, allowed: ReadonlySet<string>): ExtensionSource {
  const { metadata } = resource
  const packaged = metadata.origin === "package"

  return {
    view: {
      path: resource.path,
      name: extensionName(resource.path),
      source: packaged ? metadata.source : dirname(resource.path),
      origin: "pi",
      piEnabled: resource.enabled,
      enabled: allowed.has(extensionKey(resource.path)),
    },
    root: packaged ? (metadata.packageRoot ?? dirname(resource.path)) : dirname(resource.path),
    single: !packaged && !isEntryFile(resource.path),
    packaged,
  }
}

function coreSource(path: string): ExtensionSource {
  return {
    view: {
      path,
      name: extensionName(path),
      source: "piggy",
      origin: "builtin",
      core: true,
      enabled: true,
    },
    root: dirname(path),
    single: false,
  }
}

function piggySource(
  path: string,
  origin: "piggy" | "builtin",
  toggles: ExtensionToggles,
): ExtensionSource {
  return {
    view: {
      path,
      name: extensionName(path),
      source: origin === "builtin" ? "piggy" : dirname(path),
      origin,
      ...(experimentalKeys.has(extensionKey(path)) ? { experimental: true } : {}),
      enabled: toggledOn(path, toggles),
    },
    root: dirname(path),
    single: !isEntryFile(path),
  }
}

async function packageName(root: string): Promise<string | undefined> {
  try {
    const name: unknown = JSON.parse(await readFile(join(root, "package.json"), "utf8")).name
    return typeof name === "string" && name ? name : undefined
  } catch {
    return undefined
  }
}

async function nameSolePackageEntries(sources: ExtensionSource[]): Promise<ExtensionSource[]> {
  const perRoot = new Map<string, number>()

  for (const item of sources)
    if (item.packaged) perRoot.set(item.root, (perRoot.get(item.root) ?? 0) + 1)

  return Promise.all(
    sources.map(async (item) => {
      if (!item.packaged || perRoot.get(item.root) !== 1) return item
      const name = await packageName(item.root)
      return name ? { ...item, view: { ...item.view, name } } : item
    }),
  )
}

export async function extensionSources(
  dirs: ExtensionDirs,
  toggles: ExtensionToggles,
): Promise<ExtensionSource[]> {
  const piggy = [
    ...CORE_EXTENSIONS.map(coreSource),
    ...[...OPTIONAL_BUILTIN_EXTENSIONS, ...OPT_IN_EXTENSIONS, ...EXPERIMENTAL_EXTENSIONS].map(
      (path) => piggySource(path, "builtin", toggles),
    ),
    ...discoverPiggyExtensions(dirs.piggyDir).map((path) => piggySource(path, "piggy", toggles)),
  ]
  const pi = await nameSolePackageEntries(
    (await resolvePiExtensions(dirs.agentDir)).map((item) => piSource(item, toggles.enabled)),
  )
  return [...piggy, ...pi]
}

export async function listExtensions(
  dirs: ExtensionDirs,
  toggles: ExtensionToggles,
  options?: { locale?: string; capabilities?: Map<string, LoadedCapabilities> },
): Promise<ExtensionScopeView> {
  const locale = options?.locale ?? ""
  const capabilities = options?.capabilities
  const sources = await extensionSources(dirs, toggles)
  const views = await Promise.all(
    sources.map(async (source): Promise<ExtensionView> => {
      const summary = await readExtensionSummary(source, locale)
      const cap = capabilities?.get(extensionKey(source.view.path))
      const tools = cap?.tools.map((item) => item.name)
      const commands = cap?.commands.map((item) => item.name)

      return {
        ...source.view,
        ...(summary.displayName ? { displayName: summary.displayName } : {}),
        ...(summary.description ? { description: summary.description } : {}),
        configurable: summary.configurable,
        ...(cap ? { loaded: cap.loaded } : {}),
        ...(tools && tools.length > 0 ? { tools } : {}),
        ...(commands && commands.length > 0 ? { commands } : {}),
        ...(cap?.error ? { error: cap.error } : {}),
        ...(cap?.diagnostics?.length ? { diagnostics: cap.diagnostics } : {}),
      }
    }),
  )

  return {
    piggyDir: resolve(dirs.piggyDir),
    piDir: piExtensionsDir(dirs.agentDir),
    piggy: views.filter((view) => view.origin !== "pi"),
    pi: views.filter((view) => view.origin === "pi"),
  }
}

export async function enabledExtensionPaths(
  dirs: Partial<ExtensionDirs> & { agentDir: string },
  toggles: ExtensionToggles | undefined,
): Promise<string[]> {
  const state = toggles ?? {
    enabled: new Set<string>(),
    disabled: new Set<string>(),
    experimental: false,
  }
  const allowed = state.enabled
  const optional = [
    ...OPTIONAL_BUILTIN_EXTENSIONS,
    ...OPT_IN_EXTENSIONS,
    ...EXPERIMENTAL_EXTENSIONS,
    ...(dirs.piggyDir ? discoverPiggyExtensions(dirs.piggyDir) : []),
  ].filter((path) => toggledOn(path, state))
  const pi =
    allowed.size === 0
      ? []
      : (await resolvePiExtensions(dirs.agentDir))
          .filter((item) => allowed.has(extensionKey(item.path)))
          .map((item) => item.path)
  return [...CORE_EXTENSIONS, ...optional, ...pi]
}
