import type { AgentSession } from "@earendil-works/pi-coding-agent"
import { describe, expect, it } from "vitest"

import type { AttachmentSink, StagedAttachment } from "../src/domains/session/index.js"
import { PiHostSession } from "../src/domains/session/index.js"

const stagedFile: StagedAttachment = {
  kind: "file",
  id: "f1",
  batch: "b1",
  name: "note.md",
  mimeType: "text/markdown",
  size: 2,
  path: "/tmp/piggy-attachments/b1/f1-note.md",
}

function memorySink(items: readonly StagedAttachment[] = [stagedFile]) {
  const batches = new Map<string, StagedAttachment[]>(items.length ? [["b1", [...items]]] : [])
  const calls: string[] = []
  const sink: AttachmentSink = {
    take(batch) {
      const found = batches.get(batch)

      batches.delete(batch)
      calls.push(`take:${batch}`)
      return found
    },
    restore(batch, restored) {
      calls.push(`restore:${batch}`)
      batches.set(batch, [...restored, ...(batches.get(batch) ?? [])])
    },
  }
  return { sink, batches, calls }
}

function fakeQueueSession() {
  const prompts: string[] = []
  const followUps: string[] = []
  const steering: string[] = []
  let gate: () => Promise<void> = async () => undefined
  const raw = {
    sessionId: "s",
    isStreaming: false,
    isIdle: true,
    sessionManager: {
      getSessionFile: () => undefined,
      getEntries: () => [],
      getBranch: () => [],
      getCwd: () => "/tmp",
      getHeader: () => undefined,
    },
    subscribe: () => () => undefined,
    async prompt(text: string) {
      prompts.push(text)
      raw.isStreaming = true
      raw.isIdle = false
      await gate()
    },
    async waitForIdle() {},
    async followUp(text: string) {
      followUps.push(text)
      return "queued" as const
    },
    async steer(text: string) {
      steering.push(text)
      return "queued" as const
    },
    clearQueue() {
      const cleared = { steering: [...steering], followUp: [...followUps] }
      steering.length = 0
      followUps.length = 0
      return cleared
    },
    getSteeringMessages: () => steering,
    getFollowUpMessages: () => followUps,
  }
  return {
    session: raw as unknown as AgentSession,
    raw,
    prompts,
    followUps,
    setGate(fn: () => Promise<void>) {
      gate = fn
    },
  }
}

function fakeSession(onPrompt: () => Promise<void> = async () => undefined) {
  const prompts: string[] = []
  const session = {
    sessionId: "s",
    isIdle: true,
    sessionManager: { getSessionFile: () => undefined, getEntries: () => [] },
    subscribe: () => () => undefined,
    async prompt(text: string) {
      prompts.push(text)
      await onPrompt()
    },
    async waitForIdle() {},
  } as unknown as AgentSession
  return { session, prompts }
}

describe("网关：prompt 按 batch 原子消费附件", () => {
  it("带 batch 时取走暂存，非图片路径进 <attached_files>", async () => {
    const { sink, batches } = memorySink()
    const { session, prompts } = fakeSession()
    const host = new PiHostSession(session, undefined, sink)

    await host.prompt({ text: "看这个", attachmentBatch: "b1" })

    expect(prompts[0]).toContain("<attached_files>")
    expect(prompts[0]).toContain(stagedFile.path)
    expect(batches.has("b1")).toBe(false)
  })

  it("不带 batch 时不碰暂存", async () => {
    const { sink, batches, calls } = memorySink()
    const { session, prompts } = fakeSession()
    const host = new PiHostSession(session, undefined, sink)

    await host.prompt({ text: "普通消息" })

    expect(calls).toEqual([])
    expect(batches.get("b1")).toHaveLength(1)
    expect(prompts[0]).toBe("普通消息")
  })

  it("prompt 失败按同一个 batch 放回，附件不静默丢失", async () => {
    const { sink, batches } = memorySink()
    const { session } = fakeSession(async () => {
      throw new Error("boom")
    })
    const host = new PiHostSession(session, undefined, sink)

    await expect(host.prompt({ text: "看这个", attachmentBatch: "b1" })).rejects.toThrow("boom")
    expect(batches.get("b1")).toEqual([stagedFile])
  })

  it("prompt 在途时第二条 prompt 进 follow-up 队列而不是被 busy 拒绝", async () => {
    const fake = fakeQueueSession()
    const host = new PiHostSession(fake.session)
    let release: () => void = () => undefined
    fake.setGate(
      () =>
        new Promise<void>((resolve) => {
          release = resolve
        }),
    )
    const first = host.prompt({ text: "第一条" })
    await new Promise((resolve) => setTimeout(resolve, 0))
    await host.prompt({ text: "第二条" })
    expect(fake.prompts).toEqual(["第一条"])
    expect(fake.followUps).toEqual(["第二条"])
    release()
    await first
  })

  it("会话非空闲时 prompt 进 follow-up 队列", async () => {
    const fake = fakeQueueSession()
    fake.raw.isIdle = false
    fake.raw.isStreaming = true
    const host = new PiHostSession(fake.session)

    await host.prompt({ text: "排队这条" })

    expect(fake.prompts).toEqual([])
    expect(fake.followUps).toEqual(["排队这条"])
  })

  it("未知或已过期的 batch 直接拒绝，不发 prompt", async () => {
    const { sink, calls } = memorySink()
    const { session, prompts } = fakeSession()
    const host = new PiHostSession(session, undefined, sink)

    await expect(host.prompt({ text: "看这个", attachmentBatch: "gone" })).rejects.toMatchObject({
      code: "invalid_request",
    })
    expect(prompts).toEqual([])
    expect(calls).toEqual(["take:gone"])
  })
})
