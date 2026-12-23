import { readFile } from "node:fs/promises"
import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  DAILY_READ_TOOLS,
  DAILY_TOOLS,
  GATEWAY_CALL_CHANNEL,
  localDailyDate,
  type DailyNote,
  type GatewayCall,
  type GatewayCallEnvelope,
  type GatewayCallOutcome,
} from "@piggy/protocol"
import { describe, expect, it } from "vitest"

import dailyNotes from "../src/daily-notes/index.ts"

type ToolResult = { content: { text: string }[]; details: Record<string, unknown> }

const note: DailyNote = {
  date: "2026-01-31",
  exists: true,
  content: "- [ ] 买菜\n",
  rev: "abc",
  updatedAt: 1,
}

function harness(respond: (call: GatewayCall) => Record<string, unknown> = () => ({})) {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const calls: GatewayCall[] = []

  events.on(GATEWAY_CALL_CHANNEL, (data) => {
    const { call, respond: answer } = data as GatewayCallEnvelope

    calls.push(call)
    answer({ ok: true, result: { op: call.op, ...respond(call) } } as unknown as GatewayCallOutcome)
  })
  dailyNotes({
    events,
    registerTool: (tool: ToolDefinition) => tools.set(tool.name, tool),
  } as unknown as ExtensionAPI)
  return {
    tools,
    calls,
    run: async (name: string, params: Record<string, unknown>) =>
      (await tools.get(name)!.execute("call-1", params as never, undefined, undefined, {
        sessionManager: { getSessionId: () => "s-1" },
      } as never)) as ToolResult,
  }
}

describe("每日笔记扩展", () => {
  it("注册全部工具；只读名单只含读与列", () => {
    expect([...harness().tools.keys()]).toEqual([...DAILY_TOOLS])
    expect([...DAILY_READ_TOOLS]).toEqual(["daily_read", "daily_list"])
  })

  it("读默认取今天，带 rev 与未解决批注；没有笔记时说明可以追加", async () => {
    const h = harness((call) =>
      "date" in call && call.date === note.date
        ? { note, comments: [{ id: "c-1", quote: "买\n菜", body: "几点？" }] }
        : { note: { date: localDailyDate(), exists: false, content: "", rev: "" }, comments: [] },
    )
    const read = await h.run("daily_read", { date: note.date })
    const empty = await h.run("daily_read", {})

    expect(read.content[0]!.text).toBe(
      'date: 2026-01-31\nrev: "abc"\n\n- [ ] 买菜\n\n\nOpen comments:\n- c-1\n  quote: 买 菜\n  comment: 几点？',
    )
    expect(read.details).toEqual({ subject: { date: note.date, exists: true, comments: 1 } })
    expect(empty.content[0]!.text).toMatch(/rev: ""\n\n\(no note yet/)
    expect(h.calls.at(-1)).toEqual({
      op: "daily.read",
      sessionId: "s-1",
      date: localDailyDate(),
    })
  })

  it("列出走摘要，带 query 走全文搜索", async () => {
    const h = harness((call) =>
      call.op === "daily.search"
        ? { hits: [{ date: note.date, updatedAt: 1, snippets: ["买菜"] }] }
        : {
            summaries: [
              { ...note, preview: "买菜", todoOpen: 1, todoDone: 2, commentOpen: 3 },
              {
                ...note,
                date: "2026-01-30",
                preview: "",
                todoOpen: 0,
                todoDone: 0,
                commentOpen: 0,
              },
            ],
          },
    )
    const listed = await h.run("daily_list", { limit: 5 })
    const found = await h.run("daily_list", { query: "菜" })

    expect(h.calls).toEqual([
      { op: "daily.list", sessionId: "s-1", limit: 5 },
      { op: "daily.search", sessionId: "s-1", query: "菜" },
    ])
    expect(listed.content[0]!.text).toBe(
      "2026-01-31 · 1 open / 2 done · 3 open comments · 买菜\n2026-01-30 · 0 open / 0 done",
    )
    expect(found.content[0]!.text).toBe("2026-01-31\n  买菜")
    expect(found.details).toEqual({ subject: { query: "菜", count: 1 } })
  })

  it("三种编辑各带自己的参数；冲突时说明没改并给出最新 rev", async () => {
    const h = harness((call) =>
      "mode" in call && call.mode === "replace"
        ? {
            status: "conflict",
            conflict: { code: "human_editing_paragraph", message: "正在编辑", rev: "new" },
            note,
          }
        : { status: "saved", note },
    )
    const added = await h.run("daily_edit", { mode: "append", text: "- 一", date: note.date })
    const refused = await h.run("daily_edit", {
      mode: "replace",
      date: note.date,
      oldText: "一",
      newText: "",
      expectedRev: "abc",
    })
    await h.run("daily_edit", {
      mode: "toggle_todo",
      date: note.date,
      text: "买菜",
      done: true,
      expectedRev: "abc",
    })
    const base = { op: "daily.edit", sessionId: "s-1", date: note.date }

    expect(h.calls).toEqual([
      { ...base, mode: "append", text: "- 一" },
      { ...base, mode: "replace", oldText: "一", newText: "", expectedRev: "abc" },
      { ...base, mode: "toggle_todo", text: "买菜", done: true, expectedRev: "abc" },
    ])
    expect(added.content[0]!.text).toBe('Edited 2026-01-31. New rev: "abc"')
    expect(refused.content[0]!.text).toBe(
      'Not edited (human_editing_paragraph): 正在编辑\nCurrent rev: "new"',
    )
    expect(refused.details).toEqual({
      subject: { date: note.date, mode: "replace", status: "human_editing_paragraph" },
    })
    await expect(h.run("daily_edit", { mode: "replace", oldText: "一" })).rejects.toThrow(/newText/)
  })

  it("批注处理完标为已解决", async () => {
    const h = harness(() => ({ comment: { id: "c-1", quote: "买菜" } }))
    const done = await h.run("daily_comment_resolve", { comment: "c-1", date: note.date })

    expect(h.calls).toEqual([
      { op: "daily.comment_resolve", sessionId: "s-1", commentId: "c-1", date: note.date },
    ])
    expect(done.details).toEqual({ subject: { date: note.date, quote: "买菜" } })
  })

  it("说明文档与示意图符合扩展规范", async () => {
    const read = (name: string) =>
      readFile(new URL(`../src/daily-notes/${name}`, import.meta.url), "utf8")

    for (const name of ["README.md", "README.en.md"])
      expect(await read(name)).toMatch(/^# .+\n\n.+\n\n!\[[^\]]+\]\(\.\/diagram\.svg\)/)
    const svg = await read("diagram.svg")

    expect(svg).toContain('viewBox="0 0 560 180"')
    expect(svg).not.toMatch(/<script|<style|https?:\/\/(?!www\.w3\.org)/)
  })
})
