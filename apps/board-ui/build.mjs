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
  const fonts = join(dirname(require.resolve("@excalidraw/excalidraw")), "fonts")

  await cp(fonts, join(outDir, "fonts"), { recursive: true })
  await cp(join(src, "index.html"), join(outDir, "index.html"))
  await writeFile(join(outDir, SOURCE_HASH_FILE), `${await sourceHash()}\n`)
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) await build()
