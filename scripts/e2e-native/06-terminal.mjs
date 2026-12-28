import assert from "node:assert/strict"
import { writeFile } from "node:fs/promises"
import { join } from "node:path"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  fauxToolCall,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const PROBE = `import { createInterface } from "node:readline"
const rl = createInterface({ input: process.stdin })
console.log("PROBE_READY")
rl.on("line", (line) => {
  if (line === "bye") setTimeout(() => process.exit(0), 300)
  else setTimeout(() => console.log("GOT_" + line.toUpperCase()), 200)
})
`

function agentTurns(results) {
  const call = (name, params) =>
    fauxAssistantMessage(fauxToolCall(name, params), { stopReason: "toolUse" })
  const collect = (context) => {
    const last = context.messages.findLast((m) => m.role === "toolResult")
    results.push({
      id: last.details?.subject?.terminalId,
      subject: last.details?.subject,
      text: last.content.map((part) => part.text ?? "").join(""),
    })
    return results[0].id
  }
  return [
    () =>
      call("terminal_open", {
        title: "e2e-probe",
        command: "node probe.mjs",
        match: "^PROBE_READY",
        timeout: 30,
      }),
    (context) =>
      call("terminal_send", {
        terminalId: collect(context),
        text: "ping",
        keys: ["enter"],
        match: "GOT_PING",
        timeout: 20,
      }),
    (context) => call("terminal_read", { terminalId: collect(context) }),
    (context) => call("terminal_capture", { terminalId: collect(context), scrollback: 20 }),
    (context) =>
      call("terminal_send", {
        terminalId: collect(context),
        text: "bye",
        enter: true,
        wait: "exit",
        timeout: 20,
      }),
    (context) => {
      collect(context)
      return fauxAssistantMessage(fauxText("终端回环完成"))
    },
  ]
}

function verifyAgentLoop(results) {
  const [open, send, read, capture, exit] = results
  const seen = JSON.stringify(results)
  assert.equal(open.subject?.waited, "match", seen)
  assert.match(open.text, /PROBE_READY/, seen)
  assert.equal(send.subject?.waited, "match", seen)
  assert.match(send.text, /GOT_PING/, seen)
  assert.doesNotMatch(send.text, /PROBE_READY/, seen)
  assert.equal(read.subject?.waited, "none", seen)
  assert.match(read.text, /no new output/, seen)
  assert.match(capture.text, /PROBE_READY[\s\S]*GOT_PING/, seen)
  assert.equal(exit.subject?.waited, "exit", seen)
  assert.equal(exit.subject?.exitCode, 0, seen)
}

async function waitForPrefix(app, prefix) {
  const deadline = performance.now() + 10_000
  while (performance.now() < deadline) {
    const nodes = (await app.getNodes()).filter((n) => n.key?.startsWith(prefix))
    if (nodes.length > 0) return nodes.at(-1)
    await sleep(80)
  }
  throw new Error(`timeout waiting for key prefix ${prefix}`)
}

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

  await writeFile(join(sandbox.cwd, "probe.mjs"), PROBE)
  const results = []
  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: agentTurns(results),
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
        WEBVIEW2_USER_DATA_FOLDER: join(sandbox.dir, "webview"),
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
        await app.focusKey(extra)
        await app.key("Delete")
        await waitForTabOrder(app, before)

        await citeOnceTerminalHasOutput(app)

        await app.waitForKey("terminal-panel")
        await app.idle()
        const [termView] = await app.keysWithPrefix("term-view:")
        const { x, y, width, height } = termView.bounds
        await app.call("input", {
          window: app.windowId,
          events: [{ type: "click", x: x + width / 2, y: y + height / 2, button: "right" }],
        })
        const citeItem = await waitForMenuItem(app, "引用到对话")
        const beforeMenuCite = await app.composerValue()
        await app.call("act", { window: app.windowId, id: citeItem.id, action: "press" })
        await app.waitForComposerChange(beforeMenuCite)
        await app.waitForKey("terminal-panel")
        await app.pressKey("dock-close")
        await app.waitForNoKey("terminal-panel")

        await app.focusText("消息输入框")
        await app.type("跑一下终端回环")
        await app.key("Enter")
        await app.waitForText("终端回环完成", 60_000)
        verifyAgentLoop(results)
        assert.ok(
          !(await app.getNodes()).some((n) => n.key === "terminal-panel"),
          "agent terminals should open in the background",
        )

        await app.pressKey((await waitForPrefix(app, "grp:")).key)
        await app.waitForText("已启动终端 e2e-probe · node probe.mjs")
        const [step] = (await app.getNodes()).filter((n) => n.label?.startsWith("已启动终端"))
        await app.pressKey(step.key)
        await app.pressKey((await waitForPrefix(app, "term-open:")).key)
        await app.waitForKey(`term-view:${results[0].id}`, 10_000)
        await app.focusKey(`term-tab:${results[0].id}`)
        await app.key("Delete")
        await app.waitForNoKey(`term-tab:${results[0].id}`)
        await app.pressKey("dock-close")
        await app.waitForNoKey("dock-close")
        await app.waitForText("终端已关闭")

        await app.pressKey("view-browser")
        await app.waitForKey("browser-panel", 10_000)
        await app.pressKey("browser-close-panel")
        await app.waitForText("关闭浏览器面板？")
        await app.pressText(/^关闭$/)
        await app.waitForNoKey("browser-panel")

        await app.pressKey("view-browser")
        await app.waitForKey("browser-panel", 10_000)
        await app.waitForKey("browser-new", 10_000)
        await app.pressKey("browser-new")
        await app.waitForKey("browser-reload", 10_000)
        await app.waitForKey("browser-back", 10_000)

        await app.pressKey("view-browser")
        await app.waitForNoKey("browser-panel")
      },
    )
    console.log("e2e: 06-terminal passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}

async function citeOnceTerminalHasOutput(app) {
  const before = await app.composerValue()
  const deadline = performance.now() + 30_000
  while (performance.now() < deadline) {
    await app.pressKey("term-cite")
    await sleep(500)
    if ((await app.composerValue()) !== before) break
  }
  await app.waitForComposerChange(before, 1_000)
  await app.waitForKey("terminal-panel", 1_000)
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
