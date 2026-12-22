import assert from "node:assert/strict"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  launchNativeWindow,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

export async function runReplyNotesScenario(binPath) {
  const sandbox = await createSandbox("reply-notes")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "批注验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "给个改法" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(
        assistantMsg(
          [{ type: "text", text: "先写盘再广播。\n\n超时后标成失败。" }],
          Date.now() - 50_000,
        ),
      )
    },
  })

  let prompt = ""
  const gw = await startFauxGateway(sandbox, {
    responses: [
      (context) => {
        const { content } = context.messages.findLast((m) => m.role === "user")
        prompt = typeof content === "string" ? content : content.map((c) => c.text ?? "").join("")
        return fauxAssistantMessage(fauxText("两条批注都收到了"))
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
        const annotate = async (text, comment) => {
          await app.waitForText(text)
          const { bounds } = (await app.getNodes()).find(
            (n) => n.role === "text" && (n.label || n.value || "").startsWith(text),
          )
          const y = bounds.y + bounds.height / 2
          const x = bounds.x + bounds.width - 2
          await app.call("input", {
            window: app.windowId,
            events: [
              { type: "pointerDown", x: bounds.x + 1, y },
              { type: "pointerMove", x: bounds.x + 40, y },
              { type: "pointerMove", x, y },
              { type: "pointerUp", x, y },
            ],
          })
          await app.waitForKey("note-add")
          await app.pressKey("note-add")
          await app.waitForKey("note-text")
          await app.type(comment)
        }

        await app.waitForText("批注验证", 20_000)
        await app.clickText("批注验证")
        await annotate("先写盘再广播", "会慢多少")
        await app.key("Enter")
        await app.waitForNoKey("note-text")
        assert.match((await app.waitForKey("composer-input")).value, /先写盘再广播。\n+会慢多少/)
        await annotate("超时后标成失败", "怎么重试")
        await app.key("Ctrl+Enter")
        await app.waitForText("两条批注都收到了")
        await app.waitForText("会慢多少")
        await app.waitForText("怎么重试")
      },
    )
    assert.equal(prompt, "> 先写盘再广播。\n\n会慢多少\n\n> 超时后标成失败。\n\n怎么重试")
    console.log("e2e: 13-reply-notes passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
