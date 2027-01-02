import assert from "node:assert/strict"
import { cp, mkdir, readFile, realpath, symlink, writeFile } from "node:fs/promises"
import { dirname, join } from "node:path"

import {
  controlGateway,
  createSandbox,
  gatewayEntry,
  launchNativeWindow,
  sleep,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const SESSION = "后台任务会话"
const OUTDATED = "旧版本还有任务在运行"
const QUIT = "关闭 piggy？"

const closeMenus = [
  ["File", "Close Window"],
  ["文件", "关闭窗口"],
]

const pressClose = async (app) => {
  if (process.platform !== "darwin") return app.pressKey("window-close")
  let error
  for (const path of closeMenus) {
    try {
      return await app.call("menu", { window: app.windowId, path })
    } catch (err) {
      error = err
    }
  }
  throw error
}

async function until(read, accept, label, timeoutMs = 20_000) {
  const deadline = performance.now() + timeoutMs
  let last
  while (performance.now() < deadline) {
    last = await read()
    if (accept(last)) return last
    await sleep(100)
  }
  throw new Error(`等待超时：${label}，最后状态 ${JSON.stringify(last)}`)
}

async function copyGateway(sandbox, buildId) {
  const source = dirname(dirname(gatewayEntry))
  const target = join(sandbox.dir, "previous-gateway")
  await mkdir(target)
  await cp(join(source, "dist"), join(target, "dist"), { recursive: true })
  await cp(join(source, "package.json"), join(target, "package.json"))
  const modules = join(target, "node_modules")
  for (const name of Object.keys(
    JSON.parse(await readFile(join(source, "package.json"), "utf8")).dependencies,
  )) {
    await mkdir(dirname(join(modules, name)), { recursive: true })
    await symlink(
      await realpath(join(source, "node_modules", name)),
      join(modules, name),
      "junction",
    )
  }
  await writeFile(join(target, "dist/build-id"), buildId)
  return join(target, "dist/desktop-entry.js")
}

async function createStage(binPath, name) {
  const sandbox = await createSandbox(`background-${name}`)
  await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: SESSION,
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "之前的提问" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "之前的回答" }], Date.now() - 50_000))
    },
  })
  const env = {
    PIGGY_SESSION_DIR: sandbox.sessionDir,
    PIGGY_HOME: sandbox.piggyHome,
    PIGGY_CWD: sandbox.cwd,
    PI_CODING_AGENT_DIR: sandbox.agentDir,
    PI_OFFLINE: "1",
  }
  const identify = () => controlGateway(sandbox, "identify").catch(() => undefined)

  return {
    sandbox,
    identify,
    gone: () => until(identify, (info) => !info, "后台退出"),
    launch: (verify, extra = {}) =>
      launchNativeWindow(binPath, { ...env, ...extra }, async (app) => {
        try {
          await verify(app)
        } catch (error) {
          const log = await readFile(join(sandbox.piggyHome, "logs/gateway.log"), "utf8").catch(
            () => "",
          )
          console.error(`[${name}]`, (await app.getTexts().catch(() => [])).join(" | "))
          console.error(`[${name} gateway.log]`, log.slice(-3000))
          throw error
        }
      }),
    async openSession(app) {
      await app.waitForText(SESSION, 40_000)
      await app.clickText(SESSION)
      await app.waitForText("之前的回答")
    },
    async runCommand(app, seconds, mark) {
      await writeFile(
        join(sandbox.cwd, `${mark}.mjs`),
        `const say = (state) => console.log(["${mark}", state].join("-"))
say("started")
setTimeout(() => say("done"), ${seconds * 1000})
`,
      )
      await app.focusText("消息输入框")
      await app.type(`!node ${mark}.mjs`)
      await app.key("Enter")
      await app.waitForText(`${mark}-started`, 20_000)
      const info = await identify()
      assert.ok(info?.working, `${mark} 应在运行`)
      return info
    },
    async closeWith(app, choice) {
      await pressClose(app)
      await app.waitForText(QUIT)
      await app.quit(() => app.pressText(choice))
    },
    async cleanup() {
      await controlGateway(sandbox, "stop").catch(() => {})
      await until(identify, (info) => !info, "清理后台")
      await sleep(500)
      await sandbox.cleanup()
    },
  }
}

async function runContinue(stage) {
  let first
  await stage.launch(async (app) => {
    await stage.openSession(app)
    first = await stage.runCommand(app, 12, "alpha")
    await pressClose(app)
    await app.waitForText(QUIT)
    await app.pressText("取消")
    await app.waitForNoText(QUIT)
    await stage.closeWith(app, "后台继续")
  })
  const kept = await stage.identify()
  assert.ok(kept?.working && kept.pid === first.pid, "关窗后任务应继续")

  await stage.launch(async (app) => {
    await stage.openSession(app)
    assert.equal((await stage.identify()).pid, first.pid, "重开后应接上同一个后台")
    await app.waitForText("alpha-done", 30_000)
    await until(stage.identify, (info) => info && !info.working, "任务结束")
    await app.quit(() => pressClose(app))
  })
  assert.equal((await stage.identify())?.working, false, "没有任务时直接关窗，后台稍后自己退出")
}

async function runRecovery(stage) {
  await stage.launch(async (app) => {
    await stage.openSession(app)
    const first = await stage.runCommand(app, 5, "beta")
    process.kill(first.pid, "SIGKILL")
    const next = await until(
      stage.identify,
      (info) => info && info.pid !== first.pid,
      "后台自动恢复",
    )
    await app.waitForNoText("beta.mjs")
    await app.waitForNoText("重试")
    await app.waitForText("之前的回答")
    const again = await stage.runCommand(app, 60, "gamma")
    assert.equal(again.pid, next.pid, "恢复后应能继续发命令")
    await stage.closeWith(app, "中断并退出")
  })
  await stage.gone()
}

async function runTurnover(stage) {
  const previous = { PIGGY_GATEWAY_ENTRY: await copyGateway(stage.sandbox, "previous") }
  const leaveOldTask = async (seconds, mark) => {
    let old
    await stage.launch(async (app) => {
      await stage.openSession(app)
      old = await stage.runCommand(app, seconds, mark)
      assert.equal(old.buildId, "previous")
      await stage.closeWith(app, "后台继续")
    }, previous)
    return old
  }

  const old = await leaveOldTask(12, "delta")
  await stage.launch(async (app) => {
    await app.waitForText(OUTDATED, 20_000)
    await app.key("Escape")
    await app.waitForText(OUTDATED)
    await app.waitForNoText(OUTDATED, 30_000)
    await stage.openSession(app)
    const info = await stage.identify()
    assert.ok(info.buildId !== "previous" && info.pid !== old.pid, "任务结束后应换成新后台")
    await app.waitForText("delta-done")
    await app.quit(() => pressClose(app))
  })

  await leaveOldTask(60, "epsilon")
  await stage.launch(async (app) => {
    await app.waitForText(OUTDATED, 20_000)
    await app.pressText("中断并更新")
    await stage.openSession(app)
    const info = await stage.identify()
    assert.ok(info.buildId !== "previous" && !info.working, "中断后应换成新后台")
  })
}

export async function runBackgroundScenario(binPath) {
  const results = await Promise.allSettled(
    [runContinue, runRecovery, runTurnover].map(async (part) => {
      const stage = await createStage(binPath, part.name)
      try {
        await part(stage)
      } finally {
        await stage.cleanup()
      }
    }),
  )
  const failures = results.filter((result) => result.status === "rejected")
  if (failures.length > 0) throw new AggregateError(failures.map((result) => result.reason))
  console.log("e2e: 11-background passed")
}
