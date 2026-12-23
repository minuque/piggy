import { readFile } from "node:fs/promises"
import { join } from "node:path"
import { fauxAssistantMessage, fauxToolCall } from "@earendil-works/pi-ai/providers/faux"
import { A2A_TOOLS, type A2aInbox } from "@piggy/protocol"
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest"

import { gate, startFauxGateway, type FauxContext, type FauxGateway } from "./faux-gateway.js"

let gw: FauxGateway

beforeAll(async () => {
  gw = await startFauxGateway("a2a")
})
afterEach(() => expect(gw.leftovers()).toEqual({ unexpected: [], unused: [] }))
afterAll(() => gw.stop())

const open = async (name: string) => (await gw.session({ name })).id

const send = (
  sessionId: string,
  targetSessionId: string,
  message: string,
  more: { steer?: boolean; requestId?: string } = {},
) => gw.call<"a2a.send">({ op: "a2a.send", sessionId, targetSessionId, message, ...more })

const inbox = (sessionId: string, value?: A2aInbox) =>
  gw.call<"a2a.inbox">({ op: "a2a.inbox", sessionId, ...(value ? { inbox: value } : {}) })

const list = async (sessionId: string) =>
  (await gw.call<"a2a.list">({ op: "a2a.list", sessionId })).sessions

const prompt = (sessionId: string, message: string) =>
  gw.request({ command: "prompt", sessionId, message })

const notes = async (sessionId: string) =>
  (await gw.service.sessionBranch(sessionId)).flatMap((entry) =>
    entry.type === "custom_message" && entry.customType === "piggy.a2a"
      ? [String(entry.content)]
      : [],
  )

const received = (sessionId: string, count: number) =>
  vi.waitFor(async () => {
    expect(await notes(sessionId)).toHaveLength(count)
    expect(gw.service.liveSession(sessionId)!.getPhase()).toBe("idle")
    expect(gw.service.liveSession(sessionId)!.hasQueuedMessages()).toBe(false)
  })

const callTool = (name: string, args: Record<string, string>) =>
  fauxAssistantMessage([fauxToolCall(name, args)], { stopReason: "toolUse" })

describe("跨会话通信", () => {
  it("工具端到端：A 发消息唤起 B，B 用工具回信唤起 A，两边都不必轮询", async () => {
    const [a, b] = [await open("前端"), await open("后端")]

    gw.on("问一下后端", () => callTool("a2a_send", { session: b, message: "接口字段叫什么" }))
    gw.on("Sent to 后端", "已经问了")
    gw.on("接口字段叫什么", () => callTool("a2a_send", { session: a, message: "叫 userId" }))
    gw.on("Replied to 前端", "已答复")
    gw.on("叫 userId", "收到答复")
    await prompt(a, "问一下后端")
    await received(a, 1)
    await received(b, 1)

    expect((await notes(b))[0]).toBe(
      `<sender kind="agent" session="${a}" name="前端">\n接口字段叫什么\n</sender>`,
    )
    expect((await notes(a))[0]).toContain(`session="${b}" name="后端"`)
  })

  it("一条消息只换一次回信：第二次被拒，用户介入后才能再主动发", async () => {
    const [a, b] = [await open("甲"), await open("乙")]

    gw.on("第一问", "知道了")
    expect(await send(a, b, "第一问")).toMatchObject({ as: "message", title: "乙", running: true })
    await received(b, 1)
    gw.on("回答一", "看到")
    expect(await send(b, a, "回答一")).toMatchObject({ as: "reply" })
    await received(a, 1)
    await expect(send(b, a, "再说一句")).rejects.toThrow(/already used your reply/)
    expect((await list(b)).map((item) => item.sessionId)).not.toContain(a)

    gw.on("用户发话", "好")
    await prompt(b, "用户发话")
    gw.on("主动找你", "在")
    expect(await send(b, a, "主动找你")).toMatchObject({ as: "message" })
    await received(a, 2)
  })

  it("replies 收件箱：陌生会话被拒，自己发过消息的对方可回一次，读取与停止都不给，设置落盘", async () => {
    const [a, b] = [await open("封闭"), await open("外人")]

    expect(await inbox(a)).toMatchObject({ inbox: "open" })
    expect(await inbox(a, "replies")).toMatchObject({ sessionId: a, inbox: "replies" })
    const saved = JSON.parse(await readFile(join(gw.root, "home", "session-inbox.json"), "utf8"))
    expect(saved).toMatchObject({ version: 1, inboxes: { [a]: "replies" } })
    await expect(send(b, a, "你好")).rejects.toThrow(/only replies/)
    expect((await list(b)).map((item) => item.sessionId)).not.toContain(a)

    gw.on("请回话", "准备回")
    await send(a, b, "请回话")
    await received(b, 1)
    expect(await list(b)).toContainEqual(
      expect.objectContaining({ sessionId: a, title: "封闭", inbox: "replies", may: "reply" }),
    )
    const target = { sessionId: b, targetSessionId: a }
    await expect(gw.call<"a2a.answer">({ op: "a2a.answer", ...target })).rejects.toThrow(
      /cannot read/,
    )
    await expect(gw.call<"a2a.stop">({ op: "a2a.stop", ...target })).rejects.toThrow(/cannot stop/)

    gw.on("只此一次", "收到")
    expect(await send(b, a, "只此一次")).toMatchObject({ as: "reply" })
    await expect(send(b, a, "第二次")).rejects.toThrow(/no reply left/)
    await received(a, 1)
    await expect(
      gw.call<"a2a.inbox">({ op: "a2a.inbox", ...target, inbox: "open" }),
    ).rejects.toThrow(/only your own/)
  })

  it("requestId 重发不重复投递，也不重复扣配额；失败的可以重试", async () => {
    const [a, b] = [await open("源"), await open("宿")]
    const requestId = `a2a:${a}:call-1`

    gw.on("只投一次", "好")
    const results = await Promise.all([
      send(a, b, "只投一次", { requestId }),
      send(a, b, "只投一次", { requestId }),
    ])
    expect(results[0]).toEqual(results[1])
    await received(b, 1)
    expect(await send(a, b, "只投一次", { requestId })).toEqual(results[0])

    const replyId = `a2a:${b}:call-1`
    gw.on("回一次", "好")
    await send(b, a, "回一次", { requestId: replyId })
    expect(await send(b, a, "回一次", { requestId: replyId })).toMatchObject({ as: "reply" })
    await expect(send(b, a, "回两次", { requestId: `a2a:${b}:call-2` })).rejects.toThrow(/reply/)
    await received(a, 1)
    expect(await notes(b)).toHaveLength(1)
  })

  it("目标忙时排到本轮之后，用户 Stop 也不丢；steer 进当前这一轮", async () => {
    const [a, b] = [await open("催的"), await open("忙的")]
    const first = gate()

    gw.on("长活", first.reply("不会用到"))
    const running = prompt(b, "长活")
    await first.running
    await send(a, b, "排队等")
    expect(await notes(b)).toEqual([])
    await gw.request({ command: "abort", sessionId: b })
    await running
    await received(b, 1)

    const second = gate()
    let seen: FauxContext | undefined
    gw.on("再干一轮", second.reply(callTool("ls", {})))
    gw.on("插一句", (context) => {
      seen = context
      return fauxAssistantMessage("按新要求做完了")
    })
    const turn = prompt(b, "再干一轮")
    await second.running
    await send(a, b, "插一句", { steer: true })
    second.open()
    await turn
    await received(b, 2)
    expect(seen!.messages.filter((item) => JSON.stringify(item).includes("插一句"))).toHaveLength(1)
  })

  it("steer 没赶上就被中断：消息保留且只出现一次", async () => {
    const [a, b] = [await open("插话"), await open("被停")]
    const work = gate()

    gw.on("干到一半", work.reply("不会用到"))
    const running = prompt(b, "干到一半")
    await work.running
    await send(a, b, "没赶上", { steer: true })
    await gw.request({ command: "abort", sessionId: b })
    await running
    await received(b, 1)
    gw.on("继续吧", "好")
    await prompt(b, "继续吧")
    expect(await notes(b)).toHaveLength(1)
  })

  it("answer 读最近答复；stop 中止运行、撤回代理消息并收回配额，用户排队的留着", async () => {
    const [a, b] = [await open("调度"), await open("执行")]

    gw.on("一", "答一")
    await prompt(b, "一")
    gw.on("二", "答二")
    await prompt(b, "二")
    const target = { sessionId: a, targetSessionId: b }
    const answer = await gw.call<"a2a.answer">({ op: "a2a.answer", ...target, entries: 5 })
    expect(answer).toMatchObject({ title: "执行", running: false })
    expect(answer.answers.map((item) => item.text)).toEqual(["答一", "答二"])
    const last = await gw.call<"a2a.answer">({ op: "a2a.answer", ...target })
    expect(last.answers.map((item) => item.text)).toEqual(["答二"])
    await expect(
      gw.call<"a2a.answer">({ op: "a2a.answer", ...target, entries: 0 }),
    ).rejects.toThrow(/entries/)

    const work = gate()
    gw.on("开工", work.reply("不会用到"))
    const running = prompt(b, "开工")
    await work.running
    await send(a, b, "会被撤回")
    await send(a, b, "插队也撤回", { steer: true })
    gw.on("用户自己排的", "照做")
    await gw.request({ command: "follow_up", sessionId: b, message: "用户自己排的" })
    expect(await gw.call<"a2a.stop">({ op: "a2a.stop", ...target })).toMatchObject({
      stopped: true,
      withdrawn: 2,
    })
    await running
    await received(b, 0)
    expect(await gw.call<"a2a.stop">({ op: "a2a.stop", ...target })).toMatchObject({
      stopped: false,
      withdrawn: 0,
    })
    await inbox(a, "replies")
    await expect(send(b, a, "没有配额")).rejects.toThrow(/no reply left/)
  })

  it("子代理拿不到也调不动 a2a；子代理、归档会话和自己都不可达", async () => {
    const [a, b] = [await open("主"), await open("归档的")]

    gw.on("小任务", "好了")
    const child = await gw.call<"subagent.spawn">({
      op: "subagent.spawn",
      sessionId: a,
      name: "helper",
      task: "小任务",
      wait: true,
    })
    expect(child.tools.filter((name) => name.startsWith("a2a_"))).toEqual([])
    expect(gw.service.liveSession(a)!.toolNames("active")).toEqual(
      expect.arrayContaining([...A2A_TOOLS]),
    )
    await expect(send(child.sessionId, b, "越权")).rejects.toThrow(/Only a main session/)
    await expect(list(child.sessionId)).rejects.toThrow(/Only a main session/)
    await expect(inbox(child.sessionId, "open")).rejects.toThrow(/Only a main session/)
    await expect(send(a, child.sessionId, "x")).rejects.toThrow(/out of reach/)
    await expect(send(a, a, "x")).rejects.toThrow(/yourself/)
    const { sessionArchives } = gw.gateway as unknown as {
      sessionArchives: { patch(input: object): Promise<unknown> }
    }
    await sessionArchives.patch({ archive: [b] })
    await expect(send(a, b, "x")).rejects.toThrow(/out of reach/)
    const ids = (await list(a)).map((item) => item.sessionId)
    expect(ids).not.toContain(b)
    expect(ids).not.toContain(child.sessionId)
    expect(ids).not.toContain(a)
  })
})
