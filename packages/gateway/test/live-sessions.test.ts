import type { ServerEvent, SessionSnapshot } from "@piggy/protocol"
import { describe, expect, it, vi } from "vitest"
import type { SessionRuntimeEvent } from "../src/core/runtime-types.js"
import { LiveSessions, type ClientConnection } from "../src/server/live-sessions.js"

function fakeRuntime(phase: SessionSnapshot["phase"], id = "s-1") {
  let current = phase
  let queued = false
  const listeners = new Set<(event: SessionRuntimeEvent) => void>()
  return {
    emit(event: SessionRuntimeEvent) {
      for (const listener of listeners) listener(event)
    },
    runtime: {
      snapshot: () => ({ ...snapshot(id), phase: current }),
      history: vi.fn((_after?: string) => ({
        items: [],
        hasMore: false,
        externalTurn: false,
      })),
      getPhase: () => current,
      sync: vi.fn(async () => true),
      subscribe: (listener: (event: SessionRuntimeEvent) => void) => {
        listeners.add(listener)
        return () => listeners.delete(listener)
      },
      extensionDialogs: () => [],
      hasRunningTasks: () => false,
      hasQueuedMessages: () => queued,
      dispose: vi.fn(async () => {}),
    },
    setPhase(next: SessionSnapshot["phase"]) {
      current = next
    },
    setQueued(next: boolean) {
      queued = next
    },
  }
}

const watchSession = () => ({ stop: () => {}, ready: Promise.resolve() })
const occupy = () => {}

function snapshot(id: string): SessionSnapshot {
  return {
    id,
    cwd: "C:\\work",
    createdAt: 1,
    updatedAt: 1,
    phase: "idle",
    revision: 1,
    transcript: [],
    queue: [],
    tasks: [],
    notices: [],
    model: { provider: "test", id: "test-model" },
    thinkingLevel: "off",
    attached: false,
    locked: false,
  }
}

function connection(): ClientConnection {
  return { sessionIds: new Set(), closed: false, send: vi.fn() }
}

describe("LiveSessions.evict", () => {
  it("空闲且未连接的会话可驱逐，运行中或仍连接的会话返回可读错误", async () => {
    const fake = fakeRuntime("retry")
    const live = new LiveSessions({
      service: { openSession: async () => fake.runtime, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })
    const client = connection()

    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    await expect(live.evict("s-1")).rejects.toThrow("会话正在使用中")

    await live.execute(client, { command: "detach_session", sessionId: "s-1" })
    await expect(live.evict("s-1")).rejects.toThrow("会话正在使用中")

    fake.setPhase("idle")
    await live.evict("s-1")
    expect(fake.runtime.dispose).toHaveBeenCalledTimes(1)
  })
})

describe("LiveSessions 空闲保留", () => {
  it("断开后的空闲会话先保留，超过上限才释放最早的，重连不重新打开", async () => {
    const fakes = new Map<string, ReturnType<typeof fakeRuntime>>()
    const openSession = vi.fn(async (id: string) => {
      const fake = fakeRuntime("idle", id)
      fakes.set(id, fake)
      return fake.runtime
    })
    const live = new LiveSessions({
      service: { openSession, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })
    const client = connection()
    const ids = ["s-1", "s-2", "s-3", "s-4", "s-5", "s-6"]

    for (const sessionId of ids.slice(0, 5)) {
      await live.execute(client, { command: "attach_session", sessionId })
      await live.execute(client, { command: "detach_session", sessionId })
    }
    for (const sessionId of ids.slice(0, 5))
      expect(fakes.get(sessionId)!.runtime.dispose).not.toHaveBeenCalled()

    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    await live.execute(client, { command: "detach_session", sessionId: "s-1" })
    expect(openSession).toHaveBeenCalledTimes(5)

    await live.execute(client, { command: "attach_session", sessionId: "s-6" })
    await live.execute(client, { command: "detach_session", sessionId: "s-6" })

    expect(fakes.get("s-2")!.runtime.dispose).toHaveBeenCalledTimes(1)
    for (const sessionId of ["s-1", "s-3", "s-4", "s-5", "s-6"])
      expect(fakes.get(sessionId)!.runtime.dispose).not.toHaveBeenCalled()

    await live.evict("s-1")
    expect(fakes.get("s-1")!.runtime.dispose).toHaveBeenCalledTimes(1)
  })
})

describe("LiveSessions 外部改动", () => {
  it("运行时让出会话后断开所有连接并退回排队草稿，下次挂载重新打开", async () => {
    const fake = fakeRuntime("turn")
    const openSession = vi.fn(async () => fake.runtime)
    const live = new LiveSessions({
      service: { openSession, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })
    const client = connection()
    const restored = { text: "排队的话", attachments: [] }

    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    fake.emit({ type: "released", interrupted: true, done: Promise.resolve(restored) })
    await vi.waitFor(() =>
      expect(client.send).toHaveBeenLastCalledWith({
        type: "event",
        event: { type: "session_released", sessionId: "s-1", interrupted: true, restored },
      }),
    )
    expect(live.runningSessions()).toEqual({})
    await expect(
      live.execute(client, { command: "prompt", sessionId: "s-1", message: "x" }),
    ).rejects.toThrow("appended elsewhere")
    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    expect(openSession).toHaveBeenCalledTimes(2)
  })

  it("让出途中和让出之后，原来的连接都收到 session_changed_elsewhere；重新挂载或离开后不再算", async () => {
    const fake = fakeRuntime("idle")
    const live = new LiveSessions({
      service: { openSession: async () => fake.runtime, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })
    const client = connection()
    const stranger = connection()
    const attach = () => live.execute(client, { command: "attach_session", sessionId: "s-1" })
    const prompt = (from: ClientConnection) =>
      live.execute(from, { command: "prompt", sessionId: "s-1", message: "接着说" })
    let finish = () => {}
    const done = new Promise<undefined>((resolve) => {
      finish = () => resolve(undefined)
    })

    await attach()
    fake.emit({ type: "released", interrupted: false, done })
    await expect(prompt(client)).rejects.toMatchObject({ code: "session_changed_elsewhere" })

    finish()
    await vi.waitFor(() =>
      expect(client.send).toHaveBeenCalledWith(
        expect.objectContaining({ event: expect.objectContaining({ type: "session_released" }) }),
      ),
    )
    await expect(prompt(client)).rejects.toMatchObject({ code: "session_changed_elsewhere" })
    await expect(prompt(stranger)).rejects.toMatchObject({ code: "invalid_request" })

    await attach()
    await live.execute(client, { command: "detach_session", sessionId: "s-1" })
    await expect(prompt(client)).rejects.toMatchObject({ code: "invalid_request" })
  })
})

describe("LiveSessions 历史基线", () => {
  function setup() {
    const fake = fakeRuntime("turn")
    const live = new LiveSessions({
      service: { openSession: async () => fake.runtime, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })
    return { fake, live, client: connection() }
  }

  const sent = (client: ClientConnection) =>
    vi
      .mocked(client.send)
      .mock.calls.map(([message]) => (message.type === "event" ? message.event.type : message.type))

  it("attach 先推带锚点的历史基线，再推快照", async () => {
    const { fake, live, client } = setup()

    await live.execute(client, { command: "attach_session", sessionId: "s-1", after: "2:u2" })

    expect(fake.runtime.history).toHaveBeenCalledWith("2:u2")
    expect(sent(client)).toEqual(["session_history", "session_snapshot"])
  })

  it("sync_history 只对已 attach 的连接按序补一条基线", async () => {
    const { fake, live, client } = setup()

    await expect(
      live.execute(client, { command: "sync_history", sessionId: "s-1" }),
    ).rejects.toThrow("not attached")

    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    vi.mocked(client.send).mockClear()
    await live.execute(client, { command: "sync_history", sessionId: "s-1", after: "3:u3" })

    expect(fake.runtime.history).toHaveBeenLastCalledWith("3:u3")
    expect(sent(client)).toEqual(["session_history"])
  })

  it("空闲会话文件被外部追加时 sync_history 释放运行时并报错，让客户端改读磁盘", async () => {
    const { fake, live, client } = setup()

    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    fake.setPhase("idle")
    fake.runtime.sync.mockResolvedValueOnce(false)
    vi.mocked(client.send).mockClear()

    await expect(
      live.execute(client, { command: "sync_history", sessionId: "s-1" }),
    ).rejects.toThrow("appended elsewhere")
    expect(sent(client)).toEqual([])
  })
})

describe("LiveSessions 占用判断", () => {
  it("断开后仍在运行或有排队消息时算占用，都没有才算空闲", async () => {
    const fake = fakeRuntime("turn")
    const live = new LiveSessions({
      service: { openSession: async () => fake.runtime, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })
    const client = connection()

    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    await live.disconnect(client)
    expect(live.hasWork()).toBe(true)

    fake.setQueued(true)
    fake.setPhase("idle")
    expect(live.hasWork()).toBe(true)

    fake.setQueued(false)
    expect(live.hasWork()).toBe(false)
  })

  it("只是有人打开着会话不算有任务", async () => {
    const live = new LiveSessions({
      service: {
        openSession: async () => fakeRuntime("idle").runtime,
        watchSession,
        occupy,
      } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })

    await live.execute(connection(), { command: "attach_session", sessionId: "s-1" })
    expect(live.hasWork()).toBe(false)
  })
})

describe("LiveSessions 运行状态", () => {
  function setup() {
    const fake = fakeRuntime("idle")
    const events: string[] = []
    const broadcastEvent = vi.fn((event: ServerEvent) => {
      if (event.type === "session_running_changed")
        events.push(event.runningSince === undefined ? "ended" : "started")
    })
    const live = new LiveSessions({
      service: { openSession: async () => fake.runtime, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent,
      reportError: vi.fn(),
      isClosing: () => false,
    })
    const client: ClientConnection = {
      ...connection(),
      send: (message) => {
        if (message.type === "event" && message.event.type === "session_snapshot")
          events.push(message.event.snapshot.phase)
      },
    }
    return { fake, live, client, events }
  }

  it("开始先于首个运行快照，结束晚于空闲快照，期间不重复广播", async () => {
    const { fake, live, client, events } = setup()

    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    fake.setPhase("turn")
    fake.emit({ type: "snapshot" })
    await vi.waitFor(() => expect(events).toEqual(["idle", "started", "turn"]))
    fake.emit({ type: "snapshot" })
    await vi.waitFor(() => expect(events).toHaveLength(4))
    expect(live.runningSessions()).toEqual({ "s-1": expect.any(Number) })

    fake.setPhase("idle")
    fake.emit({ type: "snapshot" })
    await vi.waitFor(() =>
      expect(events).toEqual(["idle", "started", "turn", "turn", "idle", "ended"]),
    )
    expect(live.runningSessions()).toEqual({})
  })

  it("没有连接的会话也报告结束，运行时让出时立即清除", async () => {
    const { fake, live, client, events } = setup()

    fake.setPhase("turn")
    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    await live.execute(client, { command: "detach_session", sessionId: "s-1" })
    fake.setPhase("idle")
    fake.emit({ type: "snapshot" })
    await vi.waitFor(() => expect(events.at(-1)).toBe("ended"))

    fake.setPhase("turn")
    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    fake.emit({ type: "released", interrupted: true, done: Promise.resolve(undefined) })
    await vi.waitFor(() => expect(events.at(-1)).toBe("ended"))
    expect(live.runningSessions()).toEqual({})
  })
})

describe("LiveSessions 幂等提交", () => {
  async function setup() {
    const fake = fakeRuntime("idle")
    const sends = { prompt: vi.fn(async () => {}), steer: vi.fn(async () => {}) }
    const followUp = vi.fn(async () => {})
    Object.assign(fake.runtime, sends, { followUp })
    const live = new LiveSessions({
      service: { openSession: async () => fake.runtime, watchSession, occupy } as never,
      broadcastServerSnapshot: vi.fn(),
      broadcastEvent: vi.fn(),
      reportError: vi.fn(),
      isClosing: () => false,
    })
    const client = connection()
    await live.execute(client, { command: "attach_session", sessionId: "s-1" })
    return { live, client, prompt: sends.prompt, steer: sends.steer, followUp }
  }

  const message = { sessionId: "s-1", message: "x", attachmentBatch: "b" }

  it("断线后从新连接重发执行中的 prompt：等同一次执行，附件只消费一次", async () => {
    const { live, client, prompt } = await setup()
    let finish = () => {}
    prompt.mockImplementation(() => new Promise<void>((resolve) => (finish = resolve)))
    const command = { command: "prompt", ...message, requestId: "r-1" } as const
    const first = live.execute(client, command)
    await live.disconnect(client)
    const next = connection()

    await expect(live.execute(next, command)).rejects.toThrow("not attached")
    await live.execute(next, { command: "attach_session", sessionId: "s-1" })
    const second = live.execute(next, command)
    await vi.waitFor(() => expect(prompt).toHaveBeenCalledTimes(1))
    finish()

    expect(await first).toMatchObject({ command: "prompt" })
    expect(await second).toMatchObject({ command: "prompt", session: { attached: true } })
    await live.execute(next, command)
    expect(prompt).toHaveBeenCalledTimes(1)
  })

  it("steer 与 follow_up 同样去重，重发换了命令也算同一次，新 requestId 正常执行", async () => {
    const { live, client, prompt, steer, followUp } = await setup()

    for (const requestId of ["r-1", "r-1", "r-2"])
      await live.execute(client, { command: "steer", ...message, requestId })
    for (const requestId of ["r-3", "r-3", "r-4"])
      await live.execute(client, { command: "follow_up", ...message, requestId })
    await live.execute(client, { command: "prompt", ...message, requestId: "r-1" })

    expect(steer).toHaveBeenCalledTimes(2)
    expect(followUp).toHaveBeenCalledTimes(2)
    expect(prompt).not.toHaveBeenCalled()
  })
})
