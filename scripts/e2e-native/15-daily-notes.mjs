import assert from "node:assert/strict"
import { existsSync } from "node:fs"
import { readFile } from "node:fs/promises"
import { join } from "node:path"

import { localDailyDate } from "@piggy/protocol"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxToolCall,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "./harness.mjs"

const APPENDED = "代理补的待办"

function lastText({ messages }) {
  const { content } = messages.at(-1)
  return typeof content === "string" ? content : content.map((part) => part.text ?? "").join("")
}

async function waitUntil(check, message, timeoutMs = 15_000) {
  const deadline = performance.now() + timeoutMs
  while (performance.now() < deadline) {
    if (await check()) return
    await sleep(100)
  }
  throw new Error(message)
}

export async function runDailyNotesScenario(binPath) {
  const sandbox = await createSandbox("daily-notes")
  const today = localDailyDate()
  const file = join(sandbox.piggyHome, "daily", `${today}.md`)
  const stored = async () => (existsSync(file) ? readFile(file, "utf8") : "")
  const received = []

  const reply = async (context) => {
    if (context.messages.at(-1).role === "toolResult") return fauxAssistantMessage("笔记已处理。")
    const input = lastText(context)
    received.push(input)
    if (input.includes("升级依赖"))
      return fauxAssistantMessage(
        fauxToolCall("daily_edit", { mode: "append", text: `- [ ] ${APPENDED}` }),
        { stopReason: "toolUse" },
      )
    return fauxAssistantMessage("收到批注。")
  }

  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: Array.from({ length: 8 }, () => reply),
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
        await app.waitForKey("daily-entry", 20_000)
        await app.idle().catch(() => {})
        await app.key("Ctrl+Shift+D")
        await app.waitForKey("daily-editor")
        await app.waitForText(today)
        assert.equal(await stored(), "", "opening must not create a note")
        await app.pressKey("view-board")
        await app.waitForNoKey("daily-editor")
        await app.pressKey("dock-close")
        await app.waitForNoKey("dock-close")
        await app.waitForNoKey("view-daily")
        await app.pressKey("daily-entry")
        await app.waitForKey("daily-editor")

        await app.focusKey("daily-editor")
        for (const text of ["-", " ", "[", " ", "]", " ", "升级依赖"]) await app.type(text)
        await waitUntil(async () => (await stored()) === "- [ ] 升级依赖\n", "the todo is saved")
        await app.waitForText("每日笔记 · 1 项待办")

        await app.pressKey("daily-dispatch")
        await waitUntil(
          async () => /升级依赖 \[→ Piggy\]\(piggy:\/\/session\/[^)]+\)/.test(await stored()),
          "the note links the dispatcher",
        )
        await app.waitForText("笔记已处理。")
        assert.match(received[0], new RegExp(`${today}[\\s\\S]*- \\[ \\] 升级依赖`))
        await waitUntil(async () => (await stored()).includes(APPENDED), "the agent appended")
        await app.pressText("调用 1 次工具")
        await app.pressText("已修改每日笔记")
        await app.pressText("打开每日笔记")
        await app.waitForKey("daily-editor")
        await app.waitForText(APPENDED)

        await app.focusKey("daily-editor")
        await app.key("Ctrl+End")
        await app.key("Enter")
        await app.type("正在写")
        await waitUntil(async () => (await stored()).includes("正在写"), "typing is saved")
        const { sessionId } = await gw.gateway.dailyNotes
          .read(today)
          .then(({ rev, content }) =>
            gw.gateway.dailyNotes
              .edit(today, { mode: "append", text: "旁边追加的一行", expectedRev: rev }, "agent")
              .then(() => ({ sessionId: content.match(/session\/([^)]+)/)[1] })),
          )
        await app.waitForText("旁边追加的一行")
        await app.type("没断")
        await waitUntil(async () => {
          const text = await stored()
          return text.includes("正在写没断") && text.includes("旁边追加的一行")
        }, "the caret survives a live edit")

        await app.key("End")
        await app.key("Enter")
        for (const text of ["[文档](https://example.com/a", ")"]) await app.type(text)
        await waitUntil(
          async () => (await stored()).includes("[文档](https://example.com/a)"),
          "a typed link is saved as a link",
        )
        await app.waitForNoText("https://example.com/a")

        await app.key("Ctrl+Home")
        await app.key("Shift+End")
        await app.pressKey("daily-comment")
        await app.waitForKey("note-text")
        await app.type("只看破坏性变更")
        await app.pressKey("note-save")
        await app.waitForKey("daily-comments")
        await app.waitForText("只看破坏性变更")
        assert.equal((await stored()).includes("只看破坏性变更"), false)
        const [comment] = await gw.gateway.dailyNotes.comments(today)
        assert.equal(comment.body, "只看破坏性变更")
        await app.waitForText(/每日笔记 · 4 项待办 · 1 条批注/)

        await app.pressKey(`daily-comment-delete:${comment.id}`)
        await app.waitForNoKey(`daily-comment:${comment.id}`)
        await app.waitForText("批注已删除")
        await app.pressText("撤销")
        await app.waitForKey(`daily-comment:${comment.id}`)
        assert.deepEqual(await gw.gateway.dailyNotes.comments(today), [comment])

        await app.pressKey(`daily-comment-send:${comment.id}`)
        await waitUntil(
          () =>
            received.some((text) => text.includes(comment.id) && text.includes("只看破坏性变更")),
          "the dispatcher gets the comment",
        )
        await waitUntil(
          async () => (await gw.gateway.dailyNotes.comments(today))[0].sessionId === sessionId,
          "the comment remembers its session",
        )
        await app.pressKey(`daily-comment-resolve:${comment.id}`)
        await app.waitForNoKey(`daily-comment:${comment.id}`)

        await app.focusKey("daily-editor")
        await app.key("Ctrl+End")
        await app.type("最后一笔")
        await app.key("Ctrl+Shift+D")
        await app.waitForNoKey("daily-editor")
        await waitUntil(async () => (await stored()).includes("最后一笔"), "leaving flushes", 3_000)
      },
    )
    console.log("e2e: 15-daily-notes passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
