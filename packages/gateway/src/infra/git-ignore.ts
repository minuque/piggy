import { spawn } from "node:child_process"
import { readFile } from "node:fs/promises"
import os from "node:os"
import path from "node:path"
import { findLocalGitDirs, resolveGitBinary } from "./git-diff.js"

const GIT_TIMEOUT_MS = 5_000

function ruleCanMatch(pattern: string, relDirParts: Set<string>, nameSet: Set<string>): boolean {
  const cleaned = pattern.replaceAll("\\", "/").replace(/\/+$/, "").toLowerCase()
  if (!cleaned || cleaned.startsWith("!")) return true
  if (/[*?[\]]/.test(cleaned)) {
    const segs = cleaned.split("/").filter(Boolean)
    const last = segs.at(-1) ?? ""
    if (!last || /[*?[\]]/.test(last)) return true
    if (nameSet.has(last) || relDirParts.has(last)) return true
    return false
  }
  const segs = cleaned.split("/").filter(Boolean)
  if (segs.length === 1) return nameSet.has(segs[0]!) || relDirParts.has(segs[0]!)
  const last = segs.at(-1)!
  if (nameSet.has(last) || relDirParts.has(last)) return true
  for (const seg of segs) {
    if (relDirParts.has(seg)) return true
  }
  return false
}

function rawMayMatch(raw: string, relDirParts: Set<string>, nameSet: Set<string>): boolean {
  for (const line of raw.split(/\r?\n/)) {
    const trimmed = line.trim()
    if (!trimmed || trimmed.startsWith("#")) continue
    if (ruleCanMatch(trimmed, relDirParts, nameSet)) return true
  }
  return false
}

async function fileMayMatch(
  filePath: string,
  relDirParts: Set<string>,
  nameSet: Set<string>,
): Promise<boolean> {
  const raw = await readFile(filePath, "utf8").catch(() => null)
  return raw !== null && rawMayMatch(raw, relDirParts, nameSet)
}

function expandHome(raw: string): string {
  const unquoted = raw.trim().replace(/^"(.*)"$/, "$1")
  if (unquoted === "~") return os.homedir()
  if (unquoted.startsWith("~/") || unquoted.startsWith("~\\")) {
    return path.join(os.homedir(), unquoted.slice(2))
  }
  return unquoted
}

async function hasGlobalIgnoreRules(
  relDirParts: Set<string>,
  nameSet: Set<string>,
): Promise<boolean> {
  const home = os.homedir()
  const xdgBase = process.env.XDG_CONFIG_HOME?.trim() || path.join(home, ".config")
  const configPaths = [path.join(home, ".gitconfig"), path.join(xdgBase, "git", "config")]
  const ignorePaths = new Set<string>([path.join(xdgBase, "git", "ignore")])

  for (const cfgPath of configPaths) {
    const raw = await readFile(cfgPath, "utf8").catch(() => null)
    if (raw === null) continue
    if (/^\s*\[include(?:If\b[^\]]*)?\]/im.test(raw)) return true
    for (const match of raw.matchAll(/^\s*excludesfile\s*=\s*(.+)$/gim)) {
      const value = match[1]?.trim()
      if (value) ignorePaths.add(expandHome(value))
    }
  }

  for (const ignorePath of ignorePaths) {
    if (await fileMayMatch(ignorePath, relDirParts, nameSet)) return true
  }
  return false
}

async function mayHaveIgnoreRules(dir: string, names: string[]): Promise<boolean> {
  const dirs = await findLocalGitDirs(dir)
  if (!dirs) return false

  let current = path.resolve(dir)
  const root = path.resolve(dirs.rootDir)
  const relDir = path.relative(root, current)
  const relDirParts = new Set(
    relDir
      ? relDir
          .split(/[\\/]/)
          .filter(Boolean)
          .map((part) => part.toLowerCase())
      : [],
  )
  const nameSet = new Set(names.map((name) => name.toLowerCase()))

  for (;;) {
    if (await fileMayMatch(path.join(current, ".gitignore"), relDirParts, nameSet)) return true
    if (current === root) break
    const parent = path.dirname(current)
    if (parent === current) break
    current = parent
  }

  if (await fileMayMatch(path.join(dirs.commonDir, "info", "exclude"), relDirParts, nameSet)) {
    return true
  }
  if (await hasGlobalIgnoreRules(relDirParts, nameSet)) return true
  return false
}

export async function readIgnoredNames(dir: string, names: string[]): Promise<Set<string>> {
  if (names.length === 0) return new Set()
  if (!(await mayHaveIgnoreRules(dir, names))) return new Set()

  const bin = await resolveGitBinary()
  return new Promise((resolve) => {
    const child = spawn(bin, ["--no-optional-locks", "check-ignore", "-z", "--stdin"], {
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
