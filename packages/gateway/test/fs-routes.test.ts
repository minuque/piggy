import { execFileSync } from "node:child_process"
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import Gateway from "../src/index.js"

let gateway: Gateway | undefined
let sessionDir: string
let workspace: string
let outside: string
let base: string

beforeEach(async () => {
  sessionDir = await mkdtemp(join(tmpdir(), "piggy-fs-session-"))
  workspace = await mkdtemp(join(tmpdir(), "piggy-fs-ws-"))
  outside = await mkdtemp(join(tmpdir(), "piggy-fs-outside-"))
  await mkdir(join(workspace, "src"))
  await writeFile(join(workspace, "src", "main.ts"), "export const answer = 42\n")
  await writeFile(join(workspace, "logo.bin"), Buffer.from([0x89, 0x50, 0x00, 0x01, 0x02, 0x03]))
  await writeFile(join(workspace, "big.txt"), "x".repeat(1024 * 1024 + 1))
  await writeFile(join(outside, "secret.txt"), "secret")
  gateway = new Gateway({
    platformPort: {
      validateDirectory: async (path) => path,
    },
    createRuntime: async () =>
      ({
        getAvailable: async () => [],
        hasConfiguredAuth: () => false,
        getModel: () => undefined,
      }) as never,
    sessionDir,
  })
  base = `http://127.0.0.1:${await gateway.start()}`
  await get("/api/v1/platform/authorize-workspace", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ path: workspace }),
  })
})

afterEach(async () => {
  await gateway?.stop()
  gateway = undefined

  for (const dir of [sessionDir, workspace, outside])
    await rm(dir, { recursive: true, force: true, maxRetries: 5 })
})

function get(path: string, init?: RequestInit & { headers?: Record<string, string> }) {
  return fetch(`${base}${path}`, {
    ...init,
    headers: { authorization: gateway?.authorizationHeader() ?? "", ...init?.headers },
  })
}

const fsUrl = (kind: string, path: string, cwd = workspace) =>
  `/api/v1/platform/fs/${kind}?${new URLSearchParams({ cwd, path }).toString()}`

describe("fs routes", () => {
  it("未授权的工作区一律 403", async () => {
    expect((await get(fsUrl("text", "secret.txt", outside))).status).toBe(403)
  })

  it("越出工作区根的路径 403", async () => {
    const escape = `../${outside.split(/[\\/]/).pop()}/secret.txt`

    expect((await get(fsUrl("text", escape))).status).toBe(403)
    expect((await get(fsUrl("text", join(outside, "secret.txt")))).status).toBe(403)
  })

  it("text 读出文本；二进制与超限只给分类", async () => {
    await expect((await get(fsUrl("text", "src/main.ts"))).json()).resolves.toEqual({
      content: "export const answer = 42\n",
      size: 25,
      binary: false,
      tooLarge: false,
    })
    await expect((await get(fsUrl("text", "logo.bin"))).json()).resolves.toEqual({
      size: 6,
      binary: true,
      tooLarge: false,
    })
    await expect((await get(fsUrl("text", "big.txt"))).json()).resolves.toEqual({
      size: 1024 * 1024 + 1,
      binary: false,
      tooLarge: true,
    })
  })
})

describe("目录与内容搜索", () => {
  it("list 目录在前、名字按自然序", async () => {
    await mkdir(join(workspace, "dist"))
    await writeFile(join(workspace, "file10.ts"), "")
    await writeFile(join(workspace, "file9.ts"), "")

    const response = await get(fsUrl("list", "."))

    expect(response.status).toBe(200)

    const { entries } = (await response.json()) as {
      entries: { name: string; kind: string }[]
    }

    expect(entries.map((entry) => entry.name)).toEqual([
      "dist",
      "src",
      "big.txt",
      "file9.ts",
      "file10.ts",
      "logo.bin",
    ])

    const child = (await (await get(fsUrl("list", "src"))).json()) as {
      entries: { name: string; kind: string }[]
    }

    expect(child.entries).toEqual([{ name: "main.ts", kind: "file" }])
  })

  it("内容搜索给出路径、行号与那一行，跳过构建产物目录", async () => {
    await mkdir(join(workspace, "dist"))
    await writeFile(join(workspace, "dist", "out.js"), "needle in build output\n")
    await writeFile(
      join(workspace, "src", "main.ts"),
      "export const answer = 43\nconst needle = 1\n",
    )

    const body = (await (
      await get(
        `/api/v1/platform/fs/search?${new URLSearchParams({ cwd: workspace, q: "NEEDLE" }).toString()}`,
      )
    ).json()) as { matches: { path: string; line: number; text: string }[] }

    expect(body.matches).toEqual([{ path: "src/main.ts", line: 2, text: "const needle = 1" }])
  })

  it("内容搜索截断时说明原因：命中条数到上限、跳过过大的文件", async () => {
    await writeFile(join(workspace, "many.txt"), "hit\n".repeat(300))
    await writeFile(join(workspace, "huge.txt"), `hit${"x".repeat(2 * 1024 * 1024)}`)

    const body = (await (
      await get(
        `/api/v1/platform/fs/search?${new URLSearchParams({ cwd: workspace, q: "hit" }).toString()}`,
      )
    ).json()) as { matches: unknown[]; truncated: boolean; truncationReasons: string[] }

    expect(body.matches).toHaveLength(241)
    expect(body.truncated).toBe(true)
    expect(body.truncationReasons).toEqual(
      expect.arrayContaining(["result-limit", "content-file-limit"]),
    )
  })

  it("内容搜索没截断时原因为空", async () => {
    const body = (await (
      await get(
        `/api/v1/platform/fs/search?${new URLSearchParams({ cwd: workspace, q: "answer" }).toString()}`,
      )
    ).json()) as { truncated: boolean; truncationReasons: string[] }

    expect(body).toMatchObject({ truncated: false, truncationReasons: [] })
  })

  it("list 不列 .git，标出被 git 忽略的条目", async () => {
    execFileSync("git", ["init", "-q"], { cwd: workspace })
    await writeFile(join(workspace, ".gitignore"), "dist/\n*.log\n")
    await mkdir(join(workspace, "dist"))
    await writeFile(join(workspace, "app.log"), "")

    const { entries } = (await (await get(fsUrl("list", "."))).json()) as {
      entries: { name: string; ignored?: boolean }[]
    }

    expect(entries.some((entry) => entry.name === ".git")).toBe(false)
    expect(entries.filter((entry) => entry.ignored).map((entry) => entry.name)).toEqual([
      "dist",
      "app.log",
    ])
  })

  it("未授权的工作区 list、search 都 403", async () => {
    const cwd = encodeURIComponent(outside)

    expect((await get(fsUrl("list", ".", outside))).status).toBe(403)
    expect((await get(`/api/v1/platform/fs/search?cwd=${cwd}&q=x`)).status).toBe(403)
  })
})
