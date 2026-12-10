import { existsSync } from "node:fs"
import { readFile } from "node:fs/promises"
import { createRequire } from "node:module"
import { basename, dirname, extname, join } from "node:path"
import {
  DefaultPackageManager,
  SettingsManager,
  type ResolvedResource,
} from "@earendil-works/pi-coding-agent"
import type { AgentConfigScope, ExtensionScopeView, ExtensionView } from "@piggy/protocol"
import { extensionKey, type ExtensionToggles } from "../system/extension-allowlist.js"
import { extensionScopeDir } from "./extension-config.js"
import { readExtensionSummary, type LoadedCapabilities } from "./extension-detail.js"

const BUILTIN_PACKAGE = dirname(
  createRequire(import.meta.url).resolve("@piggy/extensions/package.json"),
)

function resolveBuiltinEntry(name: string): string {
  const compiled = join(BUILTIN_PACKAGE, "dist", name, "index.js")
  return existsSync(compiled) ? compiled : join(BUILTIN_PACKAGE, "src", name, "index.ts")
}

export const BUILTIN_EXTENSIONS = [
  "auto-rename",
  "turn-timing",
  "file-mentions",
  "context-references",
  "subagent",
  "tasks",
  "terminal",
  "browser",
  "ask",
].map(resolveBuiltinEntry)

export interface ExtensionSource {
  view: ExtensionView
  root: string
  single: boolean
  packaged?: boolean
}

async function resolveUserExtensions(cwd: string, agentDir: string): Promise<ResolvedResource[]> {
  const settingsManager = SettingsManager.create(cwd, agentDir)
  const manager = new DefaultPackageManager({
    cwd,
    agentDir,
    settingsManager,
    commandOutput: "capture",
  })
  const resolved = await manager.resolve(async () => "skip")
  return resolved.extensions.filter((item) => item.metadata.scope !== "temporary")
}

function extensionName(path: string): string {
  const file = basename(path)
  const stem = file.slice(0, file.length - extname(file).length)
  return stem === "index" ? basename(dirname(path)) : stem
}

function isEntryFile(path: string): boolean {
  return basename(path).startsWith("index.")
}

function userSource(resource: ResolvedResource, allowed: ReadonlySet<string>): ExtensionSource {
  const { metadata } = resource
  const packaged = metadata.origin === "package"
  const single = !packaged && !isEntryFile(resource.path)

  return {
    view: {
      path: resource.path,
      name: extensionName(resource.path),
      source: packaged ? metadata.source : dirname(resource.path),
      scope: metadata.scope === "project" ? "project" : "user",
      piEnabled: resource.enabled,
      enabled: resource.enabled && allowed.has(extensionKey(resource.path)),
    },
    root: packaged ? (metadata.packageRoot ?? dirname(resource.path)) : dirname(resource.path),
    single,
    packaged,
  }
}

function builtinSource(path: string, disabled: ReadonlySet<string>): ExtensionSource {
  return {
    view: {
      path,
      name: extensionName(path),
      source: "piggy",
      scope: "builtin",
      piEnabled: true,
      enabled: !disabled.has(extensionKey(path)),
    },
    root: dirname(path),
    single: false,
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
  agentDir: string,
  scope: AgentConfigScope,
  toggles: ExtensionToggles,
): Promise<ExtensionSource[]> {
  const cwd = scope === "global" ? agentDir : scope
  const users = await nameSolePackageEntries(
    (await resolveUserExtensions(cwd, agentDir))
      .map((item) => userSource(item, toggles.enabled))
      .filter((item) => scope !== "global" || item.view.scope === "user"),
  )
  return [...BUILTIN_EXTENSIONS.map((path) => builtinSource(path, toggles.disabled)), ...users]
}

export function enabledBuiltinExtensions(disabled: ReadonlySet<string>): string[] {
  return BUILTIN_EXTENSIONS.filter((path) => !disabled.has(extensionKey(path)))
}

export async function listExtensions(
  agentDir: string,
  scope: AgentConfigScope,
  toggles: ExtensionToggles,
  options?: { locale?: string; capabilities?: Map<string, LoadedCapabilities> },
): Promise<ExtensionScopeView> {
  const locale = options?.locale ?? ""
  const capabilities = options?.capabilities
  const sources = await extensionSources(agentDir, scope, toggles)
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
      }
    }),
  )
  const own = scope === "global" ? "user" : "project"

  return {
    dir: extensionScopeDir(agentDir, scope),
    builtin: views.filter((view) => view.scope === "builtin"),
    extensions: views.filter((view) => view.scope === own),
    inherited: scope === "global" ? [] : views.filter((view) => view.scope === "user"),
  }
}

export async function enabledExtensionPaths(
  cwd: string,
  agentDir: string,
  allowed: ReadonlySet<string>,
): Promise<string[]> {
  if (allowed.size === 0) return []
  return (await resolveUserExtensions(cwd, agentDir))
    .filter((item) => item.enabled && allowed.has(extensionKey(item.path)))
    .map((item) => item.path)
}
