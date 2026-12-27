import { spawn, spawnSync } from "node:child_process"

const NEEDS_QUOTE = /[\s"&|<>^%]/
const JS_ENTRY = /\.[cm]?js$/
const SHELL_COMMAND = /\.(cmd|bat)$/i

/** @typedef {{ command: string, args: string[], options: { shell?: boolean } }} CommandPlan */
function quoteArg(value) {
  return NEEDS_QUOTE.test(value) ? `"${value.replaceAll('"', '""')}"` : value
}

/**
 * @param {string} command
 * @param {string[]} args
 * @returns {CommandPlan}
 */
function shellCommand(command, args) {
  return { command: [command, ...args].map(quoteArg).join(" "), args: [], options: { shell: true } }
}

/**
 * @param {string[]} args
 * @param {{ env?: NodeJS.ProcessEnv, platform?: string }} [io]
 * @returns {CommandPlan}
 */
function pnpmCommand(args, io = {}) {
  const env = io.env ?? process.env
  const platform = io.platform ?? process.platform
  const exec = env.npm_execpath

  if (exec && JS_ENTRY.test(exec))
    return { command: process.execPath, args: [exec, ...args], options: {} }

  if (exec) return { command: exec, args, options: {} }

  if (platform === "win32") return shellCommand("pnpm.cmd", args)
  return { command: "pnpm", args, options: {} }
}

/**
 * @param {string} command
 * @param {string[]} args
 * @param {{ env?: NodeJS.ProcessEnv, platform?: string }} [io]
 * @returns {CommandPlan}
 */
export function buildCommand(command, args, io) {
  if (command === "pnpm") return pnpmCommand(args, io)

  if ((io?.platform ?? process.platform) === "win32" && SHELL_COMMAND.test(command))
    return shellCommand(command, args)
  return { command, args, options: {} }
}

function spawnOptions(plan, cwd, windowsHide = true) {
  return { cwd, windowsHide, ...plan.options }
}

/**
 * @param {string} command
 * @param {string[]} args
 * @param {{ cwd?: string, capture?: boolean, env?: NodeJS.ProcessEnv, windowsHide?: boolean }} [options]
 * @returns {string}
 */
export function run(command, args, { cwd, capture = false, env, windowsHide = true } = {}) {
  const plan = buildCommand(command, args)
  const result = spawnSync(plan.command, plan.args, {
    ...spawnOptions(plan, cwd, windowsHide),
    ...(env ? { env } : {}),
    stdio: capture ? "pipe" : "inherit",
    encoding: capture ? "utf8" : undefined,
  })

  if (result.error)
    throw new Error(`${command} 无法启动: ${result.error.message}`, { cause: result.error })

  if (result.status)
    throw new Error(
      `${command} ${args[0] ?? ""} 失败（exit ${result.status}）${result.stderr ? `: ${result.stderr}` : ""}`,
    )
  return result.stdout ?? ""
}

/**
 * @param {string[]} args
 * @param {string} cwd
 * @param {NodeJS.ProcessEnv} [env]
 * @returns {Promise<{ code: number, out: string, ms: number }>}
 */
export function runPnpm(args, cwd, env) {
  return new Promise((resolveRun) => {
    const started = Date.now()
    const plan = pnpmCommand(args)
    const child = spawn(plan.command, plan.args, {
      ...spawnOptions(plan, cwd),
      env: { ...process.env, FORCE_COLOR: "0", ...env },
    })
    let out = ""

    child.stdout.on("data", (chunk) => {
      out += chunk
    })
    child.stderr.on("data", (chunk) => {
      out += chunk
    })
    child.on("error", (error) => {
      resolveRun({ code: 1, out: `${out}${error.message}\n`, ms: Date.now() - started })
    })
    child.on("close", (code) => {
      resolveRun({ code: code ?? 1, out, ms: Date.now() - started })
    })
  })
}
