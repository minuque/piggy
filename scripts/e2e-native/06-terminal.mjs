import { createSandbox, launchNativeWindow, sleep, startFauxGateway } from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

export async function runTerminalScenario(binPath) {
  const sandbox = await createSandbox("terminal")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "终端面板验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "准备验证内置终端" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(
        assistantMsg([{ type: "text", text: "已就绪，可以启动终端。" }], Date.now() - 50_000),
      )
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
        await app.clickText("终端面板验证")
        await app.waitForText("已就绪，可以启动终端。", 20_000)

        await app.pressKey("view-terminal")
        await app.waitForKey("terminal-panel", 10_000)
        await app.pressKey("term-close-panel")
        await app.waitForText("关闭终端面板？")
        await app.pressText(/^关闭$/)
        await app.waitForNoKey("terminal-panel")

        await app.pressKey("view-terminal")
        await app.waitForKey("terminal-panel", 10_000)

        const before = (await waitForTabs(app, 1)).map((n) => n.key)
        await app.pressKey("term-new")
        const extra = (await waitForTabs(app, before.length + 1))
          .map((n) => n.key)
          .find((k) => !before.includes(k))
        await dragTabsToOrder(app, extra, before[0], [extra, ...before])
        await app.focusKey(extra)
        await app.key("Delete")
        await waitForTabOrder(app, before)

        await app.pressKey("term-cite")
        await app.waitForNoKey("terminal-panel")

        await app.pressKey("view-terminal")
        await app.waitForKey("terminal-panel", 10_000)
        await app.idle()
        const [termView] = await app.keysWithPrefix("term-view:")
        const { x, y, width, height } = termView.bounds
        await app.call("input", {
          window: app.windowId,
          events: [{ type: "click", x: x + width / 2, y: y + height / 2, button: "right" }],
        })
        const citeItem = await waitForMenuItem(app, "引用到对话")
        await app.call("act", { window: app.windowId, id: citeItem.id, action: "press" })
        await app.waitForNoKey("terminal-panel")
      },
    )
    console.log("e2e: 06-terminal passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}

async function waitForTabs(app, count) {
  const deadline = performance.now() + 10_000
  while (performance.now() < deadline) {
    const tabs = await app.keysWithPrefix("term-tab:")
    if (tabs.length === count && tabs.every((t) => t.bounds && t.bounds.width > 0)) return tabs
    await new Promise((r) => setTimeout(r, 80))
  }
  const keys = (await app.getNodes()).map((n) => n.key).filter((k) => k?.includes("term"))
  throw new Error(`timeout waiting for ${count} terminal tabs; keys: ${JSON.stringify(keys)}`)
}

async function dragTabsToOrder(app, fromKey, toKey, expected) {
  let last = []
  for (let attempt = 0; attempt < 3; attempt++) {
    await sleep(200)
    await app.idle()
    await app.dragKey(fromKey, toKey)
    const deadline = performance.now() + 2_000
    while (performance.now() < deadline) {
      last = (await app.keysWithPrefix("term-tab:")).map((n) => n.key)
      if (last.join() === expected.join()) return
      await sleep(80)
    }
  }
  throw new Error(`terminal tab order ${JSON.stringify(last)}, want ${JSON.stringify(expected)}`)
}

async function waitForTabOrder(app, keys) {
  const deadline = performance.now() + 10_000
  let last = []
  while (performance.now() < deadline) {
    last = (await app.keysWithPrefix("term-tab:")).map((n) => n.key)
    if (last.join() === keys.join()) return
    await new Promise((r) => setTimeout(r, 80))
  }
  throw new Error(`terminal tab order ${JSON.stringify(last)}, want ${JSON.stringify(keys)}`)
}

async function waitForMenuItem(app, label) {
  const deadline = performance.now() + 10_000
  while (performance.now() < deadline) {
    const item = (await app.getNodes()).find((n) => n.role === "menuItem" && n.label === label)
    if (item) return item
    await new Promise((r) => setTimeout(r, 80))
  }
  throw new Error(`timeout waiting for menu item ${label}`)
}
