import { readdir } from "node:fs/promises"
import { join } from "node:path"
import { fauxAssistantMessage, fauxToolCall } from "@earendil-works/pi-ai/providers/faux"
import {
  formatContextReference,
  GENUI_TOOLS,
  sessionReference,
  type GenuiDetails,
  type GenuiReply,
  type SessionSnapshot,
  type ToolTranscriptItem,
  type TranscriptItem,
} from "@piggy/protocol"
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest"

import { sessionToolOptions } from "../src/app/session-tools.js"
import { missingTools, subagentToolOptions } from "../src/app/subagent-session.js"
import { DiskTranscripts } from "../src/domains/session/disk-transcripts.js"
import { startFauxGateway, type FauxContext, type FauxGateway } from "./faux-gateway.js"

let gw: FauxGateway

beforeAll(async () => {
  gw = await startFauxGateway("genui")
})
afterEach(() => expect(gw.leftovers()).toEqual({ unexpected: [], unused: [] }))
afterAll(() => gw.stop())

const callTool = (name: string, args: Record<string, unknown>) => () =>
  fauxAssistantMessage([fauxToolCall(name, args as never)], { stopReason: "toolUse" })
const form = {
  question: "用哪个方案？",
  elements: [
    { type: "chart", kind: "bar", labels: ["甲", "乙"], series: [{ name: "ms", values: [3, 5] }] },
    { type: "choice", id: "plan", label: "方案", options: [{ label: "甲" }, { label: "乙" }] },
  ],
}
const genuiItem = (items: readonly TranscriptItem[]) =>
  items.find(
    (item): item is ToolTranscriptItem =>
      item.role === "tool" && GENUI_TOOLS.includes(item.toolName),
  )
const detailsOf = (item: ToolTranscriptItem | undefined) =>
  item?.details as unknown as GenuiDetails | undefined
const snapshot = async (id: string) =>
  (await gw.service.liveSession(id)!.snapshot()) as SessionSnapshot

async function waiting(message: string) {
  const { id } = await gw.session()

  gw.on(message, callTool("ask_with_ui", form))
  const done = gw.request({ command: "prompt", sessionId: id, message })
  const item = await vi.waitFor(async () => {
    const found = genuiItem((await snapshot(id)).transcript)
    expect(detailsOf(found)?.genui).toBeDefined()
    return found!
  })
  const respond = (outcome: GenuiReply, attachmentBatch?: string) =>
    gw.request({
      command: "respond_genui",
      sessionId: id,
      toolCallId: item.toolCallId,
      outcome,
      ...(attachmentBatch ? { attachmentBatch } : {}),
    })

  return { id, item, done, respond }
}

const awaiting = async (id: string) =>
  (await gw.service.sessionMetadata()).find((item) => item.id === id)?.awaitingAnswer === true

async function evict(id: string) {
  await gw.request({ command: "detach_session", sessionId: id })
  await (
    gw.gateway as unknown as { protocol: { evictSession(id: string): Promise<void> } }
  ).protocol.evictSession(id)
}

async function onDisk(id: string) {
  const sessions = join(gw.root, "sessions")
  const file = (await readdir(sessions, { recursive: true })).find((name) => name.includes(id))!
  return new DiskTranscripts().read(join(sessions, file))
}

describe("ask_with_ui 经真实 Pi 运行时", () => {
  it("等待期间快照带界面、会话标为等回答；提交后清洗的结果交给模型，本轮继续", async () => {
    const { id, item, done, respond } = await waiting("比较方案")

    expect(item).toMatchObject({ status: "running", toolName: "ask_with_ui" })
    expect(detailsOf(item)).toMatchObject({
      genui: { version: 1, question: form.question, elements: [{ id: "e0" }, { id: "plan" }] },
    })
    expect(detailsOf(item)).not.toHaveProperty("outcome")
    expect(await awaiting(id)).toBe(true)
    expect(gw.service.liveSession(id)!.pendingQuestion()).toBe(form.question)

    for (const wrong of [
      { status: "interrupted" },
      { status: "submitted" },
      { status: "replied", text: " " },
    ])
      expect((await respond(wrong as never)).ok).toBe(false)
    expect(
      (await gw.request({ command: "decline_ask", sessionId: id, toolCallId: item.toolCallId })).ok,
    ).toBe(false)

    gw.on("方案: 乙", "按乙做")
    const reply = await respond({
      status: "submitted",
      values: {
        plan: { kind: "choice", selected: ["乙", "丙"] },
        ghost: { kind: "text", text: "x" },
      },
    })

    expect(reply).toMatchObject({ ok: true, result: { command: "respond_genui", session: { id } } })
    expect((await done).ok).toBe(true)
    expect(await awaiting(id)).toBe(false)
    expect(detailsOf(genuiItem(gw.service.liveSession(id)!.historyTranscript().items))).toEqual({
      genui: detailsOf(item)!.genui,
      outcome: { status: "submitted", values: { plan: { kind: "choice", selected: ["乙"] } } },
    })
    expect((await respond({ status: "declined" })).ok).toBe(false)
  })

  it("打字回复连附件一起作为工具结果，引用照样展开，不进排队消息；批次过期时报错且仍可再答", async () => {
    const { id, done, respond } = await waiting("先问附件")
    const stage = (name: string, mimeType: string) =>
      gw.service.attachments.stage({
        batch: "b1",
        name,
        mimeType,
        stream: (async function* () {
          yield Buffer.from("hi")
        })(),
      })

    expect((await respond({ status: "replied", text: "看图" }, "missing")).ok).toBe(false)
    expect(await awaiting(id)).toBe(true)
    await stage("a.png", "image/png")
    let seen: FauxContext["messages"][number] | undefined

    gw.on("看图", (context) => {
      seen = context.messages.at(-1)
      return fauxAssistantMessage("看了")
    })
    const cited = `看图 ${formatContextReference(sessionReference("0199-a", "旧会话"))}`
    expect((await respond({ status: "replied", text: cited }, "b1")).ok).toBe(true)
    await done
    expect(seen).toMatchObject({
      role: "toolResult",
      content: [{ type: "text" }, { type: "image", mimeType: "image/png" }],
    })
    expect((await snapshot(id)).queue).toEqual([])
    expect(
      detailsOf(genuiItem(gw.service.liveSession(id)!.historyTranscript().items))?.outcome,
    ).toMatchObject({
      status: "replied",
      text: expect.stringMatching(/^看图 \[.*旧会话; ref=ctx-1\][^]*<attached_files>/),
    })
  })

  it("用户停止后结果记为 interrupted，磁盘上保留界面，会话不再算等回答", async () => {
    const { id, done } = await waiting("问完就停")

    await gw.request({ command: "abort", sessionId: id })
    await done
    expect(await awaiting(id)).toBe(false)
    await evict(id)
    expect(await awaiting(id)).toBe(false)
    expect(detailsOf(genuiItem((await onDisk(id)).items))).toMatchObject({
      genui: { question: form.question },
      outcome: { status: "interrupted" },
    })
  })

  it("参数不对时模型收到写明元素和原因的错误，不会挂起", async () => {
    const { id } = await gw.session()

    gw.on(
      "问错了",
      callTool("ask_with_ui", {
        question: "？",
        elements: [{ type: "input", id: "n", label: "名", hint: "x" }],
      }),
    )
    gw.on('Element "n" (input): hint is not a known field', "改")
    expect((await gw.request({ command: "prompt", sessionId: id, message: "问错了" })).ok).toBe(
      true,
    )
  })
})

describe("render_ui 的历史", () => {
  it("超过 4 KB 的结果从磁盘读、重开会话都带完整 details", async () => {
    const { id } = await gw.session()
    const rows = Array.from({ length: 200 }, (_, index) => [`第 ${index} 行`, index, null, true])
    const columns = ["名", "值", "空", "真"].map((label) => ({ label }))

    gw.on("画大表", callTool("render_ui", { elements: [{ type: "table", columns, rows }] }))
    gw.on("The user can see this interface now", "画好了")
    await gw.request({ command: "prompt", sessionId: id, message: "画大表" })
    const expected = {
      genui: { version: 1, elements: [{ id: "e0", type: "table", columns, rows }] },
    }

    await evict(id)
    const read = await onDisk(id)

    expect(detailsOf(genuiItem(read.items))).toEqual(expected)
    expect(read.stored.size).toBe(0)
    const page = await gw.service.sessionTranscript(id)

    if (!("items" in page)) throw new Error("没有整页")
    expect(detailsOf(genuiItem(page.items))).toEqual(expected)
    await gw.request({ command: "attach_session", sessionId: id })
    expect(detailsOf(genuiItem(gw.service.liveSession(id)!.historyTranscript().items))).toEqual(
      expected,
    )
  })
})

describe("工具名单", () => {
  it("只读会话能用两个工具，子代理一个都拿不到，点名要也不报未知工具", async () => {
    const { id } = await gw.session({ workspace: { access: "readonly" } })

    expect(gw.service.liveSession(id)!.toolNames("active")).toEqual(
      expect.arrayContaining([...GENUI_TOOLS]),
    )
    for (const tools of [undefined, ["read", ...GENUI_TOOLS]])
      expect(subagentToolOptions(tools ? { tools } : {}, {}).excludeTools).toEqual(
        expect.arrayContaining([...GENUI_TOOLS]),
      )
    expect(sessionToolOptions("readonly", { name: "a" } as never, {}).excludeTools).toEqual(
      expect.arrayContaining([...GENUI_TOOLS]),
    )
    expect(missingTools(GENUI_TOOLS, [])).toEqual([])
  })
})
