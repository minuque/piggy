import { describe, expect, it } from "vitest"
import { indexSessionText } from "../src/domains/session/index.js"

const header = { type: "session", id: "s1", cwd: "/w", timestamp: "2026-01-01T00:00:00.000Z" }
const user = (id: string, parentId: string | null) => ({
  type: "message",
  id,
  parentId,
  message: { role: "user", content: "hi" },
})
const ask = (id: string, parentId: string, name = "ask_user_question") => ({
  type: "message",
  id,
  parentId,
  message: {
    role: "assistant",
    content: [
      { type: "text", text: "先确认一下" },
      { type: "toolCall", id: "call-1", name, arguments: {} },
    ],
    stopReason: "toolUse",
  },
})
const askResult = (id: string, parentId: string) => ({
  type: "message",
  id,
  parentId,
  message: { role: "toolResult", toolCallId: "call-1", toolName: "ask_user_question" },
})

function index(entries: object[]) {
  const text = [header, ...entries].map((entry) => JSON.stringify(entry)).join("\n")
  return indexSessionText("/w/s1.jsonl", text, new Date(0))
}

describe("indexSessionText", () => {
  it.each([
    ["ask_user_question", "a1"],
    ["ask_with_ui", "a1"],
    ["render_ui", undefined],
  ])("最后停在没有结果的 %s 上时，待回答的消息是 %s", (name, expected) => {
    expect(index([user("u1", null), ask("a1", "u1", name)])?.pendingAsk).toBe(expected)
  })

  it("提问被停止或随网关退出而中断后，不算待回答", () => {
    const aborted = {
      type: "message",
      id: "a2",
      parentId: "r1",
      message: { role: "assistant", content: [], stopReason: "aborted" },
    }

    expect(
      index([user("u1", null), ask("a1", "u1"), askResult("r1", "a1"), aborted])?.pendingAsk,
    ).toBeUndefined()
  })

  it("提问在工具内已经答过，即使助手随后中止也不算待回答", () => {
    const answered = {
      ...askResult("r1", "a1"),
      message: {
        ...askResult("r1", "a1").message,
        details: { answers: [{ questionIndex: 0, answer: "main" }], cancelled: false },
      },
    }
    const aborted = {
      type: "message",
      id: "a2",
      parentId: "r1",
      message: { role: "assistant", content: [], stopReason: "aborted" },
    }

    expect(
      index([user("u1", null), ask("a1", "u1"), answered, aborted])?.pendingAsk,
    ).toBeUndefined()
  })

  it("提问之后用户已经回话就不再待回答", () => {
    expect(
      index([user("u1", null), ask("a1", "u1"), askResult("r1", "a1"), user("u2", "r1")])
        ?.pendingAsk,
    ).toBeUndefined()
  })

  it("子代理索引带出当前分支最新的思考强度", () => {
    const indexed = index([
      {
        type: "custom",
        id: "c1",
        parentId: null,
        customType: "piggy.subagent",
        data: { sessionId: "s1", parentSessionId: "p1", name: "scout", context: "fresh" },
      },
      { type: "thinking_level_change", id: "t1", parentId: "c1", thinkingLevel: "high" },
      { type: "thinking_level_change", id: "t2", parentId: "t1", thinkingLevel: "low" },
    ])

    expect(indexed?.subagentInfo).toMatchObject({ name: "scout", thinkingLevel: "low" })
  })
})
