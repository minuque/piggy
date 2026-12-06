import { execFileSync, spawn } from "node:child_process"
import { mkdirSync, readFileSync, writeFileSync } from "node:fs"
import { dirname, join, resolve } from "node:path"

import { scanApi } from "./api.mjs"
import { loadFlows, validateFlows } from "./flows.mjs"
import { scanGraph } from "./graph.mjs"
import { analyzeLayers, loadLayers } from "./layers.mjs"

const ARCH_DIR = import.meta.dirname
const CLIENT_SCRIPTS = [
  "client/data.js",
  "client/diagrams.js",
  "client/search.js",
  "client/views-dep.js",
  "client/views.js",
]
const BASE_CSS = `:root{--bg:#fcfcfd;--bg-surface:#f6f7f9;--border:#e4e6ec;--fg:#18181b;--fg-muted:#6b7280;--accent:#5e6ad2;}`
const FALLBACK_ICON =
  "data:image/svg+xml;base64," +
  Buffer.from(
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="8" fill="#5E6AD2"/></svg>',
  ).toString("base64")

const read = (path) => readFileSync(path, "utf8")
const inlineJs = (text) => text.replaceAll("</script", "<\\/script")

export async function buildArchHtml(root) {
  const flows = await loadFlows(root)
  const errors = validateFlows(root, flows)

  if (errors.length) {
    throw new Error(`arch: 数据流引用失效\n${errors.join("\n")}`)
  }

  const api = scanApi(root)
  const graph = scanGraph(root)
  const layers = analyzeLayers(graph, await loadLayers(root))

  if (layers.errors.length) {
    throw new Error(
      `arch: 分层配置和代码对不上，改 docs/architecture/layers.ts\n${layers.errors.join("\n")}`,
    )
  }

  const css = `${BASE_CSS}\n${read(join(ARCH_DIR, "page.css"))}`
  const appJs = CLIENT_SCRIPTS.map((file) => read(join(ARCH_DIR, file))).join("\n;\n")
  const data = {
    graph,
    layers: layers.views,
    api,
    flows,
    runtime: [
      ["apps/desktop", "packages/gateway", `WS ${api.ws.path} + HTTP + stdio IPC`],
      ["packages/gateway", "Pi Agent Runtime", "SDK"],
      ["packages/extensions", "Pi Agent Runtime", "Extension API"],
      ["Pi Agent Runtime", "模型服务", "HTTP"],
      ["Pi Agent Runtime", "Session JSONL", "读写"],
    ],
    commit: execFileSync("git", ["rev-parse", "--short", "HEAD"], { cwd: root }).toString().trim(),
    generatedAt: new Intl.DateTimeFormat("zh-CN", {
      dateStyle: "short",
      timeStyle: "medium",
      hour12: false,
    }).format(new Date()),
  }
  return read(join(ARCH_DIR, "page.html"))
    .replace("/*__CSS__*/", () => css.replaceAll("</style", "<\\/style"))
    .replace("/*__PELE__*/", () => "")
    .replaceAll("__ICON__", () => FALLBACK_ICON)
    .replace("/*__DATA__*/", () => JSON.stringify(data).replaceAll("<", "\\u003c"))
    .replace("/*__APP__*/", () => inlineJs(appJs))
}

const isEntry = process.argv[1] && resolve(process.argv[1]) === resolve(import.meta.filename)

if (isEntry) {
  const root = resolve(ARCH_DIR, "../..")
  const out = join(root, "docs/architecture/dist/index.html")

  try {
    const html = await buildArchHtml(root)
    mkdirSync(dirname(out), { recursive: true })
    writeFileSync(out, html)
    console.log(`arch: ${out}`)

    if (!process.argv.includes("--no-open")) {
      const [cmd, args] =
        process.platform === "win32"
          ? ["cmd", ["/c", "start", "", out]]
          : [process.platform === "darwin" ? "open" : "xdg-open", [out]]

      spawn(cmd, args, { detached: true, stdio: "ignore" }).unref()
    }
  } catch (error) {
    console.error(error instanceof Error ? error.message : String(error))
    process.exit(1)
  }
}
