import assert from "node:assert/strict"
import { readFile } from "node:fs/promises"
import { join } from "node:path"

import { createSandbox, launchNativeWindow, startFauxGateway } from "./harness.mjs"

async function runFreshSetup(binPath) {
  const sandbox = await createSandbox("onboarding")
  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_FORCE_SETUP: "1",
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PI_CODING_AGENT_DIR: sandbox.agentDir,
      },
      async (app) => {
        await app.waitForText(/先把 Pi 装上|先升级 Pi|Pi 装好了/)
        await app.waitForNoText("已检测到 Pi")
        await app.waitForNoKey("ob-skip")
        await app.waitForText(/已就绪|未检测到/)
        await app.pressKey("setup-recheck")
        await app.waitForText(/已就绪|未检测到/)
      },
    )
  } finally {
    await sandbox.cleanup()
  }
}

async function runExistingFirstRun(binPath) {
  const sandbox = await createSandbox("onboarding-existing", { onboarded: false })
  const gw = await startFauxGateway(sandbox)
  const env = {
    PIGGY_GATEWAY_URL: gw.origin,
    PIGGY_GATEWAY_TOKEN: gw.token,
    PIGGY_SESSION_DIR: sandbox.sessionDir,
    PIGGY_HOME: sandbox.piggyHome,
    PIGGY_CWD: sandbox.cwd,
    PI_CODING_AGENT_DIR: sandbox.agentDir,
  }
  try {
    await launchNativeWindow(binPath, env, async (app) => {
      await app.waitForText("已检测到 Pi", 20_000)
      await app.waitForText("你的 Pi 都接上了")
      await app.waitForNoKey("ob-back")
      await app.waitForKey("ob-pick-folder")
      await app.pressKey("ob-enter")
      await app.waitForNoKey("ob-enter")
      await app.waitForKey("new-session", 15_000)
    })

    const prefs = JSON.parse(await readFile(join(sandbox.piggyHome, "preferences.json"), "utf8"))
    assert.equal(prefs.onboarded, true, "finishing onboarding must persist onboarded=true")

    await launchNativeWindow(binPath, env, async (app) => {
      await app.waitForKey("new-session", 20_000)
      await app.waitForNoText("已检测到 Pi", 2_000)
    })
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}

export async function runOnboardingScenario(binPath) {
  await runFreshSetup(binPath)
  await runExistingFirstRun(binPath)
  console.log("e2e: 01-onboarding passed")
}
