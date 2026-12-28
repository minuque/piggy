import { execFileSync } from "node:child_process"
import { existsSync } from "node:fs"
import { mkdir, readFile, rm, writeFile } from "node:fs/promises"
import { join } from "node:path"
import { fauxAssistantMessage, fauxToolCall } from "@earendil-works/pi-ai/providers/faux"
import {
  DISPATCH_TOOLS,
  type Command,
  type CommandResult,
  type DispatchRecord,
  type DispatchRequest,
} from "@piggy/protocol"
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest"

import { canonicalizePath } from "../src/infra/directory.js"
import type { Dispatcher } from "../src/server/dispatcher.js"
import { DispatchLedger } from "../src/store/dispatch-ledger.js"
import { gate, startFauxGateway, type FauxGateway } from "./faux-gateway.js"

const git = (cwd: string, ...args: string[]) =>
  execFileSync("git", args, { cwd, encoding: "utf8", windowsHide: true }).trim()

let gw: FauxGateway
let main: string

const dispatcherOf = (gateway: FauxGateway) =>
  (gateway.gateway as unknown as { dispatcher: Dispatcher }).dispatcher

async function run(command: Command): Promise<CommandResult> {
  const reply = await gw.request(command)

  if (!reply.ok) throw new Error(reply.error.message)
  return reply.result
}

async function open(): Promise<string> {
  const result = await run({ command: "open_dispatcher" })

  if (result.command !== "open_dispatcher") throw new Error("没有调度器")
  expect(result.dispatcher.dispatcher).toBe(true)
  return result.dispatcher.id
}

async function createRepo(name: string): Promise<string> {
  const path = join(gw.root, name)

  await mkdir(path)
  await writeFile(join(path, "a.txt"), "一\n")
  git(path, "init", "-q", "-b", "main")
  git(path, "config", "user.name", "t")
  git(path, "config", "user.email", "t@example.com")
  git(path, "config", "commit.gpgsign", "false")
  git(path, "config", "core.autocrlf", "false")
  git(path, "add", ".")
  git(path, "commit", "-q", "-m", "init")
  return path
}

async function commit(path: string, file: string, content: string) {
  await writeFile(join(path, file), content)
  git(path, "add", ".")
  git(path, "commit", "-q", "-m", file)
}

const record = (taskId: string): DispatchRecord =>
  dispatcherOf(gw)
    .records()
    .find((item) => item.id === taskId)!

const dispatch = async (request: DispatchRequest & { requestId?: string }) => {
  const result = await gw.call<"dispatcher.dispatch">({
    op: "dispatcher.dispatch",
    sessionId: main,
    ...request,
  })

  if (result.status !== "dispatched") throw new Error(`blocked by ${result.blockedBy.join()}`)
  return result
}

const receipts = async () =>
  (await gw.service.sessionBranch(main)).flatMap((entry) =>
    entry.type === "custom_message" && entry.customType === "piggy.dispatch"
      ? [String(entry.content)]
      : [],
  )

const REPORT_TIMEOUT = 15_000

const reported = (taskId: string, status: DispatchRecord["status"]) =>
  vi.waitFor(async () => {
    expect(record(taskId).status).toBe(status)
    expect((await receipts()).filter((text) => text.includes(`task="${taskId}"`))).not.toEqual([])
    expect(gw.service.liveSession(main)!.getPhase()).toBe("idle")
    expect(gw.service.liveSession(main)!.hasQueuedMessages()).toBe(false)
  }, REPORT_TIMEOUT)

async function finished(request: DispatchRequest, answer = "做完了") {
  gw.on(request.prompt, answer)
  gw.on(`name="${request.title}"`, "知道了")
  const task = await dispatch(request)

  await reported(task.taskId, "completed")
  return task
}

const merge = (taskId: string) => run({ command: "dispatch_merge", taskId })
const cleanup = (taskId: string, force = false) =>
  run({ command: "dispatch_cleanup", taskId, force })

beforeAll(async () => {
  gw = await startFauxGateway("dispatcher")
  main = await open()
  await run({ command: "attach_session", sessionId: main })
})
afterEach(() => expect(gw.leftovers()).toEqual({ unexpected: [], unused: [] }))
afterAll(() => gw.stop())

describe("全局调度器会话", () => {
  it("只建一个，并发打开拿到同一个；元数据带标识，普通会话没有", async () => {
    expect(await Promise.all([open(), open()])).toEqual([main, main])
    const meta = (await gw.service.sessionMetadata()).find((item) => item.id === main)!

    expect(meta).toMatchObject({
      cwd: canonicalizePath(join(gw.root, "home", "dispatcher")),
      ephemeral: true,
    })
    const saved = JSON.parse(await readFile(join(gw.root, "home", "dispatch-ledger.json"), "utf8"))
    expect(saved).toMatchObject({ version: 1, dispatcherSessionId: main })
    const plain = await gw.session({ name: "普通" })

    expect(dispatcherOf(gw).describe({ id: plain.id, createdAt: 0 })).not.toHaveProperty(
      "dispatcher",
    )
  })

  it("dispatch_* 只给调度器；普通会话、子代理与分叉都拿不到，也不能越权调用", async () => {
    expect(gw.service.liveSession(main)!.toolNames("active")).toEqual(
      expect.arrayContaining([...DISPATCH_TOOLS]),
    )
    const plain = (await gw.session({ name: "普通二" })).id
    const names = (id: string) =>
      gw.service
        .liveSession(id)!
        .toolNames("all")
        .filter((name) => name.startsWith("dispatch_"))

    expect(names(plain)).toEqual([])
    const fork = await run({ command: "fork_session", sessionId: main })

    if (fork.command !== "fork_session") throw new Error("没有分叉")
    expect(names(fork.session.id)).toEqual([])
    gw.on("小活", "好了")
    const child = await gw.call<"subagent.spawn">({
      op: "subagent.spawn",
      sessionId: main,
      name: "helper",
      task: "小活",
      wait: true,
    })
    expect(child.tools.filter((name) => name.startsWith("dispatch_"))).toEqual([])
    await expect(
      gw.call<"dispatcher.list">({ op: "dispatcher.list", sessionId: plain }),
    ).rejects.toThrow(/Only the dispatcher/)
    expect(
      await gw.call<"dispatcher.context">({ op: "dispatcher.context", sessionId: plain }),
    ).toEqual({ op: "dispatcher.context", dispatcher: false, records: [] })
  })

  it("会话文件被外部删掉后重建一个新的", async () => {
    const other = await startFauxGateway("dispatcher-rebuild")

    try {
      const dispatcher = dispatcherOf(other)
      const first = await dispatcher.open()
      const file = (await other.service.sessionMetadata()).find((item) => item.id === first.id)

      expect(file).toBeDefined()
      await rm(join(other.root, "sessions"), { recursive: true, force: true })
      const second = await dispatcher.open()

      expect(second.id).not.toBe(first.id)
      expect(dispatcher.isDispatcher(first.id)).toBe(false)
      expect(dispatcher.isDispatcher(second.id)).toBe(true)
    } finally {
      await other.stop()
    }
  })
})

describe("派发", { timeout: 20_000 }, () => {
  it("没有目录走临时目录，立刻返回；结束后更新账本并给一条不带日志的回执", async () => {
    const work = gate()

    gw.on("查资料", work.reply("很长".repeat(400)))
    const task = await dispatch({ title: "查资料", prompt: "查资料", requestId: "r-1" })

    expect(task).toMatchObject({
      strategy: "scratch",
      access: "write",
      cwd: canonicalizePath(join(gw.root, "home", "scratch", task.childSessionId)),
    })
    expect(record(task.taskId)).toMatchObject({ status: "running", dispatcherSessionId: main })
    expect(await dispatch({ title: "查资料", prompt: "查资料", requestId: "r-1" })).toEqual(task)
    expect(dispatcherOf(gw).describe({ id: task.childSessionId, createdAt: 0 }).dispatchedBy).toBe(
      main,
    )
    gw.on('name="查资料"', "收到")
    work.open()
    await reported(task.taskId, "completed")
    const { summary } = record(task.taskId)

    expect(summary).toHaveLength(300)
    const [receipt] = (await receipts()).filter((text) => text.includes(task.taskId))

    expect(receipt!.length).toBeLessThan(900)
    expect(receipt).toContain('state="completed"')
  })

  it("只读共享、空闲目录直用、目录正忙开 worktree、非 Git 目录正忙则说明被谁占着", async () => {
    const repo = await createRepo("busy")
    const plain = join(gw.root, "plain")

    await mkdir(plain)
    const [first, held] = [gate(), gate()]

    gw.on("占住仓库", first.reply("好"))
    gw.on("占住目录", held.reply("好"))
    const writer = await dispatch({ title: "占仓", prompt: "占住仓库", cwd: repo })
    const holder = await dispatch({ title: "占目录", prompt: "占住目录", cwd: plain })

    expect([writer.strategy, holder.strategy]).toEqual(["shared-rw", "non-git-serialized"])
    const reader = await finished({
      title: "只读",
      prompt: "看一眼",
      cwd: repo,
      access: "readonly",
    })

    expect(reader).toMatchObject({ strategy: "shared-readonly", access: "readonly" })
    const isolated = await finished({ title: "并行", prompt: "并行改", cwd: repo })

    expect(isolated.strategy).toBe("git-worktree")
    expect(record(isolated.taskId)).toMatchObject({
      worktreePath: isolated.worktreePath,
      projectCwd: canonicalizePath(repo),
      diffStats: { files: 0, insertions: 0, deletions: 0, dirty: false, aheadCommits: 0 },
    })
    const count = dispatcherOf(gw).records().length

    expect(
      await gw.call<"dispatcher.dispatch">({
        op: "dispatcher.dispatch",
        sessionId: main,
        title: "撞车",
        prompt: "不会开始",
        cwd: plain,
      }),
    ).toEqual({
      op: "dispatcher.dispatch",
      status: "blocked",
      cwd: canonicalizePath(plain),
      blockedBy: [holder.childSessionId],
    })
    expect(dispatcherOf(gw).records()).toHaveLength(count)
    gw.on('name="占仓"', "好")
    first.open()
    await reported(writer.taskId, "completed")
    gw.on('name="占目录"', "好")
    held.open()
    await reported(holder.taskId, "completed")
  })

  it("参数不对直接拒绝，不留会话也不留 worktree", async () => {
    const before = (await gw.service.sessionMetadata()).length

    await expect(dispatch({ title: " ", prompt: "x" })).rejects.toThrow(/title/)
    await expect(dispatch({ title: "x", prompt: "" })).rejects.toThrow(/prompt/)
    await expect(dispatch({ title: "x", prompt: "x", cwd: "relative" })).rejects.toThrow(/absolute/)
    await expect(dispatch({ title: "x", prompt: "x", cwd: join(gw.root, "nope") })).rejects.toThrow(
      /Not a directory/,
    )
    await expect(dispatch({ title: "x", prompt: "x", model: "nope/none" })).rejects.toThrow(
      /not available/,
    )
    expect(await gw.service.sessionMetadata()).toHaveLength(before)
  })

  it("模型报错记为 failed 并带原因；用户叫停记为 stopped", async () => {
    gw.on("会失败", () =>
      fauxAssistantMessage([], { stopReason: "error", errorMessage: "额度用完了" }),
    )
    gw.on('state="failed"', "知道了")
    const failed = await dispatch({ title: "失败", prompt: "会失败" })

    await reported(failed.taskId, "failed")
    expect(record(failed.taskId).error).toContain("额度用完了")

    const work = gate()
    gw.on("会被停", work.reply("不会用到"))
    const stopped = await dispatch({ title: "被停", prompt: "会被停" })

    await work.running
    await gw.request({ command: "attach_session", sessionId: stopped.childSessionId })
    gw.on('state="stopped"', "知道了")
    await gw.request({ command: "abort", sessionId: stopped.childSessionId })
    await reported(stopped.taskId, "stopped")
  })

  it("在任务里中断并发送唯一一条待发，任务继续运行，不算被停", async () => {
    const [before, after] = [gate(), gate()]

    gw.on("长活", before.reply("不会用到"))
    const task = await dispatch({ title: "插队", prompt: "长活" })
    const sessionId = task.childSessionId

    await before.running
    await gw.request({ command: "attach_session", sessionId })
    await gw.request({ command: "follow_up", sessionId, message: "先改这个" })
    const queued = (await gw.service.liveSession(sessionId)!.snapshot()).queue

    gw.on("先改这个", after.reply("改好了"))
    expect(
      await gw.request({ command: "interrupt_queued", sessionId, queueId: queued[0]!.id }),
    ).toMatchObject({ ok: true })
    await after.running
    expect(record(task.taskId).status).toBe("running")

    gw.on('name="插队"', "收到")
    after.open()
    await reported(task.taskId, "completed")
    expect(record(task.taskId).summary).toBe("改好了")
  })
})

const question = {
  question: "用哪个？",
  header: "选择",
  options: [
    { label: "甲", description: "甲" },
    { label: "乙", description: "乙" },
  ],
}
const askFirst = () =>
  fauxAssistantMessage([fauxToolCall("ask_user_question", { questions: [question] })], {
    stopReason: "toolUse",
  })
const awaiting = async (id: string) =>
  (await gw.service.sessionMetadata()).find((item) => item.id === id)?.awaitingAnswer === true

describe("零转述的状态追踪", () => {
  it("子会话提问只改状态不唤醒调度器，用户作答后恢复运行", async () => {
    const before = (await gw.service.sessionBranch(main)).length
    gw.on("先问再做", askFirst)
    const task = await dispatch({ title: "提问", prompt: "先问再做" })

    await vi.waitFor(() => expect(record(task.taskId).status).toBe("waiting_ask"))
    expect(record(task.taskId).question).toBe(question.question)
    expect(await awaiting(task.childSessionId)).toBe(true)
    expect(await gw.service.sessionBranch(main)).toHaveLength(before)
    const { childSessionId } = task

    const attached = await run({ command: "attach_session", sessionId: childSessionId })

    expect("session" in attached && attached.session?.transcript).toEqual([
      expect.objectContaining({
        role: "tool",
        toolName: "ask_user_question",
        status: "running",
        input: { questions: [question] },
      }),
    ])
    const call = gw.service
      .liveSession(childSessionId)!
      .branch()
      .flatMap((entry) =>
        entry.type === "message" && entry.message.role === "assistant" ? entry.message.content : [],
      )
      .find((part) => part.type === "toolCall")!
    const work = gate()

    gw.on("选甲", work.reply("按甲做完了"))
    await run({
      command: "record_ask_answers",
      sessionId: childSessionId,
      toolCallId: call.type === "toolCall" ? call.id : "",
      answers: [{ questionIndex: 0, question: "用哪个？", kind: "option", answer: "甲" }],
      text: "选甲",
    })
    await work.running
    await vi.waitFor(() => expect(record(task.taskId).status).toBe("running"))
    expect(record(task.taskId)).not.toHaveProperty("question")
    expect(await awaiting(task.childSessionId)).toBe(false)
    expect(await gw.service.sessionBranch(main)).toHaveLength(before)
    gw.on('name="提问"', "好")
    work.open()
    await reported(task.taskId, "completed")
    expect(record(task.taskId).summary).toBe("按甲做完了")
  })

  it("用户在已完成的任务里继续聊，不再打扰调度器；调度器追问后再报一次", async () => {
    const task = await finished({ title: "续聊", prompt: "第一轮" })
    const { childSessionId, taskId } = task

    await run({ command: "dispatch_ack", taskIds: [taskId] })
    await gw.request({ command: "attach_session", sessionId: childSessionId })
    gw.on("用户接着问", "答用户")
    await gw.request({ command: "prompt", sessionId: childSessionId, message: "用户接着问" })
    await vi.waitFor(() => expect(record(taskId).summary).toBe("答用户"))
    expect(record(taskId)).toMatchObject({ status: "completed", acknowledged: true })
    const mine = async () => (await receipts()).filter((text) => text.includes(taskId))

    expect(await mine()).toHaveLength(1)
    gw.on("调度器追问", "答调度器")
    gw.on('name="续聊"', "好")
    await gw.call<"a2a.send">({
      op: "a2a.send",
      sessionId: main,
      targetSessionId: childSessionId,
      message: "调度器追问",
    })
    await vi.waitFor(async () => expect(await mine()).toHaveLength(2))
    await reported(taskId, "completed")
    expect(record(taskId)).not.toHaveProperty("acknowledged")
  })

  it("对派出的会话不受 replies 收件箱限制，普通会话仍被拒；调度器自己叫停不再回执", async () => {
    const work = gate()

    gw.on("长活", work.reply("不会用到"))
    const { childSessionId: child, taskId } = await dispatch({ title: "受控", prompt: "长活" })

    await work.running
    await gw.call<"a2a.inbox">({ op: "a2a.inbox", sessionId: child, inbox: "replies" })
    const outsider = (await gw.session({ name: "外人" })).id
    const target = { targetSessionId: child }

    await expect(
      gw.call<"a2a.stop">({ op: "a2a.stop", sessionId: outsider, ...target }),
    ).rejects.toThrow(/cannot stop/)
    expect(
      await gw.call<"a2a.answer">({ op: "a2a.answer", sessionId: main, ...target }),
    ).toMatchObject({ running: true })
    expect(await gw.call<"a2a.stop">({ op: "a2a.stop", sessionId: main, ...target })).toMatchObject(
      { stopped: true },
    )
    await vi.waitFor(() => expect(record(taskId).status).toBe("stopped"))
    await dispatcherOf(gw).execute({ command: "dispatch_ack", taskIds: [taskId] })
    expect((await receipts()).filter((text) => text.includes(taskId))).toEqual([])
  })

  it("交接摘要自动带上未处理的任务，普通会话的摘要原样返回", async () => {
    const task = await finished({ title: "待处理", prompt: "放着" })
    const dispatcher = dispatcherOf(gw)

    expect(dispatcher.completeHandoff(main, "摘要")).toContain(`- ${task.taskId} · completed`)
    expect(dispatcher.completeHandoff(task.childSessionId, "摘要")).toBe("摘要")
    await run({ command: "dispatch_ack", taskIds: [task.taskId] })
    expect(dispatcher.completeHandoff(main, "摘要")).not.toContain(task.taskId)
  })
})

describe("合入与清理", { timeout: 20_000 }, () => {
  it("统计未合入的改动，快进合入后归零，再清理 worktree", async () => {
    const repo = await createRepo("ff")
    const { taskId, worktreePath } = await finished({
      title: "快进",
      prompt: "快进改",
      cwd: repo,
      isolate: true,
    })

    expect(
      await gw.call<"dispatcher.context">({
        op: "dispatcher.context",
        sessionId: record(taskId).childSessionId,
      }),
    ).toEqual({
      op: "dispatcher.context",
      dispatcher: false,
      records: [],
      worktree: worktreePath,
    })
    await expect(merge(taskId)).rejects.toThrow(/no commits/)
    await commit(worktreePath!, "b.txt", "二\n三\n")
    await writeFile(join(worktreePath!, "草稿.txt"), "x\n")
    await gw.call<"dispatcher.list">({ op: "dispatcher.list", sessionId: main })
    expect(record(taskId).diffStats).toEqual({
      files: 2,
      insertions: 2,
      deletions: 0,
      dirty: true,
      aheadCommits: 1,
      untracked: 1,
    })
    await expect(merge(taskId)).rejects.toThrow(/commit them before merging/)
    await expect(cleanup(taskId)).rejects.toThrow(/uncommitted/)
    await rm(join(worktreePath!, "草稿.txt"))
    await expect(cleanup(taskId)).rejects.toThrow(/no branch/)
    await writeFile(join(repo, "脏.txt"), "x\n")
    await expect(merge(taskId)).rejects.toThrow(/has uncommitted changes/)
    await rm(join(repo, "脏.txt"))
    await merge(taskId)
    expect(git(repo, "rev-parse", "HEAD")).toBe(git(worktreePath!, "rev-parse", "HEAD"))
    expect(record(taskId).diffStats).toEqual({
      files: 0,
      insertions: 0,
      deletions: 0,
      dirty: false,
      aheadCommits: 0,
    })
    await cleanup(taskId)
    expect(existsSync(worktreePath!)).toBe(false)
    expect(record(taskId)).toMatchObject({ cleaned: true })
    await expect(merge(taskId)).rejects.toThrow(/no worktree/)
  })

  it("两边都有新提交时普通合并；冲突自动撤销，主工作区一字不差", async () => {
    const repo = await createRepo("diverged")
    const request = { cwd: repo, isolate: true }
    const clean = await finished({ title: "普通合并", prompt: "改别处", ...request })
    const clash = await finished({ title: "冲突", prompt: "改同处", ...request })

    await commit(clean.worktreePath!, "b.txt", "二\n")
    await commit(clash.worktreePath!, "a.txt", "任务版\n")
    await commit(repo, "a.txt", "主线版\n")
    await merge(clean.taskId)
    expect(git(repo, "rev-list", "--parents", "-n", "1", "HEAD").split(" ")).toHaveLength(3)
    const head = git(repo, "rev-parse", "HEAD")

    await expect(merge(clash.taskId)).rejects.toThrow(/Merge conflicts in a\.txt/)
    expect(git(repo, "rev-parse", "HEAD")).toBe(head)
    expect(git(repo, "status", "--porcelain")).toBe("")
    expect(existsSync(join(repo, ".git", "MERGE_HEAD"))).toBe(false)
    expect(await readFile(join(repo, "a.txt"), "utf8")).toBe("主线版\n")
    await cleanup(clash.taskId, true)
    expect(existsSync(clash.worktreePath!)).toBe(false)
  })

  it("用户自己没合完的合并不会被撤销", async () => {
    const repo = await createRepo("merging")
    const task = await finished({ title: "别动", prompt: "别动", cwd: repo, isolate: true })

    await commit(task.worktreePath!, "b.txt", "二\n")
    git(repo, "checkout", "-q", "-b", "side")
    await commit(repo, "c.txt", "三\n")
    git(repo, "checkout", "-q", "main")
    git(repo, "merge", "-q", "--no-ff", "--no-commit", "side")
    await expect(merge(task.taskId)).rejects.toThrow(/already under way/)
    expect(existsSync(join(repo, ".git", "MERGE_HEAD"))).toBe(true)
  })

  it("临时目录可清理；共享目录没东西可清；运行中的任务不能清也不能消掉", async () => {
    const scratch = await finished({ title: "临时", prompt: "临时活" })

    await writeFile(join(scratch.cwd, "草稿.txt"), "x\n")
    await expect(cleanup(scratch.taskId)).rejects.toThrow(/still holds 1 file/)
    expect(existsSync(join(scratch.cwd, "草稿.txt"))).toBe(true)
    await run({ command: "dispatch_cleanup", taskId: scratch.taskId, force: true })
    expect(existsSync(scratch.cwd)).toBe(false)
    const folder = join(gw.root, "shared")

    await mkdir(folder)
    const shared = await finished({ title: "共享", prompt: "共享活", cwd: folder })

    await expect(cleanup(shared.taskId)).rejects.toThrow(/nothing to clean/)
    const work = gate()

    gw.on("还在跑", work.reply("好"))
    const live = await dispatch({ title: "在跑", prompt: "还在跑" })

    await expect(cleanup(live.taskId)).rejects.toThrow(/still running/)
    await expect(run({ command: "dispatch_ack", taskIds: [live.taskId] })).rejects.toThrow(
      /still running/,
    )
    await expect(cleanup("nope")).rejects.toThrow(/No such task/)
    gw.on('name="在跑"', "好")
    work.open()
    await reported(live.taskId, "completed")
  })
})

describe("迁出与删除", { timeout: 20_000 }, () => {
  it("只读任务迁到 worktree 后账本指向新会话；不在账本里的会话也能迁", async () => {
    const repo = await createRepo("handoff")
    const task = await finished({ title: "先看", prompt: "先看看", cwd: repo, access: "readonly" })
    const moved = await gw.call<"dispatcher.handoff_worktree">({
      op: "dispatcher.handoff_worktree",
      sessionId: main,
      targetSessionId: task.childSessionId,
      branch: "feat/x",
    })

    expect(moved.sessionId).not.toBe(task.childSessionId)
    expect(record(task.taskId)).toMatchObject({
      childSessionId: moved.sessionId,
      strategy: "git-worktree",
      access: "write",
      worktreeBranch: "feat/x",
      worktreePath: moved.worktreePath,
      cwd: moved.cwd,
    })
    const own = await gw.session({ cwd: repo, workspace: { access: "readonly" } })

    expect(own.readonly).toBe(true)
    gw.on("用户的会话", "嗯")
    await gw.request({ command: "prompt", sessionId: own.id, message: "用户的会话" })
    const result = await run({ command: "handoff_session_worktree", sessionId: own.id })

    if (result.command !== "handoff_session_worktree") throw new Error("没有迁出")
    expect(existsSync(result.handoff.worktreePath)).toBe(true)
    await expect(
      run({ command: "handoff_session_worktree", sessionId: result.handoff.sessionId }),
    ).rejects.toThrow(/already works in a worktree/)
    await expect(run({ command: "handoff_session_worktree", sessionId: main })).rejects.toThrow(
      /cannot move/,
    )
  })

  it("删会话顺带回收临时目录与干净的 worktree；没保存的改动留着并继续待处理", async () => {
    const repo = await createRepo("reclaim")
    const remove = async (sessionId: string) => {
      const sessions = (
        gw.gateway as unknown as { protocol: { evictSession(id: string): Promise<void> } }
      ).protocol

      await sessions.evictSession(sessionId)
      await gw.service.deleteSessions([sessionId])
      await dispatcherOf(gw).forget(sessionId)
    }
    const scratch = await finished({ title: "删临时", prompt: "删临时" })
    const clean = await finished({ title: "删干净", prompt: "删干净", cwd: repo, isolate: true })
    const dirty = await finished({ title: "删脏的", prompt: "删脏的", cwd: repo, isolate: true })

    await writeFile(join(dirty.worktreePath!, "草稿.txt"), "x\n")
    for (const task of [scratch, clean, dirty]) await remove(task.childSessionId)
    expect(existsSync(scratch.cwd)).toBe(false)
    expect(existsSync(clean.worktreePath!)).toBe(false)
    expect(existsSync(join(dirty.worktreePath!, "草稿.txt"))).toBe(true)
    expect(record(scratch.taskId)).toMatchObject({ cleaned: true })
    expect(record(clean.taskId)).toMatchObject({ cleaned: true })
    expect(record(dirty.taskId)).not.toHaveProperty("cleaned")
    expect(record(dirty.taskId)).not.toHaveProperty("acknowledged")
  })
})

async function restart(path: string): Promise<Dispatcher> {
  const { Dispatcher: Service } = await import("../src/server/dispatcher.js")
  const restarted = new Service({
    service: gw.service,
    sessions: () => (gw.gateway as unknown as { protocol: { sessions: never } }).protocol.sessions,
    ledger: new DispatchLedger(path),
    sessionsChanged: () => {},
    reportError: (error) => {
      throw error
    },
  })

  await restarted.start()
  return restarted
}

const saveLedger = async (name: string, records: DispatchRecord[]) => {
  const path = join(gw.root, name)

  await writeFile(path, JSON.stringify({ version: 1, dispatcherSessionId: main, records }))
  return path
}

describe("重启后的一致性", { timeout: 20_000 }, () => {
  it.each(["强杀", "正常退出"])(
    "%s时停在提问上的任务标成提问中断，会话列表也不再等回答",
    async (how) => {
      const first = await startFauxGateway("dispatcher-restart")
      const outer = [gw, main] as const

      try {
        gw = first
        main = await open()
        gw.on("先问再做", askFirst)
        const task = await dispatch({ title: "问到一半", prompt: "先问再做" })

        await vi.waitFor(() => expect(record(task.taskId).status).toBe("waiting_ask"))
        expect(await awaiting(task.childSessionId)).toBe(true)
        const ledger = join(gw.root, "home", "dispatch-ledger.json")

        await vi.waitFor(async () =>
          expect(JSON.parse(await readFile(ledger, "utf8")).records[0].status).toBe("waiting_ask"),
        )
        const { sessionPaths } = gw.service as unknown as { sessionPaths: Map<string, string> }
        const file = sessionPaths.get(task.childSessionId)!
        const crashed = [ledger, file, join(gw.root, "home", "open-turns", task.childSessionId)]
        const contents = await Promise.all(crashed.map((path) => readFile(path)))

        await gw.stop({ keep: true })
        if (how === "强杀")
          await Promise.all(crashed.map((path, index) => writeFile(path, contents[index]!)))
        gw = await startFauxGateway("dispatcher-restart", first.root)
        expect(record(task.taskId)).toMatchObject({
          status: "stopped",
          interrupted: "question",
          error: expect.stringMatching(/restarted while the task waited for an answer/),
        })
        expect(await awaiting(task.childSessionId)).toBe(false)

        await run({ command: "attach_session", sessionId: main })
        gw.on("接着做", "按默认做完了")
        gw.on('name="问到一半"', "好")
        await gw.call<"a2a.send">({
          op: "a2a.send",
          sessionId: main,
          targetSessionId: task.childSessionId,
          message: "接着做",
        })
        await reported(task.taskId, "completed")
        expect(record(task.taskId)).not.toHaveProperty("interrupted")
        expect(record(task.taskId)).not.toHaveProperty("error")
      } finally {
        await gw.stop()
        ;[gw, main] = outer
      }
    },
  )

  it("已完成任务的 worktree 在重启和打开收件箱时重新统计，已清理的不碰", async () => {
    const repo = await createRepo("stale")
    const { taskId, worktreePath } = await finished({
      title: "手动提交",
      prompt: "手动提交",
      cwd: repo,
      isolate: true,
    })
    const stale = record(taskId)

    expect(stale.diffStats?.aheadCommits).toBe(0)
    await commit(worktreePath!, "b.txt", "二\n")
    const path = await saveLedger("stale-ledger.json", [
      stale,
      { ...stale, id: "gone", cleaned: true },
      { ...stale, id: "missing", worktreePath: join(gw.root, "没了") },
    ])
    const restarted = await restart(path)

    await vi.waitFor(() => expect(restarted.records()[0]!.diffStats?.aheadCommits).toBe(1))
    await restarted.close()
    expect(restarted.records().map((item) => item.diffStats?.aheadCommits)).toEqual([1, 0, 0])

    expect(record(taskId).diffStats?.aheadCommits).toBe(0)
    const refreshed = await run({ command: "dispatch_refresh" })
    expect(
      "records" in refreshed && refreshed.records.find((item) => item.id === taskId)?.diffStats,
    ).toMatchObject({ aheadCommits: 1, files: 1 })
    await merge(taskId)
    await cleanup(taskId)
  })
})

describe("账本落盘", () => {
  it("重启后把假运行的记录按会话文件校正，不再补发回执", async () => {
    const file = join(gw.root, "home", "dispatch-ledger.json")
    const done = await finished({ title: "重启前完成", prompt: "重启前完成" })
    const template = await vi.waitFor(async () => {
      const saved = JSON.parse(await readFile(file, "utf8")) as { records: DispatchRecord[] }
      const found = saved.records.find((item) => item.id === done.taskId)

      expect(found?.status).toBe("completed")
      return found!
    })
    const path = join(gw.root, "restart-ledger.json")
    const idle = await gw.session({ name: "没开始" })

    await writeFile(
      path,
      JSON.stringify({
        version: 1,
        dispatcherSessionId: main,
        records: [
          { ...template, id: "done", status: "running" },
          { ...template, id: "gone", status: "waiting_ask", childSessionId: "missing" },
          { ...template, id: "never", status: "running", childSessionId: idle.id },
          { ...template, id: "kept", status: "failed", error: "原样" },
        ],
      }),
    )
    const count = (await receipts()).length
    const restarted = await restart(path)

    expect(restarted.records().map((item) => [item.id, item.status])).toEqual([
      ["done", "completed"],
      ["gone", "stopped"],
      ["never", "stopped"],
      ["kept", "failed"],
    ])
    expect(restarted.records()[0]!.summary).toBe("做完了")
    expect(restarted.records().map((item) => item.interrupted)).toEqual([
      undefined,
      undefined,
      "turn",
      undefined,
    ])
    await restarted.close()
    expect((await receipts()).length).toBe(count)
    expect(JSON.parse(await readFile(path, "utf8")).records[1].status).toBe("stopped")
  })

  it("版本不认识或内容损坏时报错，且不覆盖原文件", async () => {
    const path = join(gw.root, "bad-ledger.json")

    for (const text of ['{"version":2,"records":[]}', '{"version":1,"records":[{"id":1}]}']) {
      await writeFile(path, text)
      const ledger = new DispatchLedger(path)

      await expect(ledger.load()).rejects.toThrow(/corrupted/)
      expect(() => ledger.setDispatcher("x")).toThrow(/not loaded/)
      expect(ledger.dispatcherSessionId).toBeUndefined()
      expect(await readFile(path, "utf8")).toBe(text)
    }
  })

  it("旧账本没有 model 与 thinkingLevel 时照常可读", async () => {
    const path = join(gw.root, "legacy-ledger.json")
    const legacy = {
      version: 1,
      dispatcherSessionId: main,
      records: [
        {
          id: "old-1",
          dispatcherSessionId: main,
          childSessionId: "c-1",
          title: "老任务",
          prompt: "做点事",
          cwd: gw.workspace,
          strategy: "scratch",
          access: "write",
          status: "completed",
          createdAt: 1,
          updatedAt: 2,
        },
      ],
    }

    await writeFile(path, JSON.stringify(legacy))
    const ledger = new DispatchLedger(path)

    await ledger.load()
    expect(ledger.get("old-1")?.model).toBeUndefined()
    expect(ledger.get("old-1")?.thinkingLevel).toBeUndefined()
  })

  it("派发记录保存实际 model 与 thinkingLevel；progress 只走内存广播且不落盘", async () => {
    const file = join(gw.root, "home", "dispatch-ledger.json")
    const hold = gate()

    gw.on("读个文件", () =>
      fauxAssistantMessage([fauxToolCall("read", { path: "notes.md" })], {
        stopReason: "toolUse",
      }),
    )
    gw.on("hello", hold.reply("读好了"))
    gw.on('name="进度任务"', "收到")
    await writeFile(join(gw.workspace, "notes.md"), "hello")
    gw.events.length = 0

    const task = await dispatch({
      title: "进度任务",
      prompt: "读个文件",
      cwd: gw.workspace,
      access: "readonly",
      thinkingLevel: "low",
    })

    try {
      await hold.running
      await vi.waitFor(() => {
        const hit = gw.events.find(
          (event) =>
            event.type === "dispatch_ledger_updated" &&
            event.records.some((item) => item.id === task.taskId && item.progress?.steps.length),
        )

        expect(hit?.type === "dispatch_ledger_updated").toBe(true)
        const current =
          hit?.type === "dispatch_ledger_updated"
            ? hit.records.find((item) => item.id === task.taskId)
            : undefined
        expect(current?.model).toEqual({ provider: "faux", id: "faux-1" })
        expect(current?.thinkingLevel).toBe("off")
        expect(current?.progress?.steps).toEqual([
          expect.objectContaining({ tool: "read", target: "notes.md" }),
        ])
      })

      await vi.waitFor(async () => {
        const savedWhileRunning = JSON.parse(await readFile(file, "utf8")) as {
          records: DispatchRecord[]
        }
        const diskRecord = savedWhileRunning.records.find((item) => item.id === task.taskId)

        expect(diskRecord?.model).toEqual({ provider: "faux", id: "faux-1" })
        expect(diskRecord?.thinkingLevel).toBe("off")
        expect(diskRecord?.progress).toBeUndefined()
      })
    } finally {
      hold.open()
    }

    await reported(task.taskId, "completed")
    expect(record(task.taskId).progress).toBeUndefined()
  })
})
