import { mkdir, writeFile } from "node:fs/promises"
import { join } from "node:path"

import {
  createSandbox,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "../e2e-native/harness.mjs"
import { assistantMsg, seedSession } from "../e2e-native/seed.mjs"
import { createFrameWindow, percentile } from "./measure.mjs"

const base = (id, type, x, y, width, height, extra) => ({
  id,
  type,
  x,
  y,
  width,
  height,
  angle: 0,
  strokeColor: "#1e1e1e",
  backgroundColor: "transparent",
  fillStyle: "solid",
  strokeWidth: 2,
  strokeStyle: "solid",
  roughness: 1,
  opacity: 100,
  groupIds: [],
  frameId: null,
  roundness: { type: 3 },
  seed: x * 7 + y * 13 + 1,
  version: 1,
  versionNonce: 1,
  isDeleted: false,
  updated: 1,
  link: null,
  locked: false,
  ...extra,
})

const label = (id, box, x, y, text) =>
  base(id, "text", x, y, 100, 25, {
    text,
    originalText: text,
    fontSize: 20,
    fontFamily: 5,
    textAlign: "center",
    verticalAlign: "middle",
    containerId: box,
    lineHeight: 1.25,
    autoResize: true,
  })

function card(i, x, y, extra) {
  return [
    base(`r${i}`, "rectangle", x, y, 160, 80, {
      boundElements: [{ type: "text", id: `t${i}` }],
      ...extra,
    }),
    label(`t${i}`, `r${i}`, x + 30, y + 28, `节点 ${i}`),
    base(`a${i}`, "arrow", x + 165, y + 40, 50, 0, {
      points: [
        [0, 0],
        [50, 0],
      ],
      endArrowhead: "arrow",
    }),
  ]
}

export const denseBoard = Array.from({ length: 267 }, (_, i) =>
  card(i, (i % 20) * 220, Math.floor(i / 20) * 160, {
    backgroundColor: "#a5d8ff",
    fillStyle: "hachure",
  }),
).flat()

const STEP_MS = 8

async function pump(app, count, event) {
  const start = performance.now()
  for (let i = 0; i < count; i++) {
    await app.call("input", { window: app.windowId, events: [event(i)] })
    const rest = start + (i + 1) * STEP_MS - performance.now()
    if (rest > 1) await sleep(rest)
  }
}

function summarize(frames, elapsed) {
  const total = frames.map((f) => f.total)
  return {
    fps: Math.round((frames.length / elapsed) * 1000),
    p50: percentile(total, 50),
    p95: percentile(total, 95),
    max: Math.max(0, ...total),
    total,
  }
}

async function measureBoard(app) {
  await sleep(800)
  const { bounds } = await app.waitForKey("board-canvas", 20_000)
  const x = bounds.x + bounds.width / 2
  const y = bounds.y + bounds.height / 2
  const run = async (name, work) => {
    const frames = createFrameWindow(app)
    const start = performance.now()
    await work()
    const elapsed = performance.now() - start
    await sleep(400)
    const drawn = frames.frames()
    if (drawn.length < 10)
      throw new Error(`bench: 窗口没有出帧（${name}，指针 ${x},${y}），可能被完全遮住`)
    return [name, summarize(drawn, elapsed)]
  }
  const drag = async () => {
    await pump(app, 1, () => ({ type: "pointerDown", x, y }))
    await pump(app, 180, (i) => ({
      type: "pointerMove",
      x: x + Math.sin(i / 20) * 160.3,
      y: y + Math.cos(i / 17) * 90.7,
    }))
    await pump(app, 1, () => ({ type: "pointerUp", x, y }))
  }
  const out = [await run("drag", drag)]
  out.push(
    await run("zoom", () =>
      pump(app, 90, (i) => ({
        type: "wheel",
        x,
        y,
        dx: 0,
        dy: i < 45 ? -30 : 30,
        mods: ["ctrl"],
      })),
    ),
  )
  for (let i = 0; i < 6; i++) await app.pressKey("board-zoom-in")
  await sleep(500)
  out.push(await run("dragClose", drag))
  await app.pressKey("board-zoom-reset")
  await app.pressKey("board-lock")
  await app.key("Ctrl+A")
  await sleep(500)
  out.push(await run("move", drag))
  return Object.fromEntries(out)
}

export async function runBoard(binPath, elements = denseBoard) {
  const sandbox = await createSandbox("bench-board")
  const seeded = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "画板基准",
    build(mgr) {
      mgr.appendMessage({ role: "user", content: [{ type: "text", text: "画" }], timestamp: 1 })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "画好了" }], 2))
    },
  })
  const boards = join(sandbox.piggyHome, "boards")
  await mkdir(boards, { recursive: true })
  await writeFile(
    join(boards, `${seeded.id}.excalidraw`),
    JSON.stringify({ type: "excalidraw", version: 2, source: "piggy", elements, files: {} }),
  )
  const gw = await startFauxGateway(sandbox, { responses: [] })
  try {
    let out
    await launchNativeWindow(
      binPath,
      {
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PIGGY_CWD: sandbox.cwd,
        PIGGY_GATEWAY_URL: gw.origin,
        PIGGY_GATEWAY_TOKEN: gw.token,
        MYGO_FRAME_STATS: "all",
      },
      async (app) => {
        await app.clickText("画板基准")
        await app.waitForText("画好了", 20_000)
        await app.key("Ctrl+4")
        await app.waitForKey("board-canvas", 20_000)
        await app.pressKey("dock-expand")
        out = await measureBoard(app)
      },
    )
    return out
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
