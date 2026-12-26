import assert from "node:assert/strict"
import { readdir } from "node:fs/promises"
import { join, resolve } from "node:path"

import { SessionManager } from "@earendil-works/pi-coding-agent"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  fauxToolCall,
  launchNativeWindow,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedRichHistorySession, seedSession } from "./seed.mjs"

async function waitForForkOf(sessionDir, parentFile, timeoutMs = 15_000) {
  const deadline = performance.now() + timeoutMs
  while (performance.now() < deadline) {
    for (const name of await readdir(sessionDir)) {
      if (!name.endsWith(".jsonl")) continue
      const header = SessionManager.open(join(sessionDir, name)).getHeader()
      if (header?.parentSession && resolve(header.parentSession) === resolve(parentFile))
        return name
    }
    await new Promise((r) => setTimeout(r, 100))
  }
  throw new Error(`no fork of ${parentFile}`)
}

async function waitForPrefix(app, prefix, timeoutMs = 10_000) {
  const deadline = performance.now() + timeoutMs
  while (performance.now() < deadline) {
    const nodes = await app.keysWithPrefix(prefix)
    if (nodes.length > 0) return nodes
    await new Promise((r) => setTimeout(r, 80))
  }
  throw new Error(`timeout waiting for key ${prefix}*`)
}

function deferred() {
  let resolve
  const promise = new Promise((res) => {
    resolve = res
  })
  return { promise, resolve }
}

function lastText({ messages }) {
  const { content } = messages.at(-1)
  return typeof content === "string" ? content : content.map((part) => part.text ?? "").join("")
}

export async function runConversationScenario(binPath) {
  const sandbox = await createSandbox("conversation")
  await seedRichHistorySession(sandbox.sessionDir, sandbox.cwd)
  const secondary = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "草稿隔离会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "这是第二个会话的历史" }],
        timestamp: Date.now() - 120_000,
      })
      mgr.appendMessage(
        assistantMsg([{ type: "text", text: "第二个会话已完成上一轮" }], Date.now() - 110_000),
      )
    },
  })

  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "压缩过的会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: `压缩前的长提问 ${"细节 ".repeat(400)}` }],
        timestamp: Date.now() - 100_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "压缩前的回答" }], Date.now() - 90_000))
      const kept = mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "保留下来的提问" }],
        timestamp: Date.now() - 80_000,
      })
      mgr.appendMessage(
        assistantMsg([{ type: "text", text: "保留下来的回答" }], Date.now() - 70_000),
      )
      mgr.appendCompaction("之前讨论了压缩前的长提问。", kept, 200)
    },
  })

  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "分页历史会话",
    build(mgr) {
      const base = Date.now() - 3_600_000

      for (let i = 1; i <= 14; i++) {
        mgr.appendMessage({
          role: "user",
          content: [{ type: "text", text: `分页第 ${i} 轮提问` }],
          timestamp: base + i * 60_000,
        })
        mgr.appendMessage(
          assistantMsg([{ type: "text", text: `分页第 ${i} 轮回答` }], base + i * 60_000 + 1_000),
        )
      }
    },
  })

  const turnStarted = deferred()
  const releaseTurn = deferred()
  const releaseSubagent = deferred()
  let callIndex = 0
  let firstPrompt
  let askResult = ""

  const replyWithSubagent = async (context) => {
    const input = lastText(context)

    if (input.includes("派一个子代理"))
      return fauxAssistantMessage(
        fauxToolCall("subagent_spawn", { name: "reviewer", task: "检查登录流程" }),
        { stopReason: "toolUse" },
      )
    if (input.includes("Started reviewer")) return fauxAssistantMessage("子代理已经派出。")
    if (input.includes("<sender ")) return fauxAssistantMessage("主会话收到了汇报。")
    if (input.includes("再确认一次")) return fauxAssistantMessage("子代理确认无误。")
    await releaseSubagent.promise
    return fauxAssistantMessage("登录流程没有问题。")
  }

  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: [
      async (context) => {
        callIndex++
        const last = context.messages.findLast((m) => m.role === "user")
        firstPrompt =
          typeof last.content === "string"
            ? last.content
            : last.content
                .filter((c) => c.type === "text")
                .map((c) => c.text)
                .join("")
        turnStarted.resolve()
        await releaseTurn.promise
        return fauxAssistantMessage(fauxText("第一轮真实流式完成"))
      },
      () => {
        callIndex++
        return fauxAssistantMessage(
          fauxToolCall(
            "ask_user_question",
            {
              questions: [
                {
                  header: "测试策略",
                  question: "优先强化哪一层测试？",
                  options: [
                    { label: "真实端到端", description: "覆盖完整链路" },
                    { label: "纯性能基准", description: "锁住帧率分配" },
                  ],
                },
              ],
            },
            { id: "call-ask-e2e" },
          ),
          { stopReason: "toolUse" },
        )
      },
      (context) => {
        callIndex++
        askResult = context.messages
          .filter((m) => m.role === "toolResult" && m.toolName === "ask_user_question")
          .flatMap((m) => m.content.filter((c) => c.type === "text").map((c) => c.text))
          .join("")
        return fauxAssistantMessage(fauxText("已收到选择并完成端到端闭环。"))
      },
      ...Array.from({ length: 6 }, () => replyWithSubagent),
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
        await app.waitForText("复杂历史会话", 20_000)
        await app.waitForKey("home-project-picker")
        await app.clickText("复杂历史会话")
        await app.waitForText("历史改动已完成，等待下一步指令。")
        await app.waitForText("编辑 1 个文件，读 1 次文件")
        await app.waitForText("+2")
        await app.waitForText("-1")

        await app.pressText("编辑 1 个文件，读 1 次文件")
        await app.waitForText(/^读 main\.go$/)
        await app.pressText(/^读 main\.go$/)
        await app.waitForText("加载完整输出")
        await app.pressText(/^加载完整输出$/)
        await app.waitForText("line-175: FULL_OUTPUT_SENTINEL")

        await app.pressKey("model-picker")
        await app.waitForKey("model-filter")
        await app.waitForText("faux/faux-fast")
        await app.clickLastText("faux/faux-fast")
        await app.waitForText("faux/faux-fast")
        await app.pressKey("model-picker")
        await app.waitForKey("model-filter")
        await app.clickLastText("faux/faux-1")
        await app.waitForText("faux/faux-1")

        await app.focusText("消息输入框")
        for (const ch of "# 检查") await app.type(ch)
        await app.key("Shift+Enter")
        for (const ch of "**粗体** 和 `go test` 以及 _斜体_ a_b_c 2*3 <kbd>x</kbd> ")
          await app.type(ch)
        await app.key("Shift+Enter")
        await app.type("@main")
        await app.waitForText(/^main\.go$/)
        await app.key("Down")
        await app.key("Enter")
        await app.key("Enter")

        await turnStarted.promise
        const sent =
          "# 检查\n\n**粗体** 和 `go test` 以及 *斜体* a_b_c 2*3 <kbd>x</kbd> \n\n@src/main.go"
        if (firstPrompt.split("\n\n<file ")[0] !== sent) {
          throw new Error(`unexpected prompt: ${JSON.stringify(firstPrompt)}`)
        }
        await app.waitForKey("stop-turn")

        await app.focusText("消息输入框")
        await app.type("流式期间的排队任务")
        await app.key("Enter")
        await app.waitForText("流式期间的排队任务")
        await app.waitForText(/^引导$/)

        await app.focusText("消息输入框")
        await app.type("旁边的草稿")
        await app.hoverText("流式期间的排队任务")
        await app.pressText(/^编辑$/)
        await app.waitForText("编辑待发 · 第 1 条")
        await app.focusText("消息输入框")
        await app.key("Ctrl+A")
        await app.type("修改后的排队引导任务")
        await app.key("Enter")
        await app.waitForNoText("编辑待发 · 第 1 条")
        await app.waitForText("修改后的排队引导任务")
        await app.waitForText("旁边的草稿")

        await app.hoverText("修改后的排队引导任务")
        await app.pressText(/^编辑$/)
        await app.waitForText("编辑待发 · 第 1 条")
        await app.pressText(/^取消$/)
        await app.waitForNoText("编辑待发 · 第 1 条")
        await app.waitForText("修改后的排队引导任务")
        await app.waitForText("旁边的草稿")

        await app.focusText("消息输入框")
        await app.key("Ctrl+A")
        await app.key("Backspace")
        await app.key("Ctrl+Enter")
        await app.waitForNoText(/^引导$/)
        await app.waitForText("修改后的排队引导任务")
        releaseTurn.resolve()

        await app.waitForText("第一轮真实流式完成", 15_000)
        await app.waitForText("优先强化哪一层测试？", 15_000)

        await app.waitForKey("add-attachment")
        await app.clickText("真实端到端")
        await app.pressKey("submit-answer")
        await app.waitForText("已收到选择并完成端到端闭环。", 15_000)
        assert.match(askResult, /真实端到端/)
        await app.waitForText("已回答")
        await app.waitForNoKey("stop-turn", 10_000)

        await app.pressKey("context-ring")
        await app.hoverText(/^消息 \S+$/)
        await app.waitForText(/^工具结果$/)
        await app.pressKey("context-group-messages")
        await app.waitForKey("context-preview-list")
        await app.waitForText(/^按顺序$/)
        await app.waitForText(/^工具调用$/)
        await app.waitForText("请读取并修改 src/main.go")
        await app.clickText(/^按大小$/)
        await app.waitForText(/^工具结果 · \d+$/)
        await app.waitForText("请读取并修改 src/main.go")
        await app.pressKey("context-preview-close")
        await app.waitForNoKey("context-preview-list")

        await app.focusText("消息输入框")
        await app.type("留在主会话的草稿")
        await app.waitForText("留在主会话的草稿")
        await app.dragText("草稿隔离会话", "消息输入框")
        await app.waitForText(/^留在主会话的草稿 草稿隔离会话\s*$/)
        await app.type("@草稿")
        await app.waitForText("补全建议")
        await app.key("Enter")
        await app.waitForText(/^留在主会话的草稿 草稿隔离会话 草稿隔离会话\s*$/)
        await app.clickText("草稿隔离会话")
        await app.waitForText("这是第二个会话的历史")
        await app.clickText("复杂历史会话")
        await app.waitForText("留在主会话的草稿")

        const extMgr = SessionManager.open(secondary.file)
        extMgr.appendMessage(
          assistantMsg([{ type: "text", text: "外部进程写入的新消息" }], Date.now()),
        )
        await app.pressKey(secondary.id)
        await app.waitForText("这是第二个会话的历史")
        await app.waitForText("外部进程写入的新消息", 15_000)

        await app.clickText("压缩过的会话")
        await app.waitForText("保留下来的回答")
        await app.pressKey("context-ring")
        await app.waitForText(/^消息 \S+ ↓\d/)
        await app.waitForText(/^工具 \S+$/)
        await app.hoverText(/^消息 \S+ ↓\d/)
        await app.waitForText(/^比上一次请求少 \d/)
        await app.waitForText(/^已释放 [1-9]\d* tokens$/)
        await app.pressKey("context-group-messages")
        await app.waitForKey("context-preview-list")
        await app.clickText(/^变化$/)
        await app.waitForText("上一次请求之后：压缩")
        await app.clickText(/^压缩前的长提问/)
        await app.waitForText(/^−$/)
        await app.waitForText(/^\+$/)
        await app.pressKey("context-preview-close")
        await app.waitForNoKey("context-preview-list")

        await app.clickText("分页历史会话")
        await app.waitForText("分页第 14 轮回答")
        await app.focusKey("transcript-list")
        await app.key("Home")
        await app.pressKey("load-older-history")
        await app.waitForNoKey("load-older-history")
        await app.waitForText("分页第 5 轮提问")
        await app.focusKey("transcript-list")
        await app.key("Home")
        await app.waitForText("分页第 1 轮提问")

        await app.clickText("草稿隔离会话")
        await app.waitForText("第二个会话已完成上一轮")
        await app.pressText("从这里分叉")
        await app.waitForText("分叉到新会话？")
        await app.pressText(/^确认$/)
        await app.waitForNoText("分叉到新会话？")
        await waitForForkOf(sandbox.sessionDir, secondary.file)
        await app.waitForText("第二个会话已完成上一轮")

        await app.focusText("消息输入框")
        await app.type("/tree")
        await app.waitForText("浏览会话树，切换到别的分支")
        await app.key("Enter")
        await app.waitForKey("session-tree")
        await app.focusKey("session-tree-search")
        await app.type("历史")
        await app.key("Enter")
        await app.waitForText("切换到这条记录？")
        await app.waitForText("总结离开的分支")
        await app.pressText(/^确认$/)
        await app.waitForNoKey("session-tree")
        await app.waitForNoText("第二个会话已完成上一轮")
        await app.waitForText(/^这是第二个会话的历史\s*$/)

        await app.focusText("消息输入框")
        await app.key("Ctrl+A")
        await app.type("!!echo piggy-$((40+2))")
        await app.waitForText("只在本地看")
        await app.key("Enter")
        await app.waitForNoText("只在本地看")
        await app.waitForText(/^piggy-42\s*$/, 15_000)
        await app.waitForText(/^不发给模型 · $/)
        await app.waitForText(/^完成$/)

        await app.focusText("消息输入框")
        await app.type("派一个子代理")
        await app.key("Enter")
        await app.waitForText("子代理已经派出。", 15_000)
        await app.pressKey("subagents-details-toggle")
        await app.waitForText(/^运行中$/)
        releaseSubagent.resolve()
        await app.waitForText("主会话收到了汇报。", 15_000)
        await app.waitForText("reviewer 已汇报")
        await app.pressKey("subagents-archive-all")
        await app.waitForNoKey("subagents-archive-all")
        await app.pressKey("subagents-archived")
        const [archived] = await waitForPrefix(app, "subagent-restore:")
        await app.pressKey(archived.key.replace("subagent-restore:", "subagent-row:"))
        await app.pressKey("task-preview-open-session")
        await app.waitForNoKey("task-preview-dialog")
        await app.waitForText("登录流程没有问题。")
        await app.focusText("消息输入框")
        await app.type("再确认一次")
        await app.key("Enter")
        await app.waitForText("子代理确认无误。", 15_000)
        await app.pressKey("header-parent")
        await app.waitForText("主会话收到了汇报。")
        await app.pressKey("subagents-details-toggle")
        await app.waitForKey("subagents-archive-all")
        await app.waitForNoKey("subagents-archived")

        if (callIndex < 3) {
          throw new Error(`expected at least 3 real faux turns, got ${callIndex}`)
        }
      },
    )
    console.log("e2e: 03-conversation passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
