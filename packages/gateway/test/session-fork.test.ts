import { mkdir, mkdtemp, readdir, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { SessionManager } from "@earendil-works/pi-coding-agent"
import { afterEach, describe, expect, it } from "vitest"

import { PiHostService } from "../src/app/service.js"

let root: string | undefined

afterEach(async () => {
  if (root) await rm(root, { recursive: true, force: true, maxRetries: 5 })
  root = undefined
})

const usage = {
  input: 1,
  output: 1,
  cacheRead: 0,
  cacheWrite: 0,
  totalTokens: 2,
  cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
}

function assistant(text: string) {
  return {
    role: "assistant" as const,
    content: [{ type: "text" as const, text }],
    api: "faux",
    provider: "faux",
    model: "faux-1",
    usage,
    stopReason: "stop" as const,
    timestamp: Date.now(),
  }
}

async function seed() {
  root = await mkdtemp(join(tmpdir(), "piggy-fork-session-"))
  const dir = join(root, "sessions")
  const cwd = join(root, "w")
  await mkdir(dir, { recursive: true })
  await mkdir(cwd, { recursive: true })
  const manager = SessionManager.create(cwd, dir)
  manager.appendMessage({ role: "user", content: "第一问", timestamp: Date.now() })
  const firstReply = manager.appendMessage(assistant("第一答"))
  manager.appendMessage({ role: "user", content: "第二问", timestamp: Date.now() })
  manager.appendMessage(assistant("第二答"))
  const host = new PiHostService({ sessionDir: dir, agentDir: join(root, "agent") })
  return { host, dir, sourceId: manager.getSessionId(), firstReply }
}

async function texts(dir: string, id: string): Promise<string[]> {
  const file = (await readdir(dir)).find((name) => name.endsWith(`_${id}.jsonl`))
  return SessionManager.open(join(dir, file ?? ""))
    .getBranch()
    .flatMap((entry) => {
      if (entry.type !== "message") return []
      const { content } = entry.message as { content: unknown }
      if (typeof content === "string") return [content]
      return (content as Array<{ type: string; text?: string }>).flatMap((block) =>
        block.type === "text" && block.text ? [block.text] : [],
      )
    })
}

describe("分叉会话", () => {
  it("从指定回复分叉出新会话，只保留到这条回复为止，并挂在原会话下", async () => {
    const { host, dir, sourceId, firstReply } = await seed()

    const forkId = await host.forkSession(sourceId, firstReply)
    const sessions = await host.listSessions()
    const fork = sessions.find((item) => item.id === forkId)

    expect(forkId).not.toBe(sourceId)
    expect(fork?.parentSessionId).toBe(sourceId)
    expect(await texts(dir, forkId)).toEqual(["第一问", "第一答"])
    await host.dispose()
  })

  it("不给消息时复制整个当前分支", async () => {
    const { host, dir, sourceId } = await seed()

    const cloneId = await host.forkSession(sourceId)

    expect(await texts(dir, cloneId)).toEqual(["第一问", "第一答", "第二问", "第二答"])
    await host.dispose()
  })

  it("找不到消息时报可读错误", async () => {
    const { host, sourceId } = await seed()

    await expect(host.forkSession(sourceId, "missing")).rejects.toThrow("找不到要分叉的消息")
    await host.dispose()
  })
})
