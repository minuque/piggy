import { createHash } from "node:crypto"
import { cp, mkdir, readdir, readFile, rm, writeFile } from "node:fs/promises"
import { createRequire } from "node:module"
import { dirname, join, relative, resolve } from "node:path"
import { pathToFileURL } from "node:url"

const here = import.meta.dirname
const src = join(here, "src")
const require = createRequire(import.meta.url)

export const outDir = resolve(here, "../desktop/nativeui/boardpanel/assets")
export const SOURCE_HASH_FILE = "source-hash"

const LOCALES = /[\\/]locales[\\/](?!en-|zh-CN-)[^\\/]+\.js$/
const REMOTE_FONTS = /https:\/\/esm\.sh\//g
const LOCAL_FONTS = "piggy-board://localhost/"
const NO_MERMAID =
  'export const parseMermaidToExcalidraw = async () => { throw new Error("Mermaid import is off") }'

export async function sourceHash() {
  const hash = createHash("sha256")
  const names = (await readdir(src)).sort().map((name) => join(src, name))

  for (const file of [join(here, "build.mjs"), join(here, "package.json"), ...names]) {
    const text = (await readFile(file, "utf8")).replaceAll("\r\n", "\n")

    hash.update(`${relative(here, file).replaceAll("\\", "/")}\0${text}\0`)
  }
  return hash.digest("hex")
}

async function fontIndex(dist) {
  const dev = join(dist, "../dev")
  const chunks = await Promise.all(
    (await readdir(dev))
      .filter((name) => name.startsWith("chunk-") && name.endsWith(".js"))
      .map((name) => readFile(join(dev, name), "utf8")),
  )
  const source = chunks.find((text) => text.includes("var XiaolaiFontFaces"))

  if (!source) throw new Error("Excalidraw no longer lists its font faces where build.mjs looks")
  const files = new Map(
    [...source.matchAll(/^var (\w+) = "\.\/fonts\/([^"]+)";$/gm)].map(([, id, file]) => [id, file]),
  )
  const [, shared = ""] = /var GOOGLE_FONTS_RANGES = \{(.*?)\};/s.exec(source) ?? []
  const ranges = new Map(
    [...shared.matchAll(/(\w+): "([^"]+)"/g)].map(([, id, range]) => [id, range]),
  )
  const index = {}

  for (const [, id, own, name] of source.matchAll(
    /\{\s*uri: (\w+_default)(?:,\s*descriptors: \{\s*unicodeRange: (?:"([^"]+)"|GOOGLE_FONTS_RANGES\.(\w+)))?/g,
  )) {
    const range = own ?? ranges.get(name)
    const file = files.get(id)

    if (!file || (name && !range)) throw new Error(`Excalidraw font ${id} is not described`)
    ;(index[dirname(file)] ??= []).push({ file, range })
  }
  return index
}

const offline = {
  name: "offline",
  setup(build) {
    build.onResolve({ filter: /^@excalidraw\/mermaid-to-excalidraw$/ }, () => ({
      path: "off",
      namespace: "mermaid",
    }))
    build.onLoad({ filter: /.*/, namespace: "mermaid" }, () => ({ contents: NO_MERMAID }))
    build.onResolve({ filter: /[\\/]locales[\\/]/ }, (args) => {
      const path = resolve(args.resolveDir, args.path)

      return LOCALES.test(path) ? { path: "empty", namespace: "locale" } : { path }
    })
    build.onLoad({ filter: /.*/, namespace: "locale" }, () => ({ contents: "export default {}" }))
    build.onLoad({ filter: /excalidraw[\\/]dist[\\/]prod[\\/].*\.js$/ }, async (args) => ({
      contents: (await readFile(args.path, "utf8")).replace(REMOTE_FONTS, LOCAL_FONTS),
      loader: "js",
    }))
  },
}

export async function build() {
  const { build: bundle } = await import("esbuild")

  await rm(outDir, { recursive: true, force: true })
  await mkdir(outDir, { recursive: true })
  await bundle({
    absWorkingDir: here,
    entryPoints: [join(src, "main.tsx"), join(src, "env.ts")],
    outdir: outDir,
    bundle: true,
    splitting: true,
    format: "esm",
    platform: "browser",
    target: ["chrome120", "safari17"],
    conditions: ["production"],
    jsx: "automatic",
    minify: true,
    legalComments: "linked",
    charset: "utf8",
    chunkNames: "chunks/[name]-[hash]",
    assetNames: "chunks/[name]-[hash]",
    loader: { ".woff2": "file", ".ttf": "file" },
    define: { "process.env.NODE_ENV": '"production"' },
    plugins: [offline],
  })
  const dist = dirname(require.resolve("@excalidraw/excalidraw"))

  await cp(join(dist, "fonts"), join(outDir, "fonts"), { recursive: true })
  await writeFile(
    join(outDir, "fonts/index.json"),
    `${JSON.stringify(await fontIndex(dist), null, 2)}\n`,
  )
  await cp(join(src, "index.html"), join(outDir, "index.html"))
  await writeFile(join(outDir, SOURCE_HASH_FILE), `${await sourceHash()}\n`)
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) await build()
