import { execFileSync } from "node:child_process"
import { existsSync } from "node:fs"
import { mkdir, writeFile } from "node:fs/promises"
import { join } from "node:path"
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest"

import { startFauxGateway, type FauxGateway } from "./faux-gateway.js"

const git = (cwd: string, ...args: string[]) =>
  execFileSync("git", args, {
    cwd,
    encoding: "utf8",
    windowsHide: true,
  }).trim()

let gw: FauxGateway

async function createRepo(name: string): Promise<string> {
  const path = join(gw.root, name)

  await mkdir(path)
  await writeFile(join(path, "a.txt"), "一\n")
  git(path, "init", "-q", "-b", "main")
  git(path, "config", "user.name", "t")
  git(path, "config", "user.email", "t@example.com")
  git(path, "config", "commit.gpgsign", "false")
  git(path, "config", "core.autocrlf", "false")
  git(path, "add", ".")
  git(path, "commit", "-q", "-m", "init")
  return path
}

beforeAll(async () => {
  gw = await startFauxGateway("session-worktree")
})
afterEach(() => expect(gw.leftovers()).toEqual({ unexpected: [], unused: [] }))
afterAll(() => gw.stop())

describe("只读会话移到 worktree", { timeout: 20_000 }, () => {
  it("迁出后在新 worktree 继续；已在 worktree 的会话拒绝再迁", async () => {
    const repo = await createRepo("handoff")
    const own = await gw.session({
      cwd: repo,
      workspace: { access: "readonly" },
    })

    expect(own.readonly).toBe(true)
    gw.on("用户的会话", "嗯")
    await gw.request({
      command: "prompt",
      sessionId: own.id,
      message: "用户的会话",
    })
    const reply = await gw.request({
      command: "handoff_session_worktree",
      sessionId: own.id,
    })

    if (!reply.ok || reply.result.command !== "handoff_session_worktree")
      throw new Error("没有迁出")
    expect(existsSync(reply.result.handoff.worktreePath)).toBe(true)
    const again = await gw.request({
      command: "handoff_session_worktree",
      sessionId: reply.result.handoff.sessionId,
    })

    expect(again.ok ? "" : again.error.message).toMatch(/already works in a worktree/)
  })
})
