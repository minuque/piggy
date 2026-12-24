import { mkdir, writeFile } from "node:fs/promises"
import { join } from "node:path"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  fauxToolCall,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const EXTENSION_SOURCE = `import { existsSync } from "node:fs"
import { join } from "node:path"

export default function typingGuardProbe(pi) {
  pi.registerTool({
    name: "typing_guard_confirm",
    label: "Typing Guard Confirm",
    description: "Ask for confirmation once a gate file appears",
    parameters: {
      type: "object",
      properties: { gate: { type: "string" } },
      required: ["gate"],
    },
    exposure: "model-only",
    executionMode: "sequential",
    execute: async (_id, params, signal, _onUpdate, ctx) => {
      const gate = join(ctx.cwd, String(params?.gate ?? "typing-guard.gate"))
      while (!existsSync(gate)) {
        if (signal?.aborted) return { content: [{ type: "text", text: "已中止" }] }
        await new Promise((resolve) => setTimeout(resolve, 20))
      }
      const allowed = await ctx.ui.confirm("确认继续？", "扩展请求测试")
      return { content: [{ type: "text", text: allowed ? "允许" : "拒绝" }] }
    },
  })
}
`

function toolCall(gate, id) {
  return fauxAssistantMessage(fauxToolCall("typing_guard_confirm", { gate }, { id }), {
    stopReason: "toolUse",
  })
}

export async function runTypingGuardScenario(binPath) {
  const sandbox = await createSandbox("typing-guard")
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "输入守卫会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "准备输入守卫测试" }],
        timestamp: Date.now() - 10_000,
      })
      mgr.appendMessage(
        assistantMsg([{ type: "text", text: "输入守卫测试已就绪" }], Date.now() - 9_000),
      )
    },
  })
  await mkdir(join(sandbox.piggyHome, "extensions"), { recursive: true })
  await writeFile(join(sandbox.piggyHome, "extensions", "typing-guard-probe.ts"), EXTENSION_SOURCE)

  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: [
      () => toolCall("typing-guard-1.gate", "call-guard-1"),
      () => fauxAssistantMessage(fauxText("确认已处理")),
      () => fauxAssistantMessage(fauxText("排队草稿已处理")),
      () => toolCall("typing-guard-2.gate", "call-guard-2"),
      () => fauxAssistantMessage(fauxText("第二次确认完成")),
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
        await app.waitForText("输入守卫会话", 20_000)
        await app.clickText("输入守卫会话")
        await app.waitForText("输入守卫测试已就绪")
        await app.focusText("消息输入框")
        await app.type("开始守卫测试")
        await app.key("Enter")
        await app.waitForKey("stop-turn", 15_000)

        await app.focusText("消息输入框")
        for (const ch of "正在输入的草稿") await app.type(ch)
        await writeFile(join(sandbox.cwd, "typing-guard-1.gate"), "1")
        for (const ch of "继续") {
          await sleep(150)
          await app.type(ch)
        }
        await app.waitForText("确认继续？", 10_000)
        await app.waitForKey("add-attachment")
        await app.key("Enter")
        await app.waitForText("1 条待发", 10_000)
        await app.waitForText("确认继续？", 5_000)
        await app.waitForKey("submit-answer", 5_000)
        await sleep(1600)
        await app.key("Enter")
        await app.waitForNoText("确认继续？", 10_000)
        await app.waitForText("确认已处理", 15_000)
        await app.waitForText("排队草稿已处理", 15_000)

        await app.focusText("消息输入框")
        await app.type("第二次守卫测试")
        await app.key("Enter")
        await app.waitForKey("stop-turn", 15_000)

        await app.focusText("消息输入框")
        for (const ch of "空闲释放测试") await app.type(ch)
        await writeFile(join(sandbox.cwd, "typing-guard-2.gate"), "1")
        await app.waitForText("确认继续？", 10_000)
        await app.waitForKey("add-attachment")
        await sleep(1600)
        await app.waitForKey("submit-answer", 5_000)
        await sleep(1200)
        await app.key("Enter")
        await app.waitForNoText("确认继续？", 10_000)
        await app.waitForText("第二次确认完成", 15_000)
      },
    )
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
  console.log("e2e: 08-typing-guard passed")
}
