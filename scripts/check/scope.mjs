export const PACKAGES = [
  { id: "@piggy/protocol", prefix: "packages/protocol/" },
  { id: "@piggy/environment", prefix: "packages/environment/" },
  { id: "@piggy/extensions", prefix: "packages/extensions/" },
  { id: "@piggy/desktop", prefix: "apps/desktop/" },
  { id: "@piggy/gateway", prefix: "packages/gateway/" },
  { id: "@piggy/board-ui", prefix: "apps/board-ui/" },
]
export const TEST_COVERS_TYPECHECK = new Set(["@piggy/desktop"])
const PACKAGE_DEPENDENTS = {
  "@piggy/gateway": ["@piggy/desktop"],
  "@piggy/protocol": ["@piggy/gateway", "@piggy/desktop"],
}
const ROOT_TOOLING =
  /^(\.oxlintrc\.json$|vitest\.config\.|vitest\.workers\.mjs$|scripts\/check\/lint-ignores\.mjs$|package\.json$|pnpm-workspace\.yaml$|pnpm-lock\.yaml$|tsconfig\.base\.json$|\.oxfmtrc\.json$)/
const LINTABLE = /\.(?:[cm]?[jt]sx?)$/
const COMMENT_CHECKED = /\.(?:[cm]?[jt]sx?|go)$/
const FORMATTABLE = /\.(?:[cm]?[jt]sx?|jsonc?|css|html|md|ya?ml)$/

export function normalizeRepoPath(path) {
  return path.replaceAll("\\", "/")
}

/** @param {readonly string[]} files */
export function classifyTouched(files) {
  const normalized = files.map(normalizeRepoPath).filter(Boolean)
  const packages = []

  for (const pkg of PACKAGES) {
    if (normalized.some((file) => file.startsWith(pkg.prefix))) packages.push(pkg.id)
  }

  for (const pkg of [...packages]) {
    for (const dependent of PACKAGE_DEPENDENTS[pkg] ?? []) {
      if (!packages.includes(dependent)) packages.push(dependent)
    }
  }

  const scripts = normalized.some((file) => file.startsWith("scripts/"))
  const rootTooling = normalized.some((file) => ROOT_TOOLING.test(file))
  const formatFiles = normalized.filter((file) => FORMATTABLE.test(file))
  const lintFiles = normalized.filter((file) => LINTABLE.test(file))
  const commentFiles = normalized.filter((file) => COMMENT_CHECKED.test(file))
  return {
    packages,
    scripts,
    rootTooling,
    formatFiles,
    lintFiles,
    commentFiles,
    escalate: rootTooling,
  }
}
