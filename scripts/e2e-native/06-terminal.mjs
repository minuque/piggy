import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  fauxToolCall,
  launchNativeWindow,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

export async function runTerminalScenario(binPath) {
  const sandbox = await createSandbox("terminal")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "终端联动验证",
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

  let openedTermId = ""
  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: [
      () =>
        fauxAssistantMessage(
          fauxToolCall("terminal_open", {
            title: "e2e-runner",
            command: "echo PIGGY_TERM_E2E_OK",
            reveal: true,
          }),
          { stopReason: "toolUse" },
        ),
      (context) => {
        const last = context.messages.findLast((m) => m.role === "toolResult")
        const raw = JSON.stringify(last ?? {})
        const match = raw.match(/term-\d+/)
        openedTermId = match ? match[0] : "term-1"
        return fauxAssistantMessage(
          fauxToolCall("terminal_wait", {
            terminalId: openedTermId,
            pattern: "PIGGY_TERM_E2E_OK",
            timeout: 10,
          }),
          { stopReason: "toolUse" },
        )
      },
      (context) => {
        const last = context.messages.findLast((m) => m.role === "toolResult")
        const text = JSON.stringify(last ?? {})
        const verified = text.includes("PIGGY_TERM_E2E_OK")
        return fauxAssistantMessage(
          fauxText(verified ? "终端回环校验通过：PIGGY_TERM_E2E_OK" : `终端输出异常：${text}`),
        )
      },
    ],
  })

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
        await app.clickText("终端联动验证")
        await app.waitForText("已就绪，可以启动终端。", 20_000)

        await app.pressKey("view-terminal")
        await app.waitForKey("terminal-panel", 10_000)
        await app.pressKey("term-close-panel")
        await app.waitForText("关闭终端面板？")
        await app.pressText(/^关闭$/)
        await app.waitForNoKey("terminal-panel")

        await app.focusText("消息输入框")
        await app.type("跑一下终端校验")
        await app.key("Enter")

        await app.waitForKey("terminal-panel", 15_000)
        await app.waitForText("e2e-runner", 15_000)

        await app.pressKey("view-chat")
        await app.waitForNoKey("terminal-panel")
        await app.waitForText("终端回环校验通过：PIGGY_TERM_E2E_OK", 20_000)

        await app.pressKey("view-terminal")
        await app.waitForKey("terminal-panel", 10_000)

        const before = (await app.keysWithPrefix("term-tab:")).map((n) => n.key)
        await app.pressKey("term-new")
        const extra = (await waitForTabs(app, before.length + 1))
          .map((n) => n.key)
          .find((k) => !before.includes(k))
        await app.dragKey(extra, before[0])
        await waitForTabOrder(app, [extra, ...before])
        await app.focusKey(extra)
        await app.key("Delete")
        await waitForTabOrder(app, before)

        await app.pressKey("term-cite")
        await app.waitForNoKey("terminal-panel")
        await app.waitForText("e2e-runner", 10_000)

        await app.pressKey("view-terminal")
        await app.waitForKey("terminal-panel", 10_000)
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
    if (tabs.length === count) return tabs
    await new Promise((r) => setTimeout(r, 80))
  }
  const keys = (await app.getNodes()).map((n) => n.key).filter((k) => k?.includes("term"))
  throw new Error(`timeout waiting for ${count} terminal tabs; keys: ${JSON.stringify(keys)}`)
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
