import { readFile, stat } from "node:fs/promises"
import { extname, isAbsolute, join, relative, resolve } from "node:path"
import type { AgentConfigScope, ExtensionDetailView } from "@piggy/protocol"
import { extensionKey } from "../../store/extension-allowlist.js"
import { readExtensionConfig, readExtensionManifest } from "./extension-config.js"
import { readExtensionOverview } from "./extension-overview.js"
import type { ExtensionSource, LoadedCapabilities } from "./extension-types.js"

export type { ExtensionSource, LoadedCapabilities } from "./extension-types.js"

const IMAGE_LIMIT = 512 * 1024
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

        if (
          !line ||
          line.startsWith("![") ||
          line.startsWith("[![") ||
          line.startsWith("<") ||
          line.startsWith("- ") ||
          line.startsWith("* ")
        )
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
  const [manifest, overview, readmeText] = source.single
    ? [{ settings: [] }, undefined, ""]
    : await Promise.all([
        readExtensionManifest(source.root, locale),
        readExtensionOverview(source.root, locale),
        readme(source, locale),
      ])
  const settings = manifest.settings
  const configSnapshot =
    options && settings.length > 0
      ? await readExtensionConfig(options.agentDir, options.scope, source.view.name, settings)
      : undefined

  return {
    readme: readmeText,
    loaded: Boolean(loaded?.loaded),
    tools: loaded?.tools ?? [],
    commands: loaded?.commands ?? [],
    ...(loaded?.error ? { error: loaded.error } : {}),
    ...(loaded?.diagnostics?.length ? { diagnostics: loaded.diagnostics } : {}),
    ...(overview ? { overview } : {}),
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
