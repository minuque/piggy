import assert from "node:assert/strict"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { seedSession } from "./seed.mjs"

export async function runUsageScenario(binPath) {
  const sandbox = await createSandbox("usage")
  const projectA = join(sandbox.cwd, "alpha-proj")
  const projectB = join(sandbox.cwd, "beta-proj")
  const now = Date.now()

  const s1 = await seedSession(sandbox.sessionDir, projectA, {
    name: "用量验证会话 Alpha",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "统计测试问题一" }],
        timestamp: now - 30_000,
      })
      mgr.appendMessage({
        role: "assistant",
        content: [{ type: "text", text: "统计测试回复一" }],
        api: "faux",
        provider: "faux",
        model: "faux-1",
        usage: {
          input: 1200,
          output: 400,
          cacheRead: 3000,
          cacheWrite: 200,
          totalTokens: 4800,
          cost: {
            input: 0.0036,
            output: 0.006,
            cacheRead: 0.0009,
            cacheWrite: 0.00075,
            total: 0.01125,
          },
        },
        stopReason: "stop",
        durationMs: 2500,
        timestamp: now - 25_000,
      })
    },
  })

  await seedSession(sandbox.sessionDir, projectB, {
    name: "用量验证会话 Beta",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "统计测试问题二" }],
        timestamp: now - 15_000,
      })
      mgr.appendMessage({
        role: "assistant",
        content: [{ type: "text", text: "统计测试回复二" }],
        api: "faux",
        provider: "faux",
        model: "faux-1",
        usage: {
          input: 500,
          output: 200,
          cacheRead: 500,
          cacheWrite: 0,
          totalTokens: 1200,
          cost: {
            input: 0.0015,
            output: 0.003,
            cacheRead: 0.00015,
            cacheWrite: 0,
            total: 0.00465,
          },
        },
        stopReason: "stop",
        durationMs: 1200,
        timestamp: now - 10_000,
      })
    },
  })

  const gw = await startFauxGateway(sandbox)
  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_GATEWAY_URL: gw.origin,
        PIGGY_GATEWAY_TOKEN: gw.token,
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PIGGY_CWD: sandbox.cwd,
      },
      async (app) => {
        await app.waitForText("用量验证会话 Alpha", 20_000)
        await app.waitForKey("open-usage")
        await app.pressKey("open-usage")

        await app.waitForKey("usage-dialog")
        await app.waitForText("用量统计")
        await app.waitForText("总 Tokens")
        await app.waitForText("faux-1")
        await app.waitForText("6k")
        await app.waitForNoKey("usage-cost-mode")

        await app.clickText("柱状")
        await app.clickText("折线")

        await app.clickText("按月")
        await app.waitForKey("usage-month-prev")
        await app.clickText("12周")

        await app.waitForKey("usage-table-search")
        await app.pressKey("usage-project-filter")
        await app.waitForKey("usage-project-search")
        await app.pressKey(`usage-proj:${projectA}`)
        await app.waitForText("4.8k")
        await app.pressKey("usage-project-filter")
        await app.pressKey("usage-proj:all")
        await app.waitForText("6k")

        await app.clickText("按项目")
        await app.waitForText("alpha-proj")
        await app.waitForText("beta-proj")

        await app.clickText("Top 会话")
        await app.waitForText("用量验证会话 Alpha")
        await app.pressKey(`usage-sess:${s1.id}`)
        await app.waitForNoKey("usage-dialog")
        await app.waitForText("统计测试回复一")

        await app.pressKey("open-usage")
        await app.waitForKey("usage-dialog")
        await app.clickText("今天")
        await app.waitForText("00h")
        await app.clickText("按模型")
        await app.waitForText("faux-1")
        await app.pressKey("usage-close")
        await app.waitForNoKey("usage-dialog")

        const res = await fetch(`${gw.origin}/api/v1/platform/usage?range=30d`, {
          headers: { Authorization: `Bearer ${gw.token}` },
        })
        assert.equal(res.status, 200)
        const data = await res.json()
        assert.equal(data.totals.requests, 2)
        assert.equal(data.totals.totalTokens, 6000)
        assert.equal(data.byProject.length, 2)
      },
    )
    console.log("e2e: 15-usage passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
