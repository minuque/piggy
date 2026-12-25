import type { AgentSessionEvent } from "@earendil-works/pi-coding-agent"
import type { TranscriptProgress } from "@piggy/protocol"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { TranscriptProjection } from "../src/domains/session/index.js"
import { ProgressQueue } from "../src/domains/session/progress-queue.js"
import type { MessageUpdate } from "../src/domains/session/transcript.js"

type Part = { type: "text"; text: string } | Record<string, unknown>

function stream() {
  const projection = new TranscriptProjection()
  const updated = vi.spyOn(projection, "updated")
  const sent: TranscriptProgress[] = []
  const queue = new ProgressQueue(projection, (item) => sent.push(item))
  const content: Part[] = []
  const message = {
    role: "assistant",
    content,
    provider: "p",
    model: "m",
    timestamp: 1,
  }
  const event = (type: string, extra: object = {}) =>
    ({ type, message: { ...message }, ...extra }) as unknown as AgentSessionEvent
  const update = (type: string, contentIndex: number, delta = "") =>
    queue.update(
      event("message_update", {
        assistantMessageEvent: { type, contentIndex, delta },
      }) as MessageUpdate,
    )

  projection.progress(event("message_start"))
  return { updated, queue, sent, content, update }
}

const textOf = (items: TranscriptProgress[]) => {
  let text = ""

  for (const item of items) {
    if (item.type === "assistant_delta") text += item.delta
    else if (item.type === "item_updated" && item.item.role === "assistant")
      text = item.item.content.map((part) => (part.type === "text" ? part.text : "")).join("")
  }
  return text
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe("流式进度合并", () => {
  it("工具参数一帧内来多少次增量都只投影一次，发出的是最新内容", () => {
    const { updated, sent, content, update } = stream()
    const call = { type: "toolCall", id: "c", name: "write", arguments: { content: "" } }

    content.push(call)
    for (let step = 1; step <= 100; step += 1) {
      call.arguments = { content: "x".repeat(step) }
      update("toolcall_delta", 0)
    }
    vi.advanceTimersByTime(16)

    expect(updated).toHaveBeenCalledTimes(1)
    expect(sent).toHaveLength(1)
    expect(sent[0]).toMatchObject({
      type: "item_updated",
      item: { content: [{ type: "toolCall", input: { content: "x".repeat(100) } }] },
    })
  })

  it("新段落开头与紧跟的文字增量不会重复，也不会丢", () => {
    const { sent, content, update } = stream()
    const part = { type: "text" as const, text: "" }

    content.push(part)
    update("text_start", 0)

    for (const [index, delta] of ["你", "好", "世", "界"].entries()) {
      part.text += delta
      update("text_delta", 0, delta)
      if (index === 1) vi.advanceTimersByTime(16)
    }
    vi.advanceTimersByTime(16)

    expect(textOf(sent)).toBe("你好世界")
    expect(sent.map((item) => item.type)).toEqual(["item_updated", "assistant_delta"])
  })

  it("工具参数和文字在一帧内交错，两边都不丢", () => {
    const { sent, content, update } = stream()
    const part = { type: "text" as const, text: "" }
    const call = { type: "toolCall", id: "c", name: "write", arguments: {} }

    content.push(part)
    update("text_start", 0)
    vi.advanceTimersByTime(16)
    content.push(call)
    update("toolcall_start", 1)

    for (const delta of ["你", "好"]) {
      part.text += delta
      update("text_delta", 0, delta)
    }
    vi.advanceTimersByTime(16)

    expect(textOf(sent)).toBe("你好")
    expect(sent.at(-1)).toMatchObject({
      type: "item_updated",
      item: { content: [{ type: "text" }, { type: "toolCall", toolCallId: "c" }] },
    })
  })

  it("其他条目插进来时，还没发的更新先按原顺序发出", () => {
    const { queue, sent, content, update } = stream()

    content.push({ type: "text", text: "先" })
    update("text_start", 0)
    queue.forward({ type: "item_finished", item: { id: "t" } } as unknown as TranscriptProgress)
    vi.advanceTimersByTime(16)

    expect(sent.map((item) => item.type)).toEqual(["item_updated", "item_finished"])
  })
})
