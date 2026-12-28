import { existsSync } from "node:fs"
import { mkdir, open as openFile, writeFile } from "node:fs/promises"
import { join } from "node:path"
import type { SessionSnapshot } from "@piggy/protocol"
import { afterAll, beforeAll, expect, it, vi } from "vitest"
import type { PiHostSession } from "../src/domains/session/session-runtime.js"
import { canonicalizePath } from "../src/infra/directory.js"
import { startFauxGateway, type FauxGateway } from "./faux-gateway.js"

let gw: FauxGateway
let origin: string

beforeAll(async () => {
  gw = await startFauxGateway("no-project")
  const { server } = gw.gateway as unknown as { server: { address(): { port: number } } }

  origin = `http://127.0.0.1:${server.address().port}`
})

afterAll(() => gw.stop())

async function open(): Promise<SessionSnapshot> {
  const reply = await gw.request({ command: "create_session", workspace: { access: "write" } })

  if (!reply.ok || !("session" in reply.result)) throw new Error("没有会话")
  return reply.result.session
}

async function post(path: string, body: object) {
  const response = await fetch(`${origin}/api/v1/platform/${path}`, {
    method: "POST",
    headers: {
      authorization: gw.gateway.authorizationHeader(),
      "content-type": "application/json",
    },
    body: JSON.stringify(body),
  })

  return { status: response.status, body: (await response.json()) as Record<string, unknown> }
}

const detach = (sessionId: string) => gw.request({ command: "detach_session", sessionId })
const known = async () => (await gw.service.sessionMetadata()).map(({ id }) => id)

it("无项目会话各用各的目录，不算进任何项目，也能正常发消息", async () => {
  const [first, second] = [await open(), await open()]

  expect(first.cwd).toBe(canonicalizePath(join(gw.root, "home", "scratch", first.id)))
  expect(second.cwd).not.toBe(first.cwd)
  const meta = (await gw.service.sessionMetadata()).find(({ id }) => id === first.id)
  expect(meta).toMatchObject({ ephemeral: true })
  expect(meta).not.toHaveProperty("projectCwd")
  gw.on("随便聊聊", "好")
  await expect(
    gw.request({ command: "prompt", sessionId: first.id, message: "随便聊聊" }),
  ).resolves.toMatchObject({ ok: true })
})

it("目录里有文件时没确认就整批拒删，确认后连目录一起删", async () => {
  const [empty, full] = [await open(), await open()]
  const ids = [empty.id, full.id]

  await mkdir(join(full.cwd, "src"))
  await writeFile(join(full.cwd, "src", "a.txt"), "x")
  await writeFile(join(full.cwd, "b.txt"), "x")
  await Promise.all(ids.map(detach))
  expect((await post("session-removal", { ids })).body).toEqual({
    files: 2,
    folder: full.cwd,
    subagents: 0,
    sideChats: 0,
  })
  const refused = await post("delete-sessions", { ids })
  expect(refused).toMatchObject({ status: 409, body: { code: "SESSION_FILES" } })
  expect(await known()).toEqual(expect.arrayContaining(ids))
  expect(existsSync(join(full.cwd, "b.txt"))).toBe(true)

  await vi.waitFor(async () => {
    const done = await post("delete-sessions", { ids, discardFiles: true })
    expect(done.body.failed).toEqual([])
  })
  expect(await known()).not.toEqual(expect.arrayContaining([full.id]))
  expect(existsSync(empty.cwd)).toBe(false)
  expect(existsSync(full.cwd)).toBe(false)
})

it("分叉还在用同一个目录时保留文件，也不要求确认", async () => {
  const source = await open()

  gw.on("起个头", "好")
  gw.on("继续", "好")
  await gw.request({ command: "prompt", sessionId: source.id, message: "起个头" })
  await vi.waitFor(async () =>
    expect((await gw.service.sessionBranch(source.id)).length).toBeGreaterThan(1),
  )
  await writeFile(join(source.cwd, "a.txt"), "x")
  const fork = await gw.request({ command: "fork_session", sessionId: source.id })
  if (!fork.ok) throw new Error(fork.error.message)
  await detach(source.id)
  expect((await post("session-removal", { ids: [source.id] })).body).toMatchObject({ files: 0 })
  await vi.waitFor(async () =>
    expect((await post("delete-sessions", { ids: [source.id] })).body.failed).toEqual([]),
  )
  expect(existsSync(join(source.cwd, "a.txt"))).toBe(true)
})

it("批量删除时正在用的会话留下并说明原因，其余照删", async () => {
  const [busy, idle] = [await open(), await open()]

  await detach(idle.id)
  const { body } = await post("delete-sessions", { ids: [busy.id, idle.id] })
  expect(body.failed).toEqual([{ id: busy.id, message: expect.any(String) as string }])
  expect(body.deleted).toEqual([idle.id])
  expect(await known()).toContain(busy.id)
})

it("有一个子代理删不掉时，父会话和其他子代理都留下，不拆散一家", async () => {
  const parent = await open()
  const { activeSessions } = gw.service as unknown as {
    activeSessions: Map<string, PiHostSession>
  }
  const spawn = async (name: string) =>
    gw.service.createSubagent(activeSessions.get(parent.id)!, {
      name,
      context: "fresh",
      cwd: parent.cwd,
      model: parent.model,
      thinkingLevel: "off",
    } as never)
  const [busy, idle] = [await spawn("busy"), await spawn("idle")]

  await writeFile(join(parent.cwd, "a.txt"), "x")
  await detach(parent.id)
  await gw.request({ command: "attach_session", sessionId: busy })
  expect((await post("session-removal", { ids: [parent.id] })).body).toEqual({
    files: 1,
    folder: parent.cwd,
    subagents: 2,
    sideChats: 0,
  })
  const { body } = await post("delete-sessions", { ids: [parent.id], discardFiles: true })
  expect(body.deleted).toEqual([])
  expect(body.failed).toEqual([{ id: parent.id, message: expect.any(String) as string }])
  expect(await known()).toEqual(expect.arrayContaining([parent.id, busy, idle]))
  expect(existsSync(join(parent.cwd, "a.txt"))).toBe(true)

  await detach(busy)
  await vi.waitFor(async () =>
    expect(
      (await post("delete-sessions", { ids: [parent.id], discardFiles: true })).body.failed,
    ).toEqual([]),
  )
  expect(existsSync(parent.cwd)).toBe(false)
})

it("删父会话时侧聊跟着删，会话目录不会因为侧聊还在用而留下", async () => {
  const parent = await open()
  const reply = await gw.request({ command: "create_sidechat", sessionId: parent.id })

  if (!reply.ok || reply.result.command !== "create_sidechat") throw new Error("没有侧聊")
  const sideChat = reply.result.metadata.id

  await writeFile(join(parent.cwd, "a.txt"), "x")
  await detach(parent.id)
  expect((await post("session-removal", { ids: [parent.id] })).body).toEqual({
    files: 1,
    folder: parent.cwd,
    subagents: 0,
    sideChats: 1,
  })
  const refused = await post("delete-sessions", { ids: [parent.id], discardFiles: true })
  expect(refused.body).toMatchObject({ deleted: [], failed: [{ id: parent.id }] })
  expect(await known()).toEqual(expect.arrayContaining([parent.id, sideChat]))

  await detach(sideChat)
  await vi.waitFor(async () =>
    expect(
      (await post("delete-sessions", { ids: [parent.id], discardFiles: true })).body.failed,
    ).toEqual([]),
  )
  const left = await known()
  expect(left).not.toContain(parent.id)
  expect(left).not.toContain(sideChat)
  expect(existsSync(parent.cwd)).toBe(false)
})

it("只删侧聊时父会话和目录都留下", async () => {
  const parent = await open()
  const reply = await gw.request({ command: "create_sidechat", sessionId: parent.id })

  if (!reply.ok || reply.result.command !== "create_sidechat") throw new Error("没有侧聊")
  const sideChat = reply.result.metadata.id

  await detach(sideChat)
  await vi.waitFor(async () =>
    expect((await post("delete-sessions", { ids: [sideChat] })).body.deleted).toEqual([sideChat]),
  )
  expect(await known()).toContain(parent.id)
  expect(existsSync(parent.cwd)).toBe(true)
})

it.runIf(process.platform === "win32")(
  "目录里的文件被占用时会话和文件都留下，不能报删除成功",
  async () => {
    const { id, cwd } = await open()

    await writeFile(join(cwd, "a.txt"), "x")
    await writeFile(join(cwd, "locked.txt"), "x")
    await detach(id)
    const lock = await openFile(join(cwd, "locked.txt"), "r+")

    try {
      await vi.waitFor(async () => {
        const { body } = await post("delete-sessions", { ids: [id], discardFiles: true })
        expect(body).toMatchObject({
          deleted: [],
          failed: [{ id, message: expect.stringContaining("in use by another program") as string }],
        })
      })
      expect(await known()).toContain(id)
      expect(existsSync(join(cwd, "a.txt"))).toBe(true)
    } finally {
      await lock.close()
    }

    expect((await post("delete-sessions", { ids: [id], discardFiles: true })).body.failed).toEqual(
      [],
    )
    expect(existsSync(cwd)).toBe(false)
  },
)

it("home 在 Git 仓库里时不显示外层仓库，会话目录自己建的仓库照常显示", async () => {
  const { cwd } = await open()

  await mkdir(join(gw.root, ".git"), { recursive: true })
  expect(gw.service.workspace.showsGit(cwd)).toBe(false)
  await mkdir(join(cwd, ".git"))
  expect(gw.service.workspace.showsGit(cwd)).toBe(true)
  expect(gw.service.workspace.showsGit(gw.workspace)).toBe(true)
})

it("还没有目录的草稿也能拿到技能与提示词", async () => {
  await expect(gw.service.workspaceCommands(undefined)).resolves.toMatchObject({ ready: true })
})
