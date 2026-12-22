import assert from "node:assert/strict"
import { readFile } from "node:fs/promises"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { assistantMsg, seedSession, toolResultMsg } from "./seed.mjs"

const NOTICE = /^外部的 Pi 还有一个回合没结束/
const SESSION = "外部会话"

const text = (value) => [{ type: "text", text: value }]
const ask = (value) => ({ role: "user", content: text(value), timestamp: Date.now() })

export async function runExternalScenario(binPath) {
  const sandbox = await createSandbox("external")
  const { file, manager: pi } = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: SESSION,
    build: (mgr) => mgr.appendMessage(ask("外部提问")),
  })
  const gw = await startFauxGateway(sandbox)
  const env = {
    PIGGY_GATEWAY_URL: gw.origin,
    PIGGY_GATEWAY_TOKEN: gw.token,
    PIGGY_SESSION_DIR: sandbox.sessionDir,
    PIGGY_HOME: sandbox.piggyHome,
    PIGGY_CWD: sandbox.cwd,
  }

  try {
    await launchNativeWindow(binPath, env, async (app) => {
      await app.waitForText(SESSION, 40_000)
      const before = await readFile(file)
      await app.clickText(SESSION)
      await app.waitForText(NOTICE)
      assert.deepEqual(await readFile(file), before, "跟随外部会话时不应写文件")

      pi.appendMessage(assistantMsg(text("外部第一步"), Date.now(), "toolUse"))
      await app.waitForText("外部第一步")
      await app.waitForText(NOTICE)
      pi.appendMessage(assistantMsg(text("外部说完了"), Date.now()))
      await app.waitForText("外部说完了")
      await app.waitForNoText(NOTICE)

      pi.appendMessage(ask("外部追问"))
      await app.waitForText("外部追问")
      await app.waitForText(NOTICE)
      pi.appendMessage(toolResultMsg("call-1", "bash", "外部工具输出", Date.now()))

      await app.pressKey("external-continue")
      await app.waitForText("从这里继续？")
      await app.pressText("已停下，继续")
      await app.waitForNoText(NOTICE)
      await app.waitForText(/^从这里继续/)

      pi.appendMessage(ask("外部又来了"))
      await app.waitForText("外部又来了")
      await app.waitForText(NOTICE)
      const original = await readFile(file)
      await app.pressKey("external-fork")
      await app.waitForNoText(NOTICE)
      assert.deepEqual(await readFile(file), original, "分叉不应改动原会话")
    })
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
  console.log("e2e: 12-external passed")
}
