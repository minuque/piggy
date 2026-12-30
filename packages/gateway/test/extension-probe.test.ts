import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import { PiHostService } from "../src/app/service.js"
import { createSharedEventBus } from "../src/infra/event-bus.js"

let temp: string
const saved = { HOME: process.env.HOME, USERPROFILE: process.env.USERPROFILE }

beforeEach(async () => {
  temp = await mkdtemp(join(tmpdir(), "piggy-probe-"))
  process.env.HOME = join(temp, "home")
  process.env.USERPROFILE = join(temp, "home")
})

afterEach(async () => {
  process.env.HOME = saved.HOME
  process.env.USERPROFILE = saved.USERPROFILE
  await rm(temp, { recursive: true, force: true, maxRetries: 5 })
})

describe("扩展能力探针", () => {
  it("查询和重新加载不往共享总线挂监听，重新加载不执行扩展", async () => {
    const events = createSharedEventBus()
    const piggyHome = join(temp, "piggy")
    const runs = join(temp, "runs.txt")
    const extension = join(piggyHome, "extensions", "probe.ts")
    await mkdir(join(piggyHome, "extensions"), { recursive: true })
    await writeFile(
      extension,
      `import { appendFileSync } from "node:fs"
export default function (pi) {
  appendFileSync(${JSON.stringify(runs)}, "x")
  pi.events.on("probe-channel", () => {})
  pi.registerCommand("probe", { description: "probe", handler: async () => {} })
}
`,
    )
    const host = new PiHostService({
      sessionDir: join(temp, "sessions"),
      piggyHome,
      agentDir: join(temp, "agent"),
      events,
    })
    const count = async () => (await readFile(runs, "utf8")).length
    const commands = async () =>
      [...(await host.extensionCapabilities()).values()].flatMap((item) =>
        item.commands.map((command) => command.name),
      )

    expect(await commands()).toContain("probe")
    expect(await commands()).toContain("probe")
    expect(await count()).toBe(2)

    await host.reloadExtensionFiles()
    expect(await count()).toBe(2)

    expect(await commands()).toContain("probe")
    expect(await count()).toBe(3)
    expect(events.listenerCount("probe-channel")).toBe(0)
  }, 30_000)
})
