import assert from "node:assert/strict"
import { createServer } from "node:http"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, sleep, startFauxGateway } from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const SECRETS = ["hunter2-login", "sk-shown-in-clear", "918273"]
const PAGE = `<!doctype html><title>登录页</title><body style="background:#fff">
<input aria-label="账号" value="visible-account">
<input aria-label="密码" type="password" value="${SECRETS[0]}">
<input aria-label="显示的密码" type="text" autocomplete="current-password" value="${SECRETS[1]}">
<input aria-label="验证码" autocomplete="one-time-code" value="${SECRETS[2]}">
<input aria-label="空密码" type="password">
</body>`

export async function runBrowserScenario(binPath) {
  const sandbox = await createSandbox("browser")
  const seeded = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "浏览器验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "看看网页" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "网页就绪" }], Date.now() - 50_000))
    },
  })
  const site = createServer((_, response) => {
    response.setHeader("content-type", "text/html; charset=utf-8")
    response.end(PAGE)
  })
  await new Promise((resolve) => site.listen(0, "127.0.0.1", resolve))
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
        WEBVIEW2_USER_DATA_FOLDER: join(sandbox.dir, "webview"),
      },
      async (app) => {
        const host = async (call) => {
          const outcome = await gw.gateway.protocol.hostBroker.invoke({
            sessionId: seeded.id,
            ...call,
          })
          assert.ok(outcome.ok, JSON.stringify(outcome.error))
          return outcome.result
        }

        await app.clickText("浏览器验证")
        await app.waitForText("网页就绪", 20_000)
        const { tab } = await host({
          op: "browser.open",
          url: `http://127.0.0.1:${site.address().port}/`,
          reveal: true,
        })
        await app.waitForKey("browser-panel", 10_000)

        let snapshot = ""
        for (let tries = 0; tries < 50 && !snapshot.includes("账号"); tries += 1) {
          await sleep(100)
          snapshot = (await host({ op: "browser.snapshot", tabId: tab.id })).snapshot
        }
        assert.match(snapshot, /"账号" value="visible-account"/)
        for (const secret of SECRETS)
          assert.equal(snapshot.includes(secret), false, `a secret reached the model: ${snapshot}`)
        assert.equal(snapshot.match(/\[filled\]/g)?.length, 3, snapshot)

        await app.pressKey("browser-annotate")
        await app.waitForKey("annotate-done", 20_000)
        await app.pressKey("lightbox-close")
        await app.waitForNoKey("annotate-done")
        assert.equal(
          (await app.keysWithPrefix("att-preview:")).length,
          0,
          "closing attaches nothing",
        )

        await app.pressKey("browser-annotate")
        await app.waitForKey("annotate-done", 20_000)
        await app.pressKey("annotate-done")
        await app.waitForNoKey("annotate-done", 20_000)
        assert.equal(
          (await app.keysWithPrefix("att-preview:")).length,
          1,
          "the picture is attached",
        )
      },
    )
    console.log("e2e: 21-browser passed")
  } finally {
    await gw.stop()
    site.close()
    await sandbox.cleanup()
  }
}
