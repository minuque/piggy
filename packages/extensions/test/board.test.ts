import { readFile } from "node:fs/promises"
import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  BOARD_READ_TOOLS,
  BOARD_TOOLS,
  GATEWAY_CALL_CHANNEL,
  HOST_CALL_CHANNEL,
  type GatewayCallEnvelope,
  type GatewayCallOutcome,
  type HostCallEnvelope,
  type HostCallOutcome,
  type HostError,
} from "@piggy/protocol"
import { describe, expect, it } from "vitest"

import board from "../src/board/index.ts"

const PNG =
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

type ToolResult = {
  content: { type: string; text?: string; data?: string; mimeType?: string }[]
  details: Record<string, unknown>
}

function harness(
  gateway: Record<string, unknown> = {},
  host: Record<string, unknown> | HostError = {},
) {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const calls: unknown[] = []

  events.on(GATEWAY_CALL_CHANNEL, (data) => {
    const { call, respond } = data as GatewayCallEnvelope

    calls.push(call)
    respond({ ok: true, result: { op: call.op, ...gateway } } as unknown as GatewayCallOutcome)
  })
  events.on(HOST_CALL_CHANNEL, (data) => {
    const { call, respond } = data as HostCallEnvelope

    calls.push(call)
    respond(
      ("code" in host
        ? { ok: false, error: host }
        : { ok: true, result: { op: call.op, ...host } }) as unknown as HostCallOutcome,
    )
  })
  board({
    events,
    registerTool: (tool: ToolDefinition) => tools.set(tool.name, tool),
  } as unknown as ExtensionAPI)
  return {
    tools,
    calls,
    run: async (name: string, params: Record<string, unknown> = {}) =>
      (await tools.get(name)!.execute("call-1", params as never, undefined, undefined, {
        sessionManager: { getSessionId: () => "s-1" },
      } as never)) as ToolResult,
  }
}

describe("会话画板扩展", () => {
  it("注册六个工具；只读名单只有看", () => {
    expect([...harness().tools.keys()]).toEqual([...BOARD_TOOLS])
    expect([...BOARD_READ_TOOLS]).toEqual(["board_read", "board_view"])
  })

  it("读画板带上 rev、连线与用户选区；窗口没连上也能读", async () => {
    const state = {
      exists: true,
      rev: "r1",
      elements: [
        { id: "a", type: "rectangle", x: 0, y: 0, width: 160, height: 80, text: "客户端" },
        { id: "e", type: "arrow", x: 164, y: 40, width: 72, height: 0, fromId: "a", toId: "b" },
      ],
    }
    const h = harness(state, { selectedIds: ["a"] })
    const read = await h.run("board_read")

    expect(h.calls).toEqual([
      { op: "board.read", sessionId: "s-1" },
      { op: "board.selection", sessionId: "s-1" },
    ])
    expect(read.content[0]!.text).toBe(
      [
        'rev: "r1"',
        "Selected by the user: a",
        '- a rectangle at 0,0 size 160x80 · "客户端"\n- e arrow at 164,40 size 72x0 · a -> b',
      ].join("\n\n"),
    )
    expect(read.details).toEqual({ subject: { count: 2, selected: 1 } })
    const offline = await harness(state, { code: "unavailable", message: "x" }).run("board_read")

    expect(offline.details).toEqual({ subject: { count: 2, selected: 0 } })
    const none = await harness({ exists: false, rev: "", elements: [] }, { selectedIds: [] }).run(
      "board_read",
    )

    expect(none.content[0]!.text).toMatch(/no board yet/)
  })

  it("新增、修改、删除都转发给网关，改名的 id 会告诉模型", async () => {
    const added = harness({
      rev: "r2",
      elementCount: 3,
      ids: ["x9", "b"],
      idMap: { a: "x9", b: "b" },
    })
    const elements = [
      { type: "rectangle", id: "a" },
      { type: "ellipse", id: "b" },
    ]
    const add = await added.run("board_add", { elements, expectedRev: "r1" })

    expect(added.calls).toEqual([
      { op: "board.add", sessionId: "s-1", elements, expectedRev: "r1" },
    ])
    expect(add.content[0]!.text).toBe('Added 2: x9, b\nRenamed, id was taken: a -> x9\nrev: "r2"')
    expect(add.details).toEqual({ subject: { count: 2, total: 3 } })

    const updated = harness({ rev: "r3", elementCount: 3, updated: ["b"] })
    const patches = [{ id: "b", x: 10 }]
    const update = await updated.run("board_update", { patches })

    expect(updated.calls).toEqual([{ op: "board.update", sessionId: "s-1", patches }])
    expect(update.details).toEqual({ subject: { count: 1, total: 3 } })

    const removed = harness({ rev: "r4", elementCount: 2, removed: ["b", "b-label"] })
    const remove = await removed.run("board_remove", { ids: ["b"] })

    expect(removed.calls).toEqual([{ op: "board.remove", sessionId: "s-1", ids: ["b"] }])
    expect(remove.details).toEqual({ subject: { count: 1, total: 2 } })
    const cleared = await harness({ rev: "r5", elementCount: 0, removed: ["a", "c"] }).run(
      "board_remove",
      { clear: true },
    )

    expect(cleared.content[0]!.text).toBe('Cleared the board\nrev: "r5"')
    expect(cleared.details).toEqual({ subject: { count: 2, total: 0, clear: true } })
  })

  it("Mermaid 先由窗口转成元素，再交给网关落盘；转换失败不落盘", async () => {
    const elements = [{ id: "m", type: "rectangle" }]
    const h = harness({ rev: "r2", elementCount: 1, ids: ["m"] }, { elements })
    const placed = await h.run("board_mermaid", { code: "graph TD; A-->B" })

    expect(h.calls).toEqual([
      { op: "board.mermaid", sessionId: "s-1", code: "graph TD; A-->B" },
      { op: "board.apply_elements", sessionId: "s-1", elements, replace: false },
    ])
    expect(placed.details).toEqual({ subject: { count: 1, total: 1 } })
    const broken = harness({}, { code: "invalid_request", message: "Parse error on line 1" })

    await expect(broken.run("board_mermaid", { code: "?" })).rejects.toThrow(
      "Board invalid_request: Parse error on line 1",
    )
    expect(broken.calls).toHaveLength(1)
  })

  it("看画板返回图片块，details 不含 base64；窗口没连上时说清楚", async () => {
    const h = harness(
      {},
      {
        pngBase64: PNG,
        width: 1,
        height: 1,
        gridStep: 50,
        bounds: { x: -20, y: 0, width: 400, height: 300 },
      },
    )
    const view = await h.run("board_view", { gridStep: 50 })
    const [summary, image] = view.content

    expect(h.calls).toEqual([{ op: "board.view", sessionId: "s-1", gridStep: 50 }])
    expect(summary!.text).toBe("Board from -20,0 to 380,300; grid every 50.")
    expect(image).toMatchObject({ type: "image", mimeType: "image/png" })
    expect(image!.data).toBeTruthy()
    expect(view.details).toEqual({ subject: { width: 1, height: 1, gridStep: 50 } })
    expect(JSON.stringify(view.details)).not.toContain(image!.data)
    await expect(
      harness({}, { code: "unavailable", message: "x" }).run("board_view"),
    ).rejects.toThrow(/desktop window is not connected/)
  })

  it("说明文档与示意图符合扩展规范", async () => {
    const read = (name: string) =>
      readFile(new URL(`../src/board/${name}`, import.meta.url), "utf8")

    for (const name of ["README.md", "README.en.md"])
      expect(await read(name)).toMatch(/^# .+\n\n.+\n\n!\[[^\]]+\]\(\.\/diagram\.svg\)/)
    const svg = await read("diagram.svg")

    expect(svg).toContain('viewBox="0 0 560 180"')
    expect(svg).not.toMatch(/<script|<style|https?:\/\/(?!www\.w3\.org)/)
  })
})
