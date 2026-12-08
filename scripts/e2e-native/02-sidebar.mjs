import { writeFile } from "node:fs/promises"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { seedSession } from "./seed.mjs"

export async function runSidebarScenario(binPath) {
  const sandbox = await createSandbox("sidebar")
  const alphaCwd = join(sandbox.dir, "alpha-app")
  const betaCwd = join(sandbox.dir, "beta-kit")

  const s1 = await seedSession(sandbox.sessionDir, alphaCwd, {
    name: "主工作会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "检查 alpha 架构" }],
        timestamp: Date.now() - 10_000,
      })
    },
  })
  const s2 = await seedSession(sandbox.sessionDir, betaCwd, {
    name: "设计评审",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "评审 beta 样式" }],
        timestamp: Date.now() - 20_000,
      })
    },
  })
  await seedSession(sandbox.sessionDir, alphaCwd, {
    name: "子任务检查",
    parentSession: s1.file,
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "子任务内容" }],
        timestamp: Date.now() - 5_000,
      })
    },
  })

  await writeFile(
    join(sandbox.piggyHome, "native-sidebar.json"),
    JSON.stringify({ pinnedIds: [s2.id] }),
    "utf8",
  )

  const gw = await startFauxGateway(sandbox)
  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_GATEWAY_URL: gw.origin,
        PIGGY_GATEWAY_TOKEN: gw.token,
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PIGGY_CWD: alphaCwd,
      },
      async (app) => {
        await app.waitForText("2 个会话", 20_000)
        await app.waitForText("置顶")
        await app.waitForText("alpha-app")
        await app.waitForText("设计评审")
        await app.waitForText("主工作会话")
        await app.waitForText("+1")

        await app.pressKey("scope-filter")
        await app.waitForText("按项目筛选")
        await app.clickLastText("beta-kit")
        await app.waitForNoText("主工作会话")
        await app.waitForText("设计评审")
        await app.pressKey("scope-clear-all")
        await app.waitForText("主工作会话")
        await app.pressKey("scope-filter")

        await app.pressKey(`settle:${s2.id}`)
        await app.waitForText("已完成 1")
        await app.pressText("已完成 1")
        await app.waitForKey(`restore:${s2.id}`)
        await app.pressKey(`restore:${s2.id}`)
        await app.waitForText("已完成 0")
        await app.waitForText("置顶")

        await app.key("Ctrl+K")
        await app.waitForKey("close-search-modal")
        await app.focusText("搜索会话弹层")
        await app.type("工作")
        await app.waitForText("主工作会话")
        await app.key("Enter")
        await app.waitForNoKey("close-search-modal")
        await app.waitForText("检查 alpha 架构")

        await app.pressKey("new-session")
        await app.waitForText("3 个会话")
      },
    )
    console.log("e2e: 02-sidebar passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
