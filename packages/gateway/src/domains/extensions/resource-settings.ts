import { existsSync } from "node:fs"
import { readFile } from "node:fs/promises"
import { homedir } from "node:os"
import { dirname, isAbsolute, join, relative, resolve, sep } from "node:path"
import type { DefaultResourceLoader, ResolvedResource } from "@earendil-works/pi-coding-agent"
import type { AgentConfigScope } from "@piggy/protocol"

import { piSettingsFile, readSettingsFile, updateSettingsFile } from "./settings-file.js"

type ResourceKind = "skills" | "prompts"

type Diagnostic = ReturnType<DefaultResourceLoader["getSkills"]>["diagnostics"][number]

interface ResourceIssue {
  kind: "broken" | "collision"
  path: string
  name: string
  message: string
}

export interface ScopeView<V> {
  own: V[]
  inherited: V[]
  issues: ResourceIssue[]
}

const MAX_REMEMBERED_SCOPES = 8

export function resourceKey(path: string): string {
  const full = resolve(path)
  return process.platform === "win32" ? full.toLowerCase() : full
}

function expandHome(path: string): string {
  return path === "~" || path.startsWith("~/") ? join(homedir(), path.slice(1)) : path
}

export function isOverrideEntry(entry: string): boolean {
  return entry.startsWith("-") || entry.startsWith("+") || entry.startsWith("!")
}

export async function readCustomDirs(
  agentDir: string,
  scope: AgentConfigScope,
  kind: ResourceKind,
): Promise<string[]> {
  const entries = (await readSettingsFile(piSettingsFile(agentDir, scope)))[kind]
  if (!Array.isArray(entries)) return []
  return entries.filter((item) => typeof item === "string" && !isOverrideEntry(item))
}

export async function setResourceEnabled(options: {
  agentDir: string
  scope: AgentConfigScope
  kind: ResourceKind
  roots: readonly string[]
  filePath: string
  enabled: boolean
}): Promise<void> {
  const { agentDir, scope, kind, roots, filePath, enabled } = options
  const file = piSettingsFile(agentDir, scope)
  const base = dirname(file)
  const target = resourceKey(filePath)
  const entry = `-${excludePath(scope, roots, filePath)}`
  const excludes = (item: unknown) =>
    typeof item === "string" &&
    (item === entry ||
      (item.startsWith("-") && resourceKey(resolve(base, expandHome(item.slice(1)))) === target))

  await updateSettingsFile(file, (settings) => {
    const current: unknown[] = Array.isArray(settings[kind]) ? settings[kind] : []
    const next = current.filter((item) => !excludes(item))

    if (!enabled) next.push(entry)
    if (next.length > 0) return { ...settings, [kind]: next }
    const { [kind]: _, ...rest } = settings
    return rest
  })
}

function excludePath(scope: AgentConfigScope, roots: readonly string[], filePath: string): string {
  const root = roots.find((dir) => resourceKey(filePath).startsWith(resourceKey(dir) + sep))
  if (scope === "global" || !root) return filePath
  const path = relative(dirname(root), filePath)
  return path.startsWith("..") || isAbsolute(path) ? filePath : path.split(sep).join("/")
}

export async function describeScope<T extends { filePath: string }, V extends { name: string }>(
  scope: AgentConfigScope,
  resources: readonly ResolvedResource[],
  result: { items: readonly T[]; diagnostics: readonly Diagnostic[] },
  describe: (resource: ResolvedResource, item: T | undefined) => Promise<V>,
): Promise<ScopeView<V>> {
  const loaded = new Map(result.items.map((item) => [resourceKey(item.filePath), item]))
  const messages = new Map<string, string[]>()
  const view: ScopeView<V> = { own: [], inherited: [], issues: [] }
  const reportedKeys = new Set<string>()
  const collisions = result.diagnostics.flatMap(({ type, message, collision }) =>
    type === "collision" && collision?.loserPath
      ? [{ path: collision.loserPath, name: collision.name ?? "", message }]
      : [],
  )
  const losers = new Set(collisions.map(({ path }) => resourceKey(path)))

  for (const { type, path, message } of result.diagnostics) {
    if (type === "collision" || !path) continue
    const key = resourceKey(path)
    messages.set(key, [...(messages.get(key) ?? []), message])
  }

  const listed = resources.filter(({ metadata }) => scope !== "global" || metadata.scope === "user")
  const described = await Promise.all(
    listed.map(async (resource) => {
      const key = resourceKey(resource.path)
      const item = loaded.get(key)
      return { resource, key, item, entry: await describe(resource, item) }
    }),
  )

  for (const { resource, key, item, entry } of described) {
    const isOwn = scope === "global" || resource.metadata.scope === "project"

    const covered = !isOwn && losers.has(key)
    const shown = Boolean(item) || !resource.enabled || covered

    if (isOwn || covered) reportedKeys.add(key)
    if (shown) (isOwn ? view.own : view.inherited).push(entry)
    else if (isOwn)
      view.issues.push({
        kind: "broken",
        path: resource.path,
        name: entry.name,
        message: (messages.get(key) ?? []).join("; "),
      })
  }

  for (const collision of collisions)
    if (reportedKeys.has(resourceKey(collision.path)))
      view.issues.push({ kind: "collision", ...collision })

  return view
}

async function settingsText(agentDir: string, scope: AgentConfigScope): Promise<string> {
  const files = new Set([piSettingsFile(agentDir), piSettingsFile(agentDir, scope)])
  const texts = await Promise.all([...files].map((file) => readFile(file, "utf8").catch(() => "")))
  return texts.join("\0")
}

export class KnownPaths {
  private readonly scopes = new Map<string, { settings: string; paths: ReadonlySet<string> }>()

  async remember<V>(
    agentDir: string,
    scope: AgentConfigScope,
    scan: () => Promise<V>,
    pathsOf: (view: V) => readonly string[],
  ): Promise<V> {
    const id = `${agentDir}\0${scope}`
    const settings = await settingsText(agentDir, scope)
    const view = await scan()

    this.scopes.delete(id)
    this.scopes.set(id, { settings, paths: new Set(pathsOf(view).map(resourceKey)) })
    if (this.scopes.size > MAX_REMEMBERED_SCOPES)
      this.scopes.delete(this.scopes.keys().next().value!)
    return view
  }

  async includes(
    agentDir: string,
    scope: AgentConfigScope,
    path: string,
    rescan: () => Promise<unknown>,
  ): Promise<boolean> {
    const id = `${agentDir}\0${scope}`
    const known = this.scopes.get(id)
    const key = resourceKey(path)

    if (known?.paths.has(key) && existsSync(path))
      if (known.settings === (await settingsText(agentDir, scope))) return true
    await rescan()
    return this.scopes.get(id)?.paths.has(key) ?? false
  }
}
