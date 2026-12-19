import assert from "node:assert/strict"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

export async function runComposerFocusScenario(binPath) {
  const sandbox = await createSandbox("composer-focus")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "聚焦输入验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "准备验证聚焦输入" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(
        assistantMsg([{ type: "text", text: "聚焦输入已就绪" }], Date.now() - 50_000),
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
        PIGGY_E2E_CLIPBOARD: "粘贴内容",
      },
      async (app) => {
        await app.waitForText("聚焦输入验证", 20_000)
        await app.clickText("聚焦输入验证")
        await app.waitForText("聚焦输入已就绪", 20_000)

        await app.clickText("准备验证聚焦输入")
        await app.type("聚焦打字")
        await app.waitForText("聚焦打字")
        const typed = await app.waitForKey("composer-input")
        assert.equal(
          typed.value,
          "聚焦打字",
          "typing into the transcript should reach the composer",
        )

        await app.clickText("聚焦输入已就绪")
        await app.key("Ctrl+V")
        await app.waitForText("聚焦打字粘贴内容")
        const pasted = await app.waitForKey("composer-input")
        assert.equal(
          pasted.value,
          "聚焦打字粘贴内容",
          "paste should append at the end of the draft",
        )
      },
    )
    console.log("e2e: 08-composer-focus passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
