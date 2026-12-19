import { ASK_DECLINED_TEXT, ASK_REPLY_CHANNEL } from "@piggy/protocol/source"
import { describe, expect, it } from "vitest"

import ask, { ASK_TOOL } from "../src/ask/index.ts"

type Result = { content: unknown[]; details?: unknown; terminate?: boolean }
type Tool = {
  name: string
  execute(id: string, params: unknown, signal?: AbortSignal): Promise<Result>
}

function setup() {
  const tools: Tool[] = []
  const listeners = new Set<(data: unknown) => void>()
  const events = {
    on: (_channel: string, fn: (data: unknown) => void) => {
      listeners.add(fn)
      return () => listeners.delete(fn)
    },
    emit: (channel: string, data: unknown) => {
      if (channel === ASK_REPLY_CHANNEL) for (const fn of [...listeners]) fn(data)
    },
  }
  ask({ registerTool: (tool: Tool) => tools.push(tool), events } as never)
  return { tool: tools.find((item) => item.name === ASK_TOOL)!, events, listeners }
}

const params = { questions: [{ question: "用哪个库？", header: "库", options: [] }] }

describe("ask 工具", () => {
  it("等到对应调用的回答，回答作为工具结果返回", async () => {
    const { tool, events, listeners } = setup()
    const pending = tool.execute("call-1", params)
    const answers = [{ questionIndex: 0, question: "用哪个库？", kind: "option", answer: "zod" }]
    const image = { type: "image", data: "aGk=", mimeType: "image/png" }

    events.emit(ASK_REPLY_CHANNEL, { toolCallId: "other", cancelled: true })
    events.emit(ASK_REPLY_CHANNEL, {
      toolCallId: "call-1",
      text: "库：zod",
      images: [image],
      answers,
    })
    const result = await pending

    expect(result.terminate).toBeUndefined()
    expect(result.content).toEqual([{ type: "text", text: "库：zod" }, image])
    expect(result.details).toEqual({ answers })
    expect(listeners.size).toBe(0)
  })

  it("用户不回答时返回拒绝说明", async () => {
    const { tool, events } = setup()
    const pending = tool.execute("call-1", params)

    events.emit(ASK_REPLY_CHANNEL, { toolCallId: "call-1", cancelled: true })

    expect(await pending).toEqual({
      content: [{ type: "text", text: ASK_DECLINED_TEXT }],
      details: { cancelled: true },
    })
  })

  it("中止时以错误结束并停止监听", async () => {
    const { tool, listeners } = setup()
    const controller = new AbortController()
    const pending = tool.execute("call-1", params, controller.signal)

    controller.abort()

    await expect(pending).rejects.toThrow("Aborted")
    expect(listeners.size).toBe(0)
  })
})
