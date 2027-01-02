import { execFile } from "node:child_process"
import { mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import path from "node:path"
import { promisify } from "node:util"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import { readGitCommits, readGitDiff, readGitFileDiff } from "../src/infra/git-diff.js"

const execFileAsync = promisify(execFile)
let dir: string

async function git(...args: string[]): Promise<void> {
  await execFileAsync("git", args, { cwd: dir })
}

async function commit(file: string, content: string, message: string): Promise<void> {
  await writeFile(path.join(dir, file), content)
  await git("add", file)
  await git("commit", "-q", "-m", message)
}

beforeEach(async () => {
  dir = await mkdtemp(path.join(tmpdir(), "piggy-git-diff-"))
  await git("init", "-q", "-b", "main")
  await git("config", "user.email", "test@example.com")
  await git("config", "user.name", "test")
  await git("config", "core.autocrlf", "false")
  await commit("a.txt", "one\ntwo\n", "init")
})

afterEach(async () => {
  await rm(dir, { recursive: true, force: true })
})

describe("readGitDiff", () => {
  it("没有远端时只给未提交改动，不给领先落后基准", async () => {
    await writeFile(path.join(dir, "a.txt"), "one\n")

    expect(await readGitDiff(dir)).toEqual({
      branch: "main",
      base: null,
      ahead: 0,
      behind: 0,
      files: [{ path: "a.txt", added: 0, deleted: 1, untracked: false }],
    })
  })

  it("忽略空白时只改空白的文件不计入，其余按去空白后的行数统计", async () => {
    await commit("b.txt", "x\ny\n", "b")
    await writeFile(path.join(dir, "a.txt"), "one  \n  two\n")
    await writeFile(path.join(dir, "b.txt"), "x \nz\n")

    expect((await readGitDiff(dir))?.files).toEqual([
      { path: "a.txt", added: 2, deleted: 2, untracked: false },
      { path: "b.txt", added: 2, deleted: 2, untracked: false },
    ])
    expect((await readGitDiff(dir, { ignoreWhitespace: true }))?.files).toEqual([
      { path: "b.txt", added: 1, deleted: 1, untracked: false },
    ])
  })

  it("默认分支不叫 main 时按远端 HEAD 指向的分支比较", async () => {
    await git("update-ref", "refs/remotes/origin/trunk", "HEAD")
    await git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
    await commit("b.txt", "new\n", "local")

    expect(await readGitDiff(dir)).toMatchObject({ base: "origin/trunk", ahead: 1, behind: 0 })
  })

  it("合计分叉后的提交、未提交改动与未跟踪文件，并给出领先落后数", async () => {
    await git("update-ref", "refs/remotes/origin/main", "HEAD")
    await git("checkout", "-q", "-b", "feat")
    await commit("b.txt", "new\n", "feat")
    await git("checkout", "-q", "main")
    await commit("c.txt", "main only\n", "main moves")
    await git("update-ref", "refs/remotes/origin/main", "HEAD")
    await git("checkout", "-q", "feat")
    await writeFile(path.join(dir, "a.txt"), "one\n")
    await writeFile(path.join(dir, "draft.md"), "draft\n")

    expect(await readGitDiff(dir)).toEqual({
      branch: "feat",
      base: "origin/main",
      ahead: 1,
      behind: 1,
      files: [
        { path: "a.txt", added: 0, deleted: 1, untracked: false },
        { path: "b.txt", added: 1, deleted: 0, untracked: false },
        { path: "draft.md", added: null, deleted: null, untracked: true },
      ],
    })
  })

  it("支持按指定 base=HEAD 或单次 commit 查询改动清单", async () => {
    await git("update-ref", "refs/remotes/origin/main", "HEAD")
    await commit("b.txt", "hello\n", "add b")
    const latest = (await execFileAsync("git", ["rev-parse", "HEAD"], { cwd: dir })).stdout.trim()
    await writeFile(path.join(dir, "a.txt"), "one\n")

    expect(await readGitDiff(dir, { base: "HEAD" })).toEqual({
      branch: "main",
      base: "HEAD",
      ahead: 0,
      behind: 0,
      files: [{ path: "a.txt", added: 0, deleted: 1, untracked: false }],
    })

    expect(await readGitDiff(dir, { commit: latest })).toEqual({
      branch: "main",
      base: latest,
      ahead: 0,
      behind: 0,
      files: [{ path: "b.txt", added: 1, deleted: 0, untracked: false }],
    })
  })

  it("支持 packed-refs、worktree、分离 HEAD 与非 Git 目录", async () => {
    await git("update-ref", "refs/remotes/origin/main", "HEAD")
    await git("pack-refs", "--all", "--prune")
    await writeFile(path.join(dir, "a.txt"), "one\n")

    expect(await readGitDiff(dir)).toEqual({
      branch: "main",
      base: "origin/main",
      ahead: 0,
      behind: 0,
      files: [{ path: "a.txt", added: 0, deleted: 1, untracked: false }],
    })

    const wtDir = await mkdtemp(path.join(tmpdir(), "piggy-git-wt-"))
    const plainDir = await mkdtemp(path.join(tmpdir(), "piggy-not-git-"))
    try {
      await rm(wtDir, { recursive: true, force: true })
      await git("worktree", "add", "-q", "-b", "wt-feat", wtDir)
      await writeFile(path.join(wtDir, "a.txt"), "one\n")
      expect(await readGitDiff(wtDir)).toEqual({
        branch: "wt-feat",
        base: "origin/main",
        ahead: 0,
        behind: 0,
        files: [{ path: "a.txt", added: 0, deleted: 1, untracked: false }],
      })

      await git("checkout", "-q", "--detach", "HEAD")
      expect(await readGitDiff(dir)).toMatchObject({
        branch: "HEAD",
        base: "origin/main",
        ahead: 0,
        behind: 0,
      })

      expect(await readGitDiff(plainDir)).toBeNull()
    } finally {
      await git("worktree", "remove", "--force", wtDir).catch(() => {})
      await rm(wtDir, { recursive: true, force: true })
      await rm(plainDir, { recursive: true, force: true })
    }
  })
})

describe("readGitCommits & readGitFileDiff", () => {
  it("返回提交历史、总数与候选比较引用", async () => {
    await commit("b.txt", "hello\n", "second commit\n\nwhy it changed\nmore detail")
    const result = await readGitCommits(dir, 10)

    expect(result.total).toBe(2)
    expect(result.commits).toHaveLength(2)
    expect(result.commits[0]?.subject).toBe("second commit")
    expect(result.commits[0]?.body).toBe("why it changed\nmore detail")
    expect(result.commits[1]?.body).toBe("")
    expect(result.refs).toContain("HEAD")
    expect(result.refs).toContain("main")

    const page = await readGitCommits(dir, 1, 1)
    expect(page.total).toBe(2)
    expect(page.commits.map((c) => c.subject)).toEqual(["init"])
  })

  it("读取工作区与指定提交的文件双文本并拒绝越界路径", async () => {
    await commit("b.txt", "v1\n", "add b")
    const commitHash = (
      await execFileAsync("git", ["rev-parse", "HEAD"], { cwd: dir })
    ).stdout.trim()
    await writeFile(path.join(dir, "b.txt"), "v2\n")
    await writeFile(path.join(dir, "new.txt"), "fresh\n")

    expect(await readGitFileDiff(dir, "b.txt", { base: "HEAD" })).toEqual({
      oldContent: "v1\n",
      newContent: "v2\n",
      binary: false,
      tooLarge: false,
    })

    expect(await readGitFileDiff(dir, "new.txt", { base: "HEAD" })).toEqual({
      oldContent: "",
      newContent: "fresh\n",
      binary: false,
      tooLarge: false,
    })

    expect(await readGitFileDiff(dir, "b.txt", { commit: commitHash })).toEqual({
      oldContent: "",
      newContent: "v1\n",
      binary: false,
      tooLarge: false,
    })

    expect(await readGitFileDiff(dir, "../escape.txt")).toBeNull()
  })
})
