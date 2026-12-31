import { execFile } from "node:child_process"
import { mkdir, writeFile } from "node:fs/promises"
import { join } from "node:path"
import { promisify } from "node:util"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const execFileAsync = promisify(execFile)

async function initGitFixture(cwd) {
  const git = (...args) => execFileAsync("git", args, { cwd, windowsHide: true })
  await git("init", "-q", "-b", "main")
  await git("config", "user.email", "e2e@piggy.local")
  await git("config", "user.name", "PiggyE2E")
  await git("config", "core.autocrlf", "false")
  await mkdir(join(cwd, "src"), { recursive: true })
  await writeFile(
    join(cwd, "src/app.go"),
    'package main\n\nfunc main() {\n\tprintln("hello")\n}\n',
    "utf8",
  )
  await writeFile(join(cwd, "README.md"), "# Workspace Fixture\n\n- Native tree\n", "utf8")
  await writeFile(join(cwd, "spacing.txt"), "keep\n", "utf8")
  await mkdir(join(cwd, "zz"), { recursive: true })
  for (const name of bulkFiles) await writeFile(join(cwd, "zz", name), "before\n", "utf8")
  await git("add", ".")
  await git("commit", "-q", "-m", "chore: initial commit")
  await writeFile(
    join(cwd, "src/app.go"),
    'package main\n\nfunc main() {\n\tprintln("workspace_sentinel_token")\n}\n',
    "utf8",
  )
  await writeFile(join(cwd, "src/helper.go"), "package main\n\nfunc helper() {}\n", "utf8")
  await writeFile(join(cwd, "spacing.txt"), "keep  \n", "utf8")
  for (const name of bulkFiles) await writeFile(join(cwd, "zz", name), "after\n", "utf8")
}

const bulkFiles = Array.from({ length: 30 }, (_, i) => `bulk-${String(i + 1).padStart(2, "0")}.txt`)

export async function runWorkspaceScenario(binPath) {
  const sandbox = await createSandbox("workspace")
  await initGitFixture(sandbox.cwd)
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "工作区面板验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "请检查工作区变更" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(
        assistantMsg(
          [{ type: "text", text: "已完成改动，请在右侧面板审阅。" }],
          Date.now() - 50_000,
        ),
      )
    },
  })

  const gw = await startFauxGateway(sandbox, { responses: [] })

  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_GATEWAY_URL: gw.origin,
        PIGGY_GATEWAY_TOKEN: gw.token,
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PIGGY_CWD: sandbox.cwd,
        WEBVIEW2_USER_DATA_FOLDER: join(sandbox.dir, "webview"),
      },
      async (app) => {
        await app.clickText("工作区面板验证")
        await app.waitForText("已完成改动，请在右侧面板审阅。", 20_000)

        await app.pressKey("view-git")
        await app.waitForKey("workspace-panel")
        await app.waitForKey("transcript-list")
        await app.waitForNoKey("ws-git-search")
        await app.waitForText("app.go")

        await app.pressKey("ws-tree-toggle")
        await app.waitForText("提交记录")
        await app.waitForNoKey("ws-git-search")
        await app.waitForText("chore: initial commit")
        await app.pressKey("ws-tree-toggle")
        await app.waitForNoText("提交记录")

        await app.pressKey("ws-git-search-toggle")
        await app.waitForKey("ws-git-search")
        await app.waitForText("提交记录")
        await app.type("spacing")
        await app.waitForNoText("app.go")
        await app.key("Escape")
        await app.waitForText("app.go")
        await app.waitForKey("ws-git-search")
        await app.key("Escape")
        await app.waitForNoKey("ws-git-search")

        await app.waitForNoKey("diffcard:src/helper.go")
        await app.pressKey("ws-toggle-expand-all")
        await app.waitForKey("cite:src/app.go")
        await app.pressKey("ws-toggle-expand-all")
        await app.waitForNoKey("cite:src/app.go")

        await app.waitForNoKey("diffcard:src/helper.go")
        await app.clickText("helper.go")
        await waitForCardInFeed(app, "diffcard:src/helper.go")

        await app.pressKey("view-files")
        await app.waitForNoText("未打开文件")
        await app.waitForText("README.md")
        await app.clickText("README.md")
        await app.waitForKey("ws-md-toggle")
        await app.waitForText("Workspace Fixture")

        await app.pressKey("dock-expand")
        await app.waitForNoKey("transcript-list")
        await app.pressKey("dock-restore")
        await app.waitForKey("transcript-list")

        await app.pressKey("dock-expand")
        await app.waitForNoKey("transcript-list")
        await app.pressKey("ws-cite-file")
        await app.waitForText("已添加到聊天")
        await app.waitForNoKey("transcript-list")
        await app.waitForKey("workspace-panel")
        await app.pressKey("dock-restore")
        await app.waitForKey("transcript-list")
        await app.waitForText(/^\uFFFC\s*$/)
        await app.waitForKey("dock-expand")

        await app.pressKey("view-board")
        await app.waitForKey("board-panel")
        await app.waitForNoKey("workspace-panel")
        await app.waitForKey("transcript-list")
        await app.pressKey("view-files")
        await app.waitForKey("workspace-panel")
        await app.waitForNoKey("board-panel")
        await app.waitForNoKey("ws-file-filter")

        await app.pressKey("ws-tree-toggle")
        await app.pressKey("ws-file-search-toggle")
        await app.waitForKey("ws-file-filter")
        await app.focusKey("ws-file-filter")
        await app.type("? workspace_sentinel_token")
        await app.waitForText("L4", 10_000)
        await app.clickLastText("L4")
        await app.waitForText("src/app.go")
        await app.pressKey("ws-tree-toggle")

        const readmeTab = "ws-file-tab:README.md"
        const appTab = "ws-file-tab:src/app.go"
        await waitForFileTabs(app, [readmeTab, appTab])
        await app.waitForNoText("改动文件较多时默认折叠")
        await app.idle()
        await app.dragKey(appTab, readmeTab)
        await waitForFileTabs(app, [appTab, readmeTab])
        await app.focusKey(readmeTab)
        await app.key("Delete")
        await waitForFileTabs(app, [appTab])

        await app.pressKey("dock-close")
        await app.waitForNoKey("workspace-panel")
        await app.pressKey("view-files")
        await app.waitForKey("workspace-panel")
        await app.pressKey("view-files")
        await app.waitForNoKey("workspace-panel")
      },
    )
    console.log("e2e: 05-workspace passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}

async function waitForFileTabs(app, keys) {
  const deadline = performance.now() + 10_000
  let last = []
  while (performance.now() < deadline) {
    last = (await app.keysWithPrefix("ws-file-tab:")).map((n) => n.key)
    if (last.join() === keys.join()) return
    await new Promise((r) => setTimeout(r, 80))
  }
  throw new Error(`file tabs ${JSON.stringify(last)}, want ${JSON.stringify(keys)}`)
}

async function waitForCardInFeed(app, key) {
  const deadline = performance.now() + 10_000
  while (performance.now() < deadline) {
    const nodes = await app.getNodes()
    const feed = nodes.find((n) => n.key === "ws-git-feed")
    const card = nodes.find((n) => n.key === key)
    if (
      feed &&
      card &&
      card.bounds.y >= feed.bounds.y &&
      card.bounds.y < feed.bounds.y + feed.bounds.height
    )
      return
    await new Promise((r) => setTimeout(r, 80))
  }
  throw new Error(`timeout waiting for ${key} to scroll into the git feed`)
}
