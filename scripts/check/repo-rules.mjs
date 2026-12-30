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
const CODEMAP = "docs/CODEMAP.md"
const VERIFY_UI = "scripts/verify-ui/verify-ui.mjs"
const DESIGNLAB_SHELL = "apps/desktop/cmd/designlab/shell.go"
const KIT_DIR = "apps/desktop/nativeui/kit/"
const DOC_MAX_KB = {
  "AGENTS.md": 3,
  "docs/PRODUCT.md": 4,
  "docs/DESIGN.md": 6,
  [CODEMAP]: 4,
}

const PI_LOCATOR = "packages/gateway/src/infra/pi-locator.ts"
const PI_VERSION_MIRRORS = [
  ["package.json", /"pi-coding-agent-min":\s*"npm:@earendil-works\/pi-coding-agent@([\d.]+)"/],
  ["README.md", /Pi `\^([\d.]+)`/],
  ["README.en.md", /Pi `\^([\d.]+)`/],
]

function auditMinPiVersion(fileSet, read) {
  if (!fileSet.has(PI_LOCATOR)) return []
  const declared = read(PI_LOCATOR).match(/MIN_PI_VERSION = \[([^\]]+)\]/)

  if (!declared) return [`${PI_LOCATOR}: 没有读到 MIN_PI_VERSION`]
  const version = declared[1]
    .split(",")
    .map((part) => part.trim())
    .join(".")

  return PI_VERSION_MIRRORS.flatMap(([file, pattern]) => {
    const found = fileSet.has(file) ? read(file).match(pattern)?.[1] : undefined

    return found === version
      ? []
      : [
          `${file}: 最低 Pi 版本是 ${found ?? "空"}，与 ${PI_LOCATOR} 的 MIN_PI_VERSION ${version} 不一致；一起改后跑 pnpm test:pi-compat`,
        ]
  })
}

function codeTokens(text) {
  return [...text.matchAll(/`([^`\n]+)`/g)].map((match) => match[1])
}

function auditCodemap(text, files) {
  const problems = []
  const paths = files
    .filter((file) => !file.startsWith("docs/"))
    .map((file) => `/${file.toLowerCase()}`)
  const rows = text
    .split(/\r?\n/)
    .map((line) => line.split("|").map((cell) => cell.trim()))
    .filter((cells) => cells.length === 5 && codeTokens(cells[2]).length > 0)

  if (rows.length === 0) problems.push(`${CODEMAP}: 没有读到「功能 | 搜索词 | 搜不到的」表格`)

  for (const [, feature, words] of rows) {
    for (const word of codeTokens(words)) {
      if (!paths.some((path) => path.includes(word.toLowerCase())))
        problems.push(`${CODEMAP}: 「${feature}」的搜索词 ${word} 搜不到任何文件`)
    }
  }

  const searchWords = new Set(rows.flatMap((cells) => codeTokens(cells[2])))

  for (const token of new Set(codeTokens(text))) {
    if (searchWords.has(token) || token.includes(" ") || !token.includes("/")) continue
    const exists = token.endsWith("/")
      ? files.some((file) => file.startsWith(token))
      : files.includes(token)
    if (!exists) problems.push(`${CODEMAP}: 路径 ${token} 不存在`)
  }

  return problems
}

function auditDocs(fileSet, files, read) {
  const problems = []

  for (const [doc, maxKb] of Object.entries(DOC_MAX_KB)) {
    if (!fileSet.has(doc)) continue
    const bytes = Buffer.byteLength(read(doc).replaceAll("\r\n", "\n"))
    if (bytes > maxKb * 1024)
      problems.push(
        `${doc}: ${(bytes / 1024).toFixed(1)}KB，上限 ${maxKb}KB；先删掉或合并旧条目，调高上限要用户同意`,
      )
  }

  if (fileSet.has(CODEMAP)) problems.push(...auditCodemap(read(CODEMAP), files))

  return problems
}

function auditVerifyUi(fileSet, files, read) {
  if (!fileSet.has(VERIFY_UI)) return []
  const problems = []
  const src = read(VERIFY_UI)
  const pagesMatch = src.match(/LAB_SHELL_PAGES\s*=\s*new Set\(\[([\s\S]*?)\]\)/)
  const pages = new Set(
    pagesMatch ? [...pagesMatch[1].matchAll(/"([^"]+)"/g)].map((m) => m[1]) : [],
  )
  const kitMatch = src.match(/KIT_SCENARIOS\s*=\s*\{([\s\S]*?)\}/)
  const hasKitDir = files.some((f) => f.startsWith(KIT_DIR))
  if (kitMatch) {
    for (const m of kitMatch[1].matchAll(/"([^"]+\.go)"\s*:\s*\[([^\]]*)\]/g)) {
      const kitFile = m[1]
      const targets = [...m[2].matchAll(/"([^"]+)"/g)].map((t) => t[1])
      if (hasKitDir && !fileSet.has(`${KIT_DIR}${kitFile}`)) {
        problems.push(
          `${VERIFY_UI}: KIT_SCENARIOS 中的 ${kitFile} 在 ${KIT_DIR} 下不存在，请同步日落或更名`,
        )
      }
      for (const target of targets) {
        if (pages.size > 0 && !pages.has(target)) {
          problems.push(`${VERIFY_UI}: KIT_SCENARIOS["${kitFile}"] 指向未登记场景 ${target}`)
        }
      }
    }
  }
  if (fileSet.has(DESIGNLAB_SHELL) && pages.size > 0) {
    const shell = read(DESIGNLAB_SHELL)
    for (const m of shell.matchAll(/labPage\{key:\s*"([^"]+)"\s*,/g)) {
      if (!pages.has(m[1])) {
        problems.push(`${VERIFY_UI}: designlab 页面 ${m[1]} 未登记在 LAB_SHELL_PAGES 中`)
      }
    }
  }
  return problems
}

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

  problems.push(...auditMinPiVersion(fileSet, read))
  problems.push(...auditDocs(fileSet, files, read))
  problems.push(...auditVerifyUi(fileSet, files, read))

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
