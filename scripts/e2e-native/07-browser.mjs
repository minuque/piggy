import { createServer } from "node:http"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  fauxToolCall,
  launchNativeWindow,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const FIXTURE_HTML = `<!doctype html>
<html>
<head><meta charset="utf-8"><title>Piggy Browser Fixture</title></head>
<body>
  <h1>Piggy Browser E2E</h1>
  <p id="count">count=0</p>
  <button id="inc" onclick="window.__c=(window.__c||0)+1;document.getElementById('count').textContent='count='+window.__c">Increment</button>
  <button id="boom" onclick="console.error('PIGGY_PAGE_BOOM')">Trigger Error</button>
</body>
</html>`

function startFixtureServer() {
  return new Promise((resolve, reject) => {
    const server = createServer((_req, res) => {
      res.writeHead(200, { "Content-Type": "text/html; charset=utf-8" })
      res.end(FIXTURE_HTML)
    })
    server.once("error", reject)
    server.listen(0, "127.0.0.1", () => {
      const addr = server.address()
      resolve({
        port: addr.port,
        close: () => new Promise((done) => server.close(() => done())),
      })
    })
  })
}

function refForLabel(snapshotText, label) {
  const escaped = label.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")
  const match = snapshotText.match(new RegExp(`"${escaped}"[^\\n]*\\[ref=(e\\d+)\\]`))
  return match ? match[1] : ""
}

export async function runBrowserScenario(binPath) {
  const fixture = await startFixtureServer()
  const sandbox = await createSandbox("browser")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "内置浏览器联动验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "准备验证内置浏览器" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(
        assistantMsg([{ type: "text", text: "已就绪，可以打开预览页面。" }], Date.now() - 50_000),
      )
    },
  })

  let tabId = "tab-1"
  let incRef = ""
  let boomRef = ""

  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: [
      () =>
        fauxAssistantMessage(fauxToolCall("browser_open", { port: fixture.port }), {
          stopReason: "toolUse",
        }),
      (context) => {
        const last = JSON.stringify(context.messages.findLast((m) => m.role === "toolResult") ?? {})
        const match = last.match(/tab-\d+/)
        if (match) tabId = match[0]
        return fauxAssistantMessage(fauxToolCall("browser_snapshot", { tabId }), {
          stopReason: "toolUse",
        })
      },
      (context) => {
        const last = context.messages.findLast((m) => m.role === "toolResult")
        const raw =
          typeof last?.content === "string"
            ? last.content
            : (last?.content ?? []).map((p) => p.text ?? "").join("\n")
        incRef = refForLabel(raw, "Increment")
        boomRef = refForLabel(raw, "Trigger Error")
        return fauxAssistantMessage(
          fauxToolCall("browser_act", { tabId, action: "click", ref: incRef }),
          { stopReason: "toolUse" },
        )
      },
      () =>
        fauxAssistantMessage(
          fauxToolCall("browser_act", { tabId, action: "click", ref: boomRef }),
          { stopReason: "toolUse" },
        ),
      () =>
        fauxAssistantMessage(fauxToolCall("browser_snapshot", { tabId }), {
          stopReason: "toolUse",
        }),
      (context) => {
        const last = context.messages.findLast((m) => m.role === "toolResult")
        const raw =
          typeof last?.content === "string"
            ? last.content
            : (last?.content ?? []).map((p) => p.text ?? "").join("\n")
        const okCount = raw.includes("count=1")
        const okErr = raw.includes("PIGGY_PAGE_BOOM")
        return fauxAssistantMessage(
          fauxText(
            okCount && okErr
              ? "浏览器回环校验通过：count=1 · PIGGY_PAGE_BOOM"
              : `浏览器校验异常：${raw}`,
          ),
        )
      },
      () =>
        fauxAssistantMessage(fauxToolCall("browser_act", { tabId, action: "click", ref: incRef }), {
          stopReason: "toolUse",
        }),
      (context) => {
        const last = JSON.stringify(context.messages.findLast((m) => m.role === "toolResult") ?? {})
        return fauxAssistantMessage(
          fauxText(
            last.includes("human_control")
              ? "接管校验通过：human_control"
              : `未拦截接管操作：${last}`,
          ),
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
        await app.clickText("内置浏览器联动验证")
        await app.waitForText("已就绪，可以打开预览页面。", 20_000)

        await app.pressKey("view-browser")
        await app.waitForKey("browser-panel", 10_000)
        await app.pressKey("browser-close-panel")
        await app.waitForText("关闭浏览器面板？")
        await app.pressText(/^关闭$/)
        await app.waitForNoKey("browser-panel")

        await app.focusText("消息输入框")
        await app.type("打开本地页面并点击测试")
        await app.key("Enter")

        await app.waitForText("浏览器回环校验通过：count=1 · PIGGY_PAGE_BOOM", 25_000)
        await app.waitForNoKey("browser-panel")

        await app.pressKey("view-browser")
        await app.waitForKey("browser-panel", 10_000)
        await app.waitForText("Piggy Browser Fixture", 15_000)

        await app.pressKey("browser-control")
        await app.waitForText("交还 AI", 10_000)

        await app.pressKey("view-browser")
        await app.waitForNoKey("browser-panel")

        await app.focusText("消息输入框")
        await app.type("再点一次按钮")
        await app.key("Enter")
        await app.waitForText("接管校验通过：human_control", 20_000)
      },
    )
    console.log("e2e: 07-browser passed")
  } finally {
    await gw.stop()
    await fixture.close()
    await sandbox.cleanup()
  }
}
