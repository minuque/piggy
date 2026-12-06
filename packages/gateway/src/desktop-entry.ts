import { realpath } from "node:fs/promises"
import { resolve } from "node:path"
import { createInterface } from "node:readline"
import { parseArgs } from "node:util"

import type { DirectoryPort } from "./system/directory.js"
import { locateLocalPi, type PiLocation } from "./system/pi-locator.js"
import { registerPiModuleLoader, verifyPiRuntime } from "./system/pi-loader.js"

const IPC_PREFIX = "__PIG_IPC__:"

type ChildIpcMessage =
  | {
      type: "ready"
      port: number
      launchToken: string
      nodeVersion: string
      piVersion: string
      piRoot: string
      piSource: string
    }
  | { type: "failed"; message: string }
  | { type: "select-directory"; id: number }

type ParentIpcMessage =
  | { type: "directory-selected"; id: number; path?: string; error?: string }
  | { type: "stop" }

function emit(message: ChildIpcMessage): void {
  process.stdout.write(`${IPC_PREFIX}${JSON.stringify(message)}\n`)
}

function envDir(name: "PIG_SESSION_DIR" | "PIG_CWD" | "PIG_HOME"): string | undefined {
  const value = process.env[name]
  return value ? resolve(value) : undefined
}

function createStdioDirectoryPort(canonicalizePath: (path: string) => string) {
  let nextId = 1
  const pending = new Map<
    number,
    { resolve: (path: string | undefined) => void; reject: (error: Error) => void }
  >()
  const port: DirectoryPort = {
    selectDirectory() {
      const id = nextId++
      return new Promise<string | undefined>((resolvePromise, rejectPromise) => {
        pending.set(id, { resolve: resolvePromise, reject: rejectPromise })
        emit({ type: "select-directory", id })
      })
    },
    async validateDirectory(path: string) {
      return canonicalizePath(await realpath(path))
    },
  }

  return {
    port,
    settle(message: Extract<ParentIpcMessage, { type: "directory-selected" }>) {
      const entry = pending.get(message.id)

      if (!entry) return
      pending.delete(message.id)

      if (message.error) entry.reject(new Error(message.error))
      else entry.resolve(message.path ? canonicalizePath(message.path) : undefined)
    },
  }
}

const { values } = parseArgs({
  options: {
    "web-root": { type: "string" },
    port: { type: "string" },
    "pi-node-modules": { type: "string" },
    "require-local-pi": { type: "boolean" },
    preflight: { type: "boolean" },
  },
})

const env: NodeJS.ProcessEnv = { ...process.env }

if (values["pi-node-modules"]) env.PIG_PI_NODE_MODULES = values["pi-node-modules"]

const allowWorkspaceFallback = values["require-local-pi"] !== true
const location: PiLocation | undefined = locateLocalPi({ env, allowWorkspaceFallback })

if (values.preflight) {
  const report = await verifyPiRuntime(location)
  process.stdout.write(`${JSON.stringify(report)}\n`)
  process.exit(0)
}

if (!location) {
  emit({
    type: "failed",
    message: "未找到本机安装的 Pi CLI（@earendil-works/pi-coding-agent）。请先安装 pi 后重试。",
  })
  process.exit(1)
}

let gateway: { start(): Promise<number>; stop(): Promise<void>; launchToken: string } | undefined
let stopping = false

async function stop(): Promise<void> {
  if (stopping) return
  stopping = true

  try {
    await gateway?.stop()
  } finally {
    process.exit(0)
  }
}

try {
  const report = await verifyPiRuntime(location)

  if (!report.ok) {
    const reason = report.checks
      .filter((item) => !item.ok && item.id !== "shell")
      .map((item) => item.summary)
      .join("；")
    emit({ type: "failed", message: reason || "本机 Node 或 Pi 运行时不兼容。" })
    process.exit(1)
  }

  registerPiModuleLoader(location.nodeModulesDir)
  const gatewayMod = await import("./index.js")
  const directory = createStdioDirectoryPort(gatewayMod.canonicalizePath)
  const rl = createInterface({ input: process.stdin, crlfDelay: Number.POSITIVE_INFINITY })

  rl.on("line", (line) => {
    const trimmed = line.trim()

    if (!trimmed) return

    try {
      const message = JSON.parse(trimmed) as ParentIpcMessage

      if (message.type === "directory-selected") directory.settle(message)
      else if (message.type === "stop") void stop()
    } catch {}
  })
  rl.once("close", () => void stop())
  process.once("SIGINT", () => void stop())
  process.once("SIGTERM", () => void stop())

  const requestedPort = values.port ? Number.parseInt(values.port, 10) : 0
  const listenPort = Number.isInteger(requestedPort) && requestedPort > 0 ? requestedPort : 0
  const webRoot = values["web-root"] ? resolve(values["web-root"]) : undefined
  const sessionDir = envDir("PIG_SESSION_DIR")
  const pigHome = envDir("PIG_HOME")
  const cwd = envDir("PIG_CWD")

  gateway = new gatewayMod.default({
    platformPort: directory.port,
    port: listenPort,
    fallbackPort: listenPort > 0,
    ...(webRoot ? { webRoot } : {}),
    ...(sessionDir ? { sessionDir } : {}),
    ...(pigHome ? { pigHome } : {}),
    ...(cwd ? { cwd } : {}),
  })
  const port = await gateway.start()
  emit({
    type: "ready",
    port,
    launchToken: gateway.launchToken,
    nodeVersion: process.version,
    piVersion: location.version,
    piRoot: location.packageDir,
    piSource: location.source,
  })
} catch (error) {
  emit({ type: "failed", message: error instanceof Error ? error.message : String(error) })
  process.exit(1)
}
