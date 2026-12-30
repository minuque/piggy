import { execFileSync } from "node:child_process"

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

const FRAME_RE =
  /mygo: frame (\d+) took ([\d.]+) ms: animation ([\d.]+), layout ([\d.]+) \(.*?\), paint ([\d.]+) \(.*?\), present ([\d.]+) .*?, other ([\d.]+);/g

const SPAN_RE = /piggy-bench: span ([\w.-]+) ([\d.]+)/g

export function parseFrames(text) {
  const frames = []
  for (const m of text.matchAll(FRAME_RE)) {
    const [, n, total, animation, layout, paint, present, other] = m.map(Number)
    frames.push({ n, total, present, work: animation + layout + paint + other, layout, paint })
  }
  return frames
}

export function parseSpans(text) {
  const spans = []
  for (const m of text.matchAll(SPAN_RE)) {
    spans.push({ name: m[1], ms: Number(m[2]) })
  }
  return spans
}

export function percentile(values, p) {
  if (values.length === 0) return 0
  const sorted = [...values].sort((a, b) => a - b)
  const idx = Math.min(sorted.length - 1, Math.max(0, Math.ceil((p / 100) * sorted.length) - 1))
  return sorted[idx]
}

export function median(values) {
  return percentile(values, 50)
}

export function frameSummary(frames) {
  const work = frames.map((f) => f.work)
  return {
    count: frames.length,
    p50: percentile(work, 50),
    p95: percentile(work, 95),
    max: work.length ? Math.max(...work) : 0,
    work,
  }
}

export function createFrameWindow(app) {
  let from = app.stderr().length
  return {
    reset() {
      from = app.stderr().length
    },
    frames() {
      return parseFrames(app.stderr().slice(from))
    },
  }
}

export function createSpanWindow(app) {
  let from = app.stderr().length
  const spans = (name) => {
    const list = parseSpans(app.stderr().slice(from))
    return name ? list.filter((s) => s.name === name).map((s) => s.ms) : list
  }
  return {
    reset() {
      from = app.stderr().length
    },
    spans,
    async waitForSpan(name, timeoutMs = 30_000) {
      const deadline = performance.now() + timeoutMs
      while (performance.now() < deadline) {
        const hit = spans(name)
        if (hit.length > 0) return hit[hit.length - 1]
        await sleep(5)
      }
      throw new Error(`bench: timed out waiting for span ${name}`)
    },
    async waitForSpanCount(name, count, timeoutMs = 30_000) {
      const deadline = performance.now() + timeoutMs
      while (performance.now() < deadline) {
        const hit = spans(name)
        if (hit.length >= count) return hit
        await sleep(5)
      }
      return spans(name)
    },
  }
}

export async function pumpWheel(
  app,
  { x, y, dx = 0, dy = -240, count = 90, intervalMs = 1000 / 60 },
) {
  const start = performance.now()
  for (let i = 0; i < count; i++) {
    await app.call("input", {
      window: app.windowId,
      events: [{ type: "wheel", x, y, dx, dy }],
    })
    const remaining = start + (i + 1) * intervalMs - performance.now()
    if (remaining > 1) await sleep(remaining)
  }
}

const nodeText = (n) => `${n.label ?? ""}\n${n.value ?? ""}`

const matches = (text, match) =>
  typeof match === "string" ? text.includes(match) : match.test(text)

export function hasText(nodes, match) {
  return nodes.some((n) => matches(nodeText(n), match))
}

export function hasKey(nodes, key) {
  return nodes.some((n) => n.key === key)
}

export function hasKeyPrefix(nodes, prefix) {
  return nodes.some((n) => n.key?.startsWith(prefix))
}

export async function until(app, predicate, timeoutMs = 30_000) {
  const deadline = performance.now() + timeoutMs
  while (performance.now() < deadline) {
    const nodes = await app.getNodes()
    if (predicate(nodes)) return nodes
    await sleep(10)
  }
  throw new Error("bench: timed out waiting for the window to reach the expected state")
}

export function displayRefreshHz() {
  if (process.platform !== "win32") return 60
  try {
    const raw = execFileSync(
      "powershell",
      [
        "-NoProfile",
        "-Command",
        "(Get-CimInstance Win32_VideoController | Select-Object -ExpandProperty CurrentRefreshRate) -join ','",
      ],
      { encoding: "utf8", windowsHide: true },
    )
    const rates = raw
      .split(",")
      .map(Number)
      .filter((n) => n > 0)
    return rates.length ? Math.max(...rates) : 60
  } catch {
    return 60
  }
}

function windowsProcessTable() {
  const raw = execFileSync(
    "powershell",
    [
      "-NoProfile",
      "-Command",
      "Get-CimInstance Win32_Process | Select-Object ProcessId,ParentProcessId,WorkingSetSize,KernelModeTime,UserModeTime | ConvertTo-Json -Compress",
    ],
    { encoding: "utf8", windowsHide: true, maxBuffer: 64 * 1024 * 1024 },
  )
  return JSON.parse(raw).map((p) => ({
    pid: p.ProcessId,
    ppid: p.ParentProcessId,
    memory: Number(p.WorkingSetSize),
    cpuMs: (Number(p.KernelModeTime) + Number(p.UserModeTime)) / 10_000,
  }))
}

function posixProcessTable() {
  const raw = execFileSync("ps", ["-A", "-o", "pid=,ppid=,rss=,time="], { encoding: "utf8" })
  return raw
    .trim()
    .split("\n")
    .map((line) => {
      const [pid, ppid, rss, time] = line.trim().split(/\s+/)
      const [clock, days] = time.includes("-") ? time.split("-").reverse() : [time, "0"]
      const secs = clock
        .split(":")
        .map(Number)
        .reduce((acc, n) => acc * 60 + n, 0)
      return {
        pid: Number(pid),
        ppid: Number(ppid),
        memory: Number(rss) * 1024,
        cpuMs: (secs + Number(days) * 86400) * 1000,
      }
    })
}

export function sampleProcessTree(rootPid) {
  const table = process.platform === "win32" ? windowsProcessTable() : posixProcessTable()
  const children = new Map()
  for (const p of table) {
    if (!children.has(p.ppid)) children.set(p.ppid, [])
    children.get(p.ppid).push(p)
  }
  const byPid = new Map(table.map((p) => [p.pid, p]))
  const tree = []
  const queue = byPid.has(rootPid) ? [byPid.get(rootPid)] : []
  while (queue.length > 0) {
    const p = queue.shift()
    tree.push(p)
    queue.push(...(children.get(p.pid) ?? []))
  }
  return {
    at: performance.now(),
    memory: tree.reduce((sum, p) => sum + p.memory, 0),
    cpuMs: tree.reduce((sum, p) => sum + p.cpuMs, 0),
    processes: tree.length,
  }
}

export function cpuPercent(before, after) {
  const wall = after.at - before.at
  return wall > 0 ? ((after.cpuMs - before.cpuMs) / wall) * 100 : 0
}
