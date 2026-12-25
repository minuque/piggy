import assert from "node:assert/strict"
import { writeFile } from "node:fs/promises"
import { join } from "node:path"

import {
  createSandbox,
  fauxAssistantMessage,
  launchNativeWindow,
  root,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const SUGGESTION = "跑一遍测试再提交"

export async function runSuggestionScenario(binPath) {
  const sandbox = await createSandbox("suggestion")
  await writeFile(
    join(sandbox.piggyHome, "extensions.json"),
    JSON.stringify({
      enabled: [join(root, "packages/extensions/dist/prompt-suggestion/index.js")],
      disabled: [],
    }),
  )
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "下一句建议验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "先看登录模块" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "看完了" }], Date.now() - 50_000))
    },
  })

  const prompts = []
  const answer = (context) => {
    const { content } = context.messages.at(-1)
    const text = typeof content === "string" ? content : content.map((part) => part.text).join("")
    prompts.push(text)
    if (text.includes("Last assistant reply")) return fauxAssistantMessage(SUGGESTION)
    return fauxAssistantMessage(text.startsWith(SUGGESTION) ? "测试通过" : "登录修好了")
  }
  const gw = await startFauxGateway(sandbox, { responses: Array.from({ length: 8 }, () => answer) })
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
        await app.waitForText("下一句建议验证", 20_000)
        await app.clickText("下一句建议验证")
        await app.waitForText("看完了", 20_000)

        await app.focusKey("composer-input")
        await app.type("修一下登录")
        await app.key("Enter")
        await app.waitForText("登录修好了", 20_000)
        await app.waitForKey("composer-suggestion", 20_000)
        assert.equal((await app.waitForKey("composer-input")).value ?? "", "")

        await app.key("Tab")
        await app.waitForText(SUGGESTION)
        await app.type("，谢谢")
        assert.equal((await app.waitForKey("composer-input")).value, `${SUGGESTION}，谢谢`)
        assert.ok(
          !prompts.some((text) => text.startsWith(SUGGESTION)),
          "accepting a suggestion must not send it",
        )

        await app.key("Enter")
        await app.waitForText("测试通过", 20_000)
        assert.ok(prompts.includes(`${SUGGESTION}，谢谢`))
      },
    )
    console.log("e2e: 18-suggestion passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
