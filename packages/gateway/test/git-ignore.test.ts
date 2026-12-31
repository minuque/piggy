import { execFile } from "node:child_process"
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import path from "node:path"
import { promisify } from "node:util"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import { readIgnoredNames } from "../src/infra/git-ignore.js"

const execFileAsync = promisify(execFile)
let dir: string

async function git(...args: string[]): Promise<void> {
  await execFileAsync("git", args, { cwd: dir })
}

beforeEach(async () => {
  dir = await mkdtemp(path.join(tmpdir(), "piggy-git-ignore-"))
  await git("init", "-q", "-b", "main")
})

afterEach(async () => {
  await rm(dir, { recursive: true, force: true })
})

describe("readIgnoredNames", () => {
  it("无规则时返回空集合，存在 .gitignore 或子目录继承时准确识别", async () => {
    await writeFile(path.join(dir, "a.log"), "x")
    expect([...(await readIgnoredNames(dir, ["a.log", "src"]))]).toEqual([])

    await writeFile(path.join(dir, ".gitignore"), "*.log\n")
    expect([...(await readIgnoredNames(dir, ["a.log", "src"]))]).toEqual(["a.log"])

    const sub = path.join(dir, "sub")
    await mkdir(sub, { recursive: true })
    await writeFile(path.join(sub, "b.log"), "y")
    expect([...(await readIgnoredNames(sub, ["b.log", "main.ts"]))]).toEqual(["b.log"])

    await writeFile(path.join(dir, ".gitignore"), "**/.claude/settings.local.json\n**/cache/\n")
    const claudeDir = path.join(dir, ".claude")
    const cacheDir = path.join(dir, "cache")
    await mkdir(claudeDir, { recursive: true })
    await mkdir(cacheDir, { recursive: true })
    await writeFile(path.join(claudeDir, "settings.local.json"), "{}")
    await writeFile(path.join(cacheDir, "item.txt"), "1")
    expect([...(await readIgnoredNames(dir, ["src"]))]).toEqual([])
    expect([...(await readIgnoredNames(claudeDir, ["settings.local.json", "keep.json"]))]).toEqual([
      "settings.local.json",
    ])
    expect([...(await readIgnoredNames(cacheDir, ["item.txt"]))]).toEqual(["item.txt"])
  })

  it("识别 .git/info/exclude 并对非 Git 目录返回空集合", async () => {
    await writeFile(path.join(dir, ".git", "info", "exclude"), "secret.txt\n")
    expect([...(await readIgnoredNames(dir, ["secret.txt", "ok.txt"]))]).toEqual(["secret.txt"])

    const plain = await mkdtemp(path.join(tmpdir(), "piggy-no-git-"))
    try {
      await writeFile(path.join(plain, ".gitignore"), "*.tmp\n")
      expect([...(await readIgnoredNames(plain, ["a.tmp"]))]).toEqual([])
    } finally {
      await rm(plain, { recursive: true, force: true })
    }
  })
})
