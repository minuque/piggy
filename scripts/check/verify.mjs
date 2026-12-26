import {
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  utimesSync,
  writeFileSync,
} from "node:fs"
import { constants, getPriority, homedir, setPriority, tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { setTimeout as sleep } from "node:timers/promises"

import { run, runPnpm } from "../run.mjs"
import { digest, planSteps } from "./plan.mjs"
import { reportResults, statusLine } from "./runner.mjs"

const root = resolve(import.meta.dirname, "../..")
const isCI = (env = process.env) => Boolean(env.CI) && !/^(?:0|false)$/i.test(env.CI.trim())
const LOWERS_PRIORITY = process.platform === "win32" && !isCI()
const STAGES = [
  { stage: "static", limit: 3, background: true },
  { stage: "typecheck", limit: 2, background: true },
  { stage: "test", limit: 1 },
]
const KEEP_MS = 14 * 24 * 60 * 60 * 1000

function git(args, { cwd = root, env } = {}) {
  return run("git", args, { cwd, capture: true, env: { ...process.env, ...env } }).trim()
}

function commonDir() {
  return resolve(root, git(["rev-parse", "--git-common-dir"]))
}

export function snapshotWorkingTree() {
  const temp = mkdtempSync(join(tmpdir(), "piggy-index-"))

  try {
    const index = join(temp, "index")
    const env = { GIT_INDEX_FILE: index }

    copyFileSync(resolve(root, git(["rev-parse", "--git-path", "index"])), index)
    git(["add", "-A"], { env })
    const tree = git(["write-tree"], { env })

    return git(["commit-tree", tree, "-p", "HEAD", "-m", "piggy verify snapshot"])
  } finally {
    rmSync(temp, { recursive: true, force: true })
  }
}

function readSnapshot(commit) {
  const entries = new Map(
    git(["ls-tree", "-r", "-t", commit])
      .split("\n")
      .map((line) => {
        const [meta, path] = line.split("\t")
        return [path, meta.split(" ")[2]]
      }),
  )
  const manifestAt = (path) => JSON.parse(git(["cat-file", "blob", entries.get(path)]))
  const packages = [...entries.keys()]
    .filter((path) => /^(?:packages|apps)\/[^/]+\/package\.json$/.test(path))
    .sort()
    .map((path) => ({
      ...manifestAt(path),
      dir: path.slice(0, -"/package.json".length),
    }))

  return {
    tree: git(["rev-parse", `${commit}^{tree}`]),
    packages,
    rootManifest: manifestAt("package.json"),
    oid: (path) => entries.get(path) ?? "",
  }
}

export function createLedger(dir) {
  mkdirSync(dir, { recursive: true })

  return {
    has(key) {
      const file = join(dir, key)

      if (!existsSync(file)) return false
      const now = new Date()
      utimesSync(file, now, now)
      return true
    },
    add(key) {
      writeFileSync(join(dir, key), "")
    },
    prune(now = Date.now()) {
      for (const name of readdirSync(dir)) {
        const file = join(dir, name)
        if (now - statSync(file).mtimeMs > KEEP_MS) rmSync(file, { force: true })
      }
    },
  }
}

function isRunning(pid) {
  try {
    process.kill(pid, 0)
    return true
  } catch (error) {
    return error.code === "EPERM"
  }
}

export async function withLock(file, action) {
  for (let announced = false; ; await sleep(500)) {
    try {
      writeFileSync(file, String(process.pid), { flag: "wx" })
      break
    } catch (error) {
      if (error.code !== "EEXIST") throw error
    }

    const owner = existsSync(file) ? Number(readFileSync(file, "utf8")) : 0

    if (owner && !isRunning(owner)) rmSync(file, { force: true })
    else if (!announced) {
      console.log(`verify: 另一个检查（pid ${owner || "?"}）正在使用验证目录，等它结束`)
      announced = true
    }
  }

  try {
    return await action()
  } finally {
    rmSync(file, { force: true })
  }
}

function checkout(dir, commit) {
  if (existsSync(join(dir, ".git"))) {
    try {
      git(["checkout", "--quiet", "--detach", commit], { cwd: dir })
      if (!git(["status", "--porcelain"], { cwd: dir })) return
    } catch {}
    console.log("verify: 验证目录状态不对，重建")
    git(["worktree", "remove", "--force", dir])
  }

  git(["worktree", "prune"])
  mkdirSync(resolve(dir, ".."), { recursive: true })
  git(["worktree", "add", "--quiet", "--detach", dir, commit])
}

function resetHome(home) {
  rmSync(home, { recursive: true, force: true, maxRetries: 3, retryDelay: 100 })
  mkdirSync(home, { recursive: true })
}

function preparePhase(dir, name, key, args) {
  const marker = join(dir, "node_modules", `.piggy-${name}`)

  if (existsSync(marker) && readFileSync(marker, "utf8") === key) return []
  rmSync(marker, { force: true })
  return [
    {
      steps: [{ name, args }],
      limit: 1,
      required: true,
      onPass: () => writeFileSync(marker, key),
    },
  ]
}

function installPhase(dir, { installKey }) {
  return preparePhase(dir, "install", installKey, [
    "install",
    "--frozen-lockfile",
    "--ignore-scripts",
    "--prefer-offline",
    "--config.confirmModulesPurge=false",
  ])
}

function buildPhase(dir, { installKey, buildKey }) {
  return preparePhase(dir, "build", digest([installKey, buildKey]), [
    "--filter",
    "@piggy/extensions...",
    "build",
  ])
}

/**
 * @param {string[]} [argv]
 * @param {NodeJS.ProcessEnv} [env]
 */
export function runMode(argv = process.argv.slice(2), env = process.env) {
  const ci = isCI(env)

  return { all: ci || argv.includes("--all"), verbose: ci || argv.includes("--verbose") }
}

export async function runPool(
  steps,
  cwd,
  { limit = 1, env, failFast = true, onPass, onResult, exec = runPnpm } = {},
) {
  const results = new Array(steps.length)
  let cursor = 0
  let stopped = false

  async function worker() {
    while (!stopped && cursor < steps.length) {
      const index = cursor
      cursor += 1
      const step = steps[index]
      const result = { name: step.name, ...(await exec(step.args, cwd, env)) }

      results[index] = result
      if (result.code === 0) onPass?.(step)
      else if (failFast) stopped = true
      onResult?.(result)
    }
  }

  await Promise.all(Array.from({ length: Math.min(limit, steps.length) }, worker))
  return {
    results: results.filter(Boolean),
    skipped: steps.filter((_, index) => !results[index]).map((step) => step.name),
  }
}

async function withLowPriority(action) {
  if (!LOWERS_PRIORITY) return await action()
  const original = getPriority()

  setPriority(constants.priority.PRIORITY_BELOW_NORMAL)
  try {
    return await action()
  } finally {
    setPriority(original)
  }
}

export function stagePhases(steps, { testEnv, ...options } = {}) {
  return STAGES.map(({ stage, ...phase }) => ({
    ...options,
    ...phase,
    steps: steps.filter((step) => step.stage === stage),
    env: stage === "test" ? { ...options.env, ...testEnv } : options.env,
  }))
}

export async function runPhases(phases, cwd, { failFast = true, onResult, exec } = {}) {
  const results = []
  const skipped = []
  let blocked = false

  for (const { steps, required = false, background = false, ...options } of phases) {
    if (blocked) {
      skipped.push(...steps.map((step) => step.name))
      continue
    }

    const pool = () => runPool(steps, cwd, { ...options, failFast, onResult, exec })
    const ran = await (background ? withLowPriority(pool) : pool())

    results.push(...ran.results)
    skipped.push(...ran.skipped)
    blocked = (failFast || required) && ran.results.some((result) => result.code !== 0)
  }

  return { results, skipped }
}

export async function runAndReport(label, phases, cwd, { all, verbose, started }) {
  const { results, skipped } = await runPhases(phases, cwd, {
    failFast: !all,
    onResult: (result) => console.log(statusLine(result)),
  })

  reportResults(label, results, { skipped, verbose, ms: Date.now() - started })
}

export async function verify(commit, label, { started = Date.now(), ...mode } = runMode()) {
  const common = commonDir()
  const ledger = createLedger(join(common, "piggy-verified"))
  const plan = planSteps(readSnapshot(commit))
  const pendingSteps = () => plan.steps.filter((step) => !ledger.has(step.key))

  if (pendingSteps().length === 0) {
    console.log(`${label}: 内容都已验证过，跳过 ${plan.steps.length} 步`)
    return
  }

  const dir = join(homedir(), ".cache", "piggy-verify", digest([common]).slice(0, 12))
  const home = `${dir}.home`

  mkdirSync(resolve(dir, ".."), { recursive: true })
  await withLock(`${dir}.lock`, async () => {
    const pending = pendingSteps()

    if (pending.length === 0) {
      console.log(`${label}: 内容都已验证过，跳过 ${plan.steps.length} 步`)
      return
    }

    console.log(
      `${label}: 跳过已验证的 ${plan.steps.length - pending.length} 步，运行 ${pending.map((step) => step.name).join(", ")}`,
    )
    resetHome(home)
    checkout(dir, commit)
    const [checks, ...packagePhases] = stagePhases(pending, {
      env: { GOFLAGS: `${process.env.GOFLAGS ?? ""} -trimpath`.trim() },
      testEnv: { PIGGY_HOME: home },
      onPass: (step) => ledger.add(step.key),
    })
    const needsBuild = packagePhases.some((phase) => phase.steps.length > 0)

    await runAndReport(
      label,
      [
        ...installPhase(dir, plan),
        checks,
        ...(needsBuild ? buildPhase(dir, plan) : []),
        ...packagePhases,
      ],
      dir,
      { ...mode, started },
    )
    ledger.prune()
  })
}
