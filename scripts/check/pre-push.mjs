import { mkdtempSync, readFileSync, rmSync } from "node:fs"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

import { run } from "../run.mjs"

const root = resolve(import.meta.dirname, "../..")
const DELETED = /^0+$/

/** @param {string} input */
export function pushedCommits(input) {
  const commits = input
    .split(/\r?\n/)
    .map((line) => line.trim().split(/\s+/)[1])
    .filter((sha) => sha && !DELETED.test(sha))

  return [...new Set(commits)]
}

/** @param {{ commit: string, head: string, status: string }} state */
export function matchesWorkingTree({ commit, head, status }) {
  return commit === head && status.trim() === ""
}

function git(args) {
  return run("git", args, { cwd: root, capture: true }).trim()
}

function check(cwd, env) {
  run("pnpm", ["check", "--since", "origin/main"], { cwd, env })
}

function checkIsolated(commit) {
  const parent = mkdtempSync(join(tmpdir(), "piggy-pre-push-"))
  const tree = join(parent, "piggy")

  console.log(
    `pre-push: 工作区与待推送的 ${commit.slice(0, 8)} 不一致，在临时 worktree 里检查该提交`,
  )

  try {
    git(["worktree", "add", "--detach", tree, commit])
    run("pnpm", ["install", "--frozen-lockfile", "--ignore-scripts", "--prefer-offline"], {
      cwd: tree,
    })
    run("pnpm", ["--filter", "@piggy/extensions...", "build"], { cwd: tree })
    check(tree, { ...process.env, GOFLAGS: `${process.env.GOFLAGS ?? ""} -trimpath`.trim() })
  } finally {
    rmSync(parent, { recursive: true, force: true, maxRetries: 5 })
    git(["worktree", "remove", "--force", tree])
  }
}

function main() {
  for (const pushed of pushedCommits(readFileSync(0, "utf8"))) {
    const commit = git(["rev-parse", `${pushed}^{commit}`])
    const head = git(["rev-parse", "HEAD"])
    const status = git(["status", "--porcelain"])

    if (matchesWorkingTree({ commit, head, status })) check(root)
    else checkIsolated(commit)
  }
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  try {
    main()
  } catch (error) {
    console.error(`pre-push: ${error.message}`)
    process.exitCode = 1
  }
}
