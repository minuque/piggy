import { readdir, readFile, realpath, stat } from "node:fs/promises"
import { basename, extname, isAbsolute, join, relative, resolve, sep } from "node:path"
import type { AgentConfigScope, ExtensionDetailView, FileTextResponse } from "@piggy/protocol"
import { extensionKey } from "../../store/extension-allowlist.js"
import { readExtensionConfig, readExtensionManifest } from "./extension-config.js"
import type { ExtensionSource, LoadedCapabilities } from "./extension-types.js"

export type { ExtensionSource, LoadedCapabilities } from "./extension-types.js"

const MAX_FILES = 200
const TEXT_LIMIT = 1024 * 1024
const IMAGE_LIMIT = 512 * 1024
const BINARY_PROBE = 8000
const SKIP_DIRS = new Set(["node_modules", ".git", "dist", "coverage"])
const CODE_FILES = new Set([
  ".ts",
  ".tsx",
  ".mts",
  ".cts",
  ".js",
  ".jsx",
  ".mjs",
  ".cjs",
  ".json",
  ".md",
])
const IMAGE_TYPES: Record<string, string> = {
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".gif": "image/gif",
  ".webp": "image/webp",
}

function inside(root: string, target: string): boolean {
  const rel = relative(extensionKey(root), extensionKey(target))
  return rel !== "" && !rel.startsWith("..") && !isAbsolute(rel)
}

async function readText(path: string): Promise<string | undefined> {
  return readFile(path, "utf8").catch(() => undefined)
}

async function listFiles(root: string): Promise<string[]> {
  const files: string[] = []
  const queue = [root]

  while (queue.length && files.length < MAX_FILES) {
    const dir = queue.shift()!
    const entries = await readdir(dir, { withFileTypes: true }).catch(() => [])

    for (const entry of entries.sort((a, b) => a.name.localeCompare(b.name))) {
      const full = join(dir, entry.name)

      if (entry.isDirectory()) {
        if (!SKIP_DIRS.has(entry.name)) queue.push(full)
      } else if (
        entry.isFile() &&
        CODE_FILES.has(extname(entry.name).toLowerCase()) &&
        files.length < MAX_FILES
      ) {
        files.push(relative(root, full).split(sep).join("/"))
      }
    }
  }

  return files
}

async function inlineImages(markdown: string, root: string): Promise<string> {
  const pattern = /!\[([^\]]*)\]\(([^)\s]+)\)/g
  const replacements = await Promise.all(
    [...markdown.matchAll(pattern)].map(async (match) => {
      const target = match[2] ?? ""
      const type = IMAGE_TYPES[extname(target).toLowerCase()]

      if (!type || /^[a-z]+:/i.test(target)) return match[0]
      const file = resolve(root, target)

      if (!inside(root, file)) return match[0]
      const info = await stat(file).catch(() => undefined)

      if (!info?.isFile() || info.size > IMAGE_LIMIT) return match[0]
      const data = (await readFile(file)).toString("base64")
      return `![${match[1] ?? ""}](data:${type};base64,${data})`
    }),
  )
  let index = 0
  return markdown.replace(pattern, () => replacements[index++] ?? "")
}

async function readme(source: ExtensionSource, locale: string): Promise<string> {
  if (source.single) return ""
  const names = locale.startsWith("en")
    ? ["README.en.md", "README.md"]
    : ["README.md", "README.en.md"]

  for (const name of names) {
    const text = await readText(join(source.root, name))

    if (text !== undefined) return inlineImages(text, source.root)
  }

  const manifest = await readText(join(source.root, "package.json"))

  try {
    const description: unknown = manifest ? JSON.parse(manifest).description : undefined
    return typeof description === "string" ? description : ""
  } catch {
    return ""
  }
}

export async function readExtensionSummary(
  source: ExtensionSource,
  locale: string,
): Promise<{ displayName?: string; description?: string; configurable: boolean }> {
  const manifest = source.single
    ? { settings: [] }
    : await readExtensionManifest(source.root, locale)
  let displayName = manifest.displayName
  let description = manifest.description

  if (!source.single && (!displayName || !description)) {
    const names = locale.startsWith("en")
      ? ["README.en.md", "README.md"]
      : ["README.md", "README.en.md"]

    for (const name of names) {
      const text = await readText(join(source.root, name))

      if (text === undefined) continue

      for (const rawLine of text.split(/\r?\n/)) {
        const line = rawLine.trim()

        if (!line || line.startsWith("![") || line.startsWith("- ") || line.startsWith("* "))
          continue

        if (line.startsWith("#")) {
          if (!displayName) displayName = line.replace(/^#+\s*/, "").trim() || undefined
          continue
        }

        if (!description) {
          description = line
          break
        }
      }

      break
    }
  }

  return {
    ...(displayName ? { displayName } : {}),
    ...(description ? { description } : {}),
    configurable: manifest.settings.length > 0,
  }
}

export async function readExtensionDetail(
  source: ExtensionSource,
  locale: string,
  loaded: LoadedCapabilities | undefined,
  options?: { agentDir: string; scope: AgentConfigScope },
): Promise<ExtensionDetailView> {
  const entry = source.single
    ? basename(source.view.path)
    : relative(source.root, source.view.path).split(sep).join("/")
  const manifest = source.single
    ? { settings: [] }
    : await readExtensionManifest(source.root, locale)
  const settings = manifest.settings
  const configSnapshot =
    options && settings.length > 0
      ? await readExtensionConfig(options.agentDir, options.scope, source.view.name, settings)
      : undefined

  return {
    readme: await readme(source, locale),
    files: source.single ? [entry] : await listFiles(source.root),
    entry,
    loaded: Boolean(loaded?.loaded),
    tools: loaded?.tools ?? [],
    commands: loaded?.commands ?? [],
    ...(loaded?.error ? { error: loaded.error } : {}),
    ...(loaded?.diagnostics?.length ? { diagnostics: loaded.diagnostics } : {}),
    ...(settings.length > 0 ? { settings } : {}),
    ...(configSnapshot
      ? {
          config: configSnapshot.config,
          inheritedConfig: configSnapshot.inheritedConfig,
          overridden: configSnapshot.overridden,
          configFile: configSnapshot.configFile,
        }
      : {}),
  }
}

export async function readExtensionFile(
  source: ExtensionSource,
  file: string,
): Promise<{ status: 200; data: FileTextResponse } | { status: 403 | 404 }> {
  const name = file.trim()

  if (!name) return { status: 403 }
  const candidate = resolve(source.root, name)

  if (
    source.single
      ? extensionKey(candidate) !== extensionKey(source.view.path)
      : !inside(source.root, candidate)
  )
    return { status: 403 }
  let realRoot: string
  let realFile: string

  try {
    ;[realRoot, realFile] = await Promise.all([realpath(source.root), realpath(candidate)])
  } catch {
    return { status: 404 }
  }

  if (!inside(realRoot, realFile)) return { status: 403 }
  const info = await stat(realFile).catch(() => undefined)

  if (!info?.isFile()) return { status: 404 }

  if (info.size > TEXT_LIMIT)
    return { status: 200, data: { size: info.size, binary: false, tooLarge: true } }
  const bytes = await readFile(realFile)

  if (bytes.subarray(0, BINARY_PROBE).includes(0))
    return { status: 200, data: { size: info.size, binary: true, tooLarge: false } }
  return {
    status: 200,
    data: { content: bytes.toString("utf8"), size: info.size, binary: false, tooLarge: false },
  }
}
