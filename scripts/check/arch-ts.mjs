import { existsSync, readdirSync, readFileSync, statSync } from "node:fs"
import { join, posix, relative, resolve } from "node:path"
import { pathToFileURL } from "node:url"
import ts from "typescript"

const root = resolve(import.meta.dirname, "../..")

const SCANNED_PACKAGES = ["protocol", "environment", "extensions", "gateway"]

export const PACKAGE_RULES = [
  { pkg: "protocol", forbid: "*" },
  { pkg: "environment", forbid: "*" },
  { pkg: "extensions", forbid: ["gateway"] },
]

export const GATEWAY_DOMAIN_RULES = [
  { domain: "infra", forbid: ["store", "auth", "pi", "server"] },
  { domain: "store", forbid: ["auth", "pi", "server"] },
  { domain: "auth", forbid: ["store", "pi", "server"] },
  { domain: "pi", forbid: ["server", "auth"] },
]

function scriptKindOf(filePath) {
  return filePath.endsWith(".tsx") ? ts.ScriptKind.TSX : ts.ScriptKind.TS
}

function parseSpecifiers(file, text) {
  const sourceFile = ts.createSourceFile(
    file,
    text,
    ts.ScriptTarget.Latest,
    false,
    scriptKindOf(file),
  )
  const specifiers = []

  const visit = (node) => {
    if (
      (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) &&
      node.moduleSpecifier &&
      ts.isStringLiteral(node.moduleSpecifier)
    ) {
      specifiers.push(node.moduleSpecifier.text)
    }

    ts.forEachChild(node, visit)
  }

  visit(sourceFile)
  return specifiers
}

function packageOf(file) {
  const parts = file.split("/")

  return parts[0] === "packages" && parts[2] === "src" ? parts[1] : undefined
}

function domainOf(file) {
  if (!file.startsWith("packages/gateway/src/")) return undefined
  const rest = file.slice("packages/gateway/src/".length)
  const slash = rest.indexOf("/")

  return slash < 0 ? undefined : rest.slice(0, slash)
}

function resolveRelative(from, specifier, known) {
  const base = posix.normalize(posix.join(posix.dirname(from), specifier))
  const candidates = [base]

  if (base.endsWith(".js")) candidates.push(`${base.slice(0, -3)}.ts`)

  if (base.endsWith(".mjs")) candidates.push(`${base.slice(0, -4)}.mts`)

  candidates.push(`${base}.ts`, `${base}/index.ts`)

  return candidates.find((candidate) => known.has(candidate))
}

function piggyPackage(specifier) {
  if (!specifier.startsWith("@piggy/")) return undefined

  return specifier.slice("@piggy/".length).split("/")[0]
}

function violates(pkg, target, forbid) {
  if (forbid === "*") return target !== pkg

  return forbid.includes(target)
}

function findCycle(edges, scc) {
  const allowed = new Set(scc)
  const start = scc[0]
  const path = [start]
  const seen = new Set([start])

  const walk = (node) => {
    for (const next of edges.get(node) ?? []) {
      if (!allowed.has(next)) continue

      if (next === start) return [...path, start]

      if (seen.has(next)) continue

      seen.add(next)
      path.push(next)
      const found = walk(next)

      if (found) return found

      path.pop()
      seen.delete(next)
    }

    return undefined
  }

  return walk(start) ?? scc
}

function cyclicComponents(nodes, edges) {
  let cursor = 0
  const index = new Map()
  const low = new Map()
  const stack = []
  const onStack = new Set()
  const components = []

  const connect = (node) => {
    index.set(node, cursor)
    low.set(node, cursor)
    cursor += 1
    stack.push(node)
    onStack.add(node)

    for (const next of edges.get(node) ?? []) {
      if (!index.has(next)) {
        connect(next)
        low.set(node, Math.min(low.get(node), low.get(next)))
      } else if (onStack.has(next)) {
        low.set(node, Math.min(low.get(node), index.get(next)))
      }
    }

    if (low.get(node) === index.get(node)) {
      const component = []
      let member

      do {
        member = stack.pop()
        onStack.delete(member)
        component.push(member)
      } while (member !== node)

      if (component.length > 1 || (edges.get(node) ?? []).includes(node))
        components.push(component.sort())
    }
  }

  for (const node of nodes) if (!index.has(node)) connect(node)

  return components
}

export function auditTsArch({ files, read }) {
  const problems = []
  const known = new Set(files)
  const edges = new Map()

  for (const file of files) {
    const outgoing = new Set()
    const ownPackage = packageOf(file)
    const ownDomain = domainOf(file)

    for (const specifier of parseSpecifiers(file, read(file))) {
      if (specifier.startsWith(".")) {
        const target = resolveRelative(file, specifier, known)

        if (!target) continue

        outgoing.add(target)
        const targetDomain = domainOf(target)

        if (
          ownDomain &&
          targetDomain &&
          ownDomain !== targetDomain &&
          GATEWAY_DOMAIN_RULES.some(
            (rule) => rule.domain === ownDomain && rule.forbid.includes(targetDomain),
          )
        )
          problems.push(`反向层依赖: ${file} -> ${target}`)
        continue
      }

      const targetPackage = piggyPackage(specifier)

      if (!targetPackage || !ownPackage) continue

      const rule = PACKAGE_RULES.find((item) => item.pkg === ownPackage)

      if (rule && violates(ownPackage, targetPackage, rule.forbid))
        problems.push(`反向包依赖: ${file} 依赖 @piggy/${targetPackage}`)
    }

    edges.set(file, [...outgoing].sort())
  }

  for (const component of cyclicComponents([...files].sort(), edges)) {
    const cycle = findCycle(edges, component)

    problems.push(`循环依赖: ${cycle.join(" -> ")}`)
  }

  return problems
}

function collectSourceFiles() {
  const files = []

  const walk = (dir) => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const full = join(dir, entry.name)

      if (entry.isDirectory()) {
        walk(full)
        continue
      }

      if (!/\.m?tsx?$/.test(entry.name) || /\.test\.m?tsx?$/.test(entry.name)) continue

      files.push(relative(root, full).replaceAll("\\", "/"))
    }
  }

  for (const pkg of SCANNED_PACKAGES) {
    const dir = resolve(root, "packages", pkg, "src")

    if (existsSync(dir) && statSync(dir).isDirectory()) walk(dir)
  }

  return files.sort()
}

function main() {
  const files = collectSourceFiles()
  const problems = auditTsArch({
    files,
    read: (file) => readFileSync(resolve(root, file), "utf8"),
  })

  for (const problem of problems) console.error(problem)

  if (problems.length > 0) process.exit(1)
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) main()
