import {
  fauxAssistantMessage,
  fauxText,
  fauxThinking,
  fauxToolCall,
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
  createSpanWindow,
  frameSummary,
  hasKey,
  hasKeyPrefix,
  hasText,
  percentile,
  pumpWheel,
  sampleProcessTree,
  until,
} from "./measure.mjs"

const MB = 1024 * 1024

const benchEnv = (sandbox, gw) => ({
  PIGGY_SESSION_DIR: sandbox.sessionDir,
  PIGGY_HOME: sandbox.piggyHome,
  PIGGY_CWD: sandbox.cwd,
  PIGGY_GATEWAY_URL: gw.origin,
  PIGGY_GATEWAY_TOKEN: gw.token,
  MYGO_FRAME_STATS: "all",
})

const sidebarReady = (nodes) => !hasKey(nodes, "splash") && hasText(nodes, LONG_SESSION)

export async function runStartup(binPath, sandbox) {
  const gw = await startFauxGateway(sandbox, { responses: [] })
  const out = {}
  try {
    await launchNativeWindow(binPath, benchEnv(sandbox, gw), async (app) => {
      out.window = performance.now() - app.startedAt
      const nodes = await until(app, (n) => sidebarReady(n) || hasText(n, "运行环境"), 60_000)
      if (!sidebarReady(nodes))
        throw new Error("bench: startup fell into onboarding, runtime not ready")
      out.ready = performance.now() - app.startedAt
    })
  } finally {
    await gw.stop()
  }
  return out
}

async function switchTo(app, spans, name) {
  spans.reset()
  await app.clickText(name)
  const [ms] = await Promise.all([
    spans.waitForSpan("switch"),
    until(app, (nodes) => hasText(nodes, endMark(name))),
  ])
  return ms
}

async function measureSwitches(app, spans, out) {
  const [first] = NORMAL_SESSIONS
  out.switchCold = await switchTo(app, spans, first)
  out.switchLong = await switchTo(app, spans, LONG_SESSION)
}

async function measureTyping(app, spans, text) {
  await app.focusText("消息输入框")
  spans.reset()
  const chars = [...text]
  for (const ch of chars) {
    await app.type(ch)
    await sleep(60)
  }
  return spans.waitForSpanCount("stream.typing", chars.length, 5_000)
}

async function measureStreaming(app, spans, out) {
  await app.focusText("消息输入框")
  await app.type("请输出一份完整的架构分析")
  const frames = createFrameWindow(app)
  spans.reset()
  await app.key("Enter")
  out.firstToken = await spans.waitForSpan("stream.firstToken")
  await until(app, (nodes) => hasText(nodes, STREAM_START), 60_000)
  await sleep(600)
  const typing = await measureTyping(app, spans, "流式期间继续输入下一条指令")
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
  await pumpWheel(app, { x, y, dy: -240, count: 90, intervalMs: 1000 / 60 })
  await sleep(300)
  out.scrollFrames = frameSummary(frames.frames())
  out.scrolled = !hasText(await app.getNodes(), STREAM_END)
}

async function measurePanels(app, spans, out) {
  await until(app, (nodes) => hasKey(nodes, "view-git"))
  spans.reset()
  await app.pressKey("view-files")
  const [filesMs] = await Promise.all([
    spans.waitForSpan("panel.files"),
    until(app, (nodes) => nodes.some((n) => n.label === "src")),
  ])
  out.panelFiles = filesMs

  spans.reset()
  await app.pressKey("view-git")
  const [gitMs] = await Promise.all([
    spans.waitForSpan("panel.git"),
    until(app, (nodes) => hasKey(nodes, "ws-git-feed") && hasKeyPrefix(nodes, "diffcard:")),
  ])
  out.panelGit = gitMs

  await app.pressKey("dock-close")
  await until(app, (nodes) => !hasKey(nodes, "dock-close") && hasKey(nodes, "transcript-list"))
}

async function measurePanelToggle(app, out) {
  await sleep(300)
  const frames = createFrameWindow(app)
  for (let i = 0; i < 2; i++) {
    await app.pressKey("toggle-sidebar")
    await sleep(450)
    await app.pressKey("toggle-sidebar")
    await sleep(450)
    await app.pressKey("view-files")
    await sleep(450)
    await app.pressKey("dock-close")
    await sleep(450)
  }
  out.toggleFrames = frameSummary(frames.frames())
}

async function measureIdle(app, out) {
  const list = (await app.getNodes()).find((n) => n.key === "transcript-list")
  if (list) {
    const x = list.bounds.x + 20
    const y = list.bounds.y + 20
    await app.call("input", {
      window: app.windowId,
      events: [
        { type: "pointerDown", x, y },
        { type: "pointerUp", x, y },
      ],
    })
  }
  await sleep(5000)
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
    responses: [
      () =>
        fauxAssistantMessage(
          [
            fauxThinking("先读取核心模块代码，再输出性能与增量渲染架构分析。"),
            fauxToolCall("read", { path: "src/module-000.go" }),
            fauxToolCall("read", { path: "src/module-001.go" }),
          ],
          { stopReason: "toolUse" },
        ),
      () =>
        fauxAssistantMessage([
          fauxThinking("已确认增量排版与虚拟列表路径，开始生成完整报告。"),
          fauxText(streamingReply()),
        ]),
    ],
  })
  const out = {}
  try {
    await launchNativeWindow(binPath, benchEnv(sandbox, gw), async (app) => {
      const readyNodes = await until(app, sidebarReady, 30_000)
      if (!hasText(readyNodes, NORMAL_SESSIONS[0])) {
        await app.pressText(/^展开其余/)
        await until(app, (nodes) => hasText(nodes, NORMAL_SESSIONS[0]))
      }
      const spans = createSpanWindow(app)
      await measureSwitches(app, spans, out)
      await measureStreaming(app, spans, out)
      await measureScroll(app, out)
      await measurePanels(app, spans, out)
      await measurePanelToggle(app, out)
      await measureIdle(app, out)
    })
  } finally {
    await gw.stop()
  }
  return out
}
