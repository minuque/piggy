import { readFile, writeFile } from "node:fs/promises"
import { join, resolve } from "node:path"

const VERSION = "0.21.1"
const STROKE = 1.5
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

const round = (n) => +n.toFixed(3)
const occWidth = round(STROKE + 2 * (0.5 * STROKE + 0.75))

function shape(p) {
  if (p.k === "solid") return `<path d="${p.d}" fill="currentColor"/>`
  const cap = p.cap === "butt" ? "butt" : "round"
  return `<path d="${p.d}" fill="none" stroke="currentColor" stroke-width="${STROKE}" stroke-linecap="${cap}" stroke-linejoin="round"/>`
}

function cutter(p) {
  if (p.cutD) return `<path d="${p.cutD}" fill="#000"/>`
  return `<path d="${p.d}" fill="#000" stroke="#000" stroke-width="${occWidth}" stroke-linejoin="round"/>`
}

function stillSVG(parts) {
  const defs = []
  const body = []
  parts.forEach((p, i) => {
    if (p.ghost) return
    const cuts = parts.filter((q, j) => j > i && q.part !== p.part && (q.cutD || q.occ)).map(cutter)
    if (!cuts.length) return body.push(shape(p))
    const id = `m${i}`
    defs.push(
      `<mask id="${id}" maskUnits="userSpaceOnUse" x="-6" y="-6" width="36" height="36"><rect x="-6" y="-6" width="36" height="36" fill="#fff"/>${cuts.join("")}</mask>`,
    )
    body.push(`<g mask="url(#${id})">${shape(p)}</g>`)
  })
  const head = defs.length ? `<defs>${defs.join("")}</defs>` : ""
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none">${head}${body.join("")}</svg>\n`
}

const icons = {}
for (const name of names) {
  const src = await fetchText(`${CDN}/dist/cdn/line/icons/${name}.js`)
  const body = src
    .replace(/^import\{line as (\w+)\}from"[^"]+";/, "const $1=(n,d)=>d;")
    .replace(/export\{(\w+) as default\};?\s*$/, "export default $1;")
  const { default: def } = await import(`data:text/javascript,${encodeURIComponent(body)}`)
  const parts = def.w[String(STROKE)].o.map((p) =>
    Object.fromEntries(KEEP.filter((k) => k in p).map((k) => [k, p[k]])),
  )
  icons[name] = { parts, fx: def.fx ?? null }
  await writeFile(join(dir, `${name}.svg`), stillSVG(parts))
}

await writeFile(out, `${JSON.stringify(icons, null, 1)}\n`)
await writeFile(join(dir, "LICENSE"), await fetchText(`${CDN}/LICENSE`))
console.log(`kubai-icons@${VERSION}: ${names.length} icons at stroke ${STROKE}`)
