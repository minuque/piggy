import assert from "node:assert/strict"
import test from "node:test"

import { createSpanWindow, parseSpans, pumpWheel } from "./measure.mjs"
import { aggregate, METRICS } from "./metrics.mjs"

test("parseSpans extracts piggy-bench span lines", () => {
  const log = [
    "mygo: frame 1 took 2.1 ms: animation 0.1, layout 0.4 (1), paint 0.8 (1), present 0.5 (ok), other 0.3;",
    "piggy-bench: span switch 42.125",
    "piggy-bench: span stream.typing 9.500",
    "piggy-bench: span panel.git 118.000",
  ].join("\n")
  assert.deepEqual(parseSpans(log), [
    { name: "switch", ms: 42.125 },
    { name: "stream.typing", ms: 9.5 },
    { name: "panel.git", ms: 118 },
  ])
})

test("createSpanWindow slices from reset point", async () => {
  let buf = "piggy-bench: span switch 99.000\n"
  const app = { stderr: () => buf }
  const win = createSpanWindow(app)
  assert.deepEqual(win.spans("switch"), [])
  buf += "piggy-bench: span switch 14.500\n"
  assert.equal(await win.waitForSpan("switch", 500), 14.5)
  win.reset()
  buf += "piggy-bench: span stream.typing 8.000\npiggy-bench: span stream.typing 12.000\n"
  assert.deepEqual(await win.waitForSpanCount("stream.typing", 2, 500), [8, 12])
})

test("pumpWheel sends exact wheel count with coordinates", async () => {
  const calls = []
  const app = {
    windowId: "w1",
    async call(method, params) {
      calls.push({ method, params })
    },
  }
  await pumpWheel(app, { x: 100, y: 200, dy: -120, count: 4, intervalMs: 1 })
  assert.equal(calls.length, 4)
  assert.deepEqual(calls[0], {
    method: "input",
    params: { window: "w1", events: [{ type: "wheel", x: 100, y: 200, dx: 0, dy: -120 }] },
  })
})

test("aggregate covers all 20 curated metrics without redundant entries", () => {
  assert.equal(METRICS.length, 20)
  const ids = new Set(METRICS.map((m) => m.id))
  for (const removed of [
    "switch.warm",
    "switch.evicted",
    "panel.chat",
    "stream.max",
    "scroll.max",
    "startup.memory",
  ]) {
    assert.equal(ids.has(removed), false, `expected ${removed} to be pruned`)
  }
  assert.equal(ids.has("panel.toggle.p95"), true)
  assert.equal(ids.has("panel.toggle.jank"), true)

  const run = {
    startup: { window: 300, ready: 900 },
    board: { drag: { p95: 1 }, move: { p95: 1 }, zoom: { total: [1, 12] } },
    flow: {
      switchCold: 45,
      switchLong: 180,
      firstToken: 120,
      streamFrames: { p95: 6, work: [4, 6, 8] },
      typeP95: 14,
      scrollFrames: { p95: 5, work: [3, 5, 7] },
      panelFiles: 35,
      panelGit: 95,
      toggleFrames: { p95: 4, work: [2, 4, 6] },
      idleFrames: 0,
      idleCpu: 0.2,
      memory: 220,
    },
  }
  const agg = aggregate([run], null, { budget: 16.67 })
  assert.equal(agg.length, 20)
  assert.ok(agg.every((m) => m.rating === "good"))
})
