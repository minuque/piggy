import { spawn } from "node:child_process"

const GIT_TIMEOUT_MS = 5_000

export function readIgnoredNames(dir: string, names: string[]): Promise<Set<string>> {
  if (names.length === 0) return Promise.resolve(new Set())
  return new Promise((resolve) => {
    const child = spawn("git", ["check-ignore", "-z", "--stdin"], {
      cwd: dir,
      windowsHide: true,
      timeout: GIT_TIMEOUT_MS,
    })
    let out = ""

    child.stdout.setEncoding("utf8")
    child.stdout.on("data", (chunk: string) => {
      out += chunk
    })
    child.once("error", () => resolve(new Set()))
    child.once("close", () => resolve(new Set(out.split("\0").filter(Boolean))))
    child.stdin.once("error", () => {})
    child.stdin.end(`${names.join("\0")}\0`)
  })
}
