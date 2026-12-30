import { mkdir, readFile, writeFile } from "node:fs/promises"
import { join } from "node:path"
import {
  DefaultPackageManager,
  DefaultResourceLoader,
  parseFrontmatter,
  type PromptTemplate,
  type ResolvedResource,
} from "@earendil-works/pi-coding-agent"
import type {
  AgentConfigScope,
  PromptFileView,
  PromptScopeView,
  PromptTemplateView,
} from "@piggy/protocol"

import { settingsWithoutPackages } from "./resource-loader.js"
import {
  describeScope,
  KnownPaths,
  readCustomDirs,
  resourceKey,
  setResourceEnabled,
} from "./resource-settings.js"

const knownPaths = new KnownPaths()

function promptRoots(agentDir: string, scope: AgentConfigScope): string[] {
  return scope === "global" ? [join(agentDir, "prompts")] : [join(scope, ".pi", "prompts")]
}

function bodySummary(body: string): string {
  const firstLine = body.split(/\r?\n/).find((line) => line.trim())

  if (!firstLine) return ""
  return firstLine.length > 60 ? `${firstLine.slice(0, 60)}...` : firstLine
}

async function viewOf(
  resource: ResolvedResource,
  loaded: PromptTemplate | undefined,
): Promise<PromptTemplateView> {
  if (loaded) {
    return {
      name: loaded.name,
      description: loaded.description,
      ...(loaded.argumentHint ? { argumentHint: loaded.argumentHint } : {}),
      filePath: resource.path,
      enabled: resource.enabled,
    }
  }

  let frontmatter: Record<string, unknown> = {}
  let body = ""

  try {
    const parsed = parseFrontmatter<Record<string, unknown>>(await readFile(resource.path, "utf8"))
    frontmatter = parsed.frontmatter
    body = parsed.body
  } catch {}

  const description =
    typeof frontmatter.description === "string" ? frontmatter.description : bodySummary(body)
  const argumentHint =
    typeof frontmatter["argument-hint"] === "string" ? frontmatter["argument-hint"] : undefined

  return {
    name: resource.path.split(/[\\/]/).pop()?.replace(/\.md$/, "") ?? "",
    description,
    ...(argumentHint ? { argumentHint } : {}),
    filePath: resource.path,
    enabled: resource.enabled,
  }
}

async function scan(agentDir: string, scope: AgentConfigScope): Promise<PromptScopeView> {
  const cwd = scope === "global" ? agentDir : scope
  const settingsManager = settingsWithoutPackages(cwd, agentDir)
  const customDirs = await readCustomDirs(agentDir, scope, "prompts")
  const { prompts: resources } = await new DefaultPackageManager({
    cwd,
    agentDir,
    settingsManager,
  }).resolve()
  const loader = new DefaultResourceLoader({
    cwd,
    agentDir,
    settingsManager,
    noExtensions: true,
    noSkills: true,
    noThemes: true,
    noContextFiles: true,
  })

  await loader.reload()
  const { prompts, diagnostics } = loader.getPrompts()
  const { own, inherited, issues } = await describeScope(
    scope,
    resources,
    { items: prompts, diagnostics },
    viewOf,
  )
  return {
    roots: promptRoots(agentDir, scope),
    prompts: own,
    inherited,
    diagnostics: issues,
    customDirs,
  }
}

export function listPrompts(agentDir: string, scope: AgentConfigScope): Promise<PromptScopeView> {
  return knownPaths.remember(
    agentDir,
    scope,
    () => scan(agentDir, scope),
    ({ prompts, inherited, diagnostics }) => [
      ...[...prompts, ...inherited].map(({ filePath }) => filePath),
      ...diagnostics.map(({ path }) => path),
    ],
  )
}

export function isKnownPromptPath(
  agentDir: string,
  scope: AgentConfigScope,
  path: string,
): Promise<boolean> {
  return knownPaths.includes(agentDir, scope, path, () => listPrompts(agentDir, scope))
}

export function setPromptEnabled(
  agentDir: string,
  scope: AgentConfigScope,
  filePath: string,
  enabled: boolean,
): Promise<void> {
  const roots = promptRoots(agentDir, scope)
  return setResourceEnabled({ agentDir, scope, kind: "prompts", roots, filePath, enabled })
}

const PROMPT_NAME_LIMIT = 64
const FILE_NAME_BYTE_LIMIT = 255
const PROMPT_NAME_FORBIDDEN = /[\s<>:"/\\|?*\p{Cc}]/u
const WINDOWS_DEVICE_NAME = /^(con|prn|aux|nul|com\d|lpt\d)(\.|$)/i

export function isValidPromptName(name: string): boolean {
  return (
    name.length > 0 &&
    [...name].length <= PROMPT_NAME_LIMIT &&
    Buffer.byteLength(`${name}.md`) <= FILE_NAME_BYTE_LIMIT &&
    !name.startsWith(".") &&
    !name.endsWith(".") &&
    !PROMPT_NAME_FORBIDDEN.test(name) &&
    !WINDOWS_DEVICE_NAME.test(name)
  )
}

const creations = new Map<string, Promise<unknown>>()

export function createPrompt(
  agentDir: string,
  scope: AgentConfigScope,
  name: string,
): Promise<string | undefined> {
  const root = promptRoots(agentDir, scope)[0]!
  const key = resourceKey(root)
  const run = (creations.get(key) ?? Promise.resolve())
    .catch(() => undefined)
    .then(() => writeNewPrompt(agentDir, scope, root, name))

  creations.set(key, run)
  void run
    .catch(() => undefined)
    .finally(() => {
      if (creations.get(key) === run) creations.delete(key)
    })
  return run
}

async function writeNewPrompt(
  agentDir: string,
  scope: AgentConfigScope,
  root: string,
  name: string,
): Promise<string | undefined> {
  const { prompts } = await listPrompts(agentDir, scope)

  if (prompts.some((item) => item.name.toLowerCase() === name.toLowerCase())) return undefined
  const filePath = join(root, `${name}.md`)

  await mkdir(root, { recursive: true })

  try {
    await writeFile(filePath, "---\ndescription:\n---\n", { flag: "wx" })
  } catch (error) {
    if ((error as NodeJS.ErrnoException).code === "EEXIST") return undefined
    throw error
  }

  return filePath
}

export async function readPromptFile(path: string): Promise<PromptFileView> {
  return { raw: await readFile(path, "utf8") }
}
