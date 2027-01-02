import { execFileSync } from "node:child_process"
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { ExtensionAPI, ExtensionContext } from "@earendil-works/pi-coding-agent"
import {
  BOARD_ADD_TOOL,
  BOARD_READ_TOOL,
  BOARD_UPDATE_TOOL,
  BOARD_VIEW_TOOL,
  GENERATE_IMAGES_TOOL,
} from "@piggy/protocol/source"
import { afterEach, describe, expect, it, vi } from "vitest"

import turnSummary from "../src/turn-summary/index.ts"

const tempDirs: string[] = []

async function makeTempDir(prefix: string): Promise<string> {
  const dir = await mkdtemp(join(tmpdir(), prefix))
  tempDirs.push(dir)
  return dir
}

afterEach(async () => {
  await Promise.all(tempDirs.splice(0).map((dir) => rm(dir, { recursive: true, force: true })))
})

function harness(cwd: string, sessionId = "sess-1") {
  const handlers = new Map<string, (event: unknown, ctx: ExtensionContext) => unknown>()
  const sendMessage = vi.fn()
  const ctx = {
    cwd,
    sessionManager: {
      getSessionId: () => sessionId,
    },
  } as unknown as ExtensionContext

  turnSummary({
    on: (name: string, handler: (event: unknown, ctx: ExtensionContext) => unknown) => {
      handlers.set(name, handler)
    },
    sendMessage,
  } as unknown as ExtensionAPI)

  const emit = async (name: string, event: object = {}) => handlers.get(name)?.(event, ctx)

  return { emit, sendMessage }
}

describe("turn-summary", () => {
  it("纯聊天或只读工具回合静默不发卡片", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-empty-")
    const h = harness(cwd)

    await h.emit("agent_start")
    await h.emit("tool_result", { toolName: "read", input: { path: "a.ts" }, isError: false })
    await h.emit("tool_result", { toolName: BOARD_READ_TOOL, input: {}, isError: false })
    await h.emit("tool_result", { toolName: BOARD_VIEW_TOOL, input: {}, isError: false })
    await h.emit("tool_result", { toolName: "bash", input: { command: "touch x" }, isError: false })
    await h.emit("tool_result", { toolName: "write", input: { path: "fail.ts" }, isError: true })
    await h.emit("agent_end")

    expect(h.sendMessage).not.toHaveBeenCalled()
  })

  it("单轮多文件 edit/write 去重，并在非 Git 目录静默降级为 0/0", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-nongit-")
    await writeFile(join(cwd, "a.ts"), "export const a = 1\n")
    await writeFile(join(cwd, "flow.mmd"), "flowchart LR\n  A-->B\n")
    const h = harness(cwd)

    await h.emit("agent_start")
    await h.emit("tool_result", { toolName: "edit", input: { path: "a.ts" }, isError: false })
    await h.emit("tool_result", {
      toolName: "write",
      input: { path: join(cwd, "a.ts") },
      isError: false,
    })
    await h.emit("tool_result", { toolName: "write", input: { path: "flow.mmd" }, isError: false })
    await h.emit("agent_end")

    expect(h.sendMessage).toHaveBeenCalledTimes(1)
    const [message, options] = h.sendMessage.mock.calls[0]!
    expect(options).toEqual({ triggerTurn: false })
    expect(message).toMatchObject({
      customType: "turn-summary",
      display: true,
      details: {
        piggyUi: {
          version: 1,
          kind: "diff_summary",
          title: "本轮产物",
          files: [
            { path: "a.ts", add: 0, del: 0 },
            { path: "flow.mmd", add: 0, del: 0 },
          ],
        },
      },
    })
    expect(message.details.piggyUi.artifacts).toBeUndefined()
  })

  it("Git 仓库内补充已跟踪 diff 与未跟踪文件行数", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-git-")
    execFileSync("git", ["init"], { cwd, windowsHide: true })
    execFileSync("git", ["config", "user.email", "test@example.com"], { cwd, windowsHide: true })
    execFileSync("git", ["config", "user.name", "Test"], { cwd, windowsHide: true })
    await writeFile(join(cwd, "tracked.ts"), "line1\nline2\n")
    execFileSync("git", ["add", "tracked.ts"], { cwd, windowsHide: true })
    execFileSync("git", ["commit", "-m", "init"], { cwd, windowsHide: true })
    await writeFile(join(cwd, "tracked.ts"), "line1\nline2-mod\nline3\n")
    await writeFile(join(cwd, "new.ts"), "a\nb\nc\n")

    const h = harness(cwd)
    await h.emit("agent_start")
    await h.emit("tool_result", { toolName: "edit", input: { path: "tracked.ts" }, isError: false })
    await h.emit("tool_result", { toolName: "write", input: { path: "new.ts" }, isError: false })
    await h.emit("agent_end")

    expect(h.sendMessage).toHaveBeenCalledTimes(1)
    expect(h.sendMessage.mock.calls[0]![0].details.piggyUi.files).toEqual([
      { path: "tracked.ts", add: 2, del: 1 },
      { path: "new.ts", add: 3, del: 0 },
    ])
  })

  it("Git 仓库内已暂存或本轮已提交的文件仍统计真实增删行数", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-committed-")
    execFileSync("git", ["init"], { cwd, windowsHide: true })
    execFileSync("git", ["config", "user.email", "test@example.com"], { cwd, windowsHide: true })
    execFileSync("git", ["config", "user.name", "Test"], { cwd, windowsHide: true })
    await writeFile(join(cwd, "a.md"), "old1\nold2\n")
    await writeFile(join(cwd, "b.md"), "keep\n")
    execFileSync("git", ["add", "a.md", "b.md"], { cwd, windowsHide: true })
    execFileSync("git", ["commit", "-m", "init"], { cwd, windowsHide: true })

    const h = harness(cwd)
    await h.emit("agent_start")
    await writeFile(join(cwd, "a.md"), "old1\nnew2\nnew3\n")
    await writeFile(join(cwd, "b.md"), "keep\nadded\n")
    await writeFile(join(cwd, "c.mjs"), "console.log(1)\nconsole.log(2)\n")
    execFileSync("git", ["add", "a.md", "c.mjs"], { cwd, windowsHide: true })
    execFileSync("git", ["commit", "-m", "turn changes"], { cwd, windowsHide: true })
    execFileSync("git", ["add", "b.md"], { cwd, windowsHide: true })

    await h.emit("tool_result", { toolName: "edit", input: { path: "a.md" }, isError: false })
    await h.emit("tool_result", { toolName: "edit", input: { path: "b.md" }, isError: false })
    await h.emit("tool_result", { toolName: "write", input: { path: "c.mjs" }, isError: false })
    await h.emit("agent_end")

    expect(h.sendMessage).toHaveBeenCalledTimes(1)
    expect(h.sendMessage.mock.calls[0]![0].details.piggyUi.files).toEqual([
      { path: "a.md", add: 2, del: 1 },
      { path: "b.md", add: 1, del: 0 },
      { path: "c.mjs", add: 2, del: 0 },
    ])
  })

  it("无 HEAD 的新建仓库暂存新文件也统计新增行数", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-unborn-")
    execFileSync("git", ["init"], { cwd, windowsHide: true })
    const h = harness(cwd)
    await h.emit("agent_start")
    await writeFile(join(cwd, "first.ts"), "x\ny\nz\n")
    execFileSync("git", ["add", "first.ts"], { cwd, windowsHide: true })
    await h.emit("tool_result", { toolName: "write", input: { path: "first.ts" }, isError: false })
    await h.emit("agent_end")

    expect(h.sendMessage).toHaveBeenCalledTimes(1)
    expect(h.sendMessage.mock.calls[0]![0].details.piggyUi.files).toEqual([
      { path: "first.ts", add: 3, del: 0 },
    ])
  })

  it("收集并去重 generate_images 图片与画板写入产物", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-artifacts-")
    const imgPath = join(cwd, "out", "hero.png")
    const h = harness(cwd, "sess-board-1")

    await h.emit("agent_start")
    await h.emit("tool_result", {
      toolName: GENERATE_IMAGES_TOOL,
      input: {},
      details: {
        subject: {
          images: [
            { path: imgPath, mimeType: "image/png" },
            { path: "out/hero.png", mimeType: "image/png" },
            { path: "out/detail.png", mimeType: "image/png" },
          ],
        },
      },
      isError: false,
    })
    await h.emit("tool_result", { toolName: BOARD_ADD_TOOL, input: {}, isError: false })
    await h.emit("tool_result", { toolName: BOARD_UPDATE_TOOL, input: {}, isError: false })
    await h.emit("agent_end")

    expect(h.sendMessage).toHaveBeenCalledTimes(1)
    expect(h.sendMessage.mock.calls[0]![0].details.piggyUi).toEqual({
      version: 1,
      kind: "diff_summary",
      title: "本轮产物",
      files: [],
      artifacts: [
        { kind: "image", label: "hero.png", target: "out/hero.png" },
        { kind: "image", label: "detail.png", target: "out/detail.png" },
        { kind: "board", label: "会话画板", target: "sess-board-1" },
      ],
    })
  })

  it("下一轮开始会清空上一轮记录，避免串轮", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-reset-")
    const h = harness(cwd)

    await h.emit("agent_start")
    await h.emit("tool_result", { toolName: "write", input: { path: "old.ts" }, isError: false })
    await h.emit("agent_start")
    await h.emit("agent_end")

    expect(h.sendMessage).not.toHaveBeenCalled()
  })

  it("收集 codemode 内的 MCP 生图路径、文件与画板调用，自查截图不算产物", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-codemode-")
    const tempShot = join(tmpdir(), "pi-codemode-edcd6a066e9706de.png")
    const h = harness(cwd, "sess-cm-1")

    await h.emit("agent_start")
    await h.emit("tool_result", {
      toolName: "read",
      input: { path: "existing.png" },
      content: [{ type: "text", text: `[Image saved to ${tempShot} (image/png, 10KB)]` }],
      isError: false,
    })
    await h.emit("tool_result", {
      toolName: "codemode",
      input: { code: "..." },
      details: {
        calls: [
          {
            id: "c1",
            name: "mcp__magpie__chrome_devtools__take_screenshot",
            args: '{"pageId":2}',
            status: "ok",
          },
        ],
      },
      content: [
        { type: "text", text: "Script completed\nOutput:\n" },
        { type: "text", text: `[Image saved to ${tempShot} (image/png, 886.4KB)]` },
        { type: "image", mimeType: "image/png", data: "AAAA" },
      ],
      isError: false,
    })
    await h.emit("tool_result", {
      toolName: "codemode",
      input: { code: "..." },
      details: {
        calls: [
          {
            id: "c2",
            name: "mcp__magpie__magpie_image__generate_image",
            args: '{"prompt":"tree"}',
            status: "ok",
          },
          {
            id: "c3",
            name: "write",
            args: '{"path":"index.html"}',
            status: "ok",
          },
          {
            id: "c4",
            name: BOARD_ADD_TOOL,
            args: "{}",
            status: "ok",
          },
        ],
      },
      content: [
        {
          type: "text",
          text: '{"saved":"generated-images/wish-tree.png","url":"https://example.com/ignore.png"}',
        },
      ],
      isError: false,
    })
    await h.emit("tool_result", {
      toolName: "codemode",
      input: { code: "..." },
      details: {
        calls: [
          {
            id: "c5",
            name: "mcp__magpie__chrome_devtools__take_screenshot",
            args: '{"pageId":2}',
            status: "ok",
          },
        ],
      },
      content: [
        {
          type: "text",
          text: '{"shot":{"content":[{"type":"text","text":"Error: Access denied: path \\"C:/tmp/shot-hero.png\\""}]}}',
        },
      ],
      isError: false,
    })
    await h.emit("agent_end")

    expect(h.sendMessage).toHaveBeenCalledTimes(1)
    expect(h.sendMessage.mock.calls[0]![0].details.piggyUi).toEqual({
      version: 1,
      kind: "diff_summary",
      title: "本轮产物",
      files: [{ path: "index.html", add: 0, del: 0 }],
      artifacts: [
        {
          kind: "image",
          label: "wish-tree.png",
          target: "generated-images/wish-tree.png",
        },
        {
          kind: "board",
          label: "会话画板",
          target: "sess-cm-1",
        },
      ],
    })
  })

  it("生图结果解析与桌面端共用同一份样例", async () => {
    const cwd = await makeTempDir("piggy-turn-summary-images-")
    const cases = JSON.parse(
      await readFile(new URL("./fixtures/generated-images.json", import.meta.url), "utf8"),
    ) as { name: string; output: string; files: string[] }[]

    for (const { name, output, files, ...event } of cases) {
      const h = harness(cwd)
      await h.emit("agent_start")
      await h.emit("tool_result", {
        ...event,
        content: [{ type: "text", text: output }],
        isError: false,
      })
      await h.emit("agent_end")
      const artifacts = h.sendMessage.mock.calls[0]?.[0].details.piggyUi.artifacts ?? []
      expect(
        artifacts.map((item: { target: string }) => item.target),
        name,
      ).toEqual(files.map((file) => file.replaceAll("\\", "/")))
    }
  })
})
