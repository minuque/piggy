import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { existsSync } from "node:fs"
import { readFile, writeFile } from "node:fs/promises"
import { join } from "node:path"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxToolCall,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "./harness.mjs"
import { seedSession } from "./seed.mjs"

const TITLE = "补登录说明"

const git = (cwd, ...args) =>
  execFileSync("git", args, { cwd, encoding: "utf8", windowsHide: true }).trim()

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

export async function runDispatcherScenario(binPath) {
  const sandbox = await createSandbox("dispatcher")
  const { cwd } = sandbox
  await writeFile(join(cwd, "a.txt"), "一\n")
  git(cwd, "init", "-q", "-b", "main")
  git(cwd, "config", "user.name", "e2e")
  git(cwd, "config", "user.email", "e2e@example.com")
  git(cwd, "config", "commit.gpgsign", "false")
  git(cwd, "config", "core.autocrlf", "false")
  git(cwd, "add", ".")
  git(cwd, "commit", "-q", "-m", "init")
  await seedSession(sandbox.sessionDir, cwd, {
    name: "普通会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "普通会话的历史" }],
        timestamp: Date.now() - 10_000,
      })
    },
  })

  let gw
  let asked = false
  const records = () => gw.gateway.dispatcher.records()
  const reply = async (context) => {
    const input = lastText(context)

    if (input.includes("派出去"))
      return fauxAssistantMessage(
        fauxToolCall("dispatch_task", { title: TITLE, prompt: "写登录说明", cwd, isolate: true }),
        { stopReason: "toolUse" },
      )
    if (input.includes("<sender ")) return fauxAssistantMessage("回执已经看到。")
    if (input.includes("写登录说明")) {
      asked = true
      return fauxAssistantMessage(
        fauxToolCall("ask_user_question", {
          questions: [
            {
              header: "语气",
              question: "说明用什么语气？",
              options: [
                { label: "简短", description: "一句话" },
                { label: "详细", description: "分步骤" },
              ],
            },
          ],
        }),
        { stopReason: "toolUse" },
      )
    }
    if (context.messages.at(-1).toolName === "ask_user_question") {
      const { worktreePath } = records()[0]
      await writeFile(join(worktreePath, "login.md"), "点登录\n")
      return fauxAssistantMessage("登录说明写好了。")
    }
    if (input.includes("还没提交的改动")) {
      const { worktreePath } = records()[0]
      git(worktreePath, "add", ".")
      git(worktreePath, "commit", "-q", "-m", "docs")
      return fauxAssistantMessage("改动已经提交。")
    }
    return fauxAssistantMessage("任务已经派出。")
  }

  gw = await startFauxGateway(sandbox, {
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
        PIGGY_CWD: cwd,
      },
      async (app) => {
        await app.waitForText("普通会话", 20_000)
        await app.pressKey("dispatcher-entry")
        await waitUntil(
          () => gw.gateway.dispatcher.options.ledger.dispatcherSessionId,
          "dispatcher session should be created",
        )
        await app.focusText("消息输入框")
        await app.type("派出去")
        await app.key("Enter")
        await app.waitForText("任务已经派出。")
        await app.pressText("调用 1 次工具")
        await app.pressText(`已派发任务 ${TITLE}`)
        await app.waitForText("打开任务会话")

        await waitUntil(() => asked && records()[0]?.status === "waiting_ask", "task should wait")
        await app.waitForText(`${TITLE} · 等待回答`)
        const { id, worktreePath } = records()[0]
        await app.pressKey("attention-bar")
        await app.pressKey(`attention-open:${id}`)
        await app.waitForText("说明用什么语气？")
        await app.waitForKey("header-parent")
        await app.waitForNoKey("attention-bar")
        await app.clickText("简短")
        await app.pressKey("submit-answer")
        await app.waitForText("登录说明写好了。")

        await app.pressKey("header-parent")
        await app.waitForText(`${TITLE} · 已完成`)
        await app.waitForText(`任务完成：${TITLE}`)
        await app.waitForText("回执已经看到。")

        await app.pressKey("attention-bar")
        await app.waitForText("1 个新文件")
        await app.waitForText("改动还没提交，提交后才能合入")
        await app.waitForNoKey(`attention-merge:${id}`)
        await app.pressKey(`attention-commit:${id}`)
        await waitUntil(
          () => records()[0].status === "completed" && records()[0].diffStats?.aheadCommits === 1,
          "the child commits its work",
        )
        await app.waitForNoKey("attention-panel")
        await app.pressKey("attention-bar")
        await app.waitForText("1 个文件")
        await app.waitForKey(`attention-merge:${id}`)
        await app.pressKey(`attention-merge:${id}`)
        await app.waitForText(`已合入「${TITLE}」`)
        assert.equal(await readFile(join(cwd, "login.md"), "utf8"), "点登录\n")
        await app.waitForNoKey(`attention-merge:${id}`)
        await app.pressKey(`attention-cleanup:${id}`)
        await app.waitForNoKey("attention-bar")
        assert.equal(existsSync(worktreePath), false)
        assert.equal(records()[0].cleaned, true)
      },
    )
    console.log("e2e: 14-dispatcher passed")
  } finally {
    await gw.stop()
    for (const { worktreePath } of records())
      if (worktreePath && existsSync(worktreePath))
        git(cwd, "worktree", "remove", "--force", worktreePath)
    await sandbox.cleanup()
  }
}
