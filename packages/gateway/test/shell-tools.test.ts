import { mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"

import { afterEach, describe, expect, it } from "vitest"

import { shellToolsOption } from "../src/domains/extensions/index.js"

const dirs: string[] = []

async function agentDirWithShell(shellPath: string): Promise<string> {
  const dir = await mkdtemp(join(tmpdir(), "piggy-shell-tools-"))
  dirs.push(dir)
  await writeFile(join(dir, "settings.json"), JSON.stringify({ shellPath }))
  return dir
}

afterEach(async () => {
  await Promise.all(dirs.splice(0).map((dir) => rm(dir, { recursive: true, force: true })))
})

describe("shellToolsOption", () => {
  it("Windows 上找不到 bash 时用 powershell 替换 bash 工具", async () => {
    const agentDir = await agentDirWithShell(join(tmpdir(), "piggy-missing-bash.exe"))
    const expected = process.platform === "win32" ? { tools: ["-bash", "+powershell"] } : {}

    expect(shellToolsOption(agentDir, agentDir)).toEqual(expected)
  })

  it("bash 可用时保持 Pi 默认工具", async () => {
    const agentDir = await agentDirWithShell(process.execPath)

    expect(shellToolsOption(agentDir, agentDir)).toEqual({})
  })
})
