export const PACKAGES = [
  { id: "@pig/protocol", prefix: "packages/protocol/" },
  { id: "@pig/environment", prefix: "packages/environment/" },
  { id: "@pig/extensions", prefix: "packages/extensions/" },
  { id: "@pig/desktop", prefix: "apps/desktop/" },
  { id: "@pig/gateway", prefix: "packages/gateway/" },
]
const PACKAGE_DEPENDENTS = {
  "@pig/gateway": ["@pig/desktop"],
  "@pig/protocol": ["@pig/gateway", "@pig/desktop"],
}
const ROOT_TOOLING =
  /^(\.oxlintrc\.json$|vitest\.config\.|vitest\.workers\.mjs$|scripts\/check\/lint-ignores\.mjs$|package\.json$|pnpm-workspace\.yaml$|pnpm-lock\.yaml$|tsconfig\.base\.json$|\.oxfmtrc\.json$)/
const LINTABLE = /\.(?:[cm]?[jt]sx?)$/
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
  return {
    packages,
    scripts,
    rootTooling,
    formatFiles,
    lintFiles,
    escalate: rootTooling,
  }
}
