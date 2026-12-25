import { createHash } from "node:crypto"

const TOOLCHAIN = [
  ".npmrc",
  "package.json",
  "pnpm-lock.yaml",
  "pnpm-workspace.yaml",
  "tsconfig.base.json",
  "vitest.config.ts",
  "vitest.workers.mjs",
]
const RUNTIME = [process.platform, process.arch, process.version]
const RUNS_WITH_SCRIPTS = new Set(["@piggy/board-ui"])
const BUILT_PACKAGE = "@piggy/extensions"

const node = (script) => ["exec", "node", script]

const WHOLE_REPO_STEPS = [
  { name: "repo-rules", args: node("scripts/check/repo-rules.mjs") },
  { name: "arch-ts", args: node("scripts/check/arch-ts.mjs") },
  { name: "format", args: ["exec", "oxfmt", "--check", "."] },
  { name: "oxlint", args: ["exec", "oxlint", "."] },
  { name: "no-comments", args: node("scripts/check/no-comments.mjs") },
  { name: "test:scripts", args: ["exec", "node", "--test", "scripts/**/*.test.mjs"] },
]

/** @typedef {{ dir: string, name: string, scripts?: Record<string, string>, dependencies?: Record<string, string>, devDependencies?: Record<string, string> }} WorkspacePackage */

/** @param {readonly WorkspacePackage[]} packages */
export function dependencyDirs(packages, name, seen = new Set()) {
  const pkg = packages.find((item) => item.name === name)

  if (!pkg || seen.has(pkg.dir)) return seen
  seen.add(pkg.dir)
  for (const dependency of Object.keys({ ...pkg.dependencies, ...pkg.devDependencies }))
    dependencyDirs(packages, dependency, seen)
  return seen
}

/** @param {readonly unknown[]} parts */
export function digest(parts) {
  return createHash("sha256").update(JSON.stringify(parts)).digest("hex")
}

/**
 * @param {{ tree: string, packages: readonly WorkspacePackage[], oid: (path: string) => string }} snapshot
 */
export function planSteps({ tree, packages, oid }) {
  const inputsOf = (name) =>
    [...TOOLCHAIN, ...[...dependencyDirs(packages, name)].sort()].map((path) => [path, oid(path)])
  const steps = WHOLE_REPO_STEPS.map((step) => ({
    ...step,
    key: digest([step.args, RUNTIME, tree]),
  }))

  for (const { name, scripts = {} } of packages) {
    for (const script of ["typecheck", "test"]) {
      if (!scripts[script] || (script === "test" && RUNS_WITH_SCRIPTS.has(name))) continue
      const args = ["--filter", name, script]

      steps.push({
        name: `${script}:${name}`,
        args,
        key: digest([args, RUNTIME, inputsOf(name)]),
        heavy: script === "test",
      })
    }
  }

  return {
    steps,
    installKey: digest([
      RUNTIME,
      TOOLCHAIN.map(oid),
      packages.map(({ dir }) => oid(`${dir}/package.json`)),
    ]),
    buildKey: digest([RUNTIME, inputsOf(BUILT_PACKAGE), oid("scripts/build-extensions.mjs")]),
  }
}
