import { spawnSync } from "node:child_process"
import { pathToFileURL } from "node:url"

const ANSI = /\x1b\[[0-9;]*m/g
const SETTLED = new Set(["success", "failure", "timed_out", "startup_failure"])

/** @param {{ status: string, conclusion: string }[]} runs */
export function latestSettledRun(runs) {
  return runs.find((run) => run.status === "completed" && SETTLED.has(run.conclusion))
}

/** @param {string} log */
export function failedTests(log, limit = 10) {
  const found = new Set()
  const text = log.replace(ANSI, "")

  for (const m of text.matchAll(/--- FAIL: (Test\w+)/g)) found.add(m[1])
  for (const m of text.matchAll(/FAIL\s+(?:\S+\s+)?(\S+\.test\.[cm]?[jt]s) > (.+)/g))
    found.add(`${m[1]} > ${m[2].trim()}`)
  for (const m of text.matchAll(/^\s*✖ (.+?)(?: \([\d.]+m?s\))?\s*$/gm)) found.add(m[1])
  return [...found].slice(0, limit)
}

function gh(args) {
  const ran = spawnSync("gh", args, { encoding: "utf8", windowsHide: true, timeout: 20_000 })

  return ran.status === 0 ? ran.stdout : undefined
}

function main() {
  if (process.env.PIGGY_CI_RED_OK === "1") {
    console.log("ci-gate: PIGGY_CI_RED_OK=1，放行")
    return
  }

  const listed = gh([
    "run",
    "list",
    "--branch",
    "main",
    "--workflow",
    "ci.yml",
    "--limit",
    "10",
    "--json",
    "databaseId,status,conclusion,headSha,displayTitle,url",
  ])

  if (listed === undefined) {
    console.log("ci-gate: 取不到 CI 状态（gh 未安装、未登录或离线），跳过")
    return
  }

  const run = latestSettledRun(JSON.parse(listed))

  if (!run || run.conclusion === "success") return

  const jobs = JSON.parse(gh(["run", "view", String(run.databaseId), "--json", "jobs"]) ?? "{}")
  const failedJobs = (jobs.jobs ?? [])
    .filter((job) => job.conclusion === "failure")
    .map((job) => {
      const step = (job.steps ?? []).find((s) => s.conclusion === "failure")

      return step ? `${job.name} › ${step.name}` : job.name
    })
  const tests = failedTests(gh(["run", "view", String(run.databaseId), "--log-failed"]) ?? "")
  const lines = [
    "",
    "ci-gate: main 上最近一次 CI 失败，先修复再推送。",
    `  提交: ${run.headSha.slice(0, 8)} ${run.displayTitle}`,
    `  运行: ${run.url}`,
    ...failedJobs.map((job) => `  失败 job: ${job}`),
    ...tests.map((test) => `  失败测试: ${test}`),
    "  本次推送就是修复时，用 PIGGY_CI_RED_OK=1 git push 放行。",
    "",
  ]

  console.error(lines.join("\n"))
  process.exitCode = 1
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) main()
