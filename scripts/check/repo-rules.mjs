import { spawnSync } from "node:child_process"
import { existsSync, readFileSync, statSync } from "node:fs"
import { resolve } from "node:path"
import { pathToFileURL } from "node:url"

const MAX_LINES = 1000
const MAX_NATIVEUI_GO_LINES = 600
const PINNED_FIELDS = ["dependencies", "devDependencies", "optionalDependencies"]
const GENERATED_GO = /^\/\/ Code generated .* DO NOT EDIT\.$/m
const EXACT_VERSION =
  /^(?:(?:npm:(?:@[\w.-]+\/)?[\w.-]+@)?\d+\.\d+\.\d+(?:-[\w.]+)?|workspace:.+|catalog:.*)$/
const EXTENSION_DIR_PREFIX = "packages/extensions/src/"
const EXTENSION_DIAGRAM_REF = /!\[[^\]]*\]\(\.\/diagram\.svg\)/

/**
 * @param {{ files: string[], read: (file: string) => string, isDir: (dir: string) => boolean }} repo
 * @returns {string[]}
 */
export function auditRepo({ files, read }) {
  const problems = []
  const fileSet = new Set(files)
  const extensionDirs = new Set()

  for (const file of files) {
    if (file.startsWith(EXTENSION_DIR_PREFIX)) {
      const rest = file.slice(EXTENSION_DIR_PREFIX.length)
      const slash = rest.indexOf("/")
      if (slash > 0) extensionDirs.add(rest.slice(0, slash))
    }
  }

  for (const name of [...extensionDirs].sort()) {
    const dir = `${EXTENSION_DIR_PREFIX}${name}`
    const zh = `${dir}/README.md`
    const en = `${dir}/README.en.md`
    const svg = `${dir}/diagram.svg`

    if (!fileSet.has(svg)) problems.push(`${dir}: 内置扩展必须提供功能介绍示例 diagram.svg`)

    for (const readme of [zh, en]) {
      if (!fileSet.has(readme)) {
        problems.push(`${dir}: 内置扩展必须提供 ${readme.slice(dir.length + 1)}`)
      } else if (!EXTENSION_DIAGRAM_REF.test(read(readme))) {
        problems.push(`${readme}: 扩展说明必须引用 ./diagram.svg`)
      }
    }
  }

  for (const file of files) {
    let limit = 0
    if (/\.ts$/.test(file)) {
      limit = MAX_LINES
    } else if (/\.go$/.test(file) && !/_test\.go$/.test(file)) {
      limit = file.startsWith("apps/desktop/nativeui/") ? MAX_NATIVEUI_GO_LINES : MAX_LINES
    }
    if (limit === 0) continue

    const text = read(file)

    if (file.endsWith(".go") && GENERATED_GO.test(text)) continue

    const lines = text.split("\n").length

    if (lines > limit) problems.push(`${file}: ${lines} 行，功能代码不超过 ${limit} 行，先拆分`)
  }

  for (const file of files) {
    if (file.startsWith("patches/")) problems.push(`${file}: 依赖缺陷不打本地补丁`)

    if (file === "pnpm-workspace.yaml" && /^\s*patchedDependencies\s*:/m.test(read(file)))
      problems.push(`${file}: 依赖缺陷不打本地补丁（patchedDependencies）`)

    if (!file.endsWith("package.json")) continue

    const pkg = JSON.parse(read(file))

    if (pkg.pnpm?.patchedDependencies)
      problems.push(`${file}: 依赖缺陷不打本地补丁（patchedDependencies）`)

    for (const field of PINNED_FIELDS) {
      for (const [name, version] of Object.entries(pkg[field] ?? {})) {
        if (name === "patch-package")
          problems.push(`${file}: 依赖缺陷不打本地补丁（patch-package）`)
        else if (!EXACT_VERSION.test(version))
          problems.push(`${file}: ${field}.${name} 是 ${version}，直接依赖锁精确版本`)
      }
    }
  }

  return problems
}

function main() {
  const root = resolve(import.meta.dirname, "../..")
  const listed = spawnSync("git", ["ls-files", "--cached", "--others", "--exclude-standard"], {
    cwd: root,
    encoding: "utf8",
    windowsHide: true,
  })

  if (listed.status !== 0) {
    console.error(listed.stderr)
    process.exit(1)
  }

  const files = listed.stdout
    .split(/\r?\n/)
    .filter(Boolean)
    .filter((file) => existsSync(resolve(root, file)))
  const problems = auditRepo({
    files,
    read: (file) => readFileSync(resolve(root, file), "utf8"),
    isDir: (dir) => existsSync(resolve(root, dir)) && statSync(resolve(root, dir)).isDirectory(),
  })

  for (const problem of problems) console.error(problem)

  if (problems.length > 0) process.exit(1)
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) main()
