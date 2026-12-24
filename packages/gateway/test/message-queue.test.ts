import { describe, expect, it } from "vitest"
import type { AttachmentSink, PromptImage, StagedAttachment } from "../src/domains/session/index.js"
import { MessageQueue, type QueueHost } from "../src/domains/session/index.js"
import { SessionBusyError } from "../src/core/runtime-types.js"

class FakeSession {
  isStreaming = true
  isCompacting = false
  steering: string[] = []
  followUps: string[] = []
  images = new Map<string, PromptImage[] | undefined>()

  get isIdle() {
    return !this.isStreaming && !this.isCompacting
  }

  async steer(text: string, images?: PromptImage[]) {
    this.steering.push(text)
    this.images.set(text, images)
    return "queued" as const
  }

  async followUp(text: string, images?: PromptImage[]) {
    this.followUps.push(text)
    this.images.set(text, images)
    return "queued" as const
  }

  clearQueue() {
    const cleared = { steering: this.steering, followUp: this.followUps }
    this.steering = []
    this.followUps = []
    return cleared
  }

  getSteeringMessages() {
    return this.steering
  }

  getFollowUpMessages() {
    return this.followUps
  }
}

class FakeSink implements AttachmentSink {
  batches = new Map<string, StagedAttachment[]>()

  take(batch: string) {
    const items = this.batches.get(batch)
    this.batches.delete(batch)
    return items
  }

  restore(batch: string, items: readonly StagedAttachment[]) {
    this.batches.set(batch, [...items, ...(this.batches.get(batch) ?? [])])
  }
}

function image(batch: string, name: string): StagedAttachment {
  return {
    kind: "image",
    id: `${batch}-${name}`,
    name,
    mimeType: "image/png",
    batch,
    size: 3,
    data: Buffer.from("png"),
  }
}

function setup() {
  const session = new FakeSession()
  const sink = new FakeSink()
  const flushed: string[] = []
  const failures: unknown[] = []
  let flushError: unknown
  let busy = false
  const host: QueueHost = {
    canFlush: () => !busy,
    flush: async (text) => {
      if (flushError) throw flushError
      flushed.push(text)
    },
    changed: () => {},
    failed: (error) => failures.push(error),
  }
  const queue = new MessageQueue(session, host, sink)
  return {
    session,
    sink,
    queue,
    flushed,
    failures,
    failFlush: (error: unknown) => {
      flushError = error
    },
    setBusy: (value: boolean) => {
      busy = value
    },
  }
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 0))

describe("MessageQueue", () => {
  it("把 follow-up 交给 pi，送达后从镜像里消失", async () => {
    const { session, queue } = setup()

    await queue.add("follow_up", "先看测试")
    await queue.add("follow_up", "再提交")
    expect(session.followUps).toEqual(["先看测试", "再提交"])
    expect(queue.list().map((item) => [item.kind, item.text, item.held])).toEqual([
      ["follow_up", "先看测试", undefined],
      ["follow_up", "再提交", undefined],
    ])

    session.followUps.shift()
    expect(queue.list().map((item) => item.text)).toEqual(["再提交"])
  })

  it("排序、删除和转 steer 会按镜像顺序重新入队并保留图片", async () => {
    const { session, sink, queue } = setup()
    sink.batches.set("b1", [image("b1", "a.png")])

    await queue.add("follow_up", "一")
    await queue.add("follow_up", "二", "b1")
    await queue.add("follow_up", "三")
    const [first, second, third] = queue.list()

    const firstLines = (texts: string[]) => texts.map((text) => text.split("\n")[0])

    await queue.move(third!.id, 0)
    expect(firstLines(session.followUps)).toEqual(["三", "一", "二"])

    await queue.remove(first!.id)
    expect(firstLines(session.followUps)).toEqual(["三", "二"])

    await queue.toSteer(second!.id)
    expect(firstLines(session.steering)).toEqual(["二"])
    expect(session.followUps).toEqual(["三"])
    expect(session.images.get(session.steering[0]!)).toHaveLength(1)
    expect(queue.list().map((item) => [item.kind, item.text, item.attachments.length])).toEqual([
      ["steer", "二", 1],
      ["follow_up", "三", 0],
    ])
  })

  it("原位编辑替换文本与附件并保持位置", async () => {
    const { session, sink, queue } = setup()
    sink.batches.set("b1", [image("b1", "old.png"), image("b1", "keep.png")])
    sink.batches.set("b2", [image("b2", "new.png")])

    await queue.add("follow_up", "一", "b1")
    await queue.add("follow_up", "二")
    const [first] = queue.list()

    await queue.replace(first!.id, "一改", ["b1-keep.png"], "b2")
    const list = queue.list()
    expect(list.map((item) => [item.id, item.text])).toEqual([
      [first!.id, "一改"],
      [list[1]!.id, "二"],
    ])
    expect(list[0]!.attachments.map((item) => item.name)).toEqual(["keep.png", "new.png"])
    expect(session.followUps.map((text) => text.split("\n")[0])).toEqual(["一改", "二"])
    expect(session.images.get(session.followUps[0]!)).toHaveLength(2)
    expect(sink.batches.has("b2")).toBe(false)
  })

  it("原位编辑拒绝空消息", async () => {
    const { queue } = setup()

    await queue.add("follow_up", "一")
    const [first] = queue.list()

    await expect(queue.replace(first!.id, "  ", [])).rejects.toThrow("cannot be empty")
    await expect(queue.replace("missing", "x", [])).rejects.toThrow("already delivered")
    expect(queue.list().map((item) => item.text)).toEqual(["一"])
  })

  it("停止时清空 pi 队列并把全部消息合并退回", async () => {
    const { session, queue } = setup()

    await queue.add("steer", "先别改协议")
    await queue.add("follow_up", "做完跑 e2e")
    const restored = await queue.drain()

    expect(restored).toEqual({ text: "先别改协议\n\n做完跑 e2e", attachments: [] })
    expect(session.steering).toEqual([])
    expect(session.followUps).toEqual([])
    expect(queue.list()).toEqual([])
    expect(await queue.drain()).toBeUndefined()
  })

  it("会话已空闲时直接当 prompt 发出", async () => {
    const { session, queue, flushed } = setup()
    session.isStreaming = false

    await queue.add("follow_up", "你好")
    expect(flushed).toEqual(["你好"])
    expect(session.followUps).toEqual([])
    expect(queue.list()).toEqual([])
  })

  it("本轮在重新入队时结束，卡在 pi 里的消息改走 prompt", async () => {
    const { session, queue, flushed } = setup()

    await queue.add("follow_up", "一")
    await queue.add("follow_up", "二")
    session.isStreaming = false
    queue.poke()
    await settle()

    expect(flushed).toEqual(["一"])
    expect(session.followUps).toEqual([])
    expect(queue.list().map((item) => [item.text, item.held])).toEqual([["二", true]])
  })

  it("压缩期间先挂起，空闲后再发", async () => {
    const { session, queue, flushed } = setup()
    session.isStreaming = false
    session.isCompacting = true

    await queue.add("follow_up", "压缩后再问")
    expect(flushed).toEqual([])
    expect(queue.list()).toMatchObject([{ text: "压缩后再问", held: true }])

    session.isCompacting = false
    queue.poke()
    await settle()
    expect(flushed).toEqual(["压缩后再问"])
  })

  it("会话忙时不抢跑，忙完再发", async () => {
    const { session, queue, flushed, setBusy } = setup()
    session.isStreaming = false
    setBusy(true)

    await queue.add("follow_up", "等一下")
    expect(flushed).toEqual([])

    setBusy(false)
    queue.poke()
    await settle()
    expect(flushed).toEqual(["等一下"])
  })

  it("发送失败时放回队首并暂停自动发送，直到用户再改队列", async () => {
    const { session, queue, flushed, failures, failFlush } = setup()
    session.isStreaming = false
    failFlush(new Error("no api key"))

    await queue.add("follow_up", "一")
    await settle()
    expect(failures).toHaveLength(1)
    expect(queue.list()).toMatchObject([{ text: "一", held: true }])

    failFlush(undefined)
    queue.poke()
    await settle()
    expect(flushed).toEqual([])

    await queue.add("follow_up", "二")
    expect(flushed).toEqual(["一"])
  })

  it("忙碌导致的失败不暂停队列", async () => {
    const { session, queue, failures, failFlush } = setup()
    session.isStreaming = false
    failFlush(new SessionBusyError())

    await queue.add("follow_up", "一")
    await settle()
    expect(failures).toEqual([])
    expect(queue.list()).toMatchObject([{ text: "一", held: true }])
  })

  it("扩展直接排进 pi 的消息也出现在镜像里", async () => {
    const { session, queue } = setup()
    session.followUps.push("来自扩展")

    expect(queue.list()).toMatchObject([{ kind: "follow_up", text: "来自扩展" }])
    await queue.add("follow_up", "我的")
    expect(session.followUps).toEqual(["来自扩展", "我的"])
  })

  it("中断并发送：停掉当前回合立刻发送目标并保留附件，其余待发按原顺序排队", async () => {
    const { session, sink, flushed } = setup()
    const flushedImages: Array<PromptImage[] | undefined> = []
    let stopped = 0
    const customQueue: MessageQueue = new MessageQueue(
      session,
      {
        canFlush: () => !customQueue.isInterrupting(),
        flush: async (text, images) => {
          flushed.push(text)
          flushedImages.push(images)
        },
        changed: () => {},
        failed: () => {},
      },
      sink,
    )

    sink.batches.set("img-1", [image("img-1", "shot.png")])
    await customQueue.add("steer", "先听我说")
    await customQueue.add("follow_up", "第一条")
    await customQueue.add("follow_up", "插队条", "img-1")
    await customQueue.add("follow_up", "第三条")
    const target = customQueue.list().find((item) => item.text === "插队条")!

    await customQueue.interrupt(target.id, async () => {
      stopped += 1
      session.isStreaming = false
    })

    expect(stopped).toBe(1)
    expect(flushed).toHaveLength(1)
    expect(flushed[0]!.startsWith("插队条")).toBe(true)
    expect(flushedImages[0]).toHaveLength(1)
    expect(customQueue.list().map((item) => [item.kind, item.text, item.held])).toEqual([
      ["steer", "先听我说", true],
      ["follow_up", "第一条", true],
      ["follow_up", "第三条", true],
    ])
    expect(session.steering).toEqual([])
    expect(session.followUps).toEqual([])

    session.isStreaming = true
    customQueue.poke()
    await settle()
    expect(session.steering).toEqual(["先听我说"])
    expect(session.followUps).toEqual(["第一条", "第三条"])
  })

  it("中断并发送：steer 与已送达报错，空闲直接发送，连点两次只发一次", async () => {
    const { session, queue, flushed } = setup()

    await queue.add("steer", "转向")
    await queue.add("follow_up", "普通")
    const [steerItem, followItem] = queue.list()
    const stop = async () => {
      throw new Error("should not stop")
    }

    await expect(queue.interrupt(steerItem!.id, stop)).rejects.toThrow(/steer/i)
    await expect(queue.interrupt("gone", stop)).rejects.toThrow(/already delivered/)

    session.isStreaming = false
    const results = await Promise.allSettled([
      queue.interrupt(followItem!.id, stop),
      queue.interrupt(followItem!.id, stop),
    ])

    expect(results.filter((item) => item.status === "fulfilled")).toHaveLength(1)
    expect(results.filter((item) => item.status === "rejected")).toHaveLength(1)
    expect(flushed).toEqual(["普通"])
  })
})
