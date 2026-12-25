import { spawn, spawnSync } from "node:child_process"
import * as piCodingAgent from "@earendil-works/pi-coding-agent"

const SHELL_TIMEOUT_MS = 10_000
const ENV_NAME = /^[A-Za-z_][A-Za-z0-9_]*$/
const ENV_PREFIX = /^[A-Za-z_][A-Za-z0-9_]*/

interface ShellCall {
  file: string
  args: string[]
  shell: boolean
  input?: string
  env?: NodeJS.ProcessEnv
}

interface ShellOutcome {
  error?: Error | undefined
  status: number | null
  stdout: string
}

export type ShellRunner = (command: string) => Promise<string | undefined>

function shellCalls(command: string): ShellCall[] {
  const fallback = { file: command, args: [], shell: true }
  if (process.platform !== "win32") return [fallback]

  try {
    const { shell: file, args, commandTransport } = piCodingAgent.getShellConfig()
    if (commandTransport === "stdin")
      return [{ file, args, shell: false, input: command }, fallback]
    if (commandTransport === "env") {
      const env = { ...process.env, [piCodingAgent.SHELL_COMMAND_ENV_VAR]: command }
      return [{ file, args, shell: false, env }, fallback]
    }
    return [{ file, args: [...args, command], shell: false }, fallback]
  } catch {
    return []
  }
}

function outputOf({ status, stdout }: ShellOutcome): string | undefined {
  return status === 0 ? stdout.trim() || undefined : undefined
}

function callShell({ file, args, input, ...options }: ShellCall): Promise<ShellOutcome> {
  return new Promise((resolve) => {
    const child = spawn(file, args, {
      ...options,
      stdio: ["pipe", "pipe", "ignore"],
      timeout: SHELL_TIMEOUT_MS,
      windowsHide: true,
    })
    let stdout = ""

    child.stdin.on("error", () => undefined)
    child.stdin.end(input)
    child.stdout.setEncoding("utf8").on("data", (text: string) => (stdout += text))
    child.once("error", (error) => resolve({ error, status: null, stdout }))
    child.once("close", (status) => resolve({ status, stdout }))
  })
}

async function runShell(command: string): Promise<string | undefined> {
  for (const call of shellCalls(command)) {
    const outcome = await callShell(call)
    if (!outcome.error) return outputOf(outcome)
  }

  return undefined
}

function runShellSync(command: string): string | undefined {
  for (const { file, args, ...options } of shellCalls(command)) {
    const outcome = spawnSync(file, args, {
      ...options,
      encoding: "utf8",
      stdio: [options.input === undefined ? "ignore" : "pipe", "pipe", "ignore"],
      timeout: SHELL_TIMEOUT_MS,
      windowsHide: true,
    })
    if (!outcome.error) return outputOf(outcome)
  }

  return undefined
}

export function createShellRunner(): ShellRunner {
  const running = new Map<string, Promise<string | undefined>>()
  return (command) => {
    const result = running.get(command) ?? runShell(command)
    running.set(command, result)
    return result
  }
}

function resolveTemplate(template: string, description: string): string {
  let out = ""
  const missing: string[] = []
  let i = 0

  while (i < template.length) {
    const dollar = template.indexOf("$", i)

    if (dollar < 0) {
      out += template.slice(i)
      break
    }

    out += template.slice(i, dollar)
    const next = template[dollar + 1]

    if (next === "$" || next === "!") {
      out += next
      i = dollar + 2
      continue
    }

    if (next === "{") {
      const end = template.indexOf("}", dollar + 2)

      if (end < 0) {
        out += "$"
        i = dollar + 1
        continue
      }

      const name = template.slice(dollar + 2, end)

      if (ENV_NAME.test(name)) {
        const value = process.env[name]

        if (value === undefined || value === "") missing.push(name)
        else out += value
      } else {
        out += template.slice(dollar, end + 1)
      }

      i = end + 1
      continue
    }

    const match = ENV_PREFIX.exec(template.slice(dollar + 1))

    if (match) {
      const name = match[0]
      const value = process.env[name]

      if (value === undefined || value === "") missing.push(name)
      else out += value
      i = dollar + 1 + name.length
      continue
    }

    out += "$"
    i = dollar + 1
  }

  if (missing.length > 0) {
    throw new Error(
      `Failed to resolve ${description} from environment variable: ${missing.join(", ")}`,
    )
  }

  return out
}

function commandOutput(command: string, output: string | undefined, description: string): string {
  if (output !== undefined) return output
  throw new Error(`Failed to resolve ${description} from shell command: ${command}`)
}

export function resolveConfigValueSync(value: string, description: string): string {
  if (!value.startsWith("!")) return resolveTemplate(value, description)
  const command = value.slice(1)
  return commandOutput(command, runShellSync(command), description)
}

export async function resolveConfigRecord(
  input: unknown,
  description: string,
  run: ShellRunner,
): Promise<Record<string, string> | undefined> {
  if (typeof input !== "object" || input === null || Array.isArray(input)) return undefined
  const entries = Object.entries(input).filter(
    (entry): entry is [string, string] => typeof entry[1] === "string",
  )
  if (entries.length === 0) return undefined
  return Object.fromEntries(
    await Promise.all(
      entries.map(async ([key, value]) => {
        const label = `${description} "${key}"`
        if (!value.startsWith("!")) return [key, resolveTemplate(value, label)]
        const command = value.slice(1)
        return [key, commandOutput(command, await run(command), label)]
      }),
    ),
  )
}
