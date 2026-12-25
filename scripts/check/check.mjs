import { spawnSync } from "node:child_process"
import { resolve } from "node:path"

import { reportResults, splitCommandArgs } from "./runner.mjs"
import { runPool, snapshotWorkingTree, verify } from "./verify.mjs"

const root = resolve(import.meta.dirname, "../..")
const MAX_ARG_CHARS = process.platform === "win32" ? 6000 : 100_000
const LINTABLE = /\.(?:[cm]?[jt]sx?)$/
const FORMATTABLE = /\.(?:[cm]?[jt]sx?|jsonc?|css|html|md|ya?ml)$/

const CHECK_STEPS = [
  { name: "test", args: ["test"] },
  {
    name: "typecheck:packages",
    args: ["-r", "--workspace-concurrency=3", "--if-present", "typecheck"],
  },
  { name: "format", args: ["exec", "oxfmt", "--check", "."] },
  { name: "oxlint", args: ["exec", "oxlint", "."] },
  { name: "no-comments", args: ["exec", "node", "scripts/check/no-comments.mjs"] },
  { name: "repo-rules", args: ["exec", "node", "scripts/check/repo-rules.mjs"] },
  { name: "arch-ts", args: ["exec", "node", "scripts/check/arch-ts.mjs"] },
]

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

async function fixTouched() {
  const files = changedFiles()
  const fileSteps = (name, prefix, pattern) =>
    splitCommandArgs(
      prefix,
      files.filter((file) => pattern.test(file)),
      MAX_ARG_CHARS,
    ).map((args) => ({ name, args }))
  const steps = [
    ...fileSteps("format", ["exec", "oxfmt", "--no-error-on-unmatched-pattern"], FORMATTABLE),
    ...fileSteps("oxlint", ["exec", "oxlint", "--fix"], LINTABLE),
  ]
  const results = await runPool(steps, root, { limit: 1 })

  if (results.some((result) => result.code !== 0)) reportResults("check:touched 修复", results)
}

if (process.argv.includes("--touched")) {
  await fixTouched()
  if (!process.exitCode) await verify(snapshotWorkingTree(), "check:touched")
} else {
  reportResults("check", await runPool(CHECK_STEPS, root))
}
