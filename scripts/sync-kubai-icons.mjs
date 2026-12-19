import { readFile, writeFile } from "node:fs/promises"
import { join, resolve } from "node:path"

const VERSION = "0.21.1"
const STROKE = 1.5
const CDN = `https://cdn.jsdelivr.net/npm/kubai-icons@${VERSION}`
const KEEP = ["d", "k", "key", "part", "cap", "ghost", "occ", "cutD"]
const dir = resolve(import.meta.dirname, "../apps/desktop/nativeui/theme/icons")
const out = join(dir, "kubai.json")

const args = process.argv.slice(2)
const duotoneMode = args.includes("--duotone")
const extraNames = args.filter((a) => a !== "--duotone")

async function fetchText(url) {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`${url}: ${res.status}`)
  return res.text()
}

function splitTopLevelTags(html) {
  const out = []
  let i = 0
  while (i < html.length) {
    const start = html.indexOf("<", i)
    if (start < 0) break
    let depth = 0
    let pos = start
    while (pos < html.length) {
      const next = html.indexOf("<", pos)
      if (next < 0) break
      const end = html.indexOf(">", next)
      if (end < 0) break
      const tag = html.slice(next, end + 1)
      if (tag.startsWith("</")) {
        depth--
      } else if (!tag.endsWith("/>")) {
        depth++
      }
      pos = end + 1
      if (depth === 0) {
        out.push(html.slice(start, pos))
        i = pos
        break
      }
    }
    if (depth !== 0) break
  }
  return out
}

function splitDuotoneSVG(raw) {
  let rest = raw
  let defs = ""
  const defsMatch = rest.match(/^<defs>[\s\S]*?<\/defs>/)
  if (defsMatch) {
    defs = defsMatch[0].replaceAll("__K__-", "d-")
    rest = rest.slice(defsMatch[0].length)
  }
  let wrapOpen = ""
  let wrapClose = ""
  const outerTransform = rest.match(
    /^(<g transform="[^"]+">)(<g data-l="all">[\s\S]*<\/g>)(<\/g>)$/,
  )
  if (outerTransform) {
    wrapOpen = outerTransform[1]
    rest = outerTransform[2]
    wrapClose = outerTransform[3]
  }
  const innerMatch = rest.match(/^<g data-l="all">([\s\S]*)<\/g>$/)
  const inner = innerMatch ? innerMatch[1] : rest
  const chunks = splitTopLevelTags(inner)
  const layers = []
  for (const chunk of chunks) {
    if (chunk.includes('opacity="0"')) continue
    const isBody = chunk.includes("--kd-b")
    const role = isBody ? "body" : "mark"
    let cleaned = chunk
      .replaceAll("__K__-", "d-")
      .replace(/fill="#000"\s+style="fill:var\(--kd-b,[^"]+\)"/g, 'fill="currentColor"')
      .replace(/stroke="#000"\s+style="stroke:var\(--kd-b,[^"]+\)"/g, 'stroke="currentColor"')
      .replace(/stroke="var\(--ki-b,\s*currentColor\)"/g, 'stroke="currentColor"')
      .replace(/\s+pathLength="1"/g, "")
    if (layers.length > 0 && layers[layers.length - 1].role === role) {
      layers[layers.length - 1].chunks.push(cleaned)
    } else {
      layers.push({ role, chunks: [cleaned] })
    }
  }
  return layers.map((layer) => {
    const body = layer.chunks.join("")
    const usedDefs = defs && body.includes("url(#") ? defs : ""
    return {
      role: layer.role,
      svg: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none">${usedDefs}${wrapOpen}${body}${wrapClose}</svg>`,
    }
  })
}

async function syncDuotone() {
  const duotoneOut = join(dir, "duotone.json")
  const current = JSON.parse(await readFile(duotoneOut, "utf8").catch(() => "{}"))
  const names = [...new Set([...Object.keys(current), ...extraNames])].sort()
  const icons = {}
  for (const name of names) {
    const src = await fetchText(`${CDN}/dist/cdn/duotone/icons/${name}.js`)
    const body = src
      .replace(/^import\{duo as (\w+)\}from"[^"]+";/, "const $1=(n,svg)=>({n,svg});")
      .replace(/export\{(\w+) as default\};?\s*$/, "export default $1;")
    const { default: def } = await import(`data:text/javascript,${encodeURIComponent(body)}`)
    icons[name] = { layers: splitDuotoneSVG(def.svg) }
  }
  await writeFile(duotoneOut, `${JSON.stringify(icons, null, 1)}\n`)
  await writeFile(join(dir, "LICENSE"), await fetchText(`${CDN}/LICENSE`))
  console.log(`kubai-icons@${VERSION} duotone: ${names.length} icons`)
}

if (duotoneMode) {
  await syncDuotone()
  process.exit(0)
}

const current = JSON.parse(await readFile(out, "utf8").catch(() => "{}"))
const names = [...new Set([...Object.keys(current), ...extraNames])].sort()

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
