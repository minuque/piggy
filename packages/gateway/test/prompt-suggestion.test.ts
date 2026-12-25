import { SUGGESTION_CHANNEL, type SuggestionRequest } from "@piggy/protocol"
import { fauxAssistantMessage } from "@earendil-works/pi-ai/providers/faux"
import { afterAll, beforeAll, beforeEach, expect, it, vi } from "vitest"

import { gate, startFauxGateway, type FauxGateway } from "./faux-gateway.js"

let gw: FauxGateway
let requests: SuggestionRequest[] = []

beforeAll(async () => {
  gw = await startFauxGateway("suggestion")
  gw.service.eventBus.on(SUGGESTION_CHANNEL, (data) => {
    requests.push(data as SuggestionRequest)
  })
})

beforeEach(() => {
  requests = []
})

afterAll(() => gw.stop())

const prompt = (sessionId: string, message: string) =>
  gw.request({ command: "prompt", sessionId, message })

const latest = (sessionId: string) =>
  gw.events
    .flatMap((event) =>
      event.type === "session_snapshot" && event.snapshot.id === sessionId ? [event.snapshot] : [],
    )
    .at(-1)?.promptSuggestion

async function finishedTurn() {
  const { id } = await gw.session()
  gw.on("开始", "做完了")
  await prompt(id, "开始")
  expect(requests).toHaveLength(1)
  return { id, request: requests[0]! }
}

it("用户回合正常结束后请求建议，结果随快照下发，新一轮清空", async () => {
  const { id, request } = await finishedTurn()

  expect(request.sessionId).toBe(id)
  request.respond(" 跑一遍测试 ")
  await vi.waitFor(() => expect(latest(id)?.text).toBe("跑一遍测试"))

  const held = gate()
  gw.on("继续", held.reply("好"))
  const running = prompt(id, "继续")
  await held.running
  await vi.waitFor(() => expect(latest(id)).toBeUndefined())
  held.open()
  await running
  expect(requests).toHaveLength(2)
})

it("新一轮开始时取消没生成完的建议，迟到的结果丢弃", async () => {
  const { id, request } = await finishedTurn()
  gw.on("继续", "好")
  await prompt(id, "继续")

  expect(request.signal.aborted).toBe(true)
  request.respond("过期建议")
  expect(latest(id)).toBeUndefined()
})

it("空结果和超长结果不下发", async () => {
  const { id, request } = await finishedTurn()
  request.respond("")
  gw.on("继续", "好")
  await prompt(id, "继续")
  requests[1]!.respond("长".repeat(301))

  expect(latest(id)).toBeUndefined()
})

it("停止与出错的回合不请求建议", async () => {
  const { id } = await gw.session()
  const held = gate()
  gw.on("停下", held.reply("不会出现"))
  const running = prompt(id, "停下")
  await held.running
  await gw.request({ command: "abort", sessionId: id })
  held.open()
  await running

  gw.on("出错", () =>
    fauxAssistantMessage("", { stopReason: "error", errorMessage: "invalid request" }),
  )
  await prompt(id, "出错")
  expect(requests).toHaveLength(0)
})

it("还有排队消息时等队列跑完才请求一次", async () => {
  const { id } = await gw.session()
  const held = gate()
  gw.on("第一条", held.reply("一"))
  gw.on("第二条", "二")
  const running = prompt(id, "第一条")
  await held.running
  await gw.request({ command: "follow_up", sessionId: id, message: "第二条" })
  held.open()
  await running
  await vi.waitFor(() => expect(requests.filter((item) => !item.signal.aborted)).toHaveLength(1))
  expect(gw.leftovers()).toEqual({ unexpected: [], unused: [] })
})

it("别的会话唤起的回合不请求建议", async () => {
  const { id } = await gw.session()
  const runtime = (await gw.service.openSession(id)) as unknown as {
    deliver(note: object): Promise<void>
  }
  gw.on("子任务完成", "知道了")
  await runtime.deliver({ customType: "piggy.test", content: "子任务完成", details: {} })
  await vi.waitFor(() => expect(gw.leftovers().unused).toEqual([]))
  expect(requests).toHaveLength(0)
})
