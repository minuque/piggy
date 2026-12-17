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

export const GATEWAY_LAYER_RULES = [
  { layer: "infra", forbid: ["store", "core", "auth", "domains/*", "app", "server"] },
  { layer: "store", forbid: ["core", "auth", "domains/*", "app", "server"] },
  { layer: "core", forbid: ["auth", "domains/*", "app", "server"] },
  { layer: "auth", forbid: ["store", "core", "domains/*", "app", "server"] },
  { layer: "app", forbid: ["server", "auth"] },
  { layer: "domains/*", forbid: ["app", "server", "auth"] },
  { layer: "domains/workspace", forbid: ["app", "server", "auth", "domains/*"] },
  { layer: "domains/extensions", forbid: ["app", "server", "auth", "domains/*"] },
  {
    layer: "domains/providers",
    forbid: ["app", "server", "auth", "domains/session", "domains/workspace"],
  },
  {
    layer: "domains/session",
    forbid: ["app", "server", "auth", "domains/extensions", "domains/workspace"],
  },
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

function layerOf(file) {
  const prefix = "packages/gateway/src/"

  if (!file.startsWith(prefix)) return undefined
  const parts = file.slice(prefix.length).split("/")

  if (parts.length < 2) return undefined

  if (parts[0] === "domains") return parts.length >= 3 ? `domains/${parts[1]}` : undefined

  return parts[0]
}

function layerRuleFor(layer) {
  return (
    GATEWAY_LAYER_RULES.find((rule) => rule.layer === layer) ??
    (layer.startsWith("domains/")
      ? GATEWAY_LAYER_RULES.find((rule) => rule.layer === "domains/*")
      : undefined)
  )
}

function layerForbidden(ownLayer, targetLayer, forbid) {
  return forbid.some((entry) =>
    entry === "domains/*"
      ? targetLayer.startsWith("domains/") && targetLayer !== ownLayer
      : entry === targetLayer,
  )
}

function isDomainPenetration(ownLayer, targetLayer, target) {
  if (!targetLayer?.startsWith("domains/")) return false
  if (ownLayer === targetLayer) return false
  return target !== `packages/gateway/src/${targetLayer}/index.ts`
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
    const ownLayer = layerOf(file)

    for (const specifier of parseSpecifiers(file, read(file))) {
      if (specifier.startsWith(".")) {
        const target = resolveRelative(file, specifier, known)

        if (!target) continue

        outgoing.add(target)
        const targetLayer = layerOf(target)
        const rule = ownLayer ? layerRuleFor(ownLayer) : undefined

        const reverseLayer =
          ownLayer &&
          targetLayer &&
          rule &&
          ownLayer !== targetLayer &&
          layerForbidden(ownLayer, targetLayer, rule.forbid)

        if (reverseLayer) problems.push(`反向层依赖: ${file} -> ${target}`)
        else if (isDomainPenetration(ownLayer, targetLayer, target))
          problems.push(`穿透领域内部: ${file} -> ${target}`)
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
