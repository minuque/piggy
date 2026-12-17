import type { SessionSnapshot } from "@piggy/protocol"
import { describe, expect, it, vi } from "vitest"
import { LiveSessions, type ClientConnection } from "../src/server/live-sessions.js"

function fakeRuntime(phase: SessionSnapshot["phase"]) {
  let current = phase
  return {
    runtime: {
      snapshot: () => ({ ...snapshot("s-1"), phase: current }),
      history: vi.fn((_after?: string) => ({
        items: [],
        timings: [],
        hasMore: false,
        externalTurn: false,
      })),
      getPhase: () => current,
      releaseIfAppended: vi.fn(async () => false),
      subscribe: () => () => {},
      extensionDialogs: () => [],
      hasRunningTasks: () => false,
      dispose: vi.fn(async () => {}),
    },
    setPhase(next: SessionSnapshot["phase"]) {
      current = next
    },
  }
}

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
      service: { openSession: async () => fake.runtime } as never,
      broadcastServerSnapshot: vi.fn(),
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

describe("LiveSessions 历史基线", () => {
  function setup() {
    const fake = fakeRuntime("turn")
    const live = new LiveSessions({
      service: { openSession: async () => fake.runtime } as never,
      broadcastServerSnapshot: vi.fn(),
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
    fake.runtime.releaseIfAppended.mockResolvedValueOnce(true)
    vi.mocked(client.send).mockClear()

    await expect(
      live.execute(client, { command: "sync_history", sessionId: "s-1" }),
    ).rejects.toThrow("appended elsewhere")
    expect(sent(client)).toEqual([])
  })
})
