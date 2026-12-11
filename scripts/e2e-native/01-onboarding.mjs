import { createSandbox, launchNativeWindow } from "./harness.mjs"

export async function runOnboardingScenario(binPath) {
  const sandbox = await createSandbox("onboarding")
  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_FORCE_SETUP: "1",
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
      },
      async (app) => {
        await app.waitForText("首次启动环境准备")
        await app.waitForText("检测项")
        await app.waitForNoKey("setup-theme")
        await app.waitForNoKey("window-pin")
        await app.waitForNoText("本机运行环境检查")
        await app.pressKey("setup-recheck")
        await app.waitForText("检测项")
      },
    )
    console.log("e2e: 01-onboarding passed")
  } finally {
    await sandbox.cleanup()
  }
}
