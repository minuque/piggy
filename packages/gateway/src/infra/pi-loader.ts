import { existsSync } from "node:fs"
import module from "node:module"
import { join } from "node:path"
import { pathToFileURL } from "node:url"

import {
  compareSemver,
  EXPECTED_SESSION_VERSION,
  MIN_NODE_VERSION,
  MIN_PI_VERSION,
  REQUIRED_PI_AI_EXPORTS,
  REQUIRED_PI_CODING_AGENT_EXPORTS,
  REQUIRED_PI_MCP_EXPORTS,
  type PiLocation,
} from "./pi-locator.js"

const PI_SCOPE_PREFIX = "@earendil-works/"
const GATEWAY_ROOT = `${pathToFileURL(join(import.meta.dirname, "..")).href}/`
const RELATIVE_MODULE = /^\.\.?\/[^?#]*\.m?js$/

let activeLocation: Pick<PiLocation, "packageDir" | "nodeModulesDir"> | undefined
let installedRoots: string[] = []
let hooksRegistered = false

export function installRoot(packageDir: string): string {
  const url = `${pathToFileURL(packageDir).href}/`
  const nested = /\/(?:node_modules|\.pnpm)\//.exec(url)
  return nested ? url.slice(0, nested.index + nested[0].length) : url
}

export function siblingModuleUrl(
  specifier: string,
  { parentURL, conditions }: { parentURL?: string; conditions: string[] },
  roots: readonly string[],
): string | undefined {
  if (!parentURL || !conditions.includes("import") || !RELATIVE_MODULE.test(specifier))
    return undefined
  return roots.some((root) => parentURL.startsWith(root))
    ? new URL(specifier, parentURL).href
    : undefined
}

export function registerPiModuleLoader(
  location: Pick<PiLocation, "packageDir" | "nodeModulesDir">,
): void {
  activeLocation = location
  installedRoots = [GATEWAY_ROOT, installRoot(location.packageDir)]

  if (hooksRegistered) return
  const registerHooks = (
    module as unknown as {
      registerHooks?: (hooks: {
        resolve: (
          specifier: string,
          context: {
            parentURL?: string
            conditions: string[]
            importAttributes: Record<string, string>
          },
          nextResolve: (
            specifier: string,
            context?: {
              parentURL?: string
              conditions: string[]
              importAttributes: Record<string, string>
            },
          ) => { url: string; shortCircuit?: boolean },
        ) => { url: string; shortCircuit?: boolean }
      }) => void
    }
  ).registerHooks

  if (typeof registerHooks !== "function") {
    throw new Error(
      `当前 Node ${process.version} 不支持 module.registerHooks，请升级至 Node >= 22.22.2`,
    )
  }

  registerHooks({
    resolve(specifier, context, nextResolve) {
      const url = siblingModuleUrl(specifier, context, installedRoots)

      if (url) return { url, shortCircuit: true }

      if (activeLocation && specifier.startsWith(PI_SCOPE_PREFIX)) {
        const packageAnchor = pathToFileURL(
          join(activeLocation.packageDir, "_piggy_pi_anchor_.mjs"),
        ).href

        try {
          return nextResolve(specifier, { ...context, parentURL: packageAnchor })
        } catch {
          const nodeModulesAnchor = pathToFileURL(
            join(activeLocation.nodeModulesDir, "_piggy_pi_anchor_.mjs"),
          ).href
          return nextResolve(specifier, { ...context, parentURL: nodeModulesAnchor })
        }
      }

      return nextResolve(specifier, context)
    },
  })
  hooksRegistered = true
}

export interface RuntimeCheckItem {
  id: "node" | "pi" | "pi-version" | "pi-exports" | "session-version" | "shell"
  ok: boolean
  summary: string
  detail?: string
}

export interface RuntimePreflightReport {
  ok: boolean
  nodeVersion: string
  nodePath: string
  pi?: PiLocation
  sessionVersion?: number
  checks: RuntimeCheckItem[]
}

function findMissingExports(mod: Record<string, unknown>, names: readonly string[]): string[] {
  return names.filter((name) => !(name in mod))
}

export async function verifyPiRuntime(
  location: PiLocation | undefined,
): Promise<RuntimePreflightReport> {
  const checks: RuntimeCheckItem[] = []
  const nodeOk = compareSemver(process.version, MIN_NODE_VERSION)

  checks.push({
    id: "node",
    ok: nodeOk,
    summary: nodeOk
      ? `Node ${process.version}`
      : `需要 Node >= ${MIN_NODE_VERSION.join(".")}，当前为 ${process.version}`,
    detail: process.execPath,
  })

  if (!location) {
    checks.push({
      id: "pi",
      ok: false,
      summary: "未找到本机安装的 Pi CLI（@earendil-works/pi-coding-agent）",
      detail: "请先通过官方安装方式或 npm/pnpm 全局安装 pi，再点击重新检测。",
    })
    return {
      ok: false,
      nodeVersion: process.version,
      nodePath: process.execPath,
      checks,
    }
  }

  checks.push({
    id: "pi",
    ok: true,
    summary: `Pi ${location.version}（${location.source}）`,
    detail: location.packageDir,
  })

  if (!compareSemver(location.version, MIN_PI_VERSION)) {
    checks.push({
      id: "pi-version",
      ok: false,
      summary: `需要 Pi >= ${MIN_PI_VERSION.join(".")}，当前为 ${location.version}`,
    })
    return {
      ok: false,
      nodeVersion: process.version,
      nodePath: process.execPath,
      pi: location,
      checks,
    }
  }

  registerPiModuleLoader(location)

  let sessionVersion: number | undefined

  try {
    const [codingAgent, piAi, piMcp] = (await Promise.all([
      import("@earendil-works/pi-coding-agent"),
      import("@earendil-works/pi-ai"),
      import("@earendil-works/pi-mcp"),
    ])) as [Record<string, unknown>, Record<string, unknown>, Record<string, unknown>]
    const missing = [
      ...findMissingExports(codingAgent, REQUIRED_PI_CODING_AGENT_EXPORTS),
      ...findMissingExports(piAi, REQUIRED_PI_AI_EXPORTS).map((name) => `pi-ai:${name}`),
      ...findMissingExports(piMcp, REQUIRED_PI_MCP_EXPORTS).map((name) => `pi-mcp:${name}`),
    ]

    checks.push({
      id: "pi-exports",
      ok: missing.length === 0,
      summary:
        missing.length === 0
          ? "Pi SDK 导出接口兼容"
          : `本机 Pi ${location.version} 缺少兼容导出：${missing.join(", ")}`,
    })

    const sessionManagerFile = join(location.packageDir, "dist", "core", "session-manager.js")

    if (existsSync(sessionManagerFile)) {
      const sm = (await import(pathToFileURL(sessionManagerFile).href)) as {
        CURRENT_SESSION_VERSION?: number
      }
      sessionVersion = sm.CURRENT_SESSION_VERSION
    }

    const versionMatch = sessionVersion === undefined || sessionVersion === EXPECTED_SESSION_VERSION
    checks.push({
      id: "session-version",
      ok: versionMatch,
      summary: versionMatch
        ? `会话格式版本 v${sessionVersion ?? EXPECTED_SESSION_VERSION}`
        : `会话格式版本不匹配：本机 Pi 为 v${sessionVersion}，当前 piggy 期望 v${EXPECTED_SESSION_VERSION}`,
    })

    if (process.platform === "win32") {
      const getShellConfig = codingAgent.getShellConfig as () => { shell: string }
      const getPowerShellConfig = codingAgent.getPowerShellConfig as () => { shell: string }

      try {
        checks.push({
          id: "shell",
          ok: true,
          summary: "Shell 就绪",
          detail: getShellConfig().shell,
        })
      } catch {
        try {
          checks.push({
            id: "shell",
            ok: true,
            summary: "命令改用 PowerShell 执行",
            detail: getPowerShellConfig().shell,
          })
        } catch (error) {
          checks.push({
            id: "shell",
            ok: false,
            summary: "未检测到 Git Bash 与 PowerShell，命令工具将不可用",
            detail: error instanceof Error ? error.message : String(error),
          })
        }
      }
    }
  } catch (error) {
    checks.push({
      id: "pi-exports",
      ok: false,
      summary: "加载本机 Pi 包失败",
      detail: error instanceof Error ? error.message : String(error),
    })
  }

  return {
    ok: checks.filter((item) => item.id !== "shell").every((item) => item.ok),
    nodeVersion: process.version,
    nodePath: process.execPath,
    pi: location,
    ...(sessionVersion !== undefined ? { sessionVersion } : {}),
    checks,
  }
}
