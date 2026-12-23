import { existsSync, readdirSync, readFileSync, realpathSync } from "node:fs"
import { createRequire } from "node:module"
import { homedir } from "node:os"
import { delimiter, dirname, join, resolve } from "node:path"

export const MIN_NODE_VERSION = [22, 22, 2] as const
export const MIN_PI_VERSION = [1, 7, 0] as const
export const EXPECTED_SESSION_VERSION = 3

export const PI_CODING_AGENT_PKG = "@earendil-works/pi-coding-agent"

export const REQUIRED_PI_CODING_AGENT_EXPORTS = [
  "createAgentSession",
  "ModelRuntime",
  "SessionManager",
  "SettingsManager",
  "DefaultResourceLoader",
  "DefaultPackageManager",
  "ProjectTrustStore",
  "createEventBus",
  "estimateTokens",
  "formatSkillsForPrompt",
  "getAgentDir",
  "getShellConfig",
  "getPowerShellConfig",
  "parseFrontmatter",
  "CONFIG_DIR_NAME",
  "VERSION",
  "createCodemodeExtension",
  "createMcpExtension",
  "createToolSearchExtension",
  "createLocalBashOperations",
  "detectSupportedImageMimeTypeFromFile",
  "resizeImage",
] as const

export const REQUIRED_PI_AI_EXPORTS = ["getSupportedThinkingLevels"] as const

export const REQUIRED_PI_MCP_EXPORTS = [
  "isMcpServerOverride",
  "mcpNamespace",
  "validateMcpServerConfig",
] as const

export type PiLocationSource = "env" | "managed" | "path" | "global" | "workspace"

export interface PiLocation {
  packageDir: string
  nodeModulesDir: string
  version: string
  source: PiLocationSource
}

export interface LocatePiOptions {
  env?: NodeJS.ProcessEnv
  homeDir?: string
  platform?: NodeJS.Platform
  execPath?: string
  allowWorkspaceFallback?: boolean
}

export function compareSemver(actual: string, minimum: readonly [number, number, number]): boolean {
  const match = /^v?(\d+)\.(\d+)\.(\d+)/.exec(actual.trim())

  if (!match) return false
  const parts = [Number(match[1]), Number(match[2]), Number(match[3])]

  for (let i = 0; i < 3; i += 1) {
    if (parts[i]! > minimum[i]!) return true

    if (parts[i]! < minimum[i]!) return false
  }

  return true
}

function readPackageJson(
  packageDir: string,
): { name?: string; version?: string; bin?: unknown } | undefined {
  const file = join(packageDir, "package.json")

  if (!existsSync(file)) return undefined

  try {
    return JSON.parse(readFileSync(file, "utf8")) as {
      name?: string
      version?: string
      bin?: unknown
    }
  } catch {
    return undefined
  }
}

function validatePackageDir(
  packageDir: string,
  nodeModulesDir: string,
  source: PiLocationSource,
): PiLocation | undefined {
  const pkg = readPackageJson(packageDir)

  if (!pkg || pkg.name !== PI_CODING_AGENT_PKG || typeof pkg.version !== "string") return undefined
  const realPkg = safeRealpath(packageDir)
  const realNm = safeRealpath(nodeModulesDir)
  return {
    packageDir: realPkg,
    nodeModulesDir: realNm,
    version: pkg.version,
    source,
  }
}

function safeRealpath(target: string): string {
  try {
    return realpathSync(target)
  } catch {
    return resolve(target)
  }
}

function fromNodeModules(nodeModulesDir: string, source: PiLocationSource): PiLocation | undefined {
  const packageDir = join(nodeModulesDir, "@earendil-works", "pi-coding-agent")
  return validatePackageDir(packageDir, nodeModulesDir, source)
}

function fromPackageRoot(packageDir: string, source: PiLocationSource): PiLocation | undefined {
  const normalized = resolve(packageDir)
  const nodeModulesDir = dirname(dirname(normalized))
  return validatePackageDir(normalized, nodeModulesDir, source)
}

function locateManagedInstall(agentDir: string): PiLocation | undefined {
  const installRoot = join(agentDir, "install")
  const currentFile = join(installRoot, "current-version")

  if (!existsSync(currentFile)) return undefined

  try {
    const version = readFileSync(currentFile, "utf8").trim()

    if (!version || version === "." || version === ".." || !/^[0-9A-Za-z._+-]+$/.test(version))
      return undefined
    const nodeModulesDir = join(installRoot, "releases", version, "node_modules")
    return fromNodeModules(nodeModulesDir, "managed")
  } catch {
    return undefined
  }
}

function locateFromPathEntry(binDir: string, platform: NodeJS.Platform): PiLocation | undefined {
  const names = platform === "win32" ? ["pi.cmd", "pi.exe", "pi"] : ["pi"]

  for (const name of names) {
    const candidate = join(binDir, name)

    if (!existsSync(candidate)) continue
    const launcher = join(binDir, "pi-launcher.js")

    if (existsSync(launcher)) {
      const managed = locateManagedInstall(dirname(binDir))

      if (managed) return { ...managed, source: "path" }
    }

    const real = safeRealpath(candidate)
    const directCandidates = [
      join(dirname(real), "node_modules"),
      join(dirname(real), "..", "node_modules"),
      join(dirname(real), "..", "lib", "node_modules"),
      join(dirname(real), "..", ".."),
    ]

    for (const nm of directCandidates) {
      const found = fromNodeModules(nm, "path")

      if (found) return found
    }

    const maybePkg = dirname(dirname(dirname(real)))
    const fromPkg = fromPackageRoot(maybePkg, "path")

    if (fromPkg) return fromPkg
  }

  return undefined
}

function locateFromPath(env: NodeJS.ProcessEnv, platform: NodeJS.Platform): PiLocation | undefined {
  const raw = env.PATH ?? env.Path ?? ""

  if (!raw) return undefined

  for (const dir of raw.split(delimiter)) {
    const trimmed = dir.trim().replace(/^"(.*)"$/, "$1")

    if (!trimmed) continue
    const found = locateFromPathEntry(trimmed, platform)

    if (found) return found
  }

  return undefined
}

function pnpmGlobalNodeModules(
  home: string,
  env: NodeJS.ProcessEnv,
  platform: NodeJS.Platform,
): string[] {
  const bases =
    platform === "win32"
      ? [join(env.LOCALAPPDATA ?? join(home, "AppData", "Local"), "pnpm", "global")]
      : [
          join(env.XDG_DATA_HOME ?? join(home, ".local", "share"), "pnpm", "global"),
          join(home, "Library", "pnpm", "global"),
        ]
  const dirs: string[] = []

  for (const base of bases) {
    if (!existsSync(base)) continue

    try {
      const versions = readdirSync(base).sort().reverse()

      for (const entry of versions) dirs.push(join(base, entry, "node_modules"))
    } catch {}
  }

  return dirs
}

function globalNodeModulesCandidates(
  home: string,
  env: NodeJS.ProcessEnv,
  platform: NodeJS.Platform,
  execPath: string,
): string[] {
  const candidates: string[] = []

  if (env.NPM_CONFIG_PREFIX) {
    candidates.push(
      platform === "win32"
        ? join(env.NPM_CONFIG_PREFIX, "node_modules")
        : join(env.NPM_CONFIG_PREFIX, "lib", "node_modules"),
    )
  }

  if (platform === "win32") {
    const appData = env.APPDATA ?? join(home, "AppData", "Roaming")
    candidates.push(join(appData, "npm", "node_modules"))
    candidates.push(join(dirname(execPath), "node_modules"))
  } else {
    candidates.push(join(dirname(dirname(execPath)), "lib", "node_modules"))
    candidates.push("/opt/homebrew/lib/node_modules")
    candidates.push("/usr/local/lib/node_modules")
    candidates.push("/usr/lib/node_modules")
  }

  candidates.push(...pnpmGlobalNodeModules(home, env, platform))
  candidates.push(join(home, ".bun", "install", "global", "node_modules"))
  return candidates
}

function locateWorkspaceFallback(): PiLocation | undefined {
  try {
    const req = createRequire(import.meta.url)
    const pkgFile = req.resolve(`${PI_CODING_AGENT_PKG}/package.json`)
    return fromPackageRoot(dirname(pkgFile), "workspace")
  } catch {
    return undefined
  }
}

export function locateLocalPi(options: LocatePiOptions = {}): PiLocation | undefined {
  const env = options.env ?? process.env
  const home = options.homeDir ?? homedir()
  const platform = options.platform ?? process.platform
  const execPath = options.execPath ?? process.execPath

  if (env.PIGGY_PI_ROOT) {
    const found = fromPackageRoot(env.PIGGY_PI_ROOT, "env")

    if (found) return found
  }

  if (env.PIGGY_PI_NODE_MODULES) {
    const found = fromNodeModules(env.PIGGY_PI_NODE_MODULES, "env")

    if (found) return found
  }

  const agentDir = env.PI_CODING_AGENT_DIR
    ? resolve(env.PI_CODING_AGENT_DIR)
    : join(home, ".pi", "agent")
  const managed = locateManagedInstall(agentDir)

  if (managed) return managed

  const fromPath = locateFromPath(env, platform)

  if (fromPath) return fromPath

  for (const dir of globalNodeModulesCandidates(home, env, platform, execPath)) {
    const found = fromNodeModules(dir, "global")

    if (found) return found
  }

  if (options.allowWorkspaceFallback) return locateWorkspaceFallback()
  return undefined
}

export function resolvePiCliPath(packageDir: string): string {
  const pkg = readPackageJson(packageDir)
  const bin = pkg?.bin

  if (typeof bin === "string" && bin) {
    const resolved = resolve(packageDir, bin)

    if (existsSync(resolved)) return resolved
  } else if (bin && typeof bin === "object" && "pi" in bin) {
    const entry = (bin as Record<string, unknown>).pi

    if (typeof entry === "string" && entry) {
      const resolved = resolve(packageDir, entry)

      if (existsSync(resolved)) return resolved
    }
  }

  const bundled = join(packageDir, "dist", "bundle", "cli.js")

  if (existsSync(bundled)) return bundled
  return join(packageDir, "dist", "cli.js")
}
