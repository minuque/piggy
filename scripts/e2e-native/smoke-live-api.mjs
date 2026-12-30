import { createSandbox, launchNativeWindow } from "./harness.mjs"

export async function runLiveApiSmokeScenario(binPath) {
  if (process.env.PIGGY_E2E_LIVE !== "1") {
    console.log("e2e: smoke-live-api skipped (set PIGGY_E2E_LIVE=1 to run)")
    return
  }

  const sandbox = await createSandbox("live-smoke")
  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PIGGY_CWD: sandbox.cwd,
      },
      async (app) => {
        await app.waitForText("还没有会话", 25_000)
        await app.pressKey("new-session")
        await app.waitForKey("command-palette-input")
        await app.key("Enter")
        await app.waitForNoText("还没有会话", 15_000)
        await app.focusText("消息输入框")
        await app.type("只回复两个字：正常")
        await app.key("Enter")
        await app.waitForText("正常", 60_000)
      },
    )
    console.log("e2e: smoke-live-api passed")
  } finally {
    await sandbox.cleanup()
  }
}
