import { rm } from "node:fs/promises"
import { fauxAssistantMessage, fauxToolCall } from "@earendil-works/pi-ai/providers/faux"
import type { SessionEntry } from "@earendil-works/pi-coding-agent"
import type { Command, SessionMetadata } from "@piggy/protocol"
import { afterAll, beforeAll, describe, expect, it, vi } from "vitest"

import { PiHostService } from "../src/app/service.js"
import { gate, startFauxGateway, type FauxGateway } from "./faux-gateway.js"

let gw: FauxGateway

beforeAll(async () => {
  gw = await startFauxGateway("sidechat")
})

afterAll(async () => {
  await gw.stop()
})

async function create(sessionId: string, more: { entryId?: string } = {}) {
  const reply = await gw.request({ command: "create_sidechat", sessionId, ...more })

  if (!reply.ok) throw new Error(reply.error.message)
  if (reply.result.command !== "create_sidechat") throw new Error("没有侧聊")
  return reply.result
}

async function say(sessionId: string, message: string) {
  const reply = await gw.request({ command: "prompt", sessionId, message })

  if (!reply.ok) throw new Error(reply.error.message)
}

const idle = (sessionId: string) =>
  vi.waitFor(() => expect(gw.service.liveSession(sessionId)?.getPhase()).toBe("idle"))

const roles = (entries: SessionEntry[]) =>
  entries.flatMap((entry) =>
    entry.type === "message" && entry.message.role !== "system" ? [entry.message.role] : [],
  )

function activeTools(entries: SessionEntry[]) {
  const active = new Set<string>()

  for (const entry of entries) {
    if (entry.type !== "message" || entry.message.role !== "system") continue
    for (const tool of entry.message.toolsRemoved ?? []) active.delete(tool.name)
    for (const tool of entry.message.toolsAdded ?? []) active.add(tool.name)
  }

  return [...active]
}

const toolCalls = (entries: SessionEntry[]) =>
  entries.flatMap((entry) =>
    entry.type === "message" && entry.message.role === "assistant"
      ? entry.message.content.filter((part) => part.type === "toolCall")
      : [],
  )

describe("侧边聊天", () => {
  it("主会话工具调用未返回时从完整回合分叉，固定只读且沿用模型", { timeout: 30_000 }, async () => {
    const main = await gw.session()
    const hold = gate()

    gw.on("第一问", "第一答")
    await say(main.id, "第一问")
    await idle(main.id)
    gw.on("第二问", () =>
      fauxAssistantMessage([fauxToolCall("bash", { command: "sleep 1" })], {
        stopReason: "toolUse",
      }),
    )
    gw.on("", hold.reply("第二答"))
    const second = say(main.id, "第二问")
    await vi.waitFor(async () =>
      expect(toolCalls(await gw.service.sessionBranch(main.id))).toHaveLength(1),
    )

    const { session, metadata } = await create(main.id)

    expect(toolCalls(await gw.service.sessionBranch(session.id))).toEqual([])
    expect(roles(await gw.service.sessionBranch(session.id))).toEqual(["user", "assistant"])
    expect(metadata).toMatchObject({ sideChat: true, sideChatParentId: main.id })
    expect(metadata.sideChatForkEntryId).toBeTruthy()
    expect(metadata).not.toHaveProperty("parentSessionId")
    expect(metadata).not.toHaveProperty("subagent")
    expect(session.model).toEqual(main.model)

    hold.open()
    await second
    await idle(main.id)

    gw.on("侧问", "侧答")
    await say(session.id, "侧问")
    await idle(session.id)

    const tools = activeTools(await gw.service.sessionBranch(session.id))

    expect(tools).toContain("read")
    expect(tools).toContain("read_session")
    for (const name of ["bash", "edit", "write", "subagent_spawn"])
      expect(tools).not.toContain(name)
    expect(tools.filter((name) => name.startsWith("mcp__"))).toEqual([])

    const access: Command = {
      command: "set_session_access",
      sessionId: session.id,
      access: "write",
    }

    expect((await gw.request(access)).ok).toBe(false)
    expect((await gw.request({ command: "create_sidechat", sessionId: session.id })).ok).toBe(false)
  })

  it("末尾是未回答的提问时回退到上一轮完整回复", async () => {
    const main = await gw.session()
    const hold = gate()

    gw.on("已答问", "已答")
    await say(main.id, "已答问")
    await idle(main.id)
    gw.on("悬空问", hold.reply("迟到的答"))
    const pending = say(main.id, "悬空问")
    await hold.running

    expect(roles(await gw.service.sessionBranch(main.id))).toEqual(["user", "assistant", "user"])
    const { session } = await create(main.id)

    expect(roles(await gw.service.sessionBranch(session.id))).toEqual(["user", "assistant"])
    hold.open()
    await pending
    await idle(main.id)
  })

  it("首个提问尚未回答时以空历史创建只读侧聊", async () => {
    const main = await gw.session()
    const hold = gate()

    gw.on("头一问", hold.reply("头一答"))
    const pending = say(main.id, "头一问")
    await hold.running

    const { session, metadata } = await create(main.id)

    expect(roles(await gw.service.sessionBranch(session.id))).toEqual([])
    expect(metadata).toMatchObject({ sideChat: true, sideChatParentId: main.id })
    expect(metadata).not.toHaveProperty("sideChatForkEntryId")
    expect(
      (await gw.request({ command: "set_session_access", sessionId: session.id, access: "write" }))
        .ok,
    ).toBe(false)
    hold.open()
    await pending
    await idle(main.id)
  })

  it("指定已完成回复时精确分叉到该条", async () => {
    const main = await gw.session()

    gw.on("甲问", "甲答")
    await say(main.id, "甲问")
    await idle(main.id)
    const first = (await gw.service.sessionBranch(main.id)).find(
      (entry) => entry.type === "message" && entry.message.role === "assistant",
    )!
    gw.on("乙问", "乙答")
    await say(main.id, "乙问")
    await idle(main.id)

    const { session, metadata } = await create(main.id, { entryId: first.id })

    expect(metadata.sideChatForkEntryId).toBe(first.id)
    expect(roles(await gw.service.sessionBranch(session.id))).toEqual(["user", "assistant"])
  })

  it("重扫磁盘保留侧聊元数据，不被当成子代理或普通分叉", async () => {
    const main = await gw.session()
    const empty = await create(main.id)

    expect(empty.metadata).toMatchObject({ sideChat: true, sideChatParentId: main.id })

    gw.on("起头", "好的")
    await say(main.id, "起头")
    await idle(main.id)
    const { session, metadata } = await create(main.id)
    const rescanned = new PiHostService({
      sessionDir: `${gw.root}/sessions`,
      piggyHome: `${gw.root}/rescan`,
    })
    const found: SessionMetadata | undefined = (await rescanned.listSessions()).find(
      (item) => item.id === session.id,
    )

    expect(found).toMatchObject({
      sideChat: true,
      sideChatParentId: main.id,
      sideChatForkEntryId: metadata.sideChatForkEntryId,
    })
    expect(found).not.toHaveProperty("parentSessionId")
    expect(found).not.toHaveProperty("subagent")
    await rescanned.dispose()
    await rm(`${gw.root}/rescan`, { recursive: true, force: true })
  })

  it("侧聊不继承父会话名称与首句提问，按各自首条消息区分", async () => {
    const main = await gw.session()

    await gw.service.renameSession(main.id, "父会话名称")
    gw.on("主线首句", "主线回答")
    await say(main.id, "主线首句")
    await idle(main.id)

    const sideA = await create(main.id)
    const sideB = await create(main.id)

    expect(sideA.session.name).toBeUndefined()
    expect(sideB.session.name).toBeUndefined()
    expect(sideA.metadata.sessionName).toBeUndefined()
    expect(sideB.metadata.sessionName).toBeUndefined()

    gw.on("问题A", "回答A")
    await say(sideA.session.id, "问题A")
    await idle(sideA.session.id)

    gw.on("问题B", "回答B")
    await say(sideB.session.id, "问题B")
    await idle(sideB.session.id)

    expect(gw.service.liveSession(sideA.session.id)?.snapshot().name).not.toBe("父会话名称")
    expect(gw.service.liveSession(sideB.session.id)?.snapshot().name).not.toBe("父会话名称")

    const rescanned = new PiHostService({
      sessionDir: `${gw.root}/sessions`,
      piggyHome: `${gw.root}/rescan-title`,
    })
    const list = await rescanned.listSessions()
    const cards = await rescanned.listSessionCards()
    const metaA = list.find((item) => item.id === sideA.session.id)
    const metaB = list.find((item) => item.id === sideB.session.id)

    expect(metaA?.sessionName).not.toBe("父会话名称")
    expect(metaB?.sessionName).not.toBe("父会话名称")
    expect(cards.find((c) => c.id === sideA.session.id)?.firstMessage).toBe("问题A")
    expect(cards.find((c) => c.id === sideB.session.id)?.firstMessage).toBe("问题B")
    await rescanned.dispose()
    await rm(`${gw.root}/rescan-title`, { recursive: true, force: true })
  })

  it(
    "侧聊对话流不混入父会话，且自身超过首屏轮次时可分页加载更早轮次",
    { timeout: 30_000 },
    async () => {
      const main = await gw.session()

      for (let i = 1; i <= 3; i += 1) {
        gw.on(`父问${i}`, `父答${i}`)
        await say(main.id, `父问${i}`)
        await idle(main.id)
      }

      const { session: shortSide } = await create(main.id)

      gw.on("短侧问", "短侧答")
      await say(shortSide.id, "短侧问")
      await idle(shortSide.id)

      const shortLive = await gw.service.sessionTranscript(shortSide.id)

      expect("items" in shortLive).toBe(true)
      if (!("items" in shortLive)) throw new Error("expected items")
      expect(shortLive.hasMore).toBe(false)
      expect(JSON.stringify(shortLive.items)).toContain("短侧问")
      expect(JSON.stringify(shortLive.items)).not.toContain("父问")
      expect(JSON.stringify(shortLive.items)).not.toContain("父答")

      const { session: longSide } = await create(main.id)

      for (let i = 1; i <= 12; i += 1) {
        gw.on(`长侧问${i}`, `长侧答${i}`)
        await say(longSide.id, `长侧问${i}`)
        await idle(longSide.id)
      }

      const firstPage = await gw.service.sessionTranscript(longSide.id)

      expect("items" in firstPage).toBe(true)
      if (!("items" in firstPage)) throw new Error("expected items")
      expect(firstPage.hasMore).toBe(true)
      expect(JSON.stringify(firstPage.items)).toContain("长侧问12")
      expect(JSON.stringify(firstPage.items)).not.toContain('长侧问1"')
      expect(JSON.stringify(firstPage.items)).not.toContain("父问")

      const beforeAnchor = `${firstPage.start}:${firstPage.items[0]!.id}`
      const olderPage = await gw.service.sessionTranscript(longSide.id, { before: beforeAnchor })

      expect("prepend" in olderPage).toBe(true)
      if (!("prepend" in olderPage)) throw new Error("expected prepend")
      expect(olderPage.hasMore).toBe(false)
      expect(JSON.stringify(olderPage.prepend)).toContain("长侧问1")
      expect(JSON.stringify(olderPage.prepend)).not.toContain("父问")
      expect(JSON.stringify(olderPage.prepend)).not.toContain("父答")

      const rescanned = new PiHostService({
        sessionDir: `${gw.root}/sessions`,
        piggyHome: `${gw.root}/rescan-transcript`,
      })
      const diskPage = await rescanned.sessionTranscript(longSide.id)

      expect("items" in diskPage).toBe(true)
      if (!("items" in diskPage)) throw new Error("expected items")
      expect(diskPage.hasMore).toBe(true)
      const diskOlder = await rescanned.sessionTranscript(longSide.id, {
        before: `${diskPage.start}:${diskPage.items[0]!.id}`,
      })

      expect("prepend" in diskOlder).toBe(true)
      if (!("prepend" in diskOlder)) throw new Error("expected prepend")
      expect(diskOlder.hasMore).toBe(false)
      expect(JSON.stringify(diskOlder.prepend)).toContain("长侧问1")
      expect(JSON.stringify(diskOlder.prepend)).not.toContain("父问")
      await rescanned.dispose()
      await rm(`${gw.root}/rescan-transcript`, { recursive: true, force: true })
    },
  )
})
