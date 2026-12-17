import type { SessionSnapshot } from "@piggy/protocol"
import { describe, expect, it, vi } from "vitest"
import { LiveSessions, type ClientConnection } from "../src/server/live-sessions.js"

function fakeRuntime(phase: SessionSnapshot["phase"]) {
  let current = phase
  return {
    runtime: {
      snapshot: () => ({ ...snapshot("s-1"), phase: current }),
      getPhase: () => current,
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
