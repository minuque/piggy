import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

export async function runBrowserScenario(binPath) {
  const sandbox = await createSandbox("browser")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "内置浏览器面板验证",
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
        await app.clickText("内置浏览器面板验证")
        await app.waitForText("已就绪，可以打开预览页面。", 20_000)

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

        await app.pressKey("view-chat")
        await app.waitForNoKey("browser-panel")
      },
    )
    console.log("e2e: 07-browser passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
