import { mkdir, mkdtemp, readdir, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { SessionManager } from "@earendil-works/pi-coding-agent"
import { afterEach, describe, expect, it } from "vitest"

import { PiHostService } from "../src/app/service.js"
import { unfinishedTurnEntry } from "../src/domains/session/index.js"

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
  const firstUser = manager.appendMessage({
    role: "user",
    content: "第一问",
    timestamp: Date.now(),
  })
  const firstReply = manager.appendMessage(assistant("第一答"))
  const secondUser = manager.appendMessage({
    role: "user",
    content: "第二问",
    timestamp: Date.now(),
  })
  manager.appendMessage(assistant("第二答"))
  const host = new PiHostService({ sessionDir: dir, agentDir: join(root, "agent") })
  return { host, dir, sourceId: manager.getSessionId(), firstUser, firstReply, secondUser }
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

    const { sessionId: forkId, editorText } = await host.forkSession(sourceId, firstReply)
    const sessions = await host.listSessions()
    const fork = sessions.find((item) => item.id === forkId)

    expect(forkId).not.toBe(sourceId)
    expect(fork?.parentSessionId).toBe(sourceId)
    expect(editorText).toBeUndefined()
    expect(await texts(dir, forkId)).toEqual(["第一问", "第一答"])
    await host.dispose()
  })

  it("从用户消息分叉时按官方 before 语义停在上一条回复并返回原文，重开不误报未结束", async () => {
    const { host, dir, sourceId, secondUser } = await seed()

    const { sessionId: forkId, editorText } = await host.forkSession(sourceId, secondUser)
    const file = (await readdir(dir)).find((name) => name.endsWith(`_${forkId}.jsonl`))
    const branch = SessionManager.open(join(dir, file ?? "")).getBranch()

    expect(editorText).toBe("第二问")
    expect(await texts(dir, forkId)).toEqual(["第一问", "第一答"])
    expect(unfinishedTurnEntry(branch)).toBeUndefined()
    await host.dispose()
  })

  it("从首条用户消息分叉时创建空会话并挂在原会话下，返回原文且重开不误报未结束", async () => {
    const { host, dir, sourceId, firstUser } = await seed()

    const { sessionId: forkId, editorText } = await host.forkSession(sourceId, firstUser)
    const sessions = await host.listSessions()
    const fork = sessions.find((item) => item.id === forkId)
    const file = (await readdir(dir)).find((name) => name.endsWith(`_${forkId}.jsonl`))
    const branch = SessionManager.open(join(dir, file ?? "")).getBranch()

    expect(forkId).not.toBe(sourceId)
    expect(fork?.parentSessionId).toBe(sourceId)
    expect(editorText).toBe("第一问")
    expect(await texts(dir, forkId)).toEqual([])
    expect(unfinishedTurnEntry(branch)).toBeUndefined()
    await host.dispose()
  })

  it("不给消息时复制整个当前分支", async () => {
    const { host, dir, sourceId } = await seed()

    const { sessionId: cloneId, editorText } = await host.forkSession(sourceId)

    expect(editorText).toBeUndefined()
    expect(await texts(dir, cloneId)).toEqual(["第一问", "第一答", "第二问", "第二答"])
    await host.dispose()
  })

  it("找不到消息时报可读错误", async () => {
    const { host, sourceId } = await seed()

    await expect(host.forkSession(sourceId, "missing")).rejects.toThrow("找不到要分叉的消息")
    await host.dispose()
  })
})
