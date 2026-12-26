import { createHash } from "node:crypto"

const TOOLCHAIN = [
  ".npmrc",
  "pnpm-lock.yaml",
  "pnpm-workspace.yaml",
  "tsconfig.base.json",
  "vitest.config.ts",
  "vitest.workers.mjs",
]
const RUNTIME = [process.platform, process.arch, process.version]
const RUNS_WITH_SCRIPTS = new Set(["@piggy/board-ui"])
const BUILT_PACKAGE = "@piggy/extensions"
const BUILD_SCRIPT = "scripts/build-extensions.mjs"
const TASK_FIELDS = new Set(["scripts", "lint-staged"])
const TEST_ORDER = [
  "@piggy/protocol",
  "@piggy/environment",
  "@piggy/extensions",
  "@piggy/desktop",
  "@piggy/gateway",
]

const node = (script) => ["exec", "node", script]

const STATIC_STEPS = [
  { name: "repo-rules", args: node("scripts/check/repo-rules.mjs") },
  { name: "arch-ts", args: node("scripts/check/arch-ts.mjs") },
  { name: "format", args: ["exec", "oxfmt", "--check", "."] },
  { name: "oxlint", args: ["exec", "oxlint", "."] },
  { name: "no-comments", args: node("scripts/check/no-comments.mjs") },
  { name: "test:scripts", args: ["exec", "node", "--test", "scripts/**/*.test.mjs"] },
]

/** @typedef {"static" | "typecheck" | "test"} Stage */
/** @typedef {{ name: string, args: string[], stage: Stage, pkg?: string }} Step */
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

function testRank(name) {
  const rank = TEST_ORDER.indexOf(name)

  return rank < 0 ? TEST_ORDER.length : rank
}

function compareTests(a, b) {
  return testRank(a.name) - testRank(b.name) || (a.name < b.name ? -1 : 1)
}

/**
 * @param {readonly WorkspacePackage[]} packages
 * @returns {Step[]}
 */
export function listSteps(packages) {
  const scriptSteps = (stage, selected) =>
    selected
      .filter(({ scripts }) => scripts?.[stage])
      .map(({ name }) => ({
        name: `${stage}:${name}`,
        args: ["--filter", name, stage],
        stage,
        pkg: name,
      }))
  const tested = packages.filter(({ name }) => !RUNS_WITH_SCRIPTS.has(name)).sort(compareTests)

  return [
    ...STATIC_STEPS.map((step) => ({ ...step, stage: "static" })),
    ...scriptSteps("typecheck", packages),
    ...scriptSteps("test", tested),
  ]
}

/** @param {Record<string, unknown>} manifest */
function manifestDigest(manifest) {
  return digest(
    Object.entries(manifest)
      .filter(([field]) => !TASK_FIELDS.has(field))
      .sort(([a], [b]) => (a < b ? -1 : 1)),
  )
}

/**
 * @param {{ tree: string, packages: readonly WorkspacePackage[], rootManifest: Record<string, unknown>, oid: (path: string) => string }} snapshot
 */
export function planSteps({ tree, packages, rootManifest, oid }) {
  const manifest = manifestDigest(rootManifest)
  const builtDir = packages.find(({ name }) => name === BUILT_PACKAGE)?.dir
  const inputsOf = (name) => {
    const dirs = dependencyDirs(packages, name)
    const paths = [...TOOLCHAIN, ...[...dirs].sort(), ...(dirs.has(builtDir) ? [BUILD_SCRIPT] : [])]

    return [manifest, ...paths.map((path) => [path, oid(path)])]
  }

  return {
    steps: listSteps(packages).map((step) => ({
      ...step,
      key: digest([step.args, RUNTIME, step.pkg ? inputsOf(step.pkg) : tree]),
    })),
    installKey: digest([
      RUNTIME,
      manifest,
      TOOLCHAIN.map(oid),
      packages.map(({ dir }) => oid(`${dir}/package.json`)),
    ]),
    buildKey: digest([RUNTIME, inputsOf(BUILT_PACKAGE)]),
  }
}
