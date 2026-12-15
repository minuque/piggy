import { resolve } from "node:path"
import { createInterface } from "node:readline"
import { parseArgs } from "node:util"

import { locateLocalPi, type PiLocation } from "./system/pi-locator.js"
import { registerPiModuleLoader, verifyPiRuntime } from "./system/pi-loader.js"

const IPC_PREFIX = "__PIGGY_IPC__:"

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

type ParentIpcMessage = { type: "stop" }

function emit(message: ChildIpcMessage): void {
  process.stdout.write(`${IPC_PREFIX}${JSON.stringify(message)}\n`)
}

function envDir(name: "PIGGY_SESSION_DIR" | "PIGGY_CWD" | "PIGGY_HOME"): string | undefined {
  const value = process.env[name]
  return value ? resolve(value) : undefined
}

const { values } = parseArgs({
  options: {
    port: { type: "string" },
    "pi-node-modules": { type: "string" },
    "require-local-pi": { type: "boolean" },
    "experimental-extensions": { type: "boolean" },
    preflight: { type: "boolean" },
  },
})

const env: NodeJS.ProcessEnv = { ...process.env }

if (values["pi-node-modules"]) env.PIGGY_PI_NODE_MODULES = values["pi-node-modules"]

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

  registerPiModuleLoader(location)
  const gatewayMod = await import("./index.js")
  const rl = createInterface({ input: process.stdin, crlfDelay: Number.POSITIVE_INFINITY })

  rl.on("line", (line) => {
    const trimmed = line.trim()

    if (!trimmed) return

    try {
      const message = JSON.parse(trimmed) as ParentIpcMessage

      if (message.type === "stop") void stop()
    } catch {}
  })
  rl.once("close", () => void stop())
  process.once("SIGINT", () => void stop())
  process.once("SIGTERM", () => void stop())

  const requestedPort = values.port ? Number.parseInt(values.port, 10) : 0
  const listenPort = Number.isInteger(requestedPort) && requestedPort > 0 ? requestedPort : 0
  const sessionDir = envDir("PIGGY_SESSION_DIR")
  const piggyHome = envDir("PIGGY_HOME")
  const cwd = envDir("PIGGY_CWD")

  gateway = new gatewayMod.default({
    port: listenPort,
    fallbackPort: listenPort > 0,
    ...(sessionDir ? { sessionDir } : {}),
    ...(piggyHome ? { piggyHome } : {}),
    ...(cwd ? { cwd } : {}),
    ...(values["experimental-extensions"] ? { experimentalExtensions: true } : {}),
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
