import { createHash } from "node:crypto"
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  renameSync,
  rmSync,
  statSync,
  utimesSync,
  writeFileSync,
} from "node:fs"
import { homedir } from "node:os"
import { basename, join, relative, resolve } from "node:path"
import { pathToFileURL } from "node:url"
import { parseArgs } from "node:util"

import { run } from "../run.mjs"
import { killAllApps, openApp } from "./app.mjs"

const root = resolve(import.meta.dirname, "../..")
const desktopDir = join(root, "apps/desktop")
const outDir = join(root, ".tmp/verify-ui")
const exe = process.platform === "win32" ? ".exe" : ""
const SCHEME_FLAGS = { "light-theme": "lightTheme", "dark-theme": "darkTheme" }
const FEATURES = [
  "width",
  "height",
  "scale",
  "freeze-time",
  "no-state",
  "headless",
  "bare",
  "part",
  "control",
  "render",
  ...Object.keys(SCHEME_FLAGS),
]
export const LAB_SHELL_PAGES = new Set([
  "scene-workbench",
  "scene-sessions",
  "scene-onboarding",
  "buttons",
  "icon-buttons",
  "menus",
  "shortcuts",
  "inputs",
  "choices",
  "settings",
  "tags",
  "states",
  "numbers",
  "overflow",
  "notices",
  "toasts",
  "dialogs",
  "popovers",
  "palette",
  "tabs",
  "notes",
  "drops",
  "icon-ui",
  "icon-files",
  "icon-vendors",
  "icon-art",
  "empty-first",
  "empty-none",
  "empty-done",
  "empty-failed",
  "empty-access",
  "empty-skeleton",
  "token-color",
  "token-text",
  "token-shape",
  "token-size",
  "token-motion",
  "tokens",
  "empty-states",
  "components",
])
const KIT_SCENARIOS = {
  "buttons.go": ["buttons"],
  "status_action.go": ["buttons"],
  "square_button.go": ["icon-buttons"],
  "fields.go": ["inputs"],
  "search_field.go": ["inputs"],
  "badge.go": ["tags"],
  "diff_chip.go": ["tags"],
  "notice_banner.go": ["notices"],
  "dialog.go": ["dialogs"],
  "confirm.go": ["dialogs"],
  "popover_list.go": ["popovers"],
  "menu.go": ["menus"],
  "panel_tabs.go": ["tabs"],
  "toast.go": ["toasts"],
  "command_palette.go": ["palette"],
  "note_editor.go": ["notes"],
  "drop.go": ["drops"],
  "keys.go": ["shortcuts"],
  "state_icon.go": ["states"],
  "number_text.go": ["numbers"],
  "roll_text.go": ["numbers"],
  "middle_text.go": ["overflow"],
  "empty_state.go": ["empty-first", "empty-none"],
  "no_results.go": ["empty-none"],
  "errors.go": ["empty-failed"],
  "skeleton.go": ["empty-skeleton"],
}
const DEFAULT_WIDTH = 1440
const DEFAULT_HEIGHT = 900
const THEME_CONCURRENCY = 2
const CACHE_KEEP = 3
const STEPS = ["press", "click-text", "wait-text"]
const GLOBAL_RENDERER = join(homedir(), ".agents/skills/verify-ui/scripts/render-review.mjs")
const HELP = `用法: pnpm verify:ui [选项]

  --scenario <key>      场景，逗号分隔或重复传入，默认 full
  --changed             按 git 改动自动挑选对应场景
  --session <id>        工作台打开的会话
  --themes <list>       默认 light,dark
  --light-theme <id>    浅色主题，默认 piggy-light
  --dark-theme <id>     深色主题，默认 piggy-dark
  --size <WxH>          逗号分隔或重复传入，默认 full 1440x900、组件页 960 紧凑高
  --bare                强制组件页隐藏顶栏和侧栏
  --shell               强制组件页保留顶栏和侧栏
  --part <name>         仅渲染标题包含该关键字的小节
  --scale <n>           截图像素倍率 1 到 4，默认 2；真实窗口按屏幕缩放，不受影响
  --update <state>      none、available、installed
  --press <key>         按下指定 key 的元素
  --click-text <text>   点击文字
  --wait-text <text>    等文字出现
  --baseline            把当前界面存为 Before
  --diff                产出 Before 与 After 对比
  --base <rev>          Before 取自该提交，默认 HEAD
  --review              单图也生成 review.html
  --visible             开真实窗口截图，默认离屏渲染
  --keep-open           打开真实窗口并等待退出信号
`

function choices(value, allowed, name) {
  const list = value.split(",").filter(Boolean)
  const unknown = list.find((item) => !allowed.includes(item))
  if (list.length === 0 || unknown)
    throw new Error(`--${name} 只支持 ${allowed.join("、")}${unknown ? `，收到 ${unknown}` : ""}`)
  return [...new Set(list)]
}

function parseSizes(values) {
  const sizes = new Map()
  for (const value of values.flatMap((item) => item.split(","))) {
    const match = /^([1-9]\d*)x([1-9]\d*)$/i.exec(value.trim())
    if (!match) throw new Error(`--size 要写成 1440x900，收到 ${value || "空值"}`)
    const [width, height] = [Number(match[1]), Number(match[2])]
    sizes.set(`${width}x${height}`, { width, height })
  }
  return [...sizes.values()]
}

export function isLabShellScenario(scenario) {
  return LAB_SHELL_PAGES.has(scenario)
}

export function resolveRendererPath(env = process.env) {
  const candidates = [env.VERIFY_UI_RENDERER, GLOBAL_RENDERER].filter(Boolean)
  return candidates.find((candidate) => existsSync(candidate)) ?? null
}

export async function loadReviewRenderer(env = process.env) {
  const file = resolveRendererPath(env)
  if (!file) return null
  const mod = await import(pathToFileURL(file).href)
  return typeof mod.renderReviewHtml === "function" ? mod.renderReviewHtml : null
}

export function scenariosForChanges(files) {
  const picked = new Set()
  for (const raw of files) {
    const file = raw.replaceAll("\\", "/")
    if (!file.startsWith("apps/desktop/nativeui/") || file.endsWith("_test.go")) continue
    if (file.startsWith("apps/desktop/nativeui/kit/")) {
      const mapped = KIT_SCENARIOS[basename(file)] ?? ["full"]
      for (const name of mapped) picked.add(name)
      continue
    }
    if (file.startsWith("apps/desktop/nativeui/theme/")) {
      picked.add("token-color")
      picked.add("buttons")
      continue
    }
    if (file.startsWith("apps/desktop/nativeui/onboarding/")) {
      picked.add("onboarding-fresh")
      continue
    }
    picked.add("full")
  }
  return [...picked]
}

export function parseOptions(argv) {
  const text = { type: "string" }
  const flag = { type: "boolean", default: false }
  const many = { type: "string", multiple: true }
  const { values, tokens } = parseArgs({
    args: argv[0] === "--" ? argv.slice(1) : argv,
    tokens: true,
    options: {
      scenario: many,
      changed: flag,
      session: text,
      themes: { type: "string", default: "light,dark" },
      size: many,
      bare: flag,
      shell: flag,
      part: text,
      "light-theme": text,
      "dark-theme": text,
      scale: { type: "string", default: "2" },
      update: text,
      press: many,
      "click-text": many,
      "wait-text": many,
      base: text,
      baseline: flag,
      diff: flag,
      review: flag,
      visible: flag,
      "keep-open": flag,
      help: flag,
    },
  })
  const hasExplicitSize = Boolean(values.size?.length)
  const sizes = parseSizes(values.size ?? [`${DEFAULT_WIDTH}x${DEFAULT_HEIGHT}`])
  const scale = Number(choices(values.scale, ["1", "2", "3", "4"], "scale")[0])
  if (values.changed && values.scenario?.length)
    throw new Error("--changed 和 --scenario 不能同时使用")
  if (values.bare && values.shell) throw new Error("--bare 和 --shell 不能同时使用")
  const scenarios = values.changed
    ? []
    : [...new Set((values.scenario ?? ["full"]).flatMap((item) => item.split(",")).filter(Boolean))]

  if (!values.changed && scenarios.length === 0) throw new Error("--scenario 不能为空")
  if (values.update) choices(values.update, ["none", "available", "installed"], "update")
  if (values.base && !values.diff) throw new Error("--base 要和 --diff 一起用")
  if ([values.baseline, values.diff, values["keep-open"]].filter(Boolean).length > 1)
    throw new Error("--baseline、--diff、--keep-open 只能选一个")
  if (values["keep-open"] && scenarios.length > 1) throw new Error("--keep-open 只能打开一个场景")
  if (values["keep-open"] && sizes.length > 1) throw new Error("--keep-open 只能用一个尺寸")

  return {
    scenarios,
    changed: values.changed,
    session: values.session,
    themes: choices(values.themes, ["light", "dark"], "themes"),
    sizes,
    hasExplicitSize,
    ...sizes[0],
    bare: values.bare,
    shell: values.shell,
    part: values.part?.trim() || undefined,
    scale,
    lightTheme: values["light-theme"],
    darkTheme: values["dark-theme"],
    update: values.update,
    steps: tokens
      .filter((token) => token.kind === "option" && STEPS.includes(token.name))
      .map((token) => ({ action: token.name, value: token.value })),
    base: values.base,
    baseline: values.baseline,
    diff: values.diff,
    review: values.review || values.diff,
    visible: values.visible,
    keepOpen: values["keep-open"],
    help: values.help,
  }
}

export function supportedFeatures(mainSource) {
  return FEATURES.filter((name) => mainSource.includes(`"${name}"`))
}

export function wantedFeatures(options) {
  const { visible, keepOpen } = options
  const scenarios = options.scenarios ?? []
  const wantsBare =
    Boolean(options.bare) ||
    (!options.shell && !options.hasExplicitSize && scenarios.some(isLabShellScenario))
  return FEATURES.filter((name) => {
    if (["headless", "scale"].includes(name)) return !(visible || keepOpen)
    if (name === "bare") return wantsBare
    if (name === "part") return Boolean(options.part)
    if (name === "control") return !keepOpen && (options.steps?.length ?? 0) === 0
    if (name === "render") return !visible && !keepOpen && (options.steps?.length ?? 0) === 0
    if (name in SCHEME_FLAGS) return Boolean(options[SCHEME_FLAGS[name]])
    return true
  })
}

export function expandTargets(options) {
  const { scenarios, sizes } = options
  return scenarios.flatMap((scenario) => {
    const isLab = isLabShellScenario(scenario)
    const bare = Boolean(!options.shell && isLab && (options.bare || !options.hasExplicitSize))
    const part = isLab && options.part ? options.part : undefined
    return sizes.map(({ width, height }) => ({
      id: sizes.length > 1 ? `${scenario}@${width}x${height}` : scenario,
      suffix: sizes.length > 1 ? ` (${width}×${height})` : "",
      scenario,
      options: {
        ...options,
        width: bare && !options.hasExplicitSize ? 0 : width,
        height: bare && !options.hasExplicitSize ? 0 : height,
        bare,
        part,
      },
    }))
  })
}

export function appArgs(options, scenario, theme, features) {
  const args = ["-scenario", scenario, "-theme", theme]
  const canBare = features.includes("bare") && Boolean(options.bare)
  const canPart = features.includes("part") && Boolean(options.part)
  const fallbackSize = Boolean(options.bare) && !canBare
  const width = options.width > 0 ? options.width : fallbackSize ? DEFAULT_WIDTH : 0
  const height = options.height > 0 ? options.height : fallbackSize ? DEFAULT_HEIGHT : 0

  if (options.session) args.push("-session", options.session)
  if (options.update) args.push("-update", options.update)
  for (const [name, key] of Object.entries(SCHEME_FLAGS)) {
    if (features.includes(name) && options[key]) args.push(`-${name}`, options[key])
  }
  if (canBare) args.push("-bare")
  if (canPart) args.push("-part", options.part)
  if (features.includes("width") && width > 0) args.push("-width", String(width))
  if (features.includes("height") && height > 0) args.push("-height", String(height))
  if (features.includes("scale")) args.push("-scale", String(options.scale))
  if (features.includes("freeze-time")) args.push("-freeze-time")
  if (features.includes("no-state")) args.push("-no-state")
  if (features.includes("headless")) args.push("-headless")
  return args
}

export function captureKey(options, scenario, features, platform = process.platform) {
  const { session, scale, update, steps } = options
  const canBare = features.includes("bare") && Boolean(options.bare)
  const canPart = features.includes("part") && Boolean(options.part)
  const fallbackSize = Boolean(options.bare) && !canBare
  const width = options.width > 0 ? options.width : fallbackSize ? DEFAULT_WIDTH : 0
  const height = options.height > 0 ? options.height : fallbackSize ? DEFAULT_HEIGHT : 0
  const pixelFeatures = features.filter((name) => name !== "control" && name !== "render").sort()

  return createHash("sha256")
    .update(
      JSON.stringify([
        platform,
        scenario,
        session ?? null,
        width,
        height,
        scale,
        update ?? "none",
        canBare,
        canPart ? options.part : null,
        steps.map(({ action, value }) => [action, value]),
        pixelFeatures,
        ...Object.values(SCHEME_FLAGS).map((key) => options[key] ?? null),
      ]),
    )
    .digest("hex")
    .slice(0, 16)
}

export function pngSize(buffer) {
  if (buffer.toString("latin1", 1, 4) !== "PNG") throw new Error("截图不是 PNG")
  return { width: buffer.readUInt32BE(16), height: buffer.readUInt32BE(20) }
}

export function pruneCurrentCache(cacheDir, keep = CACHE_KEEP) {
  if (!existsSync(cacheDir)) return []
  const entries = readdirSync(cacheDir)
    .filter((name) => name.startsWith("designlab-cur-") && name.endsWith(exe))
    .map((name) => {
      const path = join(cacheDir, name)
      return { path, mtimeMs: statSync(path).mtimeMs }
    })
    .sort((a, b) => b.mtimeMs - a.mtimeMs)
  const removed = []
  for (const entry of entries.slice(keep)) {
    rmSync(entry.path, { force: true })
    removed.push(entry.path)
  }
  return removed
}

const log = (message) => process.stderr.write(`${message}\n`)
const git = (...args) => run("git", args, { cwd: root, capture: true }).trim()
const gitList = (...args) =>
  run("git", args, { cwd: root, capture: true }).split("\0").filter(Boolean)

function listChangedFiles() {
  return [
    ...new Set([
      ...gitList("diff", "-z", "--name-only", "HEAD"),
      ...gitList("ls-files", "-z", "--others", "--exclude-standard"),
    ]),
  ]
}

export function desktopFingerprint(repoRoot = root) {
  const list = (...args) =>
    run("git", args, { cwd: repoRoot, capture: true }).split("\0").filter(Boolean)
  const treeHash = run("git", ["rev-parse", "HEAD:apps/desktop"], {
    cwd: repoRoot,
    capture: true,
  }).trim()
  const dirty = [
    ...new Set([
      ...list("diff", "-z", "--name-only", "HEAD", "--", "apps/desktop"),
      ...list("ls-files", "-z", "--others", "--exclude-standard", "--", "apps/desktop"),
    ]),
  ]
    .map((file) => file.replaceAll("\\", "/"))
    .filter(
      (file) => !/_test\.go$/.test(file) && !/(?:^|\/)\.tmp\//.test(file) && !/\.exe$/i.test(file),
    )
    .sort()
  const hash = createHash("sha256")
  hash.update(`${process.platform}\0${process.arch}\0e2e\0${treeHash}\0`)
  for (const file of dirty) {
    const abs = join(repoRoot, file)
    if (!existsSync(abs)) {
      hash.update(`${file}\0DELETED\0`)
      continue
    }
    const data = readFileSync(abs)
    hash.update(`${file}\0${data.length}\0`)
    hash.update(data)
    hash.update("\0")
  }
  return hash.digest("hex").slice(0, 16)
}

function buildLab(cwd, target) {
  run(
    "go",
    [
      "build",
      "-buildvcs=false",
      "-tags",
      "e2e",
      ...(process.platform === "win32" ? ["-ldflags=-H=windowsgui"] : []),
      "-o",
      target,
      "./cmd/designlab",
    ],
    {
      cwd,
      capture: true,
      env: {
        ...process.env,
        CGO_ENABLED: "0",
        GOFLAGS: `${process.env.GOFLAGS ?? ""} -trimpath`.trim(),
      },
    },
  )
}

function moveIfMissing(from, to) {
  if (existsSync(to)) {
    rmSync(from, { recursive: true, force: true })
    return
  }
  try {
    renameSync(from, to)
  } catch (error) {
    if (existsSync(to)) rmSync(from, { recursive: true, force: true })
    else throw error
  }
}

function buildCurrent(workDir) {
  const cacheDir = join(outDir, "cache")
  const hash = desktopFingerprint()
  const binPath = join(cacheDir, `designlab-cur-${hash}${exe}`)
  if (existsSync(binPath)) {
    const now = new Date()
    utimesSync(binPath, now, now)
    log(`复用 designlab 缓存（${hash.slice(0, 8)}）`)
    return binPath
  }
  mkdirSync(cacheDir, { recursive: true })
  const partial = join(workDir, `designlab${exe}`)
  log(`编译 designlab（${hash.slice(0, 8)}）`)
  buildLab(desktopDir, partial)
  moveIfMissing(partial, binPath)
  pruneCurrentCache(cacheDir, CACHE_KEEP)
  return binPath
}

function buildBase(rev, hash, workDir) {
  const cacheDir = join(outDir, "cache")
  const binPath = join(cacheDir, `designlab-${hash}${exe}`)
  const sourceDir = join(cacheDir, `src-${hash}`)
  if (existsSync(binPath)) return binPath

  if (!existsSync(sourceDir)) {
    const unpacked = join(workDir, "source")
    mkdirSync(unpacked, { recursive: true })
    git("archive", "--format=tar", "-o", join(unpacked, "source.tar"), rev, "apps/desktop")
    run("tar", ["-xf", "source.tar"], { cwd: unpacked, capture: true })
    rmSync(join(unpacked, "source.tar"))
    mkdirSync(cacheDir, { recursive: true })
    moveIfMissing(unpacked, sourceDir)
  }
  log(`编译 Before（${hash.slice(0, 8)}）`)
  const partial = join(workDir, `base${exe}`)
  buildLab(join(sourceDir, "apps/desktop"), partial)
  moveIfMissing(partial, binPath)
  return binPath
}

function shotsIn(dir, themes) {
  return Object.fromEntries(themes.map((theme) => [theme, join(dir, `${theme}.png`)]))
}

const complete = (shots) => Object.values(shots).every((file) => existsSync(file))

function canReuseSession(target, features) {
  return (
    (features.includes("render") || features.includes("control")) &&
    isLabShellScenario(target.scenario) &&
    (target.options.steps?.length ?? 0) === 0
  )
}

function captureDirect({ binPath, tasks, features, workDir }) {
  const results = new Map()
  if (tasks.length === 0) return results
  const firstOptions = tasks[0].target.options
  const jobs = []
  const byId = new Map()

  for (const { target, dir } of tasks) {
    const { id, scenario, options } = target
    const shots = shotsIn(dir, options.themes)
    byId.set(id, { shots, title: scenario })
    const bare = features.includes("bare") && Boolean(options.bare)
    const part = features.includes("part") ? (options.part ?? "") : ""
    for (const theme of options.themes) {
      jobs.push({
        id,
        page: scenario,
        theme,
        bare,
        part,
        width: options.width > 0 ? options.width : 0,
        height: options.height > 0 ? options.height : 0,
        out: shots[theme],
      })
    }
  }

  const planPath = join(
    workDir,
    `render-${Date.now()}-${Math.random().toString(16).slice(2, 8)}.json`,
  )
  writeFileSync(
    planPath,
    JSON.stringify({
      scale: features.includes("scale") ? firstOptions.scale : 1,
      lightTheme: features.includes("light-theme") ? (firstOptions.lightTheme ?? "") : "",
      darkTheme: features.includes("dark-theme") ? (firstOptions.darkTheme ?? "") : "",
      freezeTime: features.includes("freeze-time"),
      jobs,
    }),
  )
  const raw = run(binPath, ["-render", planPath], {
    cwd: workDir,
    capture: true,
    env: {
      ...process.env,
      PIGGY_DISABLE_SOUND: "1",
      MYGO_LOCALE: "zh-Hans",
    },
  }).trim()
  const rendered = raw ? JSON.parse(raw) : []
  for (const item of rendered) {
    const entry = byId.get(item.id)
    if (entry && item.title) entry.title = item.title
  }
  for (const [id, entry] of byId) results.set(id, entry)
  return results
}

async function captureScenario({ binPath, options, scenario, features, workDir, dir, warnings }) {
  const shots = shotsIn(dir, options.themes)
  const headless = features.includes("headless")
  const captureTheme = async (theme) => {
    const app = await openApp({
      binPath,
      args: appArgs(options, scenario, theme, features),
      stateDir: mkdtempSync(join(workDir, "state-")),
      steps: options.steps,
      headless,
      scale: features.includes("scale") ? options.scale : 1,
    })
    try {
      if (!app.focused) warnings.push(`${scenario} ${theme} 截图时窗口没有焦点，不会显示会话通知`)
      await app.capture(shots[theme])
      return app.title
    } finally {
      await app.close()
    }
  }
  const titles = []
  const batchSize = headless ? THEME_CONCURRENCY : 1
  for (let start = 0; start < options.themes.length; start += batchSize) {
    const batch = options.themes.slice(start, start + batchSize)
    const results = await Promise.allSettled(batch.map(captureTheme))
    const failed = results.find(({ status }) => status === "rejected")
    if (failed) throw failed.reason
    titles.push(...results.map(({ value }) => value))
  }
  return { shots, title: titles.at(-1) ?? scenario }
}

async function captureBatch({ binPath, tasks, features, workDir, warnings }) {
  const results = new Map()
  if (tasks.length === 0) return results
  const headless = features.includes("headless")
  if (headless && features.includes("render")) {
    return captureDirect({ binPath, tasks, features, workDir })
  }
  const scale = features.includes("scale") ? tasks[0].target.options.scale : 1
  let app = null
  let initialized = false

  try {
    for (const task of tasks) {
      const { target, dir } = task
      const { scenario, options } = target
      const shots = shotsIn(dir, options.themes)
      let title = scenario
      for (const theme of options.themes) {
        if (!app) {
          app = await openApp({
            binPath,
            args: appArgs(options, scenario, theme, features),
            stateDir: mkdtempSync(join(workDir, "state-")),
            headless,
            scale,
            control: true,
          })
          initialized = true
          title = app.title
        } else if (initialized) {
          const resp = await app.switchView({
            page: scenario,
            theme,
            part: features.includes("part") ? (options.part ?? "") : "",
            bare: features.includes("bare") ? Boolean(options.bare) : false,
            width: options.width > 0 ? options.width : 0,
            height: options.height > 0 ? options.height : 0,
          })
          title = resp.title || app.title
        }
        if (!app.focused) warnings.push(`${scenario} ${theme} 截图时窗口没有焦点，不会显示会话通知`)
        await app.capture(shots[theme])
      }
      results.set(target.id, { shots, title })
    }
  } finally {
    await app?.close()
  }
  return results
}

export function baselineMatchesHead(meta, head) {
  return Boolean(meta?.head && head && meta.head === head)
}

function createBefore(options, workDir, warnings) {
  const wanted = wantedFeatures(options)
  let base
  const currentHead = () => git("rev-parse", "HEAD")
  const resolveBase = () => {
    if (base) return base
    const rev = git("rev-parse", "--verify", `${options.base ?? "HEAD"}^{commit}`)
    const hash = git("rev-parse", `${rev}:apps/desktop`)
    const supported = supportedFeatures(git("show", `${rev}:apps/desktop/cmd/designlab/main.go`))
    const features = wanted.filter((name) => supported.includes(name))
    const missing = wanted.filter(
      (name) =>
        name !== "headless" && name !== "control" && name !== "render" && !features.includes(name),
    )
    if (missing.length)
      warnings.push(
        `${rev.slice(0, 8)} 的 designlab 没有 ${missing.map((name) => `-${name}`).join("、")}，两侧都不传`,
      )
    if (wanted.includes("headless") && !features.includes("headless"))
      warnings.push(
        `${rev.slice(0, 8)} 的 designlab 不支持离屏截图，两侧都改用真实窗口，会弹到桌面`,
      )
    base = { rev, hash, features }
    return base
  }

  return {
    resolveBase,
    plan(target) {
      const { scenario, options: targetOptions } = target
      const baselineDir = join(outDir, "baseline", captureKey(targetOptions, scenario, wanted))
      const baseline = shotsIn(baselineDir, targetOptions.themes)
      const metaFile = join(baselineDir, "meta.json")
      if (!options.base && complete(baseline) && existsSync(metaFile)) {
        const meta = JSON.parse(readFileSync(metaFile, "utf8"))
        if (baselineMatchesHead(meta, currentHead())) {
          return {
            target,
            shots: baseline,
            features: wanted,
            source: `baseline ${meta.head.slice(0, 8)} ${meta.createdAt}`,
          }
        }
      }

      const { rev, hash, features } = resolveBase()
      const source = `commit ${rev.slice(0, 8)}`
      const dir = join(outDir, "cache/before", hash, captureKey(targetOptions, scenario, features))
      const cached = shotsIn(dir, targetOptions.themes)
      if (complete(cached)) return { target, shots: cached, features, source: `${source}（缓存）` }
      return { target, rev, hash, features, dir, source, pending: true }
    },
  }
}

function describeShots(shots) {
  return Object.fromEntries(
    Object.entries(shots).map(([theme, path]) => [theme, { path, ...pngSize(readFileSync(path)) }]),
  )
}

async function keepOpen(options, binPath, workDir) {
  const [target] = expandTargets(options)
  const [theme] = options.themes
  const app = await openApp({
    binPath,
    args: appArgs(target.options, target.scenario, theme, wantedFeatures(options)),
    stateDir: mkdtempSync(join(workDir, "state-")),
    steps: options.steps,
  })
  console.log(
    JSON.stringify({ pid: app.pid, socket: app.address, scenario: target.scenario, theme }),
  )
  await app.exited
}

async function verify(options, binPath, workDir) {
  const generatedAt = new Date().toISOString()
  const runId = `${generatedAt.replace(/\D/g, "").slice(0, 14)}-${process.pid}`
  const runDir = join(outDir, "runs", runId)
  const warnings = []
  const targets = expandTargets(options)
  const wanted = wantedFeatures(options)
  const before = options.diff ? createBefore(options, workDir, warnings) : null
  const beforePlans = new Map()
  const beforeResults = new Map()

  if (before) {
    const pending = []
    for (const target of targets) {
      const plan = before.plan(target)
      beforePlans.set(target.id, plan)
      if (plan.pending) pending.push(plan)
    }
    if (pending.length > 0) {
      const { rev, hash, features } = before.resolveBase()
      const baseBin = buildBase(rev, hash, workDir)
      const reusable = pending.filter((plan) => canReuseSession(plan.target, features))
      const isolated = pending.filter((plan) => !canReuseSession(plan.target, features))
      if (reusable.length > 0) {
        log(`截 Before ${reusable.map((plan) => plan.target.id).join("、")}`)
        try {
          const captured = await captureBatch({
            binPath: baseBin,
            tasks: reusable,
            features,
            workDir,
            warnings,
          })
          for (const [id, result] of captured) beforeResults.set(id, result)
        } catch (error) {
          for (const plan of reusable)
            warnings.push(`${plan.target.id} 没有 Before：${error.message}`)
        }
      }
      for (const plan of isolated) {
        log(`截 Before ${plan.target.id}`)
        try {
          const result = await captureScenario({
            binPath: baseBin,
            options: plan.target.options,
            scenario: plan.target.scenario,
            features,
            workDir,
            dir: plan.dir,
            warnings,
          })
          beforeResults.set(plan.target.id, result)
        } catch (error) {
          warnings.push(`${plan.target.id} 没有 Before：${error.message}`)
        }
      }
    }
  }

  const afterFeaturesFor = (target) => beforePlans.get(target.id)?.features ?? wanted
  const afterGroups = new Map()
  const afterIsolated = []
  for (const target of targets) {
    const features = afterFeaturesFor(target)
    const dir = join(runDir, target.id, "after")
    if (canReuseSession(target, features)) {
      const key = [...features].sort().join(",")
      if (!afterGroups.has(key)) afterGroups.set(key, { features, tasks: [] })
      afterGroups.get(key).tasks.push({ target, dir })
    } else {
      afterIsolated.push({ target, features, dir })
    }
  }

  const afterResults = new Map()
  for (const { features, tasks } of afterGroups.values()) {
    log(
      `截 ${options.baseline ? "baseline" : "After"} ${tasks.map((task) => task.target.id).join("、")}`,
    )
    const captured = await captureBatch({ binPath, tasks, features, workDir, warnings })
    for (const [id, result] of captured) afterResults.set(id, result)
  }
  for (const { target, features, dir } of afterIsolated) {
    log(`截 ${options.baseline ? "baseline" : "After"} ${target.id}`)
    const result = await captureScenario({
      binPath,
      options: target.options,
      scenario: target.scenario,
      features,
      workDir,
      dir,
      warnings,
    })
    afterResults.set(target.id, result)
  }

  const items = []
  for (const target of targets) {
    const { id, scenario, suffix } = target
    const features = afterFeaturesFor(target)
    const { shots, title } = afterResults.get(id)
    const scaled = features.includes("scale")
    const item = {
      id,
      title: `${title}${suffix}`,
      scale: scaled ? options.scale : 1,
      after: describeShots(shots),
    }

    const plan = beforePlans.get(id)
    const previousShots = plan?.shots ?? beforeResults.get(id)?.shots
    if (previousShots) {
      const copies = shotsIn(join(runDir, id, "before"), options.themes)
      mkdirSync(join(runDir, id, "before"), { recursive: true })
      for (const theme of options.themes) copyFileSync(previousShots[theme], copies[theme])
      item.before = describeShots(copies)
      item.beforeSource = plan.source
      for (const theme of options.themes) {
        const [a, b] = [item.before[theme], item.after[theme]]
        b.identical = readFileSync(a.path).equals(readFileSync(b.path))
        if (a.width !== b.width || a.height !== b.height)
          warnings.push(
            `${id} ${theme} 尺寸不同：Before ${a.width}x${a.height}，After ${b.width}x${b.height}`,
          )
      }
    }
    if (options.baseline) {
      const dir = join(outDir, "baseline", captureKey(target.options, scenario, wanted))
      const saved = shotsIn(dir, options.themes)
      rmSync(dir, { recursive: true, force: true })
      mkdirSync(dir, { recursive: true })
      for (const theme of options.themes) copyFileSync(shots[theme], saved[theme])
      writeFileSync(
        join(dir, "meta.json"),
        `${JSON.stringify({ head: git("rev-parse", "HEAD"), createdAt: generatedAt, scenario })}\n`,
      )
      item.baselineDir = dir
    }
    items.push(item)
  }

  const manifestPath = join(runDir, "manifest.json")
  const local = (shots) =>
    Object.fromEntries(
      Object.entries(shots).map(([theme, shot]) => [
        theme,
        relative(runDir, shot.path).replaceAll("\\", "/"),
      ]),
    )
  const manifest = {
    title: `Piggy ${options.scenarios.join("、")}`,
    generatedAt,
    items: items.map((item) => ({
      id: item.id,
      title: item.title,
      scale: item.scale,
      subtitle: [options.session, item.beforeSource].filter(Boolean).join(" · ") || undefined,
      ...(item.before ? { before: local(item.before) } : {}),
      after: local(item.after),
    })),
  }
  writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`)
  let reviewHtml = null
  if (options.review) {
    const renderReviewHtml = await loadReviewRenderer()
    if (renderReviewHtml) {
      reviewHtml = join(runDir, "review.html")
      writeFileSync(reviewHtml, renderReviewHtml(manifest, { baseDir: runDir }))
    } else {
      warnings.push("未找到全局 render-review.mjs，已跳过生成 review.html")
    }
  }
  console.log(JSON.stringify({ runDir, reviewHtml, manifestPath, warnings, items }, null, 2))
}

async function main() {
  const options = parseOptions(process.argv.slice(2))
  if (options.help) {
    console.log(HELP)
    return
  }
  if (options.changed) {
    options.scenarios = scenariosForChanges(listChangedFiles())
    if (options.scenarios.length === 0) {
      log("未检测到关联的 nativeui 改动，跳过截图")
      console.log(JSON.stringify({ skipped: true, scenarios: [], warnings: [] }, null, 2))
      return
    }
  }
  mkdirSync(join(outDir, "work"), { recursive: true })
  const workDir = mkdtempSync(join(outDir, "work", "run-"))
  const cleanup = () => {
    killAllApps()
    rmSync(workDir, { recursive: true, force: true, maxRetries: 10, retryDelay: 100 })
  }
  process.once("exit", cleanup)
  for (const signal of ["SIGINT", "SIGTERM", "SIGHUP", "SIGBREAK"])
    process.once(signal, () => process.exit(options.keepOpen ? 0 : 130))

  const binPath = buildCurrent(workDir)
  await (options.keepOpen ? keepOpen : verify)(options, binPath, workDir)
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  try {
    await main()
  } catch (error) {
    console.error(error.message)
    process.exitCode = 1
  }
}
