import { execFileSync } from "node:child_process"
import { existsSync } from "node:fs"
import { mkdir, mkdtemp, readFile, realpath, rm, symlink, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { fauxAssistantMessage, fauxToolCall } from "@earendil-works/pi-ai/providers/faux"
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest"

import { WorkspaceService } from "../src/app/workspace-service.js"
import {
  decideIsolation,
  probeWorkspaceGit,
  worktreeBase,
  WorkspaceOccupancy,
  WorktreeManager,
} from "../src/domains/workspace/index.js"
import { shellToolsOption } from "../src/domains/extensions/index.js"
import { canonicalizePath } from "../src/infra/directory.js"
import { startFauxGateway, type FauxGateway } from "./faux-gateway.js"

const git = (cwd: string, ...args: string[]) =>
  execFileSync(
    "git",
    ["-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", ...args],
    { cwd, encoding: "utf8", windowsHide: true },
  ).trim()

async function createRepo(path: string) {
  await mkdir(join(path, "app"), { recursive: true })
  await writeFile(join(path, "app", "a.txt"), "一\n")
  await writeFile(join(path, ".gitignore"), "node_modules\n")
  git(path, "init", "-q", "-b", "main")
  git(path, "add", ".")
  git(path, "commit", "-q", "-m", "init")
}

let root: string

beforeEach(async () => {
  root = await realpath(await mkdtemp(join(tmpdir(), "piggy-isolation-")))
})
afterEach(() => rm(root, { recursive: true, force: true, maxRetries: 5 }))

describe("WorkspaceOccupancy", () => {
  it("按归一路径统计读写会话，切换模式与离开即时生效，父子目录算重叠", () => {
    const occupancy = new WorkspaceOccupancy()
    const dir = join(root, "Proj")

    occupancy.enter("a", dir, "readonly")
    occupancy.enter("b", `${dir}/`, "readonly")
    expect(occupancy.readerCount(dir)).toBe(2)
    expect(occupancy.hasWriter(dir)).toBe(false)
    occupancy.enter("b", dir, "write")
    expect(occupancy.at(dir)).toEqual([
      { sessionId: "a", mode: "readonly" },
      { sessionId: "b", mode: "write" },
    ])
    expect(occupancy.overlapping(join(dir, "sub"), "a")).toEqual([
      { sessionId: "b", mode: "write" },
    ])
    expect(occupancy.overlapping(`${dir}-other`)).toEqual([])
    if (process.platform === "win32") expect(occupancy.hasWriter(dir.toUpperCase())).toBe(true)
    occupancy.leave("b")
    expect(occupancy.hasWriter(dir)).toBe(false)
  })
})

describe("五档策略", () => {
  const base = { hasDirectory: true, access: "write", git: "repo", activeWriters: 0 } as const

  it.each([
    [{ ...base, hasDirectory: false }, "scratch", "ready"],
    [{ ...base, access: "readonly", activeWriters: 3 }, "shared-readonly", "ready"],
    [base, "shared-rw", "ready"],
    [{ ...base, git: "error" }, "shared-rw", "ready"],
    [{ ...base, git: "none" }, "non-git-serialized", "ready"],
    [{ ...base, git: "none", activeWriters: 1 }, "non-git-serialized", "blocked"],
    [{ ...base, git: "none", isolate: true }, "non-git-serialized", "ready"],
    [{ ...base, activeWriters: 1 }, "git-worktree", "ready"],
    [{ ...base, isolate: true }, "git-worktree", "ready"],
    [{ ...base, git: "error", activeWriters: 1 }, "git-worktree", "unavailable"],
  ] as const)("%o → %s %s", (input, strategy, status) => {
    expect(decideIsolation(input)).toEqual({ strategy, status })
  })

  it("区分非 Git 目录、正常仓库与损坏的 Git 指针", async () => {
    const [plain, repo, broken] = ["plain", "repo", "broken"].map((name) => join(root, name))
    await mkdir(plain!)
    await mkdir(broken!)
    await createRepo(repo!)
    await writeFile(join(broken!, ".git"), "gitdir: ../nowhere\n")

    expect(await probeWorkspaceGit(plain!)).toEqual({ state: "none" })
    expect(await probeWorkspaceGit(join(repo!, "app"))).toEqual({ state: "repo", root: repo })
    expect(await probeWorkspaceGit(broken!)).toEqual({ state: "error" })
  })

  it("并发申请同一目录：Git 仓一个拿原目录一个拿工作树，非 Git 后来者阻塞、释放后可用", async () => {
    const repo = join(root, "repo")
    const plain = join(root, "plain")
    await createRepo(repo)
    await mkdir(plain)
    const service = new WorkspaceService({ piggyHome: join(root, "home"), worktreeBase: root })
    const ask = (sessionId: string, cwd?: string) =>
      service.acquire({ sessionId, access: "write", ...(cwd ? { cwd } : {}) })

    const grants = await Promise.all([ask("a", join(repo, "app")), ask("b", repo)])
    expect(grants.map((item) => item.strategy).sort()).toEqual(["git-worktree", "shared-rw"])
    expect(await ask("c", plain)).toMatchObject({ status: "ready", strategy: "non-git-serialized" })
    expect(await ask("d", plain)).toEqual({
      status: "blocked",
      strategy: "non-git-serialized",
      cwd: canonicalizePath(plain),
      blockedBy: ["c"],
    })
    expect(await service.acquire({ sessionId: "r", access: "readonly", cwd: plain })).toMatchObject(
      { strategy: "shared-readonly" },
    )
    service.occupancy.leave("c")
    expect(await ask("d", plain)).toMatchObject({ status: "ready" })
    const scratch = await ask("s")
    expect(scratch).toMatchObject({
      strategy: "scratch",
      cwd: canonicalizePath(join(root, "home", "scratch", "s")),
    })
    expect(existsSync(join(root, "home", "scratch", "s"))).toBe(true)
  })
})

describe("托管 worktree", () => {
  const manager = (more: object = {}) =>
    new WorktreeManager({ file: join(root, "managed-worktrees.json"), base: root, ...more })

  it("同盘短路径：Windows 落盘符根，POSIX 落家目录", () => {
    expect(worktreeBase("g:/code/repo", "win32")).toBe("g:/")
    expect(worktreeBase("/srv/repo", "linux", "/home/u")).toBe("/home/u")
  })

  it("创建 detached 工作树、保留子目录、记录落盘，重新加载后可安全移除", async () => {
    const repo = join(root, "repo")
    await createRepo(repo)
    const { worktree, cwd } = await manager().create({ cwd: join(repo, "app"), sessionId: "s" })

    expect(worktree).toMatchObject({
      repoRoot: canonicalizePath(repo),
      baseCommit: git(repo, "rev-parse", "HEAD"),
      sessionId: "s",
      ephemeral: true,
    })
    expect(cwd).toBe(`${worktree.worktreePath}/app`)
    expect(worktree.worktreePath).toMatch(/\/\.piggy-worktrees\/[0-9a-f]{8}\/[0-9a-f]{8}$/)
    expect(git(worktree.worktreePath, "branch", "--show-current")).toBe("")
    expect(git(repo, "branch", "--format=%(refname:short)")).toBe("main")
    const saved = JSON.parse(await readFile(join(root, "managed-worktrees.json"), "utf8"))
    expect(saved).toEqual({ version: 1, worktrees: [worktree] })

    const reloaded = manager()
    await reloaded.removeWorktree(worktree.worktreePath)
    expect(existsSync(worktree.worktreePath)).toBe(false)
    expect(git(repo, "worktree", "list", "--porcelain").match(/^worktree /gm)).toHaveLength(1)
    expect(await reloaded.list()).toEqual([])
  })

  it("有未提交改动或游离提交时拒绝移除；强制移除不会顺着链接删到外面", async () => {
    const repo = join(root, "repo")
    const shared = join(root, "shared")
    await createRepo(repo)
    await mkdir(shared)
    await writeFile(join(shared, "keep.txt"), "留着")
    const trees = manager()
    const { worktree } = await trees.create({ cwd: repo, sessionId: "s" })
    const path = worktree.worktreePath

    await writeFile(join(path, "new.txt"), "新")
    await expect(trees.removeWorktree(path)).rejects.toThrow(/uncommitted/)
    git(path, "add", ".")
    git(path, "commit", "-q", "-m", "wip")
    await expect(trees.removeWorktree(path)).rejects.toThrow(/no branch/)
    expect(await readFile(join(path, "new.txt"), "utf8")).toBe("新")
    await symlink(shared, join(path, "node_modules"), "junction")
    await trees.removeWorktree(path, { force: true })
    expect(existsSync(path)).toBe(false)
    expect(existsSync(join(shared, "keep.txt"))).toBe(true)
    await expect(trees.removeWorktree(repo)).rejects.toThrow(/Not a managed/)
  })

  it("handoff 标注源目录是否有未提交改动，新工作树从 HEAD 开始", async () => {
    const repo = join(root, "repo")
    await createRepo(repo)
    const trees = manager()

    expect(
      await trees.handoffToWorktree({ cwd: repo, sessionId: "s", branch: "task/one" }),
    ).toMatchObject({ dirtySource: false, worktree: { branch: "task/one" } })
    await writeFile(join(repo, "app", "a.txt"), "改了\n")
    const dirty = await trees.handoffToWorktree({ cwd: repo, sessionId: "s" })
    expect(dirty.dirtySource).toBe(true)
    expect(git(dirty.cwd, "status", "--porcelain")).toBe("")
    expect(git(dirty.cwd, "show", "HEAD:app/a.txt")).toBe("一")
  })

  it("默认不装依赖，按需安装走锁文件；失败时不留工作树、分支和记录", async () => {
    const repo = join(root, "repo")
    await createRepo(repo)
    await writeFile(join(repo, "pnpm-lock.yaml"), "")
    git(repo, "add", ".")
    git(repo, "commit", "-q", "-m", "lock")
    const install = vi.fn(async () => {})
    const trees = manager({ install })

    await trees.create({ cwd: repo, sessionId: "s" })
    expect(install).not.toHaveBeenCalled()
    await trees.create({ cwd: repo, sessionId: "s", setup: "install" })
    expect(install).toHaveBeenCalledWith(
      "pnpm install --frozen-lockfile --ignore-scripts",
      expect.any(String),
    )
    install.mockRejectedValueOnce(new Error("offline"))
    await expect(
      trees.create({ cwd: repo, sessionId: "s", setup: "install", branch: "task/x" }),
    ).rejects.toThrow(/offline/)
    expect(await trees.list()).toHaveLength(2)
    expect(git(repo, "worktree", "list", "--porcelain").match(/^worktree /gm)).toHaveLength(3)
    expect(git(repo, "branch", "--format=%(refname:short)")).toBe("main")
  })

  it("非 Git 目录、没有提交的仓库、危险分支名都明确报错", async () => {
    const [plain, empty, repo] = ["plain", "empty", "repo"].map((name) => join(root, name))
    await mkdir(plain!)
    await mkdir(empty!)
    git(empty!, "init", "-q")
    await createRepo(repo!)
    const trees = manager()
    const create = (cwd: string, branch?: string) =>
      trees.create({ cwd, sessionId: "s", ...(branch ? { branch } : {}) })

    await expect(create(plain!)).rejects.toThrow(/Not a Git repository/)
    await expect(create(empty!)).rejects.toThrow(/no commits/)
    await expect(create(repo!, "--force")).rejects.toThrow(/Invalid branch/)
    await expect(create(repo!, "main")).rejects.toThrow(/Could not create/)
    expect(git(repo!, "branch", "--format=%(refname:short)")).toBe("main")
  })
})

describe("会话接入", () => {
  let gw: FauxGateway

  beforeAll(async () => {
    gw = await startFauxGateway("isolation-gw")
    await createRepo(gw.workspace)
  })
  afterEach(() => expect(gw.leftovers()).toEqual({ unexpected: [], unused: [] }))
  afterAll(() => gw.stop())

  const tools = (id: string) => gw.service.liveSession(id)!.toolNames("all")
  const active = (id: string) => gw.service.liveSession(id)!.toolNames("active")
  const expectWritable = async (id: string, folder: string, file: string) => {
    expect(active(id)).toEqual(expect.arrayContaining(writable))
    gw.on(`写 ${file}`, () =>
      fauxAssistantMessage(fauxToolCall("write", { path: file, content: "落盘" }), {
        stopReason: "toolUse",
      }),
    )
    gw.on("Successfully wrote", "写好了")
    await gw.request({ command: "prompt", sessionId: id, message: `写 ${file}` })
    expect(await readFile(join(folder, file), "utf8")).toBe("落盘")
  }
  const evict = async (id: string) => {
    const { protocol } = gw.gateway as unknown as {
      protocol: { evictSession(id: string): Promise<void> }
    }
    await gw.request({ command: "detach_session", sessionId: id })
    await protocol.evictSession(id)
  }
  const shell = shellToolsOption(tmpdir()).tools ? "powershell" : "bash"
  const writable = ["write", "edit", shell]
  const writers = ["write", "edit", "bash", "powershell", "terminal_open", "subagent_spawn"]

  it("只读会话没有任何写工具，强行调用也被拒，用户自己敲的命令不受限；重开与分叉仍是只读，切回后恢复", async () => {
    const session = await gw.session({ workspace: { access: "readonly" } })
    const { id } = session

    expect(session.readonly).toBe(true)
    expect(tools(id)).toEqual(expect.arrayContaining(["read", "grep", "find", "ls", "a2a_send"]))
    expect(tools(id).filter((name) => writers.includes(name))).toEqual([])
    gw.on("改文件", () =>
      fauxAssistantMessage(
        [
          fauxToolCall("write", { path: "x.txt", content: "x" }),
          fauxToolCall("bash", { command: "echo x > x.txt" }),
          fauxToolCall("powershell", { command: "'x' > x.txt" }),
        ],
        { stopReason: "toolUse" },
      ),
    )
    gw.on("not found", "写不了")
    await gw.request({ command: "prompt", sessionId: id, message: "改文件" })
    expect(existsSync(join(gw.workspace, "x.txt"))).toBe(false)
    const results = (await gw.service.sessionBranch(id)).flatMap((entry) =>
      entry.type === "message" && entry.message.role === "toolResult" ? [entry.message] : [],
    )
    expect(results.map((item) => item.isError)).toEqual([true, true, true])
    const own = await gw.request({ command: "shell", sessionId: id, line: "echo 用户 > own.txt" })
    expect(own.ok).toBe(true)
    expect(existsSync(join(gw.workspace, "own.txt"))).toBe(true)
    expect(gw.service.workspace.occupancy.readerCount(gw.workspace)).toBe(1)

    const fork = await gw.request({ command: "fork_session", sessionId: id })
    if (!fork.ok || !("session" in fork.result)) throw new Error("分叉失败")
    expect(fork.result.session.readonly).toBe(true)
    await evict(fork.result.session.id)

    await evict(id)
    expect(gw.service.workspace.occupancy.at(gw.workspace)).toEqual([])
    const again = await gw.request({ command: "attach_session", sessionId: id })
    expect(again).toMatchObject({ ok: true, result: { session: { readonly: true } } })

    const writable = await gw.request({
      command: "set_session_access",
      sessionId: id,
      access: "write",
    })
    if (!writable.ok || !("session" in writable.result)) throw new Error("切换失败")
    expect(writable.result.session.readonly).toBeUndefined()
    expect(tools(id)).toContain("write")
    expect(gw.service.workspace.occupancy.hasWriter(gw.workspace)).toBe(true)
    await expectWritable(id, gw.workspace, "switched.txt")
    gw.on("还在吗", "在")
    expect((await gw.request({ command: "prompt", sessionId: id, message: "还在吗" })).ok).toBe(
      true,
    )
    await evict(id)
  })

  it("可写会话切只读再切回：停用过的写工具与扩展工具全部恢复，回到只读时期的分支也不丢", async () => {
    const { id } = await gw.session()
    const access = (value: "readonly" | "write") =>
      gw.request({ command: "set_session_access", sessionId: id, access: value })
    const ask = async (message: string) => {
      gw.on(message, "好")
      await gw.request({ command: "prompt", sessionId: id, message })
    }
    const original = active(id)

    await ask("第一轮")
    await access("readonly")
    await ask("第二轮")
    expect(active(id).filter((name) => writers.includes(name))).toEqual([])
    const readonlyLeaf = (await gw.service.sessionBranch(id)).at(-1)!.id
    await access("write")
    expect(active(id)).toEqual(expect.arrayContaining(original))
    await evict(id)
    await gw.request({ command: "attach_session", sessionId: id })
    expect(active(id)).toEqual(expect.arrayContaining(original))
    await expectWritable(id, gw.workspace, "toggled.txt")

    await gw.request({ command: "navigate_tree", sessionId: id, entryId: readonlyLeaf })
    expect(active(id)).toEqual(expect.arrayContaining(original))
    await evict(id)
  })

  it("空会话也能切成只读，写错的档位报错而不是放开写权限", async () => {
    const { id } = await gw.session()
    const typo = "read-only" as "readonly"

    await expect(gw.session({ workspace: { access: typo } })).rejects.toThrow(/access must be/)
    expect(
      await gw.request({ command: "set_session_access", sessionId: id, access: typo }),
    ).toMatchObject({ ok: false, error: { code: "invalid_request" } })

    await gw.request({ command: "set_session_access", sessionId: id, access: "readonly" })
    expect(tools(id)).not.toContain("write")
    await evict(id)
    await gw.request({ command: "attach_session", sessionId: id })
    expect(tools(id)).not.toContain("write")
    await evict(id)
  })

  it("第二个写会话自动进工作树并归到原项目；占用中不能移除，放下的空闲会话不算占用", async () => {
    const first = await gw.session({ workspace: { access: "write" } })
    const second = await gw.session({ workspace: { access: "write" } })

    expect(first.cwd).toBe(canonicalizePath(gw.workspace))
    expect(second.cwd).toContain("/.piggy-worktrees/")
    expect(
      (await gw.service.sessionMetadata()).find((item) => item.id === second.id),
    ).toMatchObject({ ephemeral: true, projectCwd: first.cwd })
    await expect(gw.service.workspace.removeWorktree(second.cwd)).rejects.toThrow(/still open/)
    await gw.request({ command: "detach_session", sessionId: second.id })
    await vi.waitFor(() => expect(gw.service.workspace.occupancy.at(second.cwd)).toEqual([]))
    await gw.service.workspace.removeWorktree(second.cwd)
    expect(existsSync(second.cwd)).toBe(false)
    await evict(first.id)
  })

  it("只读会话迁出到工作树：带着对话分叉成可写会话，原会话不动", async () => {
    const { id } = await gw.session({ workspace: { access: "readonly" } })

    gw.on("调研一下", "调研结论")
    await gw.request({ command: "prompt", sessionId: id, message: "调研一下" })
    await writeFile(join(gw.workspace, "draft.txt"), "草稿")
    const moved = await gw.service.handoffToWorktree(id, { branch: "task/handoff" })
    expect(moved).toMatchObject({
      dirtySource: true,
      worktree: { sessionId: moved.sessionId, branch: "task/handoff" },
    })
    const opened = await gw.request({ command: "attach_session", sessionId: moved.sessionId })
    if (!opened.ok || !("session" in opened.result)) throw new Error("打不开")
    expect(opened.result.session.cwd).toBe(moved.cwd)
    expect(opened.result.session.readonly).toBeUndefined()
    expect(tools(moved.sessionId)).toContain("write")
    await expectWritable(moved.sessionId, moved.cwd, "moved.txt")
    expect(existsSync(join(gw.workspace, "moved.txt"))).toBe(false)
    expect(JSON.stringify(await gw.service.sessionBranch(moved.sessionId))).toContain("调研结论")
    expect(gw.service.liveSession(id)!.access).toBe("readonly")
  })

  it("十几个会话同开不报监听泄漏，关掉后监听全部收回", async () => {
    const warnings: string[] = []
    const warn = (warning: Error) => warnings.push(warning.name)
    const bus = gw.service.eventBus as unknown as { listenerCount(channel: string): number }
    const counts = () => ["piggy:tasks", "piggy:host:event"].map((name) => bus.listenerCount(name))

    process.on("warning", warn)
    const before = counts()
    const opened = await Promise.all(Array.from({ length: 13 }, () => gw.session()))
    expect(counts()).toEqual(before.map((count) => count + 13))
    for (const { id } of opened) await evict(id)
    expect(counts()).toEqual(before)
    await new Promise((resolve) => setImmediate(resolve))
    process.off("warning", warn)
    expect(warnings).toEqual([])
  })
})
