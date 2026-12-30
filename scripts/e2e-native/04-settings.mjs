import assert from "node:assert/strict"
import { mkdir, readFile, writeFile } from "node:fs/promises"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, sleep, startFauxGateway } from "./harness.mjs"

async function waitForState(app, key, state, present) {
  const deadline = performance.now() + 10_000
  while (performance.now() < deadline) {
    const node = (await app.getNodes()).find((n) => n.key === key)
    if (node && (node.states ?? []).includes(state) === present) return
    await sleep(100)
  }
  throw new Error(`timeout waiting for ${key} to ${present ? "be" : "stop being"} ${state}`)
}

export async function runSettingsScenario(binPath) {
  const sandbox = await createSandbox("settings")
  const skillPath = join(sandbox.agentDir, "skills", "show-me", "SKILL.md")
  const promptPath = join(sandbox.agentDir, "prompts", "review.md")
  await mkdir(join(sandbox.agentDir, "skills", "show-me", "scripts"), { recursive: true })
  await writeFile(
    skillPath,
    "---\nname: show-me\ndescription: 用图解释当前话题\n---\n\n# show-me\n\n把当前话题画成结构图。\n",
  )
  await writeFile(join(sandbox.agentDir, "skills", "show-me", "scripts", "run.sh"), "echo ok\n")
  await mkdir(join(sandbox.agentDir, "prompts"), { recursive: true })
  await writeFile(
    promptPath,
    '---\ndescription: 审查当前改动\nargument-hint: "<file>"\n---\n\n请审查 $ARGUMENTS。\n',
  )
  const brokenPath = join(sandbox.piggyHome, "extensions", "e2e-broken.ts")
  await mkdir(join(sandbox.piggyHome, "extensions"), { recursive: true })
  await writeFile(brokenPath, 'export default function () {\n  throw new Error("boom-e2e")\n}\n')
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
        await app.waitForText("还没有会话", 20_000)
        await app.pressKey("open-settings")
        await app.waitForText("应用与更新")
        await app.waitForText("偏好")
        await app.waitForText("关于与支持")
        await app.waitForKey("about-guide")

        await app.pressKey("stab:appearance")
        await app.waitForText("侧栏布局")
        await app.waitForText("字体与字号")

        await app.pressKey("stab:keybindings")
        await app.pressKey("kb-record:piggy.session.new")
        await app.waitForNoKey("kb-record:piggy.session.new")
        await app.key("Ctrl+Alt+J")
        await app.waitForKey("kb-reset:piggy.session.new")
        await app.hoverText("新建会话")
        await app.waitForKey("kb-clear:piggy.session.new")
        await app.pressKey("kb-clear:piggy.session.new")
        await app.waitForNoKey("kb-clear:piggy.session.new")
        await app.pressKey("kb-reset:piggy.session.new")
        await app.waitForNoKey("kb-reset:piggy.session.new")

        await app.pressKey("stab:models")
        await app.waitForText("E2e Faux")
        await app.waitForKey("provider-rail")
        await app.waitForKey("provider-add")
        await app.pressKey("provider-add")
        await app.waitForText("获取模型列表")
        await app.waitForKey("cp-id")
        await app.waitForKey("cp-baseurl")
        await app.pressKey("cp-cancel")
        await app.waitForText("E2e Faux")
        await app.pressKey("pexp:faux:faux-1")
        await app.waitForText("最大输出")
        await app.pressKey("mparams-back")

        await app.pressKey("stab:core")
        await app.waitForText("多数改动对新会话生效")
        await app.waitForText("上下文与费用")
        await app.waitForKey("pi-core-trigger")
        await app.pressKey("pi-core-trigger")
        await app.waitForText("或在终端运行")
        await app.pressKey("pi-core-trigger")
        await app.waitForNoText("或在终端运行")

        await app.pressKey("stab:mcp")
        await app.waitForText("还没有 MCP 服务")
        await app.waitForNoKey("mcp-rail")
        await app.waitForKey("mcp-empty-add")
        await app.pressKey("mcp-empty-add")
        await app.waitForText("新增 MCP 服务")
        await app.waitForKey("mcp-create-json")
        await app.pressKey("mcp-create-cancel")
        await app.waitForKey("mcp-empty")

        await app.pressKey("stab:extensions")
        await app.waitForText("Piggy 扩展")
        await app.waitForText("来自 Pi")
        await app.waitForText("始终启用")
        await app.waitForNoText(/^[A-Z]:\\.*index\.[jt]s$/)
        await app.waitForText("boom-e2e")
        await app.pressKey("ext-head:" + brokenPath)
        await app.waitForKey("ext-failure-reload")
        await writeFile(brokenPath, "export default function () {}\n")
        await app.pressKey("ext-failure-reload")
        await app.waitForNoKey("ext-failure-reload")
        await app.waitForNoText("boom-e2e")
        await app.pressKey("ext-back")
        await app.waitForText("Piggy 扩展")

        const extNodes = await app.getNodes()
        const headOf = (name) =>
          extNodes.find(
            (n) =>
              n.key?.startsWith("ext-head:") &&
              new RegExp(`[\\\\/]${name}[\\\\/]index\\.`).test(n.key),
          )
        const autoRenameHead = headOf("auto-rename")
        assert.ok(autoRenameHead, "auto-rename extension row header should exist")
        await app.pressKey(autoRenameHead.key)
        await app.waitForKey("ext-back")
        const autoRenamePath = autoRenameHead.key.slice("ext-head:".length)
        await app.clickText("说明")
        await app.waitForText("架构图解")
        await app.pressKey(`ext-arch:${autoRenamePath}`)
        await app.waitForKey(`ext-arch-zoom:${autoRenamePath}`)
        await app.pressKey(`ext-arch-toggle:${autoRenamePath}`)
        await app.waitForText("flowchart")
        await app.pressKey(`ext-arch-toggle:${autoRenamePath}`)
        await app.pressKey("ext-back")
        await app.waitForText("Piggy 扩展")
        const modelToolsHead = headOf("model-tools")
        assert.ok(modelToolsHead, "model-tools extension row header should exist")
        await app.pressKey(modelToolsHead.key)
        await app.waitForText("model_list")
        await app.pressKey("ext-back")

        await app.pressKey("stab:skills")
        await app.waitForKey("sk-head:" + skillPath)
        await app.pressKey("sk-head:" + skillPath)
        await app.waitForKey("sk-files:" + skillPath)
        await app.waitForText("用图解释当前话题")
        await app.waitForKey("skill-main:" + skillPath + ":md-toggle")
        await app.pressText(/^run\.sh$/)
        await app.waitForNoKey("skill-main:" + skillPath + ":md-toggle")
        await app.pressKey("skill-back")
        await app.waitForKey("sk-search")

        await app.pressKey("stab:prompts")
        await app.waitForKey("pr-head:" + promptPath)
        await app.pressKey("pr-head:" + promptPath)
        await app.waitForKey("prompt-file:" + promptPath + ":md-toggle")
        await app.waitForText("审查当前改动")
        await app.pressKey("prompt-back")
        await app.pressKey("prompt-new")
        await app.focusKey("prompt-new-name")
        await app.type("review")
        await app.pressKey("prompt-new-create")
        await app.waitForText("已经有同名提示词")
        await app.pressKey("prompt-new-cancel")
        await app.pressKey("prompt-new")
        await app.focusKey("prompt-new-name")
        await app.type("e2e-release")
        await app.pressKey("prompt-new-create")
        const createdPath = join(sandbox.agentDir, "prompts", "e2e-release.md")
        await app.waitForKey("prompt-file:" + createdPath + ":md-toggle")
        assert.equal(await readFile(createdPath, "utf8"), "---\ndescription:\n---\n")
        await app.pressKey("prompt-back")
        await app.waitForKey("pr-head:" + createdPath)

        await app.pressKey("stab:projects")
        await app.waitForText("还没有项目目录")

        await app.pressKey("stab:notifications")
        await app.waitForText("应用内")
        await app.waitForText("提示音")
        await app.waitForText("系统原生通知")
        await app.waitForKey("pref-notify-sound")
        await app.waitForKey("pref-notify-volume")
        await app.waitForKey("pref-notify-complete-sound")
        await app.waitForKey("pref-notify-input-sound")
        await app.waitForKey("pref-notify-error-sound")
        await app.waitForKey("pref-notify-complete-sound-preview")

        const blockedSessionPos = await app.waitForKey("pref-notify-session-pos:top-center")
        assert.ok(
          (blockedSessionPos.states ?? []).includes("disabled"),
          "session position top-center should be disabled when used by general toast",
        )
        const blockedToastPos = await app.waitForKey("pref-notify-toast-pos:top-right")
        assert.ok(
          (blockedToastPos.states ?? []).includes("disabled"),
          "toast position top-right should be disabled when used by session notice",
        )
        await app.pressKey("pref-notify-session-pos:bottom-right")
        await app.waitForText("已保存")
        await waitForState(app, "pref-notify-toast-pos:bottom-right", "disabled", true)
        await app.pressKey("pref-notify-complete-sound-preview")

        await app.waitForKey("pref-notify-complete")
        await app.waitForKey("pref-notify-input")
        await app.waitForKey("pref-notify-error")
        await app.pressKey("pref-notify-complete")
        await app.waitForText("已保存")
        await app.pressKey("pref-notify")
        await app.waitForText("已保存")

        await app.pressKey("stab:general")
        await app.waitForText("应用与更新")
        await app.waitForText("关于与支持")

        await app.pressKey("about-guide")
        await app.waitForText("你的 Pi 都接上了")
        await app.pressKey("ob-skip")
        await app.waitForNoKey("ob-skip")
        await app.waitForText("应用与更新")

        await app.pressKey("settings-close")
        await app.waitForKey("new-session")

        if (process.platform !== "darwin") {
          await app.waitForKey("window-minimize")
          await app.waitForKey("window-maximize")
          await app.waitForKey("window-close")
          await app.quit(() => app.pressKey("window-close"))
        }
      },
    )

    const prefsRaw = await readFile(join(sandbox.piggyHome, "preferences.json"), "utf8")
    const prefs = JSON.parse(prefsRaw)
    assert.equal(prefs.notify, false, "notify preference must persist to disk")
    assert.equal(prefs.notifyComplete, false, "notifyComplete preference must persist to disk")
    assert.equal(
      prefs.notifySessionPosition,
      "bottom-right",
      "notifySessionPosition preference must persist to disk",
    )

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
        await app.waitForText("还没有会话", 20_000)
        await app.pressKey("open-settings")
        await app.waitForText("偏好")
        await app.pressKey("stab:notifications")
        await app.waitForText("系统原生通知")
        await waitForState(app, "pref-notify", "checked", false)
        await waitForState(app, "pref-notify-complete", "checked", false)
        await waitForState(app, "pref-notify-session-pos:bottom-right", "checked", true)
        await waitForState(app, "pref-notify-toast-pos:bottom-right", "disabled", true)
      },
    )

    console.log("e2e: 04-settings passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
