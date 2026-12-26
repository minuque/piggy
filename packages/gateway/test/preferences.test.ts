import { mkdir, mkdtemp, readFile, readdir, rename, rm, writeFile } from "node:fs/promises"
import { homedir, tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { defaultPiggyHome } from "@piggy/environment"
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
const DEFAULT_BODY = {
  theme: "auto",
  lightTheme: "piggy-light",
  darkTheme: "piggy-dark",
  palette: "piggy",
  codeTheme: "github",
  uiFont: "Geist",
  uiSize: 14,
  markdownFont: "Geist",
  markdownSize: 14,
  markdownLineHeight: 1.7,
  codeFont: "Geist Mono",
  codeSize: 13,
  contrast: 100,
  locale: "zh-CN",
  chatMaxWidth: 768,
  notify: true,
  notifyComplete: true,
  notifyInput: true,
  notifyError: true,
  notifySound: true,
  notifyVolume: 60,
  notifyCompleteSound: "zeron-done",
  notifyInputSound: "rise",
  notifyErrorSound: "error-low",
  notifySessionPosition: "top-right",
  notifyToastPosition: "top-center",
  composerRichText: true,
  glass: true,
  userName: "",
  userAvatar: "",
  onboarded: false,
  clickSound: true,
  favoriteModels: [],
  railLayout: { closed: [], hidden: [] },
  sidebarMode: "folders",
  sidebarWorkingShelf: true,
  showMetrics: false,
  projectIcons: {},
  pinnedProjects: [],
  sidebarProjectFilter: [],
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

describe("defaultPiggyHome", () => {
  it("默认落到 ~/.piggy，设置 PIGGY_HOME 后以它为根", () => {
    const custom = join(tmpdir(), "piggy-home-custom")

    expect(defaultPiggyHome({})).toBe(join(homedir(), ".piggy"))
    expect(defaultPiggyHome({ PIGGY_HOME: custom })).toBe(resolve(custom))
    expect(defaultPiggyHome({ PIGGY_HOME: "   " })).toBe(join(homedir(), ".piggy"))
  })
})

describe("preferences 接口", () => {
  it("文件不存在时返回默认值与 exists: false", async () => {
    const { base, piggyHome } = await startGateway()
    const response = await request(base, "/api/v1/platform/preferences")

    expect(response.status).toBe(200)
    expect(await response.json()).toEqual({
      preferences: DEFAULT_BODY,
      exists: false,
      file: join(piggyHome, "preferences.json"),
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
    const file = join(piggyHome, "preferences.json")
    const unknown = await request(base, "/api/v1/platform/preferences", "PATCH", { nope: 1 })

    expect(unknown.status).toBe(400)
    expect(((await unknown.json()) as { code: string }).code).toBe("INVALID_REQUEST")

    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { theme: "blue" })).status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { lightTheme: "ember" }))
        .status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { darkTheme: "sky" })).status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { uiSize: 17 })).status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { codeSize: 17 })).status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { markdownSize: 21 })).status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { markdownLineHeight: 2.5 }))
        .status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { chatMaxWidth: 700 })).status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { contrast: 42 })).status,
    ).toBe(400)
    expect(
      (await request(base, "/api/v1/platform/preferences", "PATCH", { showMetrics: "yes" })).status,
    ).toBe(400)

    for (const userAvatar of [
      "https://example.com/a.png",
      "data:image/svg+xml;base64,PHN2Zz4=",
      `data:image/png;base64,${"A".repeat(256 * 1024)}`,
    ]) {
      expect(
        (await request(base, "/api/v1/platform/preferences", "PATCH", { userAvatar })).status,
      ).toBe(400)
    }

    for (const projectIcons of [
      "invalid",
      { "/tmp/p": { kind: "glyph", glyph: "bad icon", color: "#10b981" } },
      { "/tmp/p": { kind: "glyph", glyph: "monitor", color: "green" } },
      { "/tmp/p": { kind: "image", dataUrl: "https://example.com/a.png" } },
    ]) {
      expect(
        (await request(base, "/api/v1/platform/preferences", "PATCH", { projectIcons })).status,
      ).toBe(400)
    }

    for (const pinnedProjects of ["invalid", [123]]) {
      expect(
        (await request(base, "/api/v1/platform/preferences", "PATCH", { pinnedProjects })).status,
      ).toBe(400)
    }

    for (const sidebarProjectFilter of ["invalid", [123], null]) {
      expect(
        (
          await request(base, "/api/v1/platform/preferences", "PATCH", {
            sidebarProjectFilter,
          })
        ).status,
      ).toBe(400)
    }
    await expect(readFile(file, "utf8")).rejects.toMatchObject({ code: "ENOENT" })
  })

  it("showMetrics 可开关，默认关闭", async () => {
    const { base } = await startGateway()

    expect((await patchPreferences(base, { showMetrics: true })).showMetrics).toBe(true)
    expect((await patchPreferences(base, { showMetrics: false })).showMetrics).toBe(false)
  })

  it("pinnedProjects 规范化去重并保持置顶顺序", async () => {
    const { base } = await startGateway()
    const pinned = await patchPreferences(base, {
      pinnedProjects: ["/tmp/proj-b", "/tmp/proj-a", "/tmp/proj-b", "   "],
    })

    expect(pinned.pinnedProjects).toHaveLength(2)
    expect(pinned.pinnedProjects[0]).toMatch(/proj-b$/i)
    expect(pinned.pinnedProjects[1]).toMatch(/proj-a$/i)
  })

  it("sidebarProjectFilter 规范化去重，空数组表示不过滤", async () => {
    const { base } = await startGateway()
    const filtered = await patchPreferences(base, {
      sidebarProjectFilter: ["/tmp/proj-b", "/tmp/proj-a", "/tmp/proj-b", "   "],
    })

    expect(filtered.sidebarProjectFilter).toHaveLength(2)
    expect(filtered.sidebarProjectFilter[0]).toMatch(/proj-b$/i)
    expect(filtered.sidebarProjectFilter[1]).toMatch(/proj-a$/i)

    const cleared = await patchPreferences(base, { sidebarProjectFilter: [] })
    expect(cleared.sidebarProjectFilter).toEqual([])
  })

  it("通知音量、提示音与互斥位置校验生效", async () => {
    const { base, piggyHome } = await startGateway()
    const updated = await patchPreferences(base, {
      notifySound: false,
      notifyVolume: 45,
      notifyCompleteSound: "rise",
      notifyInputSound: "chime",
      notifyErrorSound: "error-low",
      notifySessionPosition: "bottom-right",
    })

    expect(updated.notifySound).toBe(false)
    expect(updated.notifyVolume).toBe(45)
    expect(updated.notifyCompleteSound).toBe("rise")
    expect(updated.notifyInputSound).toBe("chime")
    expect(updated.notifyErrorSound).toBe("error-low")
    expect(updated.notifySessionPosition).toBe("bottom-right")
    expect(updated.notifyToastPosition).toBe("top-center")

    const collideToast = await request(base, "/api/v1/platform/preferences", "PATCH", {
      notifyToastPosition: "bottom-right",
    })
    expect(collideToast.status).toBe(400)

    const collideSame = await request(base, "/api/v1/platform/preferences", "PATCH", {
      notifySessionPosition: "bottom-left",
      notifyToastPosition: "bottom-left",
    })
    expect(collideSame.status).toBe(400)

    const badVolume = await request(base, "/api/v1/platform/preferences", "PATCH", {
      notifyVolume: 73,
    })
    expect(badVolume.status).toBe(400)

    const badSound = await request(base, "/api/v1/platform/preferences", "PATCH", {
      notifyCompleteSound: "unknown-chime",
    })
    expect(badSound.status).toBe(400)

    const swapped = await patchPreferences(base, {
      notifySessionPosition: "top-center",
      notifyToastPosition: "bottom-right",
    })
    expect(swapped.notifySessionPosition).toBe("top-center")
    expect(swapped.notifyToastPosition).toBe("bottom-right")

    const file = join(piggyHome, "preferences.json")
    await writeFile(
      file,
      JSON.stringify({
        notifySessionPosition: "top-center",
        notifyToastPosition: "top-center",
      }),
    )
    const repaired = (await (await request(base, "/api/v1/platform/preferences")).json()) as {
      preferences: UserPreferences
    }
    expect(repaired.preferences.notifySessionPosition).toBe("top-center")
    expect(repaired.preferences.notifyToastPosition).toBe("top-right")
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

  it("客户端 A 写入后客户端 B 收到 preferences_changed", async () => {
    const { base, port } = await startGateway()
    const first = await connect(port)
    const second = await connect(port)

    await patchPreferences(base, { chatMaxWidth: 1024 })

    expect(preferencesOf(await first.next(isPreferenceEvent)).chatMaxWidth).toBe(1024)
    expect(preferencesOf(await second.next(isPreferenceEvent)).chatMaxWidth).toBe(1024)
    first.close()
    second.close()
  })
})
