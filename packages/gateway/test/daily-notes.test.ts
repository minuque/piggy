import { existsSync } from "node:fs"
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { DAILY_READ_TOOLS, DAILY_TOOLS, type DailyEvent, type DailyNote } from "@piggy/protocol"
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest"

import { DailyNotesStore } from "../src/store/daily-notes.js"
import { startFauxGateway, type FauxGateway } from "./faux-gateway.js"

const DAY = "2026-01-31"

describe("DailyNotesStore", () => {
  let home: string
  let store: DailyNotesStore
  let events: DailyEvent[]
  const file = (date = DAY) => join(home, "daily", `${date}.md`)
  const put = async (content: string, date = DAY): Promise<DailyNote> => {
    await mkdir(join(home, "daily"), { recursive: true })
    await writeFile(file(date), content)
    return store.read(date)
  }
  const notes = () => events.flatMap((event) => (event.type === "daily_note_updated" ? event : []))

  beforeEach(async () => {
    home = await mkdtemp(join(tmpdir(), "piggy-daily-"))
    store = new DailyNotesStore(join(home, "daily"))
    events = []
    store.watch((event) => events.push(event))
  })
  afterEach(async () => {
    vi.useRealTimers()
    await store.close()
    await rm(home, { recursive: true, force: true, maxRetries: 5 })
  })

  it("只接受真实日期，路径穿越一律拒绝", async () => {
    for (const date of [
      "../../etc/passwd",
      "2026-02-30",
      "2026-13-01",
      "2026-1-1",
      `${DAY}\n`,
      `${DAY}/../x`,
      "",
      null,
    ]) {
      const bad = { code: "INVALID_REQUEST" }

      await expect(store.read(date)).rejects.toMatchObject(bad)
      await expect(store.save(date, "x", "")).rejects.toMatchObject(bad)
      await expect(store.addComment(date, "a", "b")).rejects.toMatchObject(bad)
      expect(() => store.setFocus(date, [])).toThrow(/date must be/)
    }
    await expect(store.read("2024-02-29")).resolves.toMatchObject({ exists: false })
    expect(await readdir(home)).toEqual([])
  })

  it("读、列、搜都不建文件；第一次保存才落盘", async () => {
    expect(await store.read(DAY)).toEqual({ date: DAY, exists: false, content: "", rev: "" })
    expect(await store.list()).toEqual([])
    expect(await store.search("任意")).toEqual([])
    expect(await store.comments(DAY)).toEqual([])
    expect(await store.save(DAY, "", "")).toMatchObject({ status: "saved", note: { rev: "" } })
    expect(existsSync(join(home, "daily"))).toBe(false)

    const saved = await store.save(DAY, "# 今天\r\n", "")

    expect(saved).toMatchObject({
      status: "saved",
      note: { exists: true, content: "# 今天\n", rev: expect.stringMatching(/^[0-9a-f]{16}$/) },
    })
    expect(await readFile(file(), "utf8")).toBe("# 今天\n")
    expect(notes()).toMatchObject([{ source: "user", content: "# 今天\n" }])
  })

  it("保存校验版本，冲突带回最新内容；内容相同不算冲突", async () => {
    const { rev } = await put("一\n")
    const theirs = await store.edit(DAY, { mode: "append", text: "二" })

    expect(await store.save(DAY, "一改\n", rev)).toMatchObject({
      status: "conflict",
      conflict: { code: "rev_mismatch", rev: theirs.note.rev },
      note: { content: "一\n\n二\n" },
    })
    expect(await store.save(DAY, "一\n\n二\n", "旧")).toMatchObject({ status: "saved" })
    expect(await store.save(DAY, "一改\n", theirs.note.rev)).toMatchObject({ status: "saved" })
    await expect(store.save(DAY, "x", undefined)).rejects.toThrow(/expectedRev/)
  })

  it("追加按需建文件，列表接列表不空行，其余空一行；带旧版本则拒绝", async () => {
    const append = async (text: string) =>
      (await store.edit(DAY, { mode: "append", text })).note.content

    expect(await append("- [ ] 一")).toBe("- [ ] 一\n")
    expect(await append("- [ ] 二\n")).toBe("- [ ] 一\n- [ ] 二\n")
    expect(await append("\n段落")).toBe("- [ ] 一\n- [ ] 二\n\n段落\n")
    expect(await append("- 三")).toBe("- [ ] 一\n- [ ] 二\n\n段落\n\n- 三\n")
    expect(notes().every((event) => event.source === "agent")).toBe(true)
    expect(await store.edit(DAY, { mode: "append", text: "四", expectedRev: "旧" })).toMatchObject({
      conflict: { code: "rev_mismatch" },
    })
    await expect(store.edit(DAY, { mode: "append", text: " " })).rejects.toThrow(/text/)
  })

  it("替换要求唯一匹配并带版本", async () => {
    const { rev } = await put("甲乙\n甲丙\n")
    const replace = (oldText: string, newText: string, expectedRev?: string) =>
      store.edit(DAY, {
        mode: "replace",
        oldText,
        newText,
        ...(expectedRev === undefined ? {} : { expectedRev }),
      })

    await expect(replace("甲乙", "x")).rejects.toThrow(/expectedRev is required/)
    await expect(replace("甲", "x", rev)).rejects.toThrow(/matches 2 places/)
    await expect(replace("丁", "x", rev)).rejects.toThrow(/not found/)
    expect(await replace("甲丙", "x", "旧")).toMatchObject({ conflict: { code: "rev_mismatch" } })
    expect((await replace("甲丙", "$& 换", rev)).note.content).toBe("甲乙\n$& 换\n")
  })

  it("按文本勾选待办：忽略代码块与会话链接，重名报错，目标状态已满足时不改", async () => {
    const { rev } = await put(
      "- [ ] 买菜 [→ 调度器](piggy://session/s-1)\n  - [x] 子项\n- [ ] 重名\n- [ ] 重名\n\n```\n- [ ] 代码\n```\n",
    )
    const toggle = (text: string, expectedRev: string, done?: boolean) =>
      store.edit(DAY, {
        mode: "toggle_todo",
        text,
        expectedRev,
        ...(done === undefined ? {} : { done }),
      })
    const first = await toggle("买菜", rev)

    expect(first.note.content).toContain("- [x] 买菜 [→ 调度器](piggy://session/s-1)\n")
    const same = await toggle("子项", first.note.rev, true)

    expect(same.note.rev).toBe(first.note.rev)
    expect((await toggle("子项", same.note.rev)).note.content).toContain("  - [ ] 子项\n")
    const { rev: latest } = await store.read(DAY)

    await expect(toggle("重名", latest)).rejects.toThrow(/matches 2 places/)
    await expect(toggle("代码", latest)).rejects.toThrow(/not found/)
  })

  it("用户正在编辑的段落改不了，别的段落照常；失焦或超时后放行", async () => {
    const { rev } = await put("第一段\n接着写\n\n- [ ] 待办 **甲**\n- [ ] 待办乙\n")
    const replace = (oldText: string, newText: string, expectedRev: string) =>
      store.edit(DAY, { mode: "replace", oldText, newText, expectedRev })
    const human = { status: "conflict", conflict: { code: "human_editing_paragraph" } }

    store.setFocus(DAY, ["第一段新打的字", "第一段\n接着写"])
    expect(await replace("接着", "x", rev)).toMatchObject(human)
    store.setFocus(DAY, ["- [ ] 待办 **甲**"])
    expect(
      await store.edit(DAY, { mode: "toggle_todo", text: "待办 **甲**", expectedRev: rev }),
    ).toMatchObject(human)
    const other = await replace("待办乙", "待办丙", rev)

    expect(other.status).toBe("saved")
    expect(await store.edit(DAY, { mode: "append", text: "- [ ] 新" })).toMatchObject({
      status: "saved",
    })
    store.setFocus("2026-02-01", [])
    const latest = (await store.read(DAY)).rev

    expect(await replace("**甲**", "丁", latest)).toMatchObject(human)
    vi.useFakeTimers({ toFake: ["Date"], now: Date.now() + 8_001 })
    const freed = await replace("**甲**", "丁", latest)

    expect(freed.status).toBe("saved")
    store.setFocus(DAY, ["- [ ] 待办 丁"])
    expect(await replace("待办 丁", "戊", freed.note.rev)).toMatchObject(human)
    store.setFocus(DAY, [])
    expect(await replace("待办 丁", "戊", freed.note.rev)).toMatchObject({ status: "saved" })
  })

  it("外部编辑器改文件会广播，自己写的不重复报", async () => {
    await store.save(DAY, "一\n", "")
    await new Promise((resolve) => setTimeout(resolve, 400))
    expect(notes()).toHaveLength(1)
    await writeFile(file(), "一\r\n外部\r\n")
    await vi.waitFor(() =>
      expect(notes().at(-1)).toMatchObject({ source: "external", content: "一\n外部\n" }),
    )
    await writeFile(file("2026-02-01"), "别的日子\n")
    await vi.waitFor(() => expect(notes().at(-1)).toMatchObject({ date: "2026-02-01" }))
    await rm(file())
    await vi.waitFor(() =>
      expect(notes().at(-1)).toMatchObject({ date: DAY, exists: false, rev: "", content: "" }),
    )
    expect(notes()).toHaveLength(4)
  })

  it("摘要按日期倒序，待办与批注计数正确，忽略无关文件", async () => {
    await put("\n# 标题\n- [ ] 一\n- [x] 二\n")
    await put("- [ ] 三\n", "2026-02-01")
    await writeFile(join(home, "daily", "2026-02-30.md"), "x")
    await writeFile(join(home, "daily", "随手.md"), "x")
    await store.addComment(DAY, "一", "为什么？")
    expect(await store.list()).toMatchObject([
      { date: "2026-02-01", preview: "三", todoOpen: 1, todoDone: 0, commentOpen: 0 },
      { date: DAY, preview: "标题", todoOpen: 1, todoDone: 1, commentOpen: 1 },
    ])
    expect(await store.list(1)).toHaveLength(1)
  })

  it("全文搜索中英文都能找，多个词要都出现，片段截在命中附近", async () => {
    await put(`开头\n${"长".repeat(300)}修复登录 Bug${"尾".repeat(300)}\n`)
    await put("登录页改版\n", "2026-02-01")
    expect((await store.search("登录")).map((hit) => hit.date)).toEqual(["2026-02-01", DAY])
    const [hit] = await store.search("bug 登录")

    expect(hit!.date).toBe(DAY)
    expect(hit!.snippets[0]).toMatch(/^….*修复登录 Bug.*…$/)
    expect(await store.search("没有的词")).toEqual([])
    await expect(store.search(" ")).rejects.toThrow(/query/)
  })

  it("批注存旁路文件：增、解决、取消、删，正文不变；文件坏了报错且不覆盖", async () => {
    await put("买菜\n")
    const added = await store.addComment(DAY, "买菜", " 几点去？ ")

    expect(added).toMatchObject({ date: DAY, quote: "买菜", body: "几点去？" })
    expect(events.at(-1)).toEqual({ type: "daily_comments_updated", date: DAY, comments: [added] })
    expect(await store.patchComment(DAY, added.id, { resolved: true })).toMatchObject({
      resolved: true,
    })
    expect(
      await store.patchComment(DAY, added.id, { resolved: false, sessionId: "s-1" }),
    ).toMatchObject({ resolved: false, sessionId: "s-1" })
    expect(await store.comments(DAY)).toHaveLength(1)
    await store.removeComment(DAY, added.id)
    expect(await store.comments(DAY)).toEqual([])
    await expect(store.patchComment(DAY, added.id, {})).rejects.toMatchObject({ code: "NOT_FOUND" })
    expect(await readFile(file(), "utf8")).toBe("买菜\n")

    const meta = join(home, "daily", ".meta", `${DAY}.comments.json`)

    await writeFile(meta, "{坏")
    await expect(store.addComment(DAY, "a", "b")).rejects.toMatchObject({
      code: "DAILY_COMMENTS_CORRUPTED",
    })
    expect(await readFile(meta, "utf8")).toBe("{坏")
    expect(await store.list()).toMatchObject([{ commentOpen: 0 }])
  })
})

describe("每日笔记接入网关", () => {
  let gw: FauxGateway
  let origin: string

  const http = async (method: string, path: string, body?: unknown) => {
    const response = await fetch(`${origin}/api/v1/platform/daily/${path}`, {
      method,
      headers: { authorization: gw.gateway.authorizationHeader() },
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    })
    return { status: response.status, body: await response.json() }
  }

  beforeAll(async () => {
    gw = await startFauxGateway("daily")
    const { server } = gw.gateway as unknown as {
      server: { address(): { port: number } }
    }

    origin = `http://127.0.0.1:${server.address().port}`
  })
  afterAll(() => gw.stop())

  it("只读会话只有读与列；可写会话与调度器拿到全部", async () => {
    const names = (id: string) =>
      gw.service
        .liveSession(id)!
        .toolNames("active")
        .filter((name) => name.startsWith("daily_"))
        .sort()
    const writable = await gw.session({ name: "可写" })
    const readonly = await gw.session({ name: "只读", workspace: { access: "readonly" } })
    const opened = await gw.request({ command: "open_dispatcher" })

    if (!opened.ok || opened.result.command !== "open_dispatcher") throw new Error("没有调度器")
    const main = opened.result.dispatcher.id

    await gw.request({ command: "attach_session", sessionId: main })
    expect(names(writable.id)).toEqual([...DAILY_TOOLS].sort())
    expect(names(readonly.id)).toEqual([...DAILY_READ_TOOLS].sort())
    expect(names(main)).toEqual([...DAILY_TOOLS].sort())
  })

  it("HTTP 读写、焦点、批注与错误码；扩展调用看到同一份数据", async () => {
    const long = "汉字".repeat(60_000)
    const saved = await http("PUT", "note", { date: DAY, content: `${long}\n`, expectedRev: "" })

    expect(saved.body.status).toBe("saved")
    const read = await gw.call<"daily.read">({ op: "daily.read", sessionId: "s", date: DAY })

    expect(read.note.content).toBe(`${long}\n`)
    const stale = await http("PUT", "note", { date: DAY, content: "x", expectedRev: "旧" })

    expect(stale).toMatchObject({ status: 200, body: { conflict: { code: "rev_mismatch" } } })
    expect(await http("PUT", "focus", { date: DAY, paragraphs: [long] })).toMatchObject({
      status: 200,
    })
    expect(
      await gw.call<"daily.edit">({
        op: "daily.edit",
        sessionId: "s",
        date: DAY,
        mode: "replace",
        oldText: long,
        newText: "",
        expectedRev: read.note.rev,
      }),
    ).toMatchObject({ status: "conflict", conflict: { code: "human_editing_paragraph" } })

    const { comment } = (await http("POST", "comments", { date: DAY, quote: "汉", body: "看看" }))
      .body

    expect((await http("GET", `summary?date=${DAY}`)).body.summary.commentOpen).toBe(1)
    await gw.call<"daily.comment_resolve">({
      op: "daily.comment_resolve",
      sessionId: "s",
      date: DAY,
      commentId: comment.id,
    })
    expect((await http("GET", `note?date=${DAY}`)).body.comments).toMatchObject([
      { id: comment.id, resolved: true },
    ])
    expect(
      (await http("PATCH", `comments/${comment.id}`, { date: DAY, resolved: false })).body.comment,
    ).toMatchObject({ resolved: false })
    expect((await http("DELETE", `comments/${comment.id}?date=${DAY}`)).status).toBe(200)
    expect((await http("DELETE", `comments/${comment.id}?date=${DAY}`)).status).toBe(404)
    const restore = (value: unknown) =>
      http("PUT", `comments/${comment.id}`, { date: DAY, comment: value })

    expect((await restore({ ...comment, body: 1 })).status).toBe(400)
    expect((await restore({ ...comment, id: "other" })).status).toBe(400)
    expect((await restore(comment)).body.comment).toEqual(comment)
    expect((await restore({ ...comment, body: "改过" })).body.comment).toEqual(comment)
    expect((await http("DELETE", `comments/${comment.id}?date=${DAY}`)).status).toBe(200)
    expect((await http("GET", "note?date=../x")).status).toBe(400)
    expect((await http("GET", "notes?limit=5")).body.summaries).toHaveLength(1)
    expect((await http("GET", `search?q=${encodeURIComponent("汉字")}`)).body.hits).toHaveLength(1)
    await expect(
      gw.call<"daily.read">({ op: "daily.read", sessionId: "s", date: "x" }),
    ).rejects.toThrow(/calendar date/)
  })
})
