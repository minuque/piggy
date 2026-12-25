import assert from "node:assert/strict"
import { mkdir, readFile, writeFile } from "node:fs/promises"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, sleep, startFauxGateway } from "./harness.mjs"

async function waitForArchDiagram(app, extPath) {
  await app.waitForKey(`ext-arch-zoom:${extPath}`)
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
        await app.waitForText("暂无会话", 20_000)
        await app.pressKey("open-settings")
        await app.waitForText("应用与更新")
        await app.waitForText("通用偏好")
        await app.waitForText("关于与支持")
        await app.waitForKey("about-guide")
        await app.waitForNoKey("row-gateway")
        await app.waitForNoKey("stab:about")

        await app.pressKey("stab:appearance")
        await app.waitForText("侧栏布局")
        await app.waitForText("字体与字号")
        await app.waitForText("对话排版与界面文字预览")

        await app.pressKey("stab:models")
        await app.waitForText("E2e Faux")
        await app.waitForKey("provider-rail")
        await app.waitForKey("provider-add")
        await app.pressKey("provider-add")
        await app.waitForText("基本信息")
        await app.waitForKey("cp-id")
        await app.waitForKey("cp-baseurl")
        await app.pressKey("cp-cancel")
        await app.waitForText("E2e Faux")
        await app.pressKey("pexp:faux:faux-1")
        await app.waitForText("最大输出")
        await app.pressKey("pexp:faux:faux-1")

        await app.pressKey("stab:core")
        await app.waitForText("Pi Core 运行时")
        await app.waitForText("Pi 核心运行设置")
        await app.waitForKey("pi-core-trigger")
        await app.pressKey("pi-core-trigger")
        await app.waitForText("或使用以下命令手动更新")
        await app.pressKey("pi-core-trigger")
        await app.waitForNoText("或使用以下命令手动更新")

        await app.pressKey("stab:mcp")
        await app.waitForText("MCP 服务器")
        await app.waitForKey("mcp-rail")
        await app.waitForKey("mcp-add")
        await app.pressKey("mcp-add")
        await app.waitForText("新增 MCP 服务")
        await app.waitForKey("mcp-create-json")
        await app.pressKey("mcp-create-cancel")
        await app.waitForKey("mcp-rail")

        await app.pressKey("stab:extensions")
        await app.waitForText("Piggy 扩展")
        await app.waitForText("Pi 扩展")
        await app.waitForText("自动重命名会话")
        await app.waitForText("核心")
        await app.waitForNoText(/^[A-Z]:\\.*index\.[jt]s$/)
        const extNodes = await app.getNodes()
        assert.ok(
          !extNodes.some((n) => n.key === "ext-new-btn"),
          "new extension button should not be present",
        )
        const autoRenameHead = extNodes.find(
          (n) =>
            typeof n.key === "string" &&
            n.key.startsWith("ext-head:") &&
            n.key.includes("auto-rename"),
        )
        assert.ok(autoRenameHead, "auto-rename extension row header should exist")
        const autoRenameCap = autoRenameHead.key.replace("ext-head:", "ext-cap-cmd:")
        assert.ok(
          extNodes.some((n) => n.key === autoRenameCap),
          "auto-rename capability trigger should exist",
        )
        await app.pressKey(autoRenameCap)
        await app.waitForText("/auto-rename")
        await app.pressKey(autoRenameHead.key)
        await app.waitForText("触发时机")
        await app.waitForText("extension-settings.json")
        await app.waitForKey("ext-back")
        await app.waitForNoText("源码")
        const autoRenamePath = autoRenameHead.key.slice("ext-head:".length)
        await app.clickText("说明")
        await app.waitForText("交互演示")
        await app.waitForText("架构图解")
        await app.waitForText("首轮对话")
        await app.clickText("架构图解")
        await waitForArchDiagram(app, autoRenamePath)
        await app.pressKey(`ext-arch-toggle:${autoRenamePath}`)
        await app.waitForText("flowchart")
        await app.pressKey(`ext-arch-toggle:${autoRenamePath}`)
        await app.pressKey("ext-back")
        await app.waitForText("Piggy 扩展")
        const terminalHead = extNodes.find(
          (n) => n.key?.startsWith("ext-head:") && /[\\/]terminal[\\/]index\./.test(n.key),
        )
        assert.ok(terminalHead, "terminal extension row header should exist")
        const terminalPath = terminalHead.key.slice("ext-head:".length)
        await app.pressKey(terminalHead.key)
        await app.waitForText("起服务不抢窗口")
        await app.clickText("架构图解")
        await waitForArchDiagram(app, terminalPath)
        await app.pressKey("ext-back")
        await app.waitForText("Piggy 扩展")
        const boardHead = extNodes.find(
          (n) => n.key?.startsWith("ext-head:") && /[\\/]board[\\/]index\./.test(n.key),
        )
        assert.ok(boardHead, "board extension row header should exist")
        const boardPath = boardHead.key.slice("ext-head:".length)
        await app.pressKey(boardHead.key)
        await app.waitForText("每个会话拥有独立画板")
        await app.clickText("架构图解")
        await waitForArchDiagram(app, boardPath)
        await app.pressKey("ext-back")
        await app.waitForText("Piggy 扩展")
        const modelToolsHead = extNodes.find(
          (n) => n.key?.startsWith("ext-head:") && /[\\/]model-tools[\\/]index\./.test(n.key),
        )
        assert.ok(modelToolsHead, "model-tools extension row header should exist")
        const modelToolsToolCap = modelToolsHead.key.replace("ext-head:", "ext-cap-tool:")
        assert.ok(
          extNodes.some((n) => n.key === modelToolsToolCap),
          "model-tools tool capability trigger should exist",
        )
        await app.pressKey(modelToolsToolCap)
        await app.waitForText("model_list")
        const modelToolsPath = modelToolsHead.key.slice("ext-head:".length)
        await app.pressKey(modelToolsHead.key)
        await app.waitForText("先看能用哪些模型")
        await app.pressKey(`${modelToolsPath}:details:0`)
        await app.waitForText("generate_images")
        await app.pressKey("ext-back")
        await app.waitForText("Piggy 扩展")

        await app.pressKey("stab:skills")
        await app.waitForText("启用技能斜杠命令")
        const skillCmdsBefore = await app.waitForKey("skill-cmds")
        const skillCmdsChecked = (skillCmdsBefore.states ?? []).includes("checked")
        await app.pressKey("skill-cmds")
        await app.waitForText("已保存")
        let skillCmdsAfter = skillCmdsBefore
        for (let i = 0; i < 50; i++) {
          const nodes = await app.getNodes()
          skillCmdsAfter = nodes.find((n) => n.key === "skill-cmds") ?? skillCmdsAfter
          if ((skillCmdsAfter.states ?? []).includes("checked") !== skillCmdsChecked) break
          await sleep(100)
        }
        assert.equal(
          (skillCmdsAfter.states ?? []).includes("checked"),
          !skillCmdsChecked,
          "skill-cmds switch should reflect saved value after reload",
        )

        await app.waitForKey("sk-head:" + skillPath)
        await app.pressKey("sk-head:" + skillPath)
        await app.waitForKey("sk-file:" + skillPath + ":scripts/run.sh")
        await app.waitForText("用图解释当前话题")
        await app.pressKey("skill-back")
        await app.waitForText("启用技能斜杠命令")

        await app.pressKey("stab:prompts")
        await app.waitForText(/^提示词 \(\d+\)$/)
        await app.waitForKey("pr-head:" + promptPath)
        await app.pressKey("pr-head:" + promptPath)
        await app.waitForKey("prompt-file:" + promptPath + ":md-toggle")
        await app.waitForText("审查当前改动")
        await app.pressKey("prompt-back")
        await app.waitForText(/^提示词 \(\d+\)$/)

        await app.pressKey("stab:projects")
        await app.waitForText("设置应用于")

        await app.pressKey("stab:notifications")
        await app.waitForText("应用内通知")
        await app.waitForText("提示音")
        await app.waitForText("系统通知")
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
        let nextBlockedToast
        for (let i = 0; i < 40; i++) {
          const nodes = await app.getNodes()
          nextBlockedToast = nodes.find((n) => n.key === "pref-notify-toast-pos:bottom-right")
          if ((nextBlockedToast?.states ?? []).includes("disabled")) break
          await sleep(100)
        }
        assert.ok(
          (nextBlockedToast?.states ?? []).includes("disabled"),
          "toast position bottom-right should become disabled after session notice moves there",
        )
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

        await app.pressKey("about-changelog")
        await app.waitForKey("changelog-close")
        const versions = (await app.keysWithPrefix("cl:")).map((n) => n.key)
        assert.ok(versions.length > 1, "changelog should list every released version")
        await app.pressKey(versions[1])
        await app.waitForText(`${versions[1].slice(3)} 更新内容`)
        await app.pressKey("changelog-close")
        await app.waitForNoKey("changelog-close")

        await app.pressKey("about-guide")
        await app.waitForText("你的 Pi 都接上了")
        await app.pressKey("ob-skip")
        await app.waitForNoKey("ob-skip")
        await app.waitForText("应用与更新")

        await app.pressKey("settings-close")
        await app.waitForKey("new-session")

        await app.waitForNoKey("window-pin")

        if (process.platform !== "darwin") {
          await app.waitForKey("window-minimize")
          await app.waitForKey("window-maximize")
          const closeNode = await app.waitForKey("window-close")
          assert.ok(
            closeNode.bounds && closeNode.bounds.width > 0 && closeNode.bounds.height > 0,
            "window-close button should render with visible bounds",
          )
          await app.pressKey("window-close")
          await app.exited()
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
        await app.waitForText("暂无会话", 20_000)
        await app.pressKey("open-settings")
        await app.waitForText("通用偏好")
        await app.pressKey("stab:notifications")
        await app.waitForText("系统通知")
        await sleep(150)
        const nodes = await app.getNodes()
        const notifySwitch = nodes.find((n) => n.key === "pref-notify")
        assert.ok(notifySwitch, "pref-notify switch should exist after restart")
        assert.ok(
          !(notifySwitch.states ?? []).includes("checked"),
          "persisted notify=false should remain unchecked after restart",
        )
        const completeSwitch = nodes.find((n) => n.key === "pref-notify-complete")
        assert.ok(completeSwitch, "pref-notify-complete switch should exist after restart")
        assert.ok(
          !(completeSwitch.states ?? []).includes("checked"),
          "persisted notifyComplete=false should remain unchecked after restart",
        )
        const sessionBottomRight = nodes.find(
          (n) => n.key === "pref-notify-session-pos:bottom-right",
        )
        assert.ok(
          sessionBottomRight,
          "pref-notify-session-pos:bottom-right should exist after restart",
        )
        assert.ok(
          (sessionBottomRight.states ?? []).includes("checked"),
          "persisted notifySessionPosition=bottom-right should remain checked after restart",
        )
        const toastBottomRight = nodes.find((n) => n.key === "pref-notify-toast-pos:bottom-right")
        assert.ok(
          (toastBottomRight?.states ?? []).includes("disabled"),
          "toast position bottom-right should remain disabled after restart",
        )
      },
    )

    console.log("e2e: 04-settings passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
