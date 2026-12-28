import {
  fauxAssistantMessage,
  fauxText,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "../e2e-native/harness.mjs"
import {
  endMark,
  LONG_SESSION,
  NORMAL_SESSIONS,
  STREAM_END,
  STREAM_START,
  streamingReply,
} from "./fixtures.mjs"
import {
  cpuPercent,
  createFrameWindow,
  frameSummary,
  hasKey,
  hasKeyPrefix,
  hasText,
  percentile,
  sampleProcessTree,
  timed,
  until,
} from "./measure.mjs"

const MB = 1024 * 1024
const SESSION_COUNT = NORMAL_SESSIONS.length + 1

const benchEnv = (sandbox) => ({
  PIGGY_SESSION_DIR: sandbox.sessionDir,
  PIGGY_HOME: sandbox.piggyHome,
  PIGGY_CWD: sandbox.cwd,
  MYGO_FRAME_STATS: "all",
})

const sidebarReady = (nodes) =>
  !hasKey(nodes, "splash") && hasText(nodes, `${SESSION_COUNT} 个会话`)

export async function runStartup(binPath, sandbox) {
  const out = {}
  await launchNativeWindow(binPath, benchEnv(sandbox), async (app) => {
    out.window = performance.now() - app.startedAt
    const nodes = await until(app, (n) => sidebarReady(n) || hasText(n, "运行环境"), 60_000)
    if (!sidebarReady(nodes))
      throw new Error("bench: startup fell into onboarding, runtime not ready")
    out.ready = performance.now() - app.startedAt
    await sleep(1500)
    out.memory = sampleProcessTree(app.pid).memory / MB
  })
  return out
}

async function switchTo(app, name) {
  return timed(
    app,
    () => app.clickText(name),
    (nodes) => hasText(nodes, endMark(name)),
  )
}

async function measureSwitches(app, out) {
  const [first, second, ...rest] = NORMAL_SESSIONS
  out.switchCold = await switchTo(app, first)
  await switchTo(app, second)
  out.switchWarm = await switchTo(app, first)
  out.switchLong = await switchTo(app, LONG_SESSION)
  for (const name of rest.slice(0, 5)) await switchTo(app, name)
  out.switchEvicted = await switchTo(app, first)
  await switchTo(app, LONG_SESSION)
}

async function composerValue(app) {
  const nodes = await app.getNodes()
  return nodes.find((n) => n.label === "消息输入框")?.value ?? ""
}

async function measureTyping(app, text) {
  await app.focusText("消息输入框")
  const latencies = []
  let typed = ""
  for (const ch of text) {
    typed += ch
    const start = performance.now()
    await app.type(ch)
    while (!(await composerValue(app)).endsWith(typed)) await sleep(2)
    latencies.push(performance.now() - start)
    await sleep(60)
  }
  return latencies
}

async function measureStreaming(app, out) {
  await app.focusText("消息输入框")
  await app.type("请输出一份完整的架构分析")
  const frames = createFrameWindow(app)
  out.firstToken = await timed(
    app,
    () => app.key("Enter"),
    (nodes) => hasText(nodes, STREAM_START),
  )
  await sleep(1000)
  const typing = await measureTyping(app, "流式期间继续输入下一条指令")
  out.typeP95 = percentile(typing, 95)
  await until(app, (nodes) => hasText(nodes, STREAM_END), 120_000)
  out.streamFrames = frameSummary(frames.frames())
  await app.focusText("消息输入框")
  await app.key("CmdOrCtrl+A")
  await app.key("Backspace")
  await sleep(500)
}

async function measureScroll(app, out) {
  const nodes = await app.getNodes()
  const list = nodes.find((n) => n.key === "transcript-list")
  if (!list) throw new Error("bench: transcript list not found")
  const x = list.bounds.x + list.bounds.width / 2
  const y = list.bounds.y + list.bounds.height / 2
  await sleep(500)
  const frames = createFrameWindow(app)
  for (let i = 0; i < 90; i++) {
    await app.call("input", {
      window: app.windowId,
      events: [{ type: "wheel", x, y, dx: 0, dy: -240 }],
    })
    await sleep(16)
  }
  await sleep(300)
  out.scrollFrames = frameSummary(frames.frames())
  out.scrolled = !hasText(await app.getNodes(), STREAM_END)
}

async function measurePanels(app, out) {
  await until(app, (nodes) => hasKey(nodes, "view-git"))
  out.panelFiles = await timed(
    app,
    () => app.pressKey("view-files"),
    (nodes) => hasKey(nodes, "ws-file-filter") && nodes.some((n) => n.label === "src"),
  )
  out.panelGit = await timed(
    app,
    () => app.pressKey("view-git"),
    (nodes) => hasKey(nodes, "ws-git-search") && hasKeyPrefix(nodes, "diffcard:"),
  )
  out.panelChat = await timed(
    app,
    () => app.pressKey("dock-close"),
    (nodes) => !hasKey(nodes, "dock-close") && hasKey(nodes, "transcript-list"),
  )
}

async function measureIdle(app, out) {
  await sleep(2000)
  const frames = createFrameWindow(app)
  const before = sampleProcessTree(app.pid)
  await sleep(10_000)
  const after = sampleProcessTree(app.pid)
  out.idleFrames = frames.frames().length
  out.idleCpu = cpuPercent(before, after)
  out.memory = after.memory / MB
}

export async function runInteractive(binPath, sandbox) {
  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 120,
    responses: [() => fauxAssistantMessage(fauxText(streamingReply()))],
  })
  const out = {}
  try {
    await launchNativeWindow(
      binPath,
      { ...benchEnv(sandbox), PIGGY_GATEWAY_URL: gw.origin, PIGGY_GATEWAY_TOKEN: gw.token },
      async (app) => {
        await until(app, sidebarReady, 30_000)
        await app.pressText(/^展开其余/)
        await until(app, (nodes) => hasText(nodes, NORMAL_SESSIONS[0]))
        await measureSwitches(app, out)
        await measureStreaming(app, out)
        await measureScroll(app, out)
        await measurePanels(app, out)
        await measureIdle(app, out)
      },
    )
  } finally {
    await gw.stop()
  }
  return out
}
