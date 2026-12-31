import assert from "node:assert/strict"
import { mkdir, readFile, stat, writeFile } from "node:fs/promises"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"
import { seedSession } from "./seed.mjs"

export async function runSidebarScenario(binPath) {
  const sandbox = await createSandbox("sidebar")
  const alphaCwd = join(sandbox.dir, "alpha-app")
  const betaCwd = join(sandbox.dir, "beta-kit")
  const gammaCwd = join(sandbox.dir, "gamma-tmp")
  await mkdir(gammaCwd, { recursive: true })

  const s1 = await seedSession(sandbox.sessionDir, alphaCwd, {
    name: "主工作会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "检查 alpha 架构" }],
        timestamp: Date.now() - 10_000,
      })
    },
  })
  const s2 = await seedSession(sandbox.sessionDir, betaCwd, {
    name: "设计评审",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "评审 beta 样式" }],
        timestamp: Date.now() - 20_000,
      })
    },
  })
  await seedSession(sandbox.sessionDir, alphaCwd, {
    name: "子任务检查",
    parentSession: s1.file,
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "子任务内容" }],
        timestamp: Date.now() - 5_000,
      })
    },
  })
  await seedSession(sandbox.sessionDir, gammaCwd, {
    name: "待清理任务",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "清理测试" }],
        timestamp: Date.now() - 30_000,
      })
    },
  })

  await writeFile(
    join(sandbox.piggyHome, "native-sidebar.json"),
    JSON.stringify({ pinnedIds: [s2.id] }),
    "utf8",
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
        PIGGY_CWD: alphaCwd,
      },
      async (app) => {
        await app.waitForText("置顶 (1)", 20_000)
        await app.waitForText("置顶 (1)")
        await app.waitForText("alpha-app")
        await app.waitForText("设计评审")
        await app.waitForText("主工作会话")
        await app.waitForNoText("子任务检查")
        await app.pressKey(`fold:${s1.id}`)
        await app.waitForText("子任务检查")
        await app.pressKey(`fold:${s1.id}`)
        await app.waitForNoText("子任务检查")

        await app.pressKey("scope-filter")
        await app.waitForText("按项目筛选")
        await app.clickLastText("beta-kit")
        await waitForFilterContains(sandbox, betaCwd)
        await app.waitForNoText("主工作会话")
        await app.waitForText("设计评审")
        await app.pressText("beta-kit 项目设置")
        await app.waitForText("危险操作")
        await app.pressKey("proj-icon-choose")
        await app.pressKey("icon-glyph:monitor")
        await app.waitForText("已保存")
        await app.pressKey("proj-pin-switch")
        await app.clickLastText("运行时")
        await app.waitForText("默认模型")
        await app.clickLastText("开启")
        await app.waitForText("全部恢复跟随")
        await app.pressKey("settings-close")
        await app.pressKey("scope-filter")
        await app.waitForText("取消置顶项目 beta-kit")
        await app.pressKey("scope-clear-all")
        await app.waitForText("主工作会话")
        await app.pressKey("scope-filter")

        await app.dragText("主工作会话", "设计评审")
        await app.waitForText("置顶 (2)")
        await waitForPinned(sandbox, [s1.id, s2.id])
        await app.waitForNoText("子任务检查")
        await app.pressKey(`fold:${s1.id}`)
        await app.waitForText("子任务检查")
        await app.pressKey(`fold:${s1.id}`)
        await app.waitForNoText("子任务检查")
        await app.dragText("主工作会话", "待清理任务")
        await app.waitForText("置顶 (1)")
        await waitForPinned(sandbox, [s2.id])
        await app.hoverText("设计评审")
        await app.pressKey(`settle:${s2.id}`)
        await app.waitForText("已归档 (1)")
        await app.pressKey("shelf-archived")
        await app.pressKey(`shelf-item:${s2.id}`)
        await app.waitForKey(`restore:${s2.id}`)
        await app.pressKey(`restore:${s2.id}`)
        await app.waitForNoKey(`restore:${s2.id}`)
        await app.pressKey("shelf-archived")
        await app.waitForText("已归档 (0)")
        await app.waitForText("置顶 (1)")

        await app.key("Ctrl+K")
        await app.waitForKey("command-palette-input")
        await app.type("子任务")
        await app.waitForText("子任务检查")
        await app.key("Enter")
        await app.waitForNoKey("command-palette-input")
        await app.waitForText("子任务内容")

        await app.pressKey("new-session")
        await app.waitForKey("command-palette-input")
        await app.key("Enter")
        await app.waitForNoKey("command-palette-input")
        await app.waitForText("草稿")

        await app.pressKey("open-settings")
        await app.waitForText("偏好")
        await app.pressKey("stab:appearance")
        await app.waitForText("侧栏布局")
        await app.pressText(/^收件箱$/)
        {
          const deadline = Date.now() + 10_000
          let mode = ""
          while (Date.now() < deadline) {
            try {
              mode = JSON.parse(
                await readFile(join(sandbox.piggyHome, "preferences.json"), "utf8"),
              ).sidebarMode
            } catch {}
            if (mode === "inbox") break
            await new Promise((r) => setTimeout(r, 200))
          }
          assert.equal(mode, "inbox")
        }
        await app.pressKey("settings-close")
        await app.waitForNoText("置顶 (1)")
        await app.waitForText("设计评审")

        await app.pressKey("scope-filter")
        await app.waitForText("按项目筛选")
        await app.pressText("gamma-tmp")
        await waitForFilterContains(sandbox, gammaCwd)
        await app.pressKey("scope-filter")

        await app.pressKey("open-settings")
        await app.pressKey("stab:projects")
        await app.waitForText("gamma-tmp")
        await app.clickLastText("gamma-tmp")
        await app.waitForKey("proj-detail-delete")
        await app.pressKey("proj-detail-delete")
        await app.waitForText("移除项目「gamma-tmp」？")
        await app.clickLastText("取消")
        await app.waitForNoText("移除项目「gamma-tmp」？")
        await app.waitForKey("proj-detail-delete")
        await app.pressKey("proj-detail-delete")
        await app.waitForText("移除项目「gamma-tmp」？")
        await app.clickLastText(/^移除并删除 \d+ 个会话$/)
        await app.waitForText("已移除项目「gamma-tmp」")
        await waitForFilterExcludes(sandbox, "gamma-tmp")
        await app.waitForNoText(/^gamma-tmp$/)
        await app.pressKey("settings-close")
        await app.waitForNoText("待清理任务")
      },
    )
    assert.ok(
      (await stat(gammaCwd)).isDirectory(),
      "local project directory on disk must not be deleted",
    )
    const prefs = JSON.parse(await readFile(join(sandbox.piggyHome, "preferences.json"), "utf8"))
    const iconValues = Object.values(prefs.projectIcons ?? {})
    assert.ok(
      iconValues.some((ic) => ic.kind === "glyph" && ic.glyph === "monitor"),
      "custom project icon should persist to preferences.json",
    )
    assert.ok(
      (prefs.pinnedProjects ?? []).some((p) => p.toLowerCase().endsWith("beta-kit")),
      "pinnedProjects should persist to preferences.json",
    )
    assert.ok(
      !(prefs.sidebarProjectFilter ?? []).some((p) => p.toLowerCase().endsWith("gamma-tmp")),
      "deleted project should be removed from sidebarProjectFilter",
    )
    const projPi = JSON.parse(await readFile(join(betaCwd, ".pi", "settings.json"), "utf8"))
    assert.deepEqual(
      projPi.defaultTools,
      ["+codemode"],
      "project Pi settings override should persist to .pi/settings.json",
    )
    console.log("e2e: 02-sidebar passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}

async function waitForFilterContains(sandbox, cwd) {
  const norm = (p) => p.replaceAll("\\", "/").toLowerCase()
  const deadline = Date.now() + 10_000
  let last = []
  while (Date.now() < deadline) {
    try {
      last =
        JSON.parse(await readFile(join(sandbox.piggyHome, "preferences.json"), "utf8"))
          .sidebarProjectFilter ?? []
    } catch {}
    if (last.some((p) => norm(p) === norm(cwd))) return
    await new Promise((r) => setTimeout(r, 100))
  }
  assert.ok(
    last.some((p) => norm(p) === norm(cwd)),
    `sidebarProjectFilter should contain ${cwd}, got ${JSON.stringify(last)}`,
  )
}

async function waitForFilterExcludes(sandbox, suffix) {
  const deadline = Date.now() + 10_000
  let last = []
  while (Date.now() < deadline) {
    try {
      last =
        JSON.parse(await readFile(join(sandbox.piggyHome, "preferences.json"), "utf8"))
          .sidebarProjectFilter ?? []
    } catch {}
    if (!last.some((p) => p.toLowerCase().endsWith(suffix))) return
    await new Promise((r) => setTimeout(r, 100))
  }
  assert.ok(
    !last.some((p) => p.toLowerCase().endsWith(suffix)),
    `sidebarProjectFilter should not contain ${suffix}`,
  )
}

async function waitForPinned(sandbox, ids) {
  const deadline = Date.now() + 10_000
  let last = []
  while (Date.now() < deadline) {
    try {
      last =
        JSON.parse(await readFile(join(sandbox.piggyHome, "native-sidebar.json"), "utf8"))
          .pinnedIds ?? []
    } catch {}
    if (last.join() === ids.join()) return
    await new Promise((r) => setTimeout(r, 100))
  }
  assert.deepEqual(last, ids)
}
