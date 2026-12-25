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
import { homedir, tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { setTimeout as sleep } from "node:timers/promises"

import { run, runPnpm } from "../run.mjs"
import { digest, planSteps } from "./plan.mjs"
import { reportResults } from "./runner.mjs"

const root = resolve(import.meta.dirname, "../..")
const CONCURRENCY = 4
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
  const packages = [...entries.keys()]
    .filter((path) => /^(?:packages|apps)\/[^/]+\/package\.json$/.test(path))
    .sort()
    .map((path) => ({
      ...JSON.parse(git(["cat-file", "blob", entries.get(path)])),
      dir: path.slice(0, -"/package.json".length),
    }))

  return {
    tree: git(["rev-parse", `${commit}^{tree}`]),
    packages,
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

function prepare(dir, { installKey, buildKey }) {
  const once = (name, key, args) => {
    const marker = join(dir, "node_modules", `.piggy-${name}`)

    if (existsSync(marker) && readFileSync(marker, "utf8") === key) return
    console.log(`verify: ${name}`)
    rmSync(marker, { force: true })
    run("pnpm", args, { cwd: dir })
    writeFileSync(marker, key)
  }

  once("install", installKey, [
    "install",
    "--frozen-lockfile",
    "--ignore-scripts",
    "--prefer-offline",
  ])
  once("build", digest([installKey, buildKey]), ["--filter", "@piggy/extensions...", "build"])
}

export async function runPool(steps, cwd, { limit = CONCURRENCY, env, onPass } = {}) {
  const results = new Array(steps.length)
  let cursor = 0

  async function worker() {
    while (cursor < steps.length) {
      const index = cursor
      cursor += 1
      const step = steps[index]
      const ran = await runPnpm(step.args, cwd, env)

      if (ran.code === 0) onPass?.(step)
      results[index] = { name: step.name, ...ran }
    }
  }

  await Promise.all(Array.from({ length: Math.min(limit, steps.length) }, worker))
  return results
}

export async function verify(commit, label) {
  const common = commonDir()
  const ledger = createLedger(join(common, "piggy-verified"))
  const plan = planSteps(readSnapshot(commit))
  const pendingSteps = () => plan.steps.filter((step) => !ledger.has(step.key))

  if (pendingSteps().length === 0) {
    console.log(`${label}: 内容都已验证过，跳过 ${plan.steps.length} 步`)
    return
  }

  const dir = join(homedir(), ".cache", "piggy-verify", digest([common]).slice(0, 12))

  mkdirSync(resolve(dir, ".."), { recursive: true })
  await withLock(`${dir}.lock`, async () => {
    const pending = pendingSteps()

    console.log(
      `${label}: 跳过已验证的 ${plan.steps.length - pending.length} 步，运行 ${pending.map((step) => step.name).join(", ")}`,
    )
    checkout(dir, commit)
    prepare(dir, plan)
    const options = {
      env: { GOFLAGS: `${process.env.GOFLAGS ?? ""} -trimpath`.trim() },
      onPass: (step) => ledger.add(step.key),
    }
    const light = await runPool(
      pending.filter((step) => !step.heavy),
      dir,
      options,
    )
    const heavy = light.every((result) => result.code === 0)
      ? await runPool(
          pending.filter((step) => step.heavy),
          dir,
          { ...options, limit: 1 },
        )
      : []

    ledger.prune()
    reportResults(label, [...light, ...heavy])
  })
}
