import { readFile, writeFile } from "node:fs/promises"
import { join, resolve } from "node:path"

const VERSION = "0.21.1"
const CDN = `https://cdn.jsdelivr.net/npm/kubai-icons@${VERSION}`
const KEEP = ["d", "k", "key", "part", "cap", "ghost", "occ", "cutD"]
const dir = resolve(import.meta.dirname, "../apps/desktop/nativeui/theme/icons")
const out = join(dir, "kubai.json")

const current = JSON.parse(await readFile(out, "utf8").catch(() => "{}"))
const names = [...new Set([...Object.keys(current), ...process.argv.slice(2)])].sort()

async function fetchText(url) {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`${url}: ${res.status}`)
  return res.text()
}

const icons = {}
for (const name of names) {
  const src = await fetchText(`${CDN}/dist/cdn/line/icons/${name}.js`)
  const body = src
    .replace(/^import\{line as (\w+)\}from"[^"]+";/, "const $1=(n,d)=>d;")
    .replace(/export\{(\w+) as default\};?\s*$/, "export default $1;")
  const { default: def } = await import(`data:text/javascript,${encodeURIComponent(body)}`)
  const parts = def.w["2"].o.map((p) =>
    Object.fromEntries(KEEP.filter((k) => k in p).map((k) => [k, p[k]])),
  )
  icons[name] = { parts, fx: def.fx ?? null }
}

await writeFile(out, `${JSON.stringify(icons, null, 1)}\n`)
await writeFile(join(dir, "LICENSE"), await fetchText(`${CDN}/LICENSE`))
console.log(`kubai-icons@${VERSION}: ${names.length} icons`)
