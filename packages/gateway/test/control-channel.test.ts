import { randomBytes } from "node:crypto"
import { mkdtemp, rm } from "node:fs/promises"
import { connect } from "node:net"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { ControlChannel, controlAddress, requestControl } from "../src/infra/control-channel.js"
import { watchIdle } from "../src/infra/idle-exit.js"

const identity = {
  buildId: "b",
  pid: 1,
  port: 2,
  launchToken: "t",
  nodeVersion: "n",
  piVersion: "p",
  piRoot: "r",
  piSource: "path",
  nodePath: "node",
  entry: "entry",
  working: false,
}

describe("ControlChannel", () => {
  let home: string
  let secret: Buffer
  let address: string
  let channel: ControlChannel

  beforeEach(async () => {
    home = await mkdtemp(join(tmpdir(), "piggy-control-"))
    secret = randomBytes(32)
    address = controlAddress(home, secret)
    channel = (await ControlChannel.acquire(address, secret, 0))!
  })

  afterEach(async () => {
    await channel.close()
    await rm(home, { recursive: true, force: true })
  })

  it("同一数据目录只有一个持有者，释放后下一个才能拿到", async () => {
    expect(await ControlChannel.acquire(address, secret, 0)).toBeUndefined()

    const waiting = ControlChannel.acquire(address, secret, 5_000)
    await channel.close()
    channel = (await waiting)!
    expect(channel).toBeDefined()
  })

  it("启动完成前的查询会等到就绪，停止命令先应答再执行", async () => {
    const stop = vi.fn()
    const asked = requestControl(address, secret, "identify")

    channel.open({ identify: () => identity, stop })
    expect(await asked).toEqual(identity)
    expect(stop).not.toHaveBeenCalled()

    expect(await requestControl(address, secret, "stop")).toEqual({ stopping: true })
    expect(stop).toHaveBeenCalledTimes(1)
  })

  it("停止过程中不再把自己交给新的连接", async () => {
    channel.open({ identify: () => identity, stop: vi.fn() })
    channel.beginStop()
    await expect(requestControl(address, secret, "identify")).rejects.toThrow()
  })

  it("密钥不同的应答不被信任，坏请求不影响后续查询", async () => {
    channel.open({ identify: () => identity, stop: vi.fn() })
    await expect(requestControl(address, randomBytes(32), "identify")).rejects.toThrow(
      "不是本机网关",
    )

    const socket = connect(address)
    const closed = new Promise((resolve) => socket.once("close", resolve))
    socket.on("error", () => {})
    socket.write("not json\n")
    await closed
    expect(await requestControl(address, secret, "identify")).toEqual(identity)
  })
})

describe("watchIdle", () => {
  afterEach(() => vi.useRealTimers())

  it("连续空闲满时限才触发一次，中途被占用则重新计时", () => {
    vi.useFakeTimers()
    let inUse = true
    const onIdle = vi.fn()
    watchIdle({ inUse: () => inUse, onIdle, graceMs: 60_000, intervalMs: 5_000 })

    vi.advanceTimersByTime(300_000)
    inUse = false
    vi.advanceTimersByTime(55_000)
    inUse = true
    vi.advanceTimersByTime(5_000)
    inUse = false
    vi.advanceTimersByTime(60_000)
    expect(onIdle).not.toHaveBeenCalled()

    vi.advanceTimersByTime(300_000)
    expect(onIdle).toHaveBeenCalledTimes(1)
  })
})
