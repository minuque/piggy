import { createHash } from "node:crypto"
import { mkdirSync, readFileSync, realpathSync, writeFileSync } from "node:fs"
import { dirname, extname, resolve } from "node:path"
import { fileURLToPath } from "node:url"

const MIME = {
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".webp": "image/webp",
  ".gif": "image/gif",
}
const THEMES = ["light", "dark"]

const CSS = `
:root{color-scheme:light;--frame:#f5f5f5;--panel:#fff;--canvas:#fafafa;--line:#e5e5e5;--dot:#e0e0e0;--text:#0a0a0a;--muted:#666;--track:#f0f0f0;--hover:#ebebeb;--active:#fff;--field:#fff;--field-line:#e5e5e5;--field-hover:#d4d4d4;--accent:#4a61b8;--accent-hover:#4357a6;--ring:#4a61b859;--take:#007a55;--needs:#bb4d00;--lift:0 1px 2px #0000001f;--card:#fff}
@media (prefers-color-scheme:dark){:root:not([data-theme=light]){color-scheme:dark;--frame:#080808;--panel:#0f0f0f;--canvas:#141414;--line:#2a2a2a;--dot:#262626;--text:#fafafa;--muted:#a1a1a1;--track:#1c1c1c;--hover:#1c1c1c;--active:#2a2a2a;--field:#ffffff0d;--field-line:#ffffff24;--field-hover:#ffffff38;--accent:#566fc9;--accent-hover:#4d64b5;--ring:#566fc966;--take:#00d492;--needs:#ffb900;--lift:none;--card:#1c1c1c}}
:root[data-theme=dark]{color-scheme:dark;--frame:#080808;--panel:#0f0f0f;--canvas:#141414;--line:#2a2a2a;--dot:#262626;--text:#fafafa;--muted:#a1a1a1;--track:#1c1c1c;--hover:#1c1c1c;--active:#2a2a2a;--field:#ffffff0d;--field-line:#ffffff24;--field-hover:#ffffff38;--accent:#566fc9;--accent-hover:#4d64b5;--ring:#566fc966;--take:#00d492;--needs:#ffb900;--lift:none;--card:#1c1c1c}
*{box-sizing:border-box}
[hidden]{display:none!important}
html,body{height:100%;margin:0}
body{display:grid;grid-template-columns:264px minmax(0,1fr);background:var(--frame);color:var(--text);font:14px/1.5 'LXGW WenKai',system-ui,-apple-system,sans-serif}
button,input{font:inherit;color:inherit}
button{cursor:pointer;border:0;background:none;transition:background-color .15s,border-color .15s,color .15s}
button:disabled{cursor:default;opacity:.5}
:focus-visible{outline:3px solid var(--ring);outline-offset:0}
.mono{font:13px/1.5 'JetBrains Mono',ui-monospace,monospace}
aside{display:flex;flex-direction:column;min-height:0}
.head{display:flex;align-items:baseline;justify-content:space-between;padding:20px 16px 12px}
h1{margin:0;font-size:16px;font-weight:600}
#progress{color:var(--muted)}
#search,#note{height:32px;padding:0 12px;border:1px solid var(--field-line);border-radius:8px;background:var(--field);transition:border-color .15s}
#search:hover,#note:hover{border-color:var(--field-hover)}
#search:focus,#note:focus{border-color:var(--accent);outline:3px solid var(--ring)}
::placeholder{color:var(--muted);opacity:1}
#search{margin:0 8px 8px}
#list{display:flex;flex:1;flex-direction:column;gap:2px;min-height:0;overflow:auto;padding:3px 8px 12px}
.foot{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:10px 8px 12px 16px}
.item{display:grid;flex:none;grid-template-columns:8px minmax(0,1fr) auto;gap:0 10px;width:100%;padding:8px 10px;border-radius:8px;text-align:left}
.item:hover{background:var(--hover)}
.item[aria-current=true]{background:var(--active);box-shadow:var(--lift)}
.item span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.item .id{grid-column:2/-1;color:var(--muted)}
.item .change{color:var(--muted)}
.state{width:8px;height:8px;margin-top:7px;border:1.5px solid var(--muted);border-radius:50%}
[data-verdict=take] .state{border-color:var(--take);background:var(--take)}
[data-verdict=skip] .state{border-color:var(--muted);background:var(--muted)}
[data-verdict=needs] .state{border-color:var(--needs);background:var(--needs)}
main{display:grid;grid-template-rows:auto minmax(0,1fr) auto;min-width:0;min-height:0;margin:8px 8px 8px 0;overflow:hidden;border:1px solid var(--line);border-radius:12px;background:var(--panel)}
.bar{display:flex;flex-wrap:wrap;align-items:center;gap:8px 12px;padding:10px 16px}
.top{border-bottom:1px solid var(--line)}
.bottom{border-top:1px solid var(--line)}
.name{flex:1 1 180px;min-width:0}
.name>*{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
#title{font-weight:600}
#subtitle{color:var(--muted)}
.seg{display:flex;height:32px;padding:3px;border-radius:8px;background:var(--track)}
.seg button{padding:0 10px;border-radius:6px;color:var(--muted);white-space:nowrap}
.seg button:hover:not(:disabled){color:var(--text)}
.seg button[aria-pressed=true]{background:var(--active);color:var(--text);box-shadow:var(--lift)}
#canvas{display:flex;overflow:auto;padding:24px;background:radial-gradient(var(--dot) 1px,transparent 1px) 0 0/16px 16px var(--canvas)}
#stage{display:flex;gap:24px;margin:auto}
figure{position:relative;flex:none;margin:0}
.frame{position:relative;overflow:hidden;border-radius:8px;outline:1px solid var(--line);background:var(--panel)}
.frame img,.frame canvas{position:absolute;top:0;left:0;display:block;max-width:none;user-select:none;-webkit-user-drag:none}
figcaption{margin-bottom:6px;color:var(--muted)}
.slide{cursor:ew-resize;touch-action:none}
.flip{cursor:pointer}
.divider{position:absolute;top:0;bottom:0;width:2px;margin-left:-1px;background:var(--accent);box-shadow:0 0 0 1px #ffffff80;pointer-events:none}
.handle{position:absolute;top:50%;left:50%;display:grid;place-items:center;width:32px;height:32px;transform:translate(-50%,-50%);border:2px solid #fff;border-radius:50%;background:var(--accent);color:#fff;font-size:16px;box-shadow:0 1px 3px #0000004d;pointer-events:auto;cursor:ew-resize;transition:opacity .15s,transform .15s}
.tag{position:absolute;padding:2px 8px;border:1px solid var(--line);border-radius:6px;background:var(--card);color:var(--text);box-shadow:0 1px 3px #00000033;white-space:nowrap;pointer-events:none}
.divider .tag{top:50%;transform:translateY(-50%);transition:opacity .15s}
.divider .old{right:26px}
.divider .new{left:26px}
.dragging .tag{opacity:0}
.dragging .handle{opacity:.7;transform:translate(-50%,-50%) scale(.8)}
.corner{top:12px;left:12px}
.corner.after{border-color:var(--accent);background:var(--accent);color:#fff}
.act{height:32px;padding:0 12px;border:1px solid var(--field-line);border-radius:8px;background:var(--field);white-space:nowrap}
.act:hover:not(:disabled){background:var(--track)}
#verdicts{display:flex;gap:8px}
#verdicts [aria-pressed=true]{border-color:currentColor}
[data-set=take][aria-pressed=true]{color:var(--take)}
[data-set=needs][aria-pressed=true]{color:var(--needs)}
#note{flex:1 1 200px;max-width:480px;min-width:0}
#sync{display:flex;align-items:center;gap:6px;color:var(--muted);white-space:nowrap}
#sync::before{width:8px;height:8px;border-radius:50%;background:var(--field-hover);content:""}
#sync[data-online=true]::before{background:var(--take)}
#next{border-color:transparent;background:var(--accent);color:#fff}
#next:hover:not(:disabled){background:var(--accent-hover)}
@media (max-width:760px){body{grid-template-columns:minmax(0,1fr);grid-template-rows:auto minmax(0,1fr)}aside{max-height:28vh}main{margin:0 8px 8px}#canvas{padding:12px}}
`

const BODY = `
<aside data-uncommentable>
  <div class="head"><h1>UI review</h1><span id="progress" class="mono"></span></div>
  <input id="search" type="search" placeholder="搜索" aria-label="搜索条目">
  <nav id="list" aria-label="条目"></nav>
  <div class="foot"><span id="sync"></span><button id="copy" class="act">复制反馈</button></div>
</aside>
<main>
  <div class="bar top" data-uncommentable>
    <div class="name"><div id="title"></div><div id="subtitle" class="mono"></div></div>
    <div id="modes" class="seg" role="group" aria-label="对比方式">
      <button data-mode="side">Side by side</button><button data-mode="slider">Slider</button><button data-mode="flip">Flip</button><button data-mode="diff">Diff</button>
    </div>
    <div id="themes" class="seg" role="group" aria-label="截图主题">
      <button data-theme-key="light">Light</button><button data-theme-key="dark">Dark</button>
    </div>
    <div id="zooms" class="seg" role="group" aria-label="缩放">
      <button data-zoom="fit">Fit</button><button data-zoom="full">100%</button>
    </div>
  </div>
  <div id="canvas"><div id="stage"></div></div>
  <div class="bar bottom" data-uncommentable>
    <div id="verdicts" role="group" aria-label="裁决">
      <button class="act" data-set="take">✓ Take</button><button class="act" data-set="skip">× Skip</button><button id="next" class="act" title="Shift+Tab">Next &gt;</button><button class="act" data-set="needs">Needs work</button>
    </div>
    <input id="note" type="text" placeholder="哪里要改" aria-label="修改意见" hidden>
  </div>
</main>
`

export function diffPixels(before, after, dark) {
  const output = new Uint8ClampedArray(after.length)
  const base = dark ? 24 : 244
  const tint = dark ? [248, 81, 73] : [229, 72, 77]
  let changed = 0
  for (let i = 0; i < after.length; i += 4) {
    const delta = Math.max(
      Math.abs(before[i] - after[i]),
      Math.abs(before[i + 1] - after[i + 1]),
      Math.abs(before[i + 2] - after[i + 2]),
      Math.abs(before[i + 3] - after[i + 3]),
    )
    if (delta > 6) {
      changed += 1
      const mix = 0.28 + 0.34 * Math.min(1, delta / 160)
      const keep = 1 - mix
      output[i] = Math.round(after[i] * keep + tint[0] * mix)
      output[i + 1] = Math.round(after[i + 1] * keep + tint[1] * mix)
      output[i + 2] = Math.round(after[i + 2] * keep + tint[2] * mix)
      output[i + 3] = 255
    } else {
      const gray = after[i] * 0.299 + after[i + 1] * 0.587 + after[i + 2] * 0.114
      const value = Math.round(base + (gray - base) * 0.45)
      output[i] = value
      output[i + 1] = value
      output[i + 2] = value
      output[i + 3] = 255
    }
  }
  return { output, ratio: changed / (after.length / 4) }
}

export function changeLabel(ratio) {
  if (ratio === 0) return "无变化"
  return ratio < 0.001 ? "<0.1%" : `${(ratio * 100).toFixed(1)}%`
}

function client(diffPixels, changeLabel) {
  const $ = (id) => document.getElementById(id)
  const review = JSON.parse($("review-data").textContent)
  const { items } = review
  const storeKey = `ui-review:${review.id}`
  const labels = { take: "Take", skip: "Skip", needs: "Needs work" }
  const state = { index: 0, mode: "slider", theme: "light", zoom: "fit", split: 50, flipped: false }
  let verdicts = {}
  let remote = null
  let remoteTimer = 0
  let relayout = () => {}
  let paintToken = 0
  let measureToken = 0
  const ratios = new Map()

  const el = (tag, className, text) => {
    const node = document.createElement(tag)
    if (className) node.className = className
    if (text) node.textContent = text
    return node
  }
  const verdictOf = (item) => verdicts[item.id] ?? { verdict: null, note: "", updatedAt: 0 }
  const saveLocal = () => {
    try {
      localStorage.setItem(storeKey, JSON.stringify(verdicts))
    } catch {}
  }
  const showSync = (online) => {
    $("sync").dataset.online = String(online)
    $("sync").textContent = online ? "已同步" : "本地保存"
    $("sync").title = online ? "裁决自动存回 Magpie" : "裁决只存在这个浏览器里"
  }
  const pushRemote = () => {
    clearTimeout(remoteTimer)
    if (!remote) return
    remoteTimer = setTimeout(() => {
      remote.set({ title: review.title, items: verdicts }).then(
        () => showSync(true),
        () => showSync(false),
      )
    }, 300)
  }
  const mergeRemote = (incoming) => {
    let changed = false
    for (const [id, entry] of Object.entries(incoming ?? {})) {
      if ((entry?.updatedAt ?? 0) <= (verdicts[id]?.updatedAt ?? 0)) continue
      verdicts[id] = entry
      changed = true
    }
    if (!changed) return
    saveLocal()
    renderList()
    renderVerdict()
  }
  const update = (patch) => {
    const item = items[state.index]
    verdicts[item.id] = { ...verdictOf(item), ...patch, updatedAt: Date.now() }
    saveLocal()
    pushRemote()
    renderList()
    renderVerdict()
  }
  const connectRemote = async () => {
    const runtime = window.magpie ?? window.claude
    const db = runtime?.db ?? (await runtime?.use?.("db"))
    if (!db) return
    const ref = db.doc(`reviews/${review.id}`)
    const snap = await ref.get()
    const stored = snap.exists ? (snap.data()?.items ?? {}) : {}
    mergeRemote(stored)
    remote = ref
    showSync(true)
    if (
      Object.entries(verdicts).some(([id, entry]) => entry.updatedAt > (stored[id]?.updatedAt ?? 0))
    )
      pushRemote()
    ref.onSnapshot(
      (next) => mergeRemote(next.exists ? next.data()?.items : {}),
      () => showSync(false),
    )
  }

  const visible = () => {
    const query = $("search").value.trim().toLowerCase()
    return items
      .map((_, index) => index)
      .filter((index) =>
        [items[index].id, items[index].title, items[index].subtitle ?? ""].some((text) =>
          text.toLowerCase().includes(query),
        ),
      )
  }
  const shots = (item = items[state.index]) => {
    const theme = item.after[state.theme] ? state.theme : item.after.light ? "light" : "dark"
    return { theme, before: item.before?.[theme], after: item.after[theme] }
  }
  const press = (group, attribute, value) => {
    for (const button of $(group).querySelectorAll("button")) {
      if (button.dataset[attribute] === undefined) continue
      button.setAttribute("aria-pressed", String(button.dataset[attribute] === value))
    }
  }

  const ratioKey = (index) => `${index}:${shots(items[index]).theme}`
  const renderChanges = () => {
    for (const badge of $("list").querySelectorAll(".change")) {
      const ratio = ratios.get(ratioKey(Number(badge.dataset.index)))
      badge.textContent = ratio === undefined ? "" : changeLabel(ratio)
      badge.hidden = ratio === undefined
    }
  }
  const renderList = () => {
    const list = $("list")
    const scroll = list.scrollTop
    const focused = list.contains(document.activeElement)
    list.replaceChildren(
      ...visible().map((index) => {
        const item = items[index]
        const { verdict } = verdictOf(item)
        const row = el("button", "item")
        const dot = el("i", "state")
        dot.setAttribute("role", "img")
        dot.setAttribute("aria-label", labels[verdict] ?? "未审")
        row.dataset.verdict = verdict ?? ""
        row.setAttribute("aria-current", String(index === state.index))
        const badge = el("span", "mono change")
        badge.dataset.index = index
        row.append(dot, el("span", "", item.title), badge, el("span", "mono id", item.id))
        row.onclick = () => go(index)
        return row
      }),
    )
    renderChanges()
    list.scrollTop = scroll
    const current = list.querySelector("[aria-current=true]")
    current?.scrollIntoView({ block: "nearest" })
    if (focused) current?.focus()
    $("progress").textContent = `${state.index + 1} / ${items.length}`
    const order = visible()
    $("next").disabled = order.length <= 1
  }
  const renderVerdict = () => {
    const { verdict, note } = verdictOf(items[state.index])
    press("verdicts", "set", verdict)
    $("note").hidden = verdict !== "needs"
    if (document.activeElement !== $("note")) $("note").value = note
  }

  const loadImage = async (src) => {
    const image = new Image()
    image.src = src
    image.draggable = false
    await image.decode().catch(() => {})
    return image
  }
  const compare = (before, after, dark) => {
    const width = Math.max(before.naturalWidth, after.naturalWidth)
    const height = Math.max(before.naturalHeight, after.naturalHeight)
    const canvas = el("canvas")
    canvas.width = width
    canvas.height = height
    const context = canvas.getContext("2d", { willReadFrequently: true })
    const [first, second] = [before, after].map((image) => {
      context.clearRect(0, 0, width, height)
      context.drawImage(image, 0, 0)
      return context.getImageData(0, 0, width, height).data
    })
    const { output, ratio } = diffPixels(first, second, dark)
    context.putImageData(new ImageData(output, width, height), 0, 0)
    return { canvas, ratio }
  }
  const measure = async () => {
    const token = ++measureToken
    for (const [index, item] of items.entries()) {
      const { theme, before, after } = shots(item)
      const key = ratioKey(index)
      if (!before || ratios.has(key)) continue
      const images = await Promise.all([loadImage(before), loadImage(after)])
      if (token !== measureToken) return
      if (images.some((image) => !image.naturalWidth)) continue
      ratios.set(key, compare(...images, theme === "dark").ratio)
      renderChanges()
      await new Promise((done) => setTimeout(done))
      if (token !== measureToken) return
    }
  }
  const frameOf = (images, className, side = "after") => {
    const frame = el("div", `frame ${className ?? ""}`)
    frame.id = `shot-${state.index}-${shots().theme}-${side}`
    frame.dataset.commentTarget = `${items[state.index].id} ${shots().theme} ${side}`
    frame.append(...images)
    return frame
  }
  const buildSlider = (before, after) => {
    const frame = frameOf([after, before], "slide")
    const divider = el("div", "divider")
    const handle = el("div", "handle", "↔")
    handle.tabIndex = 0
    handle.setAttribute("role", "slider")
    handle.setAttribute("aria-label", "改前与改后的分割位置")
    divider.append(el("span", "tag old", "改前"), handle, el("span", "tag new", "改后"))
    frame.append(divider)
    const place = (value) => {
      state.split = Math.min(100, Math.max(0, value))
      divider.style.left = `${state.split}%`
      handle.setAttribute("aria-valuenow", String(Math.round(state.split)))
      const edge = (frame.clientWidth * state.split) / 100
      before.style.clipPath = `inset(0 ${Math.max(0, before.getBoundingClientRect().width - edge)}px 0 0)`
    }
    const follow = (event) => {
      const box = frame.getBoundingClientRect()
      place(((event.clientX - box.left) / box.width) * 100)
    }
    frame.onpointerdown = (event) => {
      if (event.button !== 0) return
      event.preventDefault()
      frame.setPointerCapture(event.pointerId)
      frame.classList.add("dragging")
      follow(event)
    }
    frame.onpointermove = (event) => {
      if (frame.hasPointerCapture(event.pointerId)) follow(event)
    }
    frame.onlostpointercapture = () => frame.classList.remove("dragging")
    handle.onkeydown = (event) => {
      const step = { ArrowLeft: -2, ArrowRight: 2 }[event.key]
      if (!step) return
      event.preventDefault()
      event.stopPropagation()
      place(state.split + step)
    }
    return { nodes: [frame], frames: [frame], after: () => place(state.split) }
  }
  const buildFlip = (before, after) => {
    const frame = frameOf([after, before], "flip")
    const tag = el("span", "tag corner")
    frame.append(tag)
    const show = () => {
      before.style.visibility = state.flipped ? "hidden" : "visible"
      after.style.visibility = state.flipped ? "visible" : "hidden"
      tag.textContent = state.flipped ? "After" : "Before"
      tag.classList.toggle("after", state.flipped)
    }
    frame.onclick = () => {
      state.flipped = !state.flipped
      show()
    }
    show()
    return { nodes: [frame], frames: [frame] }
  }
  const buildDiff = (before, after, dark) => {
    const { canvas, ratio } = compare(before, after, dark)
    const frame = frameOf([canvas], "diff")
    const label = ratio === 0 ? "无像素变化" : `Diff · ${changeLabel(ratio)}`
    frame.append(el("span", "tag corner", label))
    return { nodes: [frame], frames: [frame], canvas }
  }
  const buildSide = (entries) => {
    const figures = entries.map(([label, image]) => {
      const figure = el("figure")
      figure.append(el("figcaption", "", label), frameOf([image], "", label.toLowerCase()))
      return figure
    })
    return { nodes: figures, frames: figures.map((figure) => figure.lastChild), caption: 27 }
  }
  const paint = async () => {
    const token = ++paintToken
    const item = items[state.index]
    const current = shots()
    $("title").textContent = item.title
    $("title").title = item.title
    $("modes").hidden = !current.before
    press("modes", "mode", state.mode)
    press("themes", "themeKey", current.theme)
    press("zooms", "zoom", state.zoom)
    for (const button of $("themes").children)
      button.disabled = !item.after[button.dataset.themeKey]
    const [before, after] = await Promise.all([
      current.before ? loadImage(current.before) : null,
      loadImage(current.after),
    ])
    if (token !== paintToken) return
    const images = [before, after].filter(Boolean)
    const width = Math.max(...images.map((image) => image.naturalWidth))
    const height = Math.max(...images.map((image) => image.naturalHeight))
    $("subtitle").textContent = [
      item.id,
      item.subtitle,
      `${after.naturalWidth / (item.scale ?? 1)}×${after.naturalHeight / (item.scale ?? 1)}${item.scale > 1 ? ` @${item.scale}x` : ""}`,
    ]
      .filter(Boolean)
      .join(" · ")
    $("subtitle").title = $("subtitle").textContent
    let view
    if (!before) view = buildSide([["After", after]])
    else if (state.mode === "side")
      view = buildSide([
        ["Before", before],
        ["After", after],
      ])
    else if (state.mode === "diff") view = buildDiff(before, after, current.theme === "dark")
    else view = state.mode === "flip" ? buildFlip(before, after) : buildSlider(before, after)
    $("stage").replaceChildren(...view.nodes)
    relayout = () => {
      const native = 1 / (window.devicePixelRatio || 1)
      const style = getComputedStyle($("canvas"))
      const padX = parseFloat(style.paddingLeft) * 2
      const padY = parseFloat(style.paddingTop) * 2
      const count = view.frames.length
      const availableWidth = ($("canvas").clientWidth - padX - 24 * (count - 1)) / count
      const availableHeight = $("canvas").clientHeight - padY - (view.caption ?? 0)
      const fit = Math.min(native, availableWidth / width, availableHeight / height)
      const scale = state.zoom === "fit" ? Math.max(fit, 0.02) : native
      for (const image of images) {
        image.style.width = `${image.naturalWidth * scale}px`
        image.style.height = `${image.naturalHeight * scale}px`
      }
      if (view.canvas) {
        view.canvas.style.width = `${width * scale}px`
        view.canvas.style.height = `${height * scale}px`
      }
      for (const frame of view.frames) {
        frame.style.width = `${width * scale}px`
        frame.style.height = `${height * scale}px`
      }
      view.after?.()
    }
    relayout()
  }

  const go = (index) => {
    if (index === undefined || index === state.index) return
    $("note").blur()
    state.index = index
    state.flipped = false
    renderList()
    renderVerdict()
    paint()
  }
  const cycle = (step) => {
    const order = visible()
    if (order.length <= 1) return
    const pos = order.indexOf(state.index)
    if (pos < 0) {
      go(step > 0 ? order[0] : order.at(-1))
      return
    }
    go(order[(pos + step + order.length) % order.length])
  }
  const setMode = (mode) => {
    if (!shots().before) return
    state.mode = mode
    state.flipped = false
    paint()
  }
  const setTheme = (theme) => {
    if (!items[state.index].after[theme]) return
    state.theme = theme
    paint()
    renderChanges()
    measure()
  }
  const feedback = () => {
    const groups = { needs: [], take: [], skip: [], open: [] }
    for (const item of items) {
      const { verdict, note } = verdictOf(item)
      const line = `- \`${item.id}\` ${item.title}`
      groups[verdict ?? "open"].push(verdict === "needs" ? `${line}：${note || "未写原因"}` : line)
    }
    const heads = { needs: "Needs work", take: "Take", skip: "Skip", open: "未审" }
    const sections = Object.entries(groups)
      .filter(([, lines]) => lines.length)
      .map(([key, lines]) => `## ${heads[key]}（${lines.length}）\n\n${lines.join("\n")}`)
    return `# UI review：${review.title}\n\n${sections.join("\n\n")}\n`
  }
  const copyText = async (text) => {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      const area = el("textarea")
      area.value = text
      document.body.append(area)
      area.select()
      const ok = document.execCommand("copy")
      area.remove()
      return ok
    }
  }

  const flash = (id, text) => {
    $(id).textContent = text
    setTimeout(() => ($(id).textContent = "复制反馈"), 1500)
  }

  $("modes").onclick = (event) => event.target.dataset.mode && setMode(event.target.dataset.mode)
  $("themes").onclick = (event) =>
    event.target.dataset.themeKey && setTheme(event.target.dataset.themeKey)
  $("zooms").onclick = (event) => {
    if (!event.target.dataset.zoom) return
    state.zoom = event.target.dataset.zoom
    press("zooms", "zoom", state.zoom)
    relayout()
  }
  $("verdicts").onclick = (event) => {
    const next = event.target.dataset.set
    if (!next) return
    const same = verdictOf(items[state.index]).verdict === next
    update({ verdict: same ? null : next })
    if (!same && next === "needs") $("note").focus()
  }
  $("note").oninput = () => update({ note: $("note").value })
  $("note").onkeydown = (event) => {
    if (event.key === "Enter" && !event.isComposing) $("note").blur()
  }
  $("search").oninput = renderList
  $("next").onclick = () => cycle(1)
  $("copy").onclick = async () => {
    flash("copy", (await copyText(feedback())) ? "已复制" : "复制失败")
  }
  document.addEventListener("click", (event) => {
    if (event.detail > 0) event.target.closest?.("button")?.blur()
  })
  document.addEventListener("keydown", (event) => {
    if (event.ctrlKey || event.metaKey || event.altKey || !event.shiftKey || event.key !== "Tab")
      return
    event.preventDefault()
    cycle(1)
  })
  new ResizeObserver(() => relayout()).observe($("canvas"))

  try {
    verdicts = JSON.parse(localStorage.getItem(storeKey)) ?? {}
  } catch {}
  showSync(false)
  renderList()
  renderVerdict()
  paint()
  measure()
  connectRemote().catch(() => {})
}

function escapeHtml(text) {
  return String(text).replace(
    /[&<>"']/g,
    (char) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[char],
  )
}

function embedImage(source, baseDir) {
  if (source.startsWith("data:image/")) return source
  const file = resolve(baseDir, source)
  const mime = MIME[extname(file).toLowerCase()]
  if (!mime) throw new Error(`不支持的图片格式: ${source}`)
  return `data:${mime};base64,${readFileSync(file).toString("base64")}`
}

function embedShots(shots, baseDir) {
  return Object.fromEntries(
    THEMES.filter((theme) => shots?.[theme]).map((theme) => [
      theme,
      embedImage(shots[theme], baseDir),
    ]),
  )
}

export function renderReviewHtml(manifest, { baseDir = process.cwd() } = {}) {
  if (!Array.isArray(manifest.items) || manifest.items.length === 0)
    throw new Error("manifest.items 不能为空")
  const seen = new Set()
  const items = manifest.items.map((item) => {
    if (!item.id || seen.has(item.id)) throw new Error(`条目 id 缺失或重复: ${item.id ?? ""}`)
    seen.add(item.id)
    const after = embedShots(item.after, baseDir)
    if (Object.keys(after).length === 0) throw new Error(`${item.id} 缺少 after 截图`)
    return {
      id: String(item.id),
      title: String(item.title ?? item.id),
      subtitle: item.subtitle,
      scale: item.scale,
      before: embedShots(item.before, baseDir),
      after,
    }
  })
  const title = manifest.title ?? "UI review"
  const id = createHash("sha256")
    .update(JSON.stringify([title, manifest.generatedAt, [...seen]]))
    .digest("hex")
    .slice(0, 16)
  const data = JSON.stringify({ id, title, items }).replaceAll("<", "\\u003c")

  return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>${escapeHtml(title)}</title>
<style>${CSS}</style>
</head>
<body>${BODY}<script type="application/json" id="review-data">${data}</script>
<script>(${client})(${diffPixels},${changeLabel})</script>
</body>
</html>
`
}

function main() {
  const [manifestPath, outputPath] = process.argv.slice(2)
  if (!manifestPath || !outputPath) {
    console.error("用法: node render-review.mjs <manifest.json> <output.html>")
    process.exit(2)
  }
  const source = resolve(manifestPath)
  const output = resolve(outputPath)
  const html = renderReviewHtml(JSON.parse(readFileSync(source, "utf8")), {
    baseDir: dirname(source),
  })
  mkdirSync(dirname(output), { recursive: true })
  writeFileSync(output, html)
  console.log(output)
}

if (process.argv[1] && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) main()
