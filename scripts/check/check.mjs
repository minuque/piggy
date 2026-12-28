import { spawnSync } from "node:child_process"
import { existsSync, readdirSync, readFileSync } from "node:fs"
import { join, resolve } from "node:path"

import { listSteps } from "./plan.mjs"
import { reportResults, splitCommandArgs } from "./runner.mjs"
import {
  runAndReport,
  runMode,
  runPool,
  snapshotWorkingTree,
  stagePhases,
  verify,
} from "./verify.mjs"

const root = resolve(import.meta.dirname, "../..")
const MAX_ARG_CHARS = process.platform === "win32" ? 6000 : 100_000
const LINTABLE = /\.(?:[cm]?[jt]sx?)$/
const FORMATTABLE = /\.(?:[cm]?[jt]sx?|jsonc?|css|html|md|ya?ml)$/

function workspacePackages() {
  return ["apps", "packages"]
    .flatMap((group) => readdirSync(join(root, group)).map((name) => `${group}/${name}`))
    .filter((dir) => existsSync(join(root, dir, "package.json")))
    .sort()
    .map((dir) => ({ ...JSON.parse(readFileSync(join(root, dir, "package.json"), "utf8")), dir }))
}

function changedFiles() {
  const list = (args) => {
    const ran = spawnSync("git", args, { cwd: root, encoding: "utf8", windowsHide: true })

    if (ran.status !== 0) throw new Error(ran.stderr)
    return ran.stdout.split("\0").filter(Boolean)
  }

  return [
    ...new Set([
      ...list(["diff", "-z", "--name-only", "--diff-filter=d", "HEAD"]),
      ...list(["ls-files", "-z", "--others", "--exclude-standard"]),
    ]),
  ]
}

async function fixTouched({ started, verbose }) {
  const files = changedFiles()
  const fileSteps = (name, prefix, pattern) =>
    splitCommandArgs(
      prefix,
      files.filter((file) => pattern.test(file)),
      MAX_ARG_CHARS,
    ).map((args) => ({ name, args }))
  const steps = [
    ...fileSteps("format", ["exec", "oxfmt", "--no-error-on-unmatched-pattern"], FORMATTABLE),
    ...fileSteps(
      "oxlint",
      ["exec", "oxlint", "--fix", "--no-error-on-unmatched-pattern"],
      LINTABLE,
    ),
  ]
  const { results } = await runPool(steps, root, { failFast: false })

  if (results.some((result) => result.code !== 0))
    reportResults("check:touched 修复", results, { verbose, ms: Date.now() - started })
}

const mode = { ...runMode(), started: Date.now() }

if (process.argv.includes("--touched")) {
  await fixTouched(mode)
  if (!process.exitCode) await verify(snapshotWorkingTree(), "check:touched", mode)
} else {
  await runAndReport("check", stagePhases(listSteps(workspacePackages())), root, mode)
}
