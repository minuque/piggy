import { readdir, readFile, realpath, stat } from "node:fs/promises"
import { homedir } from "node:os"
import { basename, dirname, isAbsolute, join, relative, resolve, sep } from "node:path"
import {
  DefaultPackageManager,
  loadSkills,
  parseFrontmatter,
  type ResolvedResource,
  type Skill,
} from "@earendil-works/pi-coding-agent"
import type {
  AgentConfigScope,
  FileTextResponse,
  SkillFileView,
  SkillScopeView,
  SkillView,
} from "@piggy/protocol"

import { settingsWithoutPackages } from "./resource-loader.js"
import {
  describeScope,
  isOverrideEntry,
  KnownPaths,
  readCustomDirs,
  resourceKey,
  setResourceEnabled,
} from "./resource-settings.js"
import { piSettingsFile, updateSettingsFile } from "./settings-file.js"

const MAX_FILES = 200
const TEXT_LIMIT = 1024 * 1024
const BINARY_PROBE = 8000

const knownPaths = new KnownPaths()

async function frontmatter(path: string): Promise<Record<string, unknown>> {
  try {
    return parseFrontmatter<Record<string, unknown>>(await readFile(path, "utf8")).frontmatter
  } catch {
    return {}
  }
}

async function viewOf(resource: ResolvedResource, loaded: Skill | undefined): Promise<SkillView> {
  if (loaded)
    return {
      name: loaded.name,
      description: loaded.description,
      filePath: resource.path,
      enabled: resource.enabled,
      disableModelInvocation: loaded.disableModelInvocation,
    }

  const meta = await frontmatter(resource.path)
  return {
    name:
      typeof meta.name === "string" ? meta.name : (dirname(resource.path).split(sep).pop() ?? ""),
    description: typeof meta.description === "string" ? meta.description : "",
    filePath: resource.path,
    enabled: resource.enabled,
    disableModelInvocation: meta["disable-model-invocation"] === true,
  }
}

async function scan(agentDir: string, scope: AgentConfigScope): Promise<SkillScopeView> {
  const cwd = scope === "global" ? agentDir : scope
  const settingsManager = settingsWithoutPackages(cwd, agentDir)
  const { skills: resources } = await new DefaultPackageManager({
    cwd,
    agentDir,
    settingsManager,
  }).resolve()
  const { skills, diagnostics } = loadSkills({
    cwd,
    agentDir,
    skillPaths: resources.filter(({ enabled }) => enabled).map(({ path }) => path),
    includeDefaults: false,
  })
  const { own, inherited, issues } = await describeScope(
    scope,
    resources,
    { items: skills, diagnostics },
    viewOf,
  )

  return {
    roots: skillRoots(agentDir, scope),
    skills: own,
    inherited,
    diagnostics: issues,
    enableSkillCommands: settingsManager.getEnableSkillCommands(),
    customDirs: await readCustomDirs(agentDir, scope, "skills"),
  }
}

export async function listSkills(
  agentDir: string,
  scope: AgentConfigScope,
): Promise<SkillScopeView> {
  return knownPaths.remember(
    agentDir,
    scope,
    () => scan(agentDir, scope),
    ({ skills, inherited, diagnostics }) => [
      ...[...skills, ...inherited].map(({ filePath }) => filePath),
      ...diagnostics.map(({ path }) => path),
    ],
  )
}

export async function updateSkillSettings(
  agentDir: string,
  scope: AgentConfigScope,
  patch: { enableSkillCommands?: boolean; customDirs?: string[] },
): Promise<void> {
  const dirs = patch.customDirs?.map((item) => item.trim())

  if (dirs?.some((item) => !item || isOverrideEntry(item)))
    throw new Error("invalid skill directory")

  await updateSettingsFile(piSettingsFile(agentDir, scope), (settings) => {
    const next = { ...settings }

    if (patch.enableSkillCommands !== undefined)
      next.enableSkillCommands = patch.enableSkillCommands
    if (!dirs) return next
    const current: unknown[] = Array.isArray(settings.skills) ? settings.skills : []
    const overrides = current.filter((item) => typeof item !== "string" || isOverrideEntry(item))

    next.skills = [...new Set(dirs), ...overrides]
    if (dirs.length + overrides.length === 0) delete next.skills
    return next
  })
}

function skillRoots(agentDir: string, scope: AgentConfigScope): string[] {
  return scope === "global"
    ? [join(agentDir, "skills"), join(homedir(), ".agents", "skills")]
    : [join(scope, ".pi", "skills"), join(scope, ".agents", "skills")]
}

export function isKnownSkillPath(
  agentDir: string,
  scope: AgentConfigScope,
  path: string,
): Promise<boolean> {
  return knownPaths.includes(agentDir, scope, path, () => listSkills(agentDir, scope))
}

export function setSkillEnabled(
  agentDir: string,
  scope: AgentConfigScope,
  filePath: string,
  enabled: boolean,
): Promise<void> {
  const roots = skillRoots(agentDir, scope)
  return setResourceEnabled({ agentDir, scope, kind: "skills", roots, filePath, enabled })
}

async function listFiles(root: string, dir = root, out: string[] = []): Promise<string[]> {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    if (out.length >= MAX_FILES) break
    const full = join(dir, entry.name)

    if (entry.isDirectory()) await listFiles(root, full, out)
    else if (full !== join(root, "SKILL.md")) out.push(relative(root, full).split(sep).join("/"))
  }

  return out
}

function isSkillDir(path: string): boolean {
  return basename(path) === "SKILL.md"
}

function inside(root: string, target: string): boolean {
  const rel = relative(resourceKey(root), resourceKey(target))
  return rel !== "" && !rel.startsWith("..") && !isAbsolute(rel)
}

export async function readSkillFile(path: string): Promise<SkillFileView> {
  const raw = await readFile(path, "utf8")
  return { raw, files: isSkillDir(path) ? (await listFiles(dirname(path))).sort() : [] }
}

export async function readSkillAsset(
  skillPath: string,
  file: string,
): Promise<{ status: 200; data: FileTextResponse } | { status: 403 | 404 }> {
  const name = file.trim()

  if (!isSkillDir(skillPath) || !name) return { status: 403 }
  const root = dirname(skillPath)
  const candidate = resolve(root, name)

  if (!inside(root, candidate)) return { status: 403 }
  let realRoot: string
  let realFile: string

  try {
    ;[realRoot, realFile] = await Promise.all([realpath(root), realpath(candidate)])
  } catch {
    return { status: 404 }
  }

  if (!inside(realRoot, realFile)) return { status: 403 }
  let size: number

  try {
    const info = await stat(realFile)

    if (!info.isFile()) return { status: 404 }
    size = info.size
  } catch {
    return { status: 404 }
  }

  if (size > TEXT_LIMIT) return { status: 200, data: { size, binary: false, tooLarge: true } }
  const bytes = await readFile(realFile)
  const binary = bytes.subarray(0, BINARY_PROBE).includes(0)

  if (binary) return { status: 200, data: { size, binary: true, tooLarge: false } }
  return {
    status: 200,
    data: { content: bytes.toString("utf8"), size, binary: false, tooLarge: false },
  }
}
