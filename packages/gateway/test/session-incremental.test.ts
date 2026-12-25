import { appendFile, mkdtemp, readFile, rm, stat, truncate, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { SessionManager } from "@earendil-works/pi-coding-agent"
import type { SessionTranscriptPage } from "@piggy/protocol"
import { afterEach, beforeEach, describe, expect, it } from "vitest"
import { BranchView } from "../src/domains/session/branch-view.js"
import {
  completeLength,
  ExternalAppendCheck,
  SessionIndex,
  TranscriptReader,
} from "../src/domains/session/index.js"

let root: string
let manager: SessionManager
let path: string
let clock = 0

const user = (content: string) =>
  manager.appendMessage({ role: "user", content, timestamp: (clock += 1) })

const assistant = (content: unknown[], stopReason = "stop") =>
  manager.appendMessage({
    role: "assistant",
    content,
    api: "test",
    provider: "test",
    model: "m",
    usage: {
      input: 0,
      output: 0,
      cacheRead: 0,
      cacheWrite: 0,
      totalTokens: 0,
      cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
    },
    stopReason,
    timestamp: (clock += 1),
  } as never)

const tool = (id: string, text: string) => {
  assistant([{ type: "toolCall", id, name: "read", arguments: { path: `${id}.ts` } }], "toolUse")
  return manager.appendMessage({
    role: "toolResult",
    toolCallId: id,
    toolName: "read",
    content: [{ type: "text", text }],
    isError: false,
    timestamp: (clock += 1),
  } as never)
}

const readerOf = () =>
  new TranscriptReader({
    live: () => undefined,
    findPath: async () => path,
    ownsTurn: () => false,
  })

const fresh = () => readerOf().page("s")

const ids = (page: SessionTranscriptPage) =>
  "items" in page ? page.items.map((item) => item.id) : undefined

beforeEach(async () => {
  root = await mkdtemp(join(tmpdir(), "piggy-incremental-"))
  manager = SessionManager.create(join(root, "work"), join(root, "sessions"), { id: "s" })
  user("开头")
  path = manager.getSessionFile()!
})

afterEach(() => rm(root, { recursive: true, force: true, maxRetries: 5 }))

describe("磁盘会话只读新增部分", () => {
  it("追加、切分支、整份改写后都与重新整读一致", async () => {
    const reader = readerOf()

    await reader.page("s")
    tool("c1", "很长的输出\n".repeat(2_000))
    assistant([{ type: "text", text: "旧分支" }])
    expect(await reader.page("s")).toEqual(await fresh())

    manager.branch(manager.getEntries()[0]!.id)
    assistant([{ type: "text", text: "新分支" }])
    const switched = await reader.page("s")
    expect(switched).toEqual(await fresh())
    expect(ids(switched)).toHaveLength(2)

    const [header, first] = (await readFile(path, "utf8")).split("\n")
    await writeFile(path, `${header}\n${first!.replace("开头", "改过的开头")}\n`)
    const rewritten = await reader.page("s")
    expect(rewritten).toEqual(await fresh())
    expect(JSON.stringify(rewritten)).toContain("改过的开头")
  })

  it("大段工具输出按需读回原文，页面里只带截断后的开头", async () => {
    const text = "甲乙丙\n".repeat(3_000)
    tool("c1", text)
    const reader = readerOf()
    const page = await reader.page("s")
    const item = "items" in page ? page.items.find((entry) => entry.id === "c1") : undefined

    expect(item).toMatchObject({ truncated: true, input: {}, content: [{ type: "text" }] })
    expect(await reader.item("s", "c1")).toMatchObject({
      input: { path: "c1.ts" },
      content: [{ type: "text", text }],
    })
  })

  it("别的程序正写到一半时不动文件，写完再接着读", async () => {
    const line = JSON.stringify({
      type: "message",
      id: "late",
      parentId: manager.getLeafId(),
      timestamp: new Date().toISOString(),
      message: { role: "user", content: "后半句", timestamp: 9 },
    })
    const reader = readerOf()

    await appendFile(path, line.slice(0, 40))
    const { size } = await stat(path)
    expect(ids(await reader.page("s"))).toHaveLength(1)
    expect((await stat(path)).size).toBe(size)

    await appendFile(path, `${line.slice(40)}\n`)
    expect(ids(await reader.page("s"))).toContain("late")
  })
})

describe("会话索引只扫新增部分", () => {
  const listed = async (index: SessionIndex) => (await index.list())[0]
  const scanned = () => listed(new SessionIndex(join(root, "sessions")))

  it("连续追加、切分支、截断后与重新整扫一致", async () => {
    const index = new SessionIndex(join(root, "sessions"))

    await index.list()

    for (const step of [
      () => assistant([{ type: "text", text: "一" }]),
      () => tool("c1", "x".repeat(9_000)),
      () => manager.appendModelChange("p", "m2"),
      () => manager.appendSessionInfo("新名字"),
      () => {
        manager.branch(manager.getEntries()[0]!.id)
        return assistant([{ type: "text", text: "二" }])
      },
      () => tool("c2", "y".repeat(9_000)),
    ]) {
      step()
      expect(await listed(index)).toEqual(await scanned())
    }

    const [header, first] = (await readFile(path, "utf8")).split("\n")
    await truncate(path, Buffer.byteLength(`${header}\n${first}\n`))
    const cut = await listed(index)
    expect(cut).toEqual(await scanned())
    expect(cut?.card.messageCount).toBe(1)
  })

  it("正文里的 U+2028 不会把一行会话拆成两半", async () => {
    assistant([{ type: "text", text: "前\u2028后" }])
    expect((await scanned())?.card.messageCount).toBe(2)
  })
})

describe("运行中会话", () => {
  it("分支视图追加与切换后都与 Pi 的分支一致", () => {
    const view = new BranchView(manager)
    const same = () => expect(view.read()).toEqual(manager.getBranch())
    const start = manager.getLeafId()!

    same()
    assistant([{ type: "text", text: "一" }])
    user("二")
    same()
    manager.branch(start)
    same()
    user("三")
    same()
    manager.resetLeaf()
    same()
  })

  it("从打开时的文件长度查起，打开之后到建好运行时之间的外部追加也能发现", () => {
    const loaded = completeLength(path)
    const opened = SessionManager.open(path)

    expect(new ExternalAppendCheck(opened, loaded).take()).toBe("none")
    user("外部写入")
    expect(new ExternalAppendCheck(opened, loaded).take()).toBe("message")
  })

  it("文件末尾没有换行时从头查，不漏掉被切断的那条", async () => {
    await truncate(path, (await stat(path)).size - 1)
    expect(completeLength(path)).toBe(0)
  })
})
