import assert from "node:assert/strict"
import { readFile } from "node:fs/promises"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, sleep, startFauxGateway } from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

function launchArgs(sandbox, gw) {
  return {
    PIGGY_GATEWAY_URL: gw.origin,
    PIGGY_GATEWAY_TOKEN: gw.token,
    PIGGY_SESSION_DIR: sandbox.sessionDir,
    PIGGY_HOME: sandbox.piggyHome,
    PIGGY_CWD: sandbox.cwd,
  }
}

async function storeIncludes(storePath, text, want) {
  for (let i = 0; i < 40; i++) {
    let raw = ""
    try {
      raw = await readFile(storePath, "utf8")
    } catch {}
    if (raw.includes(text) === want) return true
    await sleep(100)
  }
  return false
}

export async function runDraftsScenario(binPath) {
  const sandbox = await createSandbox("drafts")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "草稿保留会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "之前的提问" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "之前的回答" }], Date.now() - 50_000))
    },
  })
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "另一个会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "另一个提问" }],
        timestamp: Date.now() - 30_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "另一个回答" }], Date.now() - 20_000))
    },
  })
  const gw = await startFauxGateway(sandbox)
  const draftText = "重启后还在的草稿"
  const storePath = join(sandbox.piggyHome, "native-composer.json")
  try {
    await launchNativeWindow(binPath, launchArgs(sandbox, gw), async (app) => {
      await app.waitForText("草稿保留会话", 20_000)
      await app.clickText("草稿保留会话")
      await app.waitForText("之前的回答")
      await app.focusText("消息输入框")
      await app.type(draftText)
      await app.waitForText(draftText)
      assert.ok(
        await storeIncludes(storePath, draftText, true),
        "draft should be persisted to disk after typing",
      )
    })

    await launchNativeWindow(binPath, launchArgs(sandbox, gw), async (app) => {
      await app.waitForText("草稿保留会话", 20_000)
      await app.clickText("草稿保留会话")
      await app.waitForText("之前的回答")
      await app.waitForText(draftText, 15_000)
      await app.focusText("消息输入框")
      await app.key("Ctrl+S")
      await app.waitForText("暂存 1", 10_000)
      await app.waitForNoText(draftText, 10_000)
      await app.clickText("暂存 1")
      await app.waitForText("刚刚", 10_000)
      await app.clickText(draftText)
      await app.waitForText(draftText, 10_000)
      await app.waitForNoKey("composer-stash-tab", 10_000)
    })
    console.log("e2e: 10-drafts passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
