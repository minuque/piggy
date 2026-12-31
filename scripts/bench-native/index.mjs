import { execFileSync } from "node:child_process"
import { cp, mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { existsSync } from "node:fs"
import os from "node:os"
import { join, resolve } from "node:path"
import { parseArgs } from "node:util"

import { ensureGatewayDist } from "../ensure-gateway-dist.mjs"

const root = resolve(import.meta.dirname, "../..")
ensureGatewayDist(root)

const [
  { createSandbox, ensureArtifacts },
  fixtures,
  scenarios,
  { aggregate },
  { displayRefreshHz },
  { runBoard },
] = await Promise.all([
  import("../e2e-native/harness.mjs"),
  import("./fixtures.mjs"),
  import("./scenarios.mjs"),
  import("./metrics.mjs"),
  import("./measure.mjs"),
  import("./board.mjs"),
])

const { values: args } = parseArgs({
  options: {
    runs: { type: "string", default: "3" },
    baseline: { type: "string" },
    "no-baseline": { type: "boolean", default: false },
    "save-baseline": { type: "boolean", default: false },
  },
})

const runs = Math.max(1, Number.parseInt(args.runs, 10) || 3)
const benchDir = join(root, ".bench")
const baselinePath = args.baseline ? resolve(args.baseline) : join(benchDir, "baseline.json")
const git = (...a) => execFileSync("git", a, { cwd: root, encoding: "utf8" }).trim()

const commit = git("rev-parse", "--short", "HEAD")
const dirty = git("status", "--porcelain").length > 0
const stamp = new Date().toISOString().replace(/[-:]/g, "").replace("T", "-").slice(0, 15)
const outDir = join(benchDir, `${stamp}-${commit}`)

const buildDir = await mkdtemp(join(os.tmpdir(), "piggy-bench-bin-"))
const sandbox = await createSandbox("bench")
const pristine = join(sandbox.dir, "pristine")

async function restore() {
  for (const name of ["sessions", "home"]) {
    await rm(join(sandbox.dir, name), { recursive: true, force: true, maxRetries: 5 })
    await cp(join(pristine, name), join(sandbox.dir, name), { recursive: true })
  }
}

const results = []
try {
  console.log("bench: 编译带 bench 标签的桌面程序")
  const binPath = ensureArtifacts(buildDir, "bench")
  console.log("bench: 生成会话与 Git 仓库数据")
  await fixtures.seedBenchSessions(sandbox)
  await fixtures.seedGitRepo(sandbox.cwd)
  await mkdir(pristine, { recursive: true })
  await cp(sandbox.sessionDir, join(pristine, "sessions"), { recursive: true })
  await cp(sandbox.piggyHome, join(pristine, "home"), { recursive: true })

  console.log("bench: 预热启动一次，不计入结果")
  await restore()
  await scenarios.runStartup(binPath, sandbox)

  for (let i = 1; i <= runs; i++) {
    console.log(`bench: 第 ${i}/${runs} 轮`)
    await restore()
    const startup = await scenarios.runStartup(binPath, sandbox)
    await restore()
    const flow = await scenarios.runInteractive(binPath, sandbox)
    if (!flow.scrolled) console.warn("bench: 滚动后仍停在底部，滚动指标可能无效")
    const board = await runBoard(binPath)
    results.push({ startup, flow, board })
  }
} finally {
  await rm(buildDir, { recursive: true, force: true, maxRetries: 5 })
  await sandbox.cleanup()
}

const baseline =
  !args["no-baseline"] && existsSync(baselinePath)
    ? JSON.parse(await readFile(baselinePath, "utf8"))
    : null

const refreshHz = displayRefreshHz()
const ctx = { budget: 1000 / refreshHz }
const cpus = os.cpus()
const result = {
  meta: {
    commit,
    dirty,
    date: new Date().toISOString(),
    runs,
    os: `${os.type()} ${os.release()}`,
    cpu: cpus[0]?.model?.trim() ?? "",
    cores: cpus.length,
    memoryGB: Math.round(os.totalmem() / 1024 ** 3),
    refreshHz,
    frameBudgetMs: ctx.budget,
  },
  baseline: baseline ? { commit: baseline.meta.commit, date: baseline.meta.date } : null,
  metrics: aggregate(results, baseline, ctx),
  frames: {
    stream: results.map((r) => r.flow.streamFrames.work),
    scroll: results.map((r) => r.flow.scrollFrames.work),
    toggle: results.map((r) => r.flow.toggleFrames.work),
  },
}

await mkdir(outDir, { recursive: true })
await writeFile(join(outDir, "result.json"), JSON.stringify(result, null, 2))
const template = await readFile(join(import.meta.dirname, "report.html"), "utf8")
const data = JSON.stringify(result).replaceAll("</", "<\\/")
await writeFile(
  join(outDir, "report.html"),
  template.replace("__BENCH_DATA__", () => data),
)
if (args["save-baseline"]) {
  await writeFile(join(benchDir, "baseline.json"), JSON.stringify(result, null, 2))
}

const fmt = (v, unit) => `${v.toFixed(["ms", "MB", "帧"].includes(unit) ? 0 : 1)}${unit}`
for (const m of result.metrics) {
  const delta =
    m.delta === null ? "" : ` (${m.delta >= 0 ? "+" : ""}${(m.delta * 100).toFixed(0)}%)`
  console.log(`${m.rating.padEnd(4)}  ${m.group} · ${m.label}: ${fmt(m.median, m.unit)}${delta}`)
}
console.log(`bench: 报告 ${join(outDir, "report.html")}`)
