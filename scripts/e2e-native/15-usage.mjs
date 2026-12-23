import assert from "node:assert/strict"
import { writeFile } from "node:fs/promises"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { seedSession } from "./seed.mjs"

export async function runUsageScenario(binPath) {
  const sandbox = await createSandbox("usage")
  const projectA = join(sandbox.cwd, "alpha-proj")
  const projectB = join(sandbox.cwd, "beta-proj")
  const now = Date.now()

  await writeFile(
    join(sandbox.piggyHome, "usage-quotas-cache.json"),
    JSON.stringify({
      version: 2,
      updatedAt: now,
      entries: {
        faux: {
          sourceKind: "passive",
          quota: {
            provider: "faux",
            label: "Faux Subscription",
            kind: "subscription",
            status: "ok",
            updatedAt: now,
            windows: [
              {
                id: "5h",
                label: "5h",
                usedPercent: 92,
                remainingPercent: 8,
                resetsAt: now + 90 * 60 * 1000,
                source: "header",
              },
            ],
          },
        },
        openrouter: {
          sourceKind: "balance",
          quota: {
            provider: "openrouter",
            label: "OpenRouter",
            kind: "balance",
            status: "ok",
            updatedAt: now,
            windows: [],
            balance: {
              amount: 24.5,
              currency: "USD",
              display: "$24.50",
              updatedAt: now,
            },
          },
        },
        "opencode-zen": {
          sourceKind: "magpie",
          quota: {
            provider: "opencode-zen",
            label: "OpenCode Zen",
            kind: "balance",
            status: "error",
            updatedAt: now,
            windows: [],
            error: "OpenCode tells no API key its balance",
          },
        },
      },
    }),
  )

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
      mgr.appendMessage({
        role: "assistant",
        content: [{ type: "text", text: "免费模型回复" }],
        api: "faux",
        provider: "magpie",
        model: "opencode-go/deepseek-v4.1-flash-free",
        usage: {
          input: 300,
          output: 100,
          cacheRead: 0,
          cacheWrite: 0,
          totalTokens: 400,
          cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
        },
        stopReason: "stop",
        timestamp: now - 22_000,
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
      mgr.appendMessage({
        role: "assistant",
        content: [{ type: "text", text: "未计价模型回复" }],
        api: "faux",
        provider: "custom-relay",
        model: "mystery-model",
        usage: {
          input: 400,
          output: 200,
          cacheRead: 0,
          cacheWrite: 0,
          totalTokens: 600,
          cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
        },
        stopReason: "stop",
        timestamp: now - 8_000,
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
        await app.waitForKey("model-quota-warning", 15_000)

        await app.waitForKey("open-usage")
        await app.pressKey("open-usage")

        await app.waitForKey("usage-dialog")
        await app.waitForText("用量统计")
        await app.waitForText("总 Tokens")
        await app.waitForText("faux-1")
        await app.waitForText("7k")
        await app.waitForNoKey("usage-cost-mode")

        await app.waitForText("额度与余额")
        await app.waitForText("OpenRouter")
        await app.waitForText("$24.50")
        await app.waitForKey("usage-quota-unavailable-toggle")
        await app.waitForNoKey("usage-quota-unavailable-list")
        await app.pressKey("usage-quota-unavailable-toggle")
        await app.waitForKey("usage-quota-unavailable-list")
        await app.waitForText("OpenCode Zen")
        await app.pressKey("usage-quota-unavailable-toggle")
        await app.waitForNoKey("usage-quota-unavailable-list")
        await app.clickText("剩余")
        await app.waitForText("剩余 8%")
        await app.clickText("已用")

        await app.clickText("CNY")
        await app.waitForText("¥0.12")
        await app.clickText("USD")
        await app.waitForText("$0.02")

        await app.waitForKey("usage-open-pricing")
        await app.pressKey("usage-open-pricing")
        await app.waitForKey("usage-pricing-dialog")
        await app.waitForText("custom-relay/mystery-model")
        await app.pressKey("usage-price-free")
        await app.pressKey("usage-pricing-save")
        await app.pressKey("usage-pricing-close")
        await app.waitForNoKey("usage-pricing-dialog")
        await app.waitForNoKey("usage-open-pricing")

        await app.clickText("柱状")
        await app.clickText("折线")

        await app.clickText("按月")
        await app.waitForKey("usage-month-prev")
        await app.clickText("12周")

        await app.waitForKey("usage-table-search")
        await app.pressKey("usage-project-filter")
        await app.waitForKey("usage-project-search")
        await app.pressKey(`usage-proj:${projectA}`)
        await app.waitForText("5.2k")
        await app.pressKey("usage-project-filter")
        await app.pressKey("usage-proj:all")
        await app.waitForText("7k")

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
        assert.equal(data.totals.requests, 4)
        assert.equal(data.totals.totalTokens, 7000)
        assert.equal(data.unpricedModels.length, 0)
        assert.equal(data.byProject.length, 2)
      },
    )
    console.log("e2e: 15-usage passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
