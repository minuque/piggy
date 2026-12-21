import { SessionManager } from "@earendil-works/pi-coding-agent"
import { describe, expect, it } from "vitest"

import { sessionTreeView } from "../src/domains/session/session-tree.js"

const usage = {
  input: 1,
  output: 1,
  cacheRead: 0,
  cacheWrite: 0,
  totalTokens: 2,
  cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
}

function assistant(content: unknown[], stopReason: "stop" | "toolUse" | "aborted" = "stop") {
  return {
    role: "assistant" as const,
    content,
    api: "faux",
    provider: "faux",
    model: "faux-1",
    usage,
    stopReason,
    timestamp: Date.now(),
  } as never
}

describe("sessionTreeView", () => {
  it("按类型投影每个条目，工具结果显示调用名和主要参数，并保留分叉结构", () => {
    const manager = SessionManager.inMemory("/w")
    const ask = manager.appendMessage({ role: "user", content: "看下   索引\n缓存", timestamp: 1 })
    manager.appendMessage(
      assistant(
        [
          {
            type: "toolCall",
            id: "call-1",
            name: "read",
            arguments: { path: "src/session-index.ts" },
          },
        ],
        "toolUse",
      ),
    )
    manager.appendMessage({
      role: "toolResult",
      toolCallId: "call-1",
      toolName: "read",
      content: [{ type: "text", text: "..." }],
      isError: false,
      timestamp: 2,
    } as never)
    const reply = manager.appendMessage(assistant([{ type: "text", text: "找到了" }]))
    manager.appendLabelChange(reply, "方案 A")
    manager.branch(ask)
    manager.appendModelChange("faux", "faux-2")
    const other = manager.appendMessage(assistant([], "aborted"))

    const view = sessionTreeView(manager)
    const byId = new Map(view.nodes.map((node) => [node.id, node]))

    expect(view.leafId).toBe(other)
    expect(byId.get(ask)).toMatchObject({ kind: "user", text: "看下 索引 缓存", parentId: null })
    expect(view.nodes.find((node) => node.kind === "tool")?.text).toBe("read src/session-index.ts")
    expect(view.nodes.filter((node) => node.kind === "assistant" && node.text === "")).toHaveLength(
      1,
    )
    expect(byId.get(reply)).toMatchObject({ kind: "assistant", text: "找到了", label: "方案 A" })
    expect(view.nodes.find((node) => node.kind === "model")).toMatchObject({
      text: "faux-2",
      parentId: ask,
    })
    expect(byId.get(other)?.text).toBe("(aborted)")
  })
})
