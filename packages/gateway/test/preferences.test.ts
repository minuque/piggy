import { mkdir, mkdtemp, readFile, readdir, rename, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { ClientMessage, ServerMessage, UserPreferences } from "@piggy/protocol"
import { afterEach, describe, expect, it } from "vitest"
import { WebSocket } from "ws"

import Gateway from "../src/index.js"
import type { DirectoryPort } from "../src/infra/directory.js"

const runtime = {
  getAvailable: async () => [],
  hasConfiguredAuth: () => false,
  getModel: () => undefined,
}
const directoryPort: DirectoryPort = {
  async validateDirectory(path) {
    return path
  },
}
let gateway: Gateway | undefined
let root: string | undefined
const sockets: WebSocket[] = []

afterEach(async () => {
  for (const socket of sockets.splice(0)) socket.close()
  await gateway?.stop()
  gateway = undefined

  if (root) await rm(root, { recursive: true, force: true, maxRetries: 5 })
  root = undefined
})

async function startGateway() {
  root = await mkdtemp(join(tmpdir(), "piggy-preferences-"))
  const sessionDir = join(root, "sessions")
  const piggyHome = join(root, "piggy-home")

  await mkdir(sessionDir)
  gateway = new Gateway({
    platformPort: directoryPort,
    createRuntime: async () => runtime as never,
    createSession: (async () => {
      throw new Error("unexpected createSession")
    }) as never,
    sessionDir,
    piggyHome,
  })
  const port = await gateway.start()
  return { base: `http://127.0.0.1:${port}`, port, piggyHome }
}

function request(base: string, path: string, method = "GET", body?: unknown): Promise<Response> {
  return fetch(`${base}${path}`, {
    method,
    headers: {
      authorization: gateway?.authorizationHeader() ?? "",
      ...(body === undefined ? {} : { "content-type": "application/json" }),
    },
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  })
}

async function patchPreferences(base: string, body: unknown): Promise<UserPreferences> {
  const response = await request(base, "/api/v1/platform/preferences", "PATCH", body)

  expect(response.status).toBe(200)
  const parsed = (await response.json()) as { preferences: UserPreferences }
  return parsed.preferences
}

const isPreferenceEvent = (message: ServerMessage) =>
  message.type === "event" && message.event.type === "preferences_changed"

function preferencesOf(message: ServerMessage): UserPreferences {
  const event = message.type === "event" ? message.event : undefined

  if (event?.type !== "preferences_changed") throw new Error("not a preferences event")
  return event.preferences
}

interface TestClient {
  next(match: (message: ServerMessage) => boolean, timeoutMs?: number): Promise<ServerMessage>
  take(match: (message: ServerMessage) => boolean): ServerMessage[]
  close(): void
}

async function connect(port: number): Promise<TestClient> {
  const socket = new WebSocket(`ws://127.0.0.1:${port}/api/v1/pi`, {
    headers: { authorization: gateway?.authorizationHeader() ?? "" },
  })
  const inbox: ServerMessage[] = []
  const waiters: Array<() => void> = []

  sockets.push(socket)
  socket.on("message", (data) => {
    inbox.push(JSON.parse(String(data)) as ServerMessage)

    for (const wake of waiters.splice(0)) wake()
  })
  await new Promise((resolveOpen, reject) => socket.once("open", resolveOpen).once("error", reject))

  const take = (match: (message: ServerMessage) => boolean) => {
    const found: ServerMessage[] = []
    const kept: ServerMessage[] = []

    for (const message of inbox.splice(0)) (match(message) ? found : kept).push(message)
    inbox.push(...kept)
    return found
  }

  async function next(
    match: (message: ServerMessage) => boolean,
    timeoutMs = 5000,
  ): Promise<ServerMessage> {
    const deadline = Date.now() + timeoutMs

    for (;;) {
      const index = inbox.findIndex(match)

      if (index >= 0) return inbox.splice(index, 1)[0] as ServerMessage

      const left = deadline - Date.now()

      if (left <= 0) throw new Error("timed out waiting for gateway message")
      await new Promise<void>((resolveWait) => {
        const timer = setTimeout(resolveWait, left)

        waiters.push(() => {
          clearTimeout(timer)
          resolveWait()
        })
      })
    }
  }

  socket.send(JSON.stringify({ type: "hello", version: 1 } satisfies ClientMessage))
  await next((message) => message.type === "hello")
  return { next, take, close: () => socket.close() }
}

const sleep = (ms: number) => new Promise((done) => setTimeout(done, ms))

describe("preferences 接口", () => {
  it("persists the usage view, repairs damaged values and rejects unknown ones", async () => {
    const { base, piggyHome } = await startGateway()
    const usageView = {
      range: "7d",
      chartKind: "bar",
      chartMetric: "cost",
      heatmapMode: "month",
      breakdownTab: "sessions",
      quotaMode: "left",
    }
    expect((await patchPreferences(base, { usageView })).usageView).toEqual(usageView)
    const stored = JSON.parse(await readFile(join(piggyHome, "preferences.json"), "utf-8"))
    expect(stored.usageView).toEqual(usageView)

    const rejected = await request(base, "/api/v1/platform/preferences", "PATCH", {
      usageView: { ...usageView, range: "1y" },
    })
    expect(rejected.status).toBe(400)

    await writeFile(
      join(piggyHome, "preferences.json"),
      JSON.stringify({ ...stored, usageView: { range: "1y", chartKind: "bar" } }),
    )
    const repaired = await request(base, "/api/v1/platform/preferences")
    expect(
      ((await repaired.json()) as { preferences: UserPreferences }).preferences.usageView,
    ).toEqual({
      range: "30d",
      chartKind: "bar",
      chartMetric: "tokens",
      heatmapMode: "week",
      breakdownTab: "models",
      quotaMode: "used",
    })
  })

  it("首次写入的新文件待引导，已有文件缺 onboarded 视为老用户", async () => {
    const { base, piggyHome } = await startGateway()

    expect((await patchPreferences(base, { userName: "小猪" })).onboarded).toBe(false)

    await writeFile(join(piggyHome, "preferences.json"), JSON.stringify({ theme: "dark" }))
    const response = await request(base, "/api/v1/platform/preferences")
    const { preferences } = (await response.json()) as { preferences: UserPreferences }

    expect(preferences.onboarded).toBe(true)
  })

  it("PATCH 原子写入、合并字段并保留磁盘上的未知字段", async () => {
    const { base, piggyHome } = await startGateway()
    const file = join(piggyHome, "preferences.json")

    await writeFile(file, JSON.stringify({ theme: "dark", unknownTop: { keep: true } }))

    const preferences = await patchPreferences(base, {
      locale: "en",
      userName: "  小猪  ",
      userAvatar: "data:image/png;base64,iVBORw0KGgo=",
      onboarded: true,
      favoriteModels: ["anthropic/claude", "invalid", "anthropic/claude"],
      projectIcons: {
        "G:/Demo/Pig": { kind: "glyph", glyph: "monitor", color: "#10b981" },
      },
    })

    expect(preferences.locale).toBe("en")
    expect(preferences.userName).toBe("小猪")
    expect(preferences.userAvatar).toBe("data:image/png;base64,iVBORw0KGgo=")
    expect(preferences.onboarded).toBe(true)
    expect(preferences.favoriteModels).toEqual(["anthropic/claude"])
    expect(Object.values(preferences.projectIcons)).toEqual([
      { kind: "glyph", glyph: "monitor", color: "#10b981" },
    ])
    expect(preferences.theme).toBe("dark")

    const saved = JSON.parse(await readFile(file, "utf8")) as Record<string, unknown>

    expect(saved.unknownTop).toEqual({ keep: true })
    expect(saved.theme).toBe("dark")
    expect(saved.locale).toBe("en")
    expect(saved.userName).toBe("小猪")
    expect((await readdir(piggyHome)).filter((name) => name.endsWith(".tmp"))).toEqual([])
  })

  it("未知字段与非法取值返回 400，且不落盘", async () => {
    const { base, piggyHome } = await startGateway()

    for (const body of [
      { nope: 1 },
      { theme: "blue" },
      { uiSize: 17 },
      { userAvatar: "data:image/svg+xml;base64,PHN2Zz4=" },
      { userAvatar: `data:image/png;base64,${"A".repeat(256 * 1024)}` },
      { projectIcons: { "/tmp/p": { kind: "image", dataUrl: "https://example.com/a.png" } } },
      { pinnedProjects: [123] },
    ]) {
      const response = await request(base, "/api/v1/platform/preferences", "PATCH", body)

      expect(response.status).toBe(400)
    }
    await expect(readFile(join(piggyHome, "preferences.json"), "utf8")).rejects.toMatchObject({
      code: "ENOENT",
    })
  })

  it("侧栏筛选与置顶项目都保留表示对话的空路径，置顶保留原顺序并去重", async () => {
    const { base, piggyHome } = await startGateway()
    const response = await request(base, "/api/v1/platform/preferences", "PATCH", {
      sidebarProjectFilter: ["", ""],
      pinnedProjects: ["/tmp/alpha", "", "   ", "", "/tmp/beta"],
    })

    expect(response.status).toBe(200)
    const saved = JSON.parse(await readFile(join(piggyHome, "preferences.json"), "utf8"))
    expect(saved.sidebarProjectFilter).toEqual([""])
    expect(saved.pinnedProjects).toHaveLength(3)
    expect(saved.pinnedProjects[1]).toBe("")
  })

  it("两个通知位置不能重叠，磁盘上已重叠的读出时修正", async () => {
    const { base, piggyHome } = await startGateway()

    for (const body of [
      { notifyToastPosition: "top-right" },
      { notifySessionPosition: "bottom-left", notifyToastPosition: "bottom-left" },
    ]) {
      const response = await request(base, "/api/v1/platform/preferences", "PATCH", body)

      expect(response.status).toBe(400)
    }

    await writeFile(
      join(piggyHome, "preferences.json"),
      JSON.stringify({ notifySessionPosition: "top-center", notifyToastPosition: "top-center" }),
    )
    const repaired = (await (await request(base, "/api/v1/platform/preferences")).json()) as {
      preferences: UserPreferences
    }
    expect(repaired.preferences.notifySessionPosition).toBe("top-center")
    expect(repaired.preferences.notifyToastPosition).toBe("top-right")
  })

  it("旧文件没有会话通知总开关时按开启处理，关掉后能落盘", async () => {
    const { base, piggyHome } = await startGateway()

    await writeFile(join(piggyHome, "preferences.json"), JSON.stringify({ notify: false }))
    const old = (await (await request(base, "/api/v1/platform/preferences")).json()) as {
      preferences: UserPreferences
    }
    expect(old.preferences.sessionNotify).toBe(true)
    expect(old.preferences.notify).toBe(false)

    expect((await patchPreferences(base, { sessionNotify: false })).sessionNotify).toBe(false)
  })

  it("损坏的 JSON 拒绝覆写并保留原文件", async () => {
    const { base, piggyHome } = await startGateway()
    const file = join(piggyHome, "preferences.json")
    const contents = "{ not json"

    await writeFile(file, contents)

    const response = await request(base, "/api/v1/platform/preferences", "PATCH", {
      theme: "dark",
    })

    expect(response.status).toBe(409)
    expect(((await response.json()) as { code: string }).code).toBe("PREFERENCES_CORRUPTED")
    expect(await readFile(file, "utf8")).toBe(contents)
  })
})

describe("preferences 同步", () => {
  it("自身写入只推送一次，外部原子替换后再推送新值", async () => {
    const { base, port, piggyHome } = await startGateway()
    const file = join(piggyHome, "preferences.json")
    const client = await connect(port)

    await patchPreferences(base, { theme: "dark" })
    expect(preferencesOf(await client.next(isPreferenceEvent)).theme).toBe("dark")

    await sleep(300)
    expect(client.take(isPreferenceEvent)).toEqual([])

    const temp = join(piggyHome, "replace.tmp")

    await writeFile(temp, JSON.stringify({ theme: "light", locale: "en" }))
    await rename(temp, file)

    const external = preferencesOf(await client.next(isPreferenceEvent))

    expect(external.theme).toBe("light")
    expect(external.locale).toBe("en")
    client.close()
  })
})
