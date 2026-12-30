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
import { openInBrowser, startLiveServer } from "./live-server.mjs"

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
  "no-notices",
  "headless",
  "bare",
  "part",
  "play",
  "live",
  "title-prefix",
  "x",
  "y",
  "control",
  "render",
  "render-steps",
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
  "empty-figure",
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
const BATCH_CONCURRENCY = 3
const CACHE_KEEP = 3
const DEFAULT_MOTION_FRAMES = [0, 60, 120, 200, 320]
const STEPS = [
  "press",
  "click-text",
  "wait-text",
  "hover",
  "focus",
  "type",
  "key",
  "scroll",
  "advance",
]
const GLOBAL_RENDERER = join(homedir(), ".agents/skills/verify-ui/scripts/render-review.mjs")
const HELP = `用法: pnpm verify:ui [选项]

  --scenario <key>      场景，逗号分隔或重复传入，默认 full
  --batch <plan.json>   按批量清单一次截多组交互状态并汇总为 1 份 review.html
  --changed             按 git 改动自动挑选对应场景
  --session <id>        工作台打开的会话
  --themes <list>       默认 light,dark
  --light-theme <id>    浅色主题，默认 piggy-light
  --dark-theme <id>     深色主题，默认 piggy-dark
  --size <WxH>          逗号分隔或重复传入，默认 full 1440x900、组件页 960 紧凑高
  --bare                强制组件页隐藏顶栏和侧栏
  --shell               强制组件页保留顶栏和侧栏
  --part <name>         仅渲染标题包含该关键字的小节
  --with-notices        保留后台会话启动时弹出的右上角示例通知（默认屏蔽以防遮挡顶栏）
  --scale <n>           截图像素倍率 1 到 4，默认 2；真实窗口按屏幕缩放，不受影响
  --update <state>      none、available、installed
  --press <key>         按下指定 key 的元素
  --click-text <text>   点击文字
  --wait-text <text>    等文字出现
  --hover <text>        悬停到指定文字（传 out/none 移出指针）
  --focus <text>        聚焦指定文字元素
  --type <text>         向当前焦点输入文字
  --key <combo>         发送按键或快捷键（如 Enter、Escape、Cmd+K）
  --scroll <spec>       滚动（dy、dx,dy 或 目标文字:dy）
  --advance <ms>        推进虚拟时钟（毫秒）
  --frames <ms,...>     按虚拟时间点采样动效并拼成胶片条 PNG（如 0,60,120,240）
  --motion              动效胶片条快捷参数，等价于 --frames 0,60,120,200,320
  --baseline            把当前界面存为 Before
  --diff                产出 Before 与 After 对比（可与 --play 并排双窗试玩）
  --base <rev>          Before 取自该提交，默认 HEAD
  --review              单图也生成 review.html
  --visible             开真实窗口截图，默认离屏渲染
  --keep-open           打开真实窗口并等待退出信号
  --play                上手交互试玩最小原型（可配 --diff 并排弹出改前改后双窗）
  --live                产出 Review 页并启动本机交互服务，在网页内直接点选试玩 Before/After
  --no-open             配合 --live 使用，仅打印本地 Review 地址不自动打开浏览器
`

function choices(value, allowed, name) {
  const list = value.split(",").filter(Boolean)
  const unknown = list.find((item) => !allowed.includes(item))
  if (list.length === 0 || unknown)
    throw new Error(`--${name} 只支持 ${allowed.join("、")}${unknown ? `，收到 ${unknown}` : ""}`)
  return [...new Set(list)]
}

function parseFrames(raw) {
  if (raw === undefined || raw === null) return []
  const parts = (Array.isArray(raw) ? raw : String(raw).split(","))
    .map((item) => String(item).replace(/ms$/i, "").trim())
    .filter(Boolean)
  if (parts.length === 0) throw new Error("--frames 不能为空，示例：--frames 0,60,120,240")
  const list = []
  for (const part of parts) {
    if (!/^\d+$/.test(part)) throw new Error(`--frames 只支持非负整数毫秒，收到 ${part}`)
    list.push(Number(part))
  }
  return [...new Set(list)].sort((a, b) => a - b)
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
      batch: text,
      changed: flag,
      session: text,
      themes: { type: "string", default: "light,dark" },
      size: many,
      bare: flag,
      shell: flag,
      part: text,
      "with-notices": flag,
      "light-theme": text,
      "dark-theme": text,
      scale: { type: "string", default: "2" },
      update: text,
      press: many,
      "click-text": many,
      "wait-text": many,
      hover: many,
      focus: many,
      type: many,
      key: many,
      scroll: many,
      advance: many,
      frames: text,
      motion: flag,
      base: text,
      baseline: flag,
      diff: flag,
      review: flag,
      visible: flag,
      "keep-open": flag,
      play: flag,
      live: flag,
      "no-open": flag,
      help: flag,
    },
  })
  const hasExplicitSize = Boolean(values.size?.length)
  const sizes = parseSizes(values.size ?? [`${DEFAULT_WIDTH}x${DEFAULT_HEIGHT}`])
  const scale = Number(choices(values.scale, ["1", "2", "3", "4"], "scale")[0])
  const frames = values.frames
    ? parseFrames(values.frames)
    : values.motion
      ? [...DEFAULT_MOTION_FRAMES]
      : []
  if (values.changed && values.scenario?.length)
    throw new Error("--changed 和 --scenario 不能同时使用")
  if (
    values.batch &&
    (values.scenario?.length || values.changed || values["keep-open"] || values.play)
  )
    throw new Error("--batch 不能和 --scenario、--changed、--keep-open 或 --play 同时使用")
  if (values.bare && values.shell) throw new Error("--bare 和 --shell 不能同时使用")
  if (values.play && values.changed) throw new Error("--play 和 --changed 不能同时使用")
  if (values.play && values["keep-open"]) throw new Error("--play 和 --keep-open 不能同时使用")
  if (values.play && values.baseline) throw new Error("--play 和 --baseline 不能同时使用")
  if (values.live && (values.play || values["keep-open"] || values.baseline))
    throw new Error("--live 不能和 --play、--keep-open 或 --baseline 同时使用")
  const scenarios =
    values.changed || values.batch
      ? []
      : [
          ...new Set(
            (values.scenario ?? ["full"]).flatMap((item) => item.split(",")).filter(Boolean),
          ),
        ]

  if (!values.changed && !values.batch && scenarios.length === 0)
    throw new Error("--scenario 不能为空")
  if (values.update) choices(values.update, ["none", "available", "installed"], "update")
  if (values.base && !values.diff && !values.batch) throw new Error("--base 要和 --diff 一起用")
  if (
    !values.play &&
    [values.baseline, values.diff, values["keep-open"]].filter(Boolean).length > 1
  )
    throw new Error("--baseline、--diff、--keep-open 只能选一个")
  if ((values["keep-open"] || values.play) && scenarios.length > 1)
    throw new Error(`${values.play ? "--play" : "--keep-open"} 只能打开一个场景`)
  if ((values["keep-open"] || values.play) && sizes.length > 1)
    throw new Error(`${values.play ? "--play" : "--keep-open"} 只能用一个尺寸`)
  if (frames.length > 0 && (values.visible || values["keep-open"] || values.play))
    throw new Error("--frames / --motion 仅支持离屏渲染")
  if (frames.length > 0 && scenarios.some((scenario) => !isLabShellScenario(scenario)))
    throw new Error("--frames / --motion 仅支持 designlab 组件与页面场景")

  return {
    scenarios,
    batch: values.batch,
    changed: values.changed,
    session: values.session,
    themes: choices(values.themes, ["light", "dark"], "themes"),
    sizes,
    hasExplicitSize,
    ...sizes[0],
    bare: values.bare,
    shell: values.shell,
    part: values.part?.trim() || undefined,
    withNotices: values["with-notices"],
    scale,
    lightTheme: values["light-theme"],
    darkTheme: values["dark-theme"],
    update: values.update,
    steps: tokens
      .filter((token) => token.kind === "option" && STEPS.includes(token.name))
      .map((token) => ({ action: token.name, value: token.value })),
    frames,
    base: values.base,
    baseline: values.baseline,
    diff: values.diff,
    review: !values.play && (values.review || values.diff || Boolean(values.batch) || values.live),
    visible: values.visible,
    keepOpen: values["keep-open"],
    play: values.play,
    live: values.live,
    noOpen: values["no-open"],
    help: values.help,
  }
}

export function supportedFeatures(mainSource, renderSource = "") {
  return FEATURES.filter((name) =>
    name === "render-steps"
      ? renderSource.includes('json:"steps') && renderSource.includes('json:"frames')
      : mainSource.includes(`"${name}"`),
  )
}

export function wantedFeatures(options) {
  const { visible, keepOpen, play } = options
  const scenarios = options.scenarios ?? []
  const steps = options.steps ?? []
  const frames = options.frames ?? []
  const hasPress = steps.some((step) => step.action === "press")
  const hasRenderSteps = steps.length > 0 || frames.length > 0
  const wantsBare =
    Boolean(options.bare) ||
    (!options.shell && !options.hasExplicitSize && scenarios.some(isLabShellScenario))
  const interactive = Boolean(visible || keepOpen || play)
  return FEATURES.filter((name) => {
    if (["headless", "scale"].includes(name)) return !interactive
    if (name === "bare") return wantsBare
    if (name === "part") return Boolean(options.part)
    if (name === "play") return Boolean(play)
    if (name === "live") return Boolean(options.live)
    if (name === "title-prefix") return Boolean(play && options.diff)
    if (name === "x" || name === "y") return Boolean(play && options.diff)
    if (name === "no-notices") return !keepOpen && !play && !options.withNotices
    if (name === "control") return !keepOpen && !play && steps.length === 0 && frames.length === 0
    if (name === "render") return !interactive && !hasPress
    if (name === "render-steps") return !interactive && !hasPress && hasRenderSteps
    if (name in SCHEME_FLAGS) return Boolean(options[SCHEME_FLAGS[name]])
    return true
  })
}

export function expandBatchPlan(plan, defaults) {
  if (!plan || !Array.isArray(plan.items) || plan.items.length === 0)
    throw new Error("batch 清单缺少非空 items 数组")
  const seen = new Set()
  const topThemes = plan.themes
    ? choices(
        Array.isArray(plan.themes) ? plan.themes.join(",") : String(plan.themes),
        ["light", "dark"],
        "themes",
      )
    : defaults.themes
  const topScale =
    plan.scale !== undefined
      ? Number(choices(String(plan.scale), ["1", "2", "3", "4"], "scale")[0])
      : defaults.scale
  const topBase = plan.base ?? defaults.base
  const topDiff = Boolean(plan.diff ?? defaults.diff)
  const topWithNotices = Boolean(plan.withNotices ?? defaults.withNotices)
  const topConcurrency = Math.min(
    Math.max(1, Number(plan.concurrency ?? BATCH_CONCURRENCY) || BATCH_CONCURRENCY),
    3,
  )

  const targets = []
  for (const [index, raw] of plan.items.entries()) {
    const scenario = String(raw.scenario ?? "full").trim()
    if (!scenario) throw new Error(`batch 第 ${index + 1} 项缺少 scenario`)
    const baseId = String(raw.id ?? `${scenario}-${index + 1}`).trim()
    const rawSizes = raw.sizes ?? (raw.size ? [raw.size] : null)
    const hasExplicitSize = Boolean(rawSizes?.length)
    const sizes = parseSizes(
      hasExplicitSize
        ? (Array.isArray(rawSizes) ? rawSizes : [rawSizes]).map(String)
        : [`${DEFAULT_WIDTH}x${DEFAULT_HEIGHT}`],
    )
    const themes = raw.themes
      ? choices(
          Array.isArray(raw.themes) ? raw.themes.join(",") : String(raw.themes),
          ["light", "dark"],
          "themes",
        )
      : topThemes
    const scale =
      raw.scale !== undefined
        ? Number(choices(String(raw.scale), ["1", "2", "3", "4"], "scale")[0])
        : topScale
    const steps = (raw.steps ?? []).map((step) => {
      if (!STEPS.includes(step?.action))
        throw new Error(`batch ${baseId} 的步骤只支持 ${STEPS.join("、")}，收到 ${step?.action}`)
      return { action: step.action, value: String(step.value ?? "") }
    })
    const frames = raw.frames
      ? parseFrames(raw.frames)
      : raw.motion
        ? [...DEFAULT_MOTION_FRAMES]
        : []
    const shell = Boolean(raw.shell ?? plan.shell ?? defaults.shell)
    const isLab = isLabShellScenario(scenario)
    if (frames.length > 0 && !isLab)
      throw new Error(`batch ${baseId} 的 frames / motion 仅支持 designlab 组件与页面场景`)
    const bare = Boolean(!shell && isLab && (raw.bare ?? plan.bare ?? !hasExplicitSize))
    const part = isLab && raw.part ? String(raw.part).trim() : undefined
    const diff = Boolean(raw.diff ?? topDiff)
    const base = raw.base ?? topBase
    const withNotices = Boolean(raw.withNotices ?? topWithNotices)

    for (const { width, height } of sizes) {
      const id = sizes.length > 1 ? `${baseId}@${width}x${height}` : baseId
      if (seen.has(id)) throw new Error(`batch 条目 id 重复：${id}`)
      seen.add(id)
      const suffix = sizes.length > 1 ? ` (${width}×${height})` : ""
      const itemOptions = {
        ...defaults,
        scenarios: [scenario],
        session: raw.session ?? plan.session ?? defaults.session,
        themes,
        sizes: [{ width, height }],
        hasExplicitSize,
        width: bare && !hasExplicitSize ? 0 : width,
        height: bare && !hasExplicitSize ? 0 : height,
        bare,
        shell,
        part,
        withNotices,
        scale,
        lightTheme: raw.lightTheme ?? plan.lightTheme ?? defaults.lightTheme,
        darkTheme: raw.darkTheme ?? plan.darkTheme ?? defaults.darkTheme,
        update: raw.update ?? plan.update ?? defaults.update,
        steps,
        frames,
        diff,
        base,
      }
      targets.push({
        id,
        titleOverride: raw.title ? `${raw.title}${suffix}` : undefined,
        suffix,
        scenario,
        options: itemOptions,
      })
    }
  }
  return {
    title: String(plan.title ?? "Piggy UI 批量自验"),
    concurrency: topConcurrency,
    targets,
  }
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

export function appArgs(options, scenario, theme, features, extra = {}) {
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
  if (features.includes("play") && options.play) args.push("-play")
  if (features.includes("title-prefix") && extra.titlePrefix)
    args.push("-title-prefix", extra.titlePrefix)
  if (features.includes("x") && Number.isInteger(extra.x)) args.push("-x", String(extra.x))
  if (features.includes("y") && Number.isInteger(extra.y)) args.push("-y", String(extra.y))
  if (features.includes("width") && width > 0) args.push("-width", String(width))
  if (features.includes("height") && height > 0) args.push("-height", String(height))
  if (features.includes("scale")) args.push("-scale", String(options.scale))
  if (features.includes("freeze-time")) args.push("-freeze-time")
  if (features.includes("no-state")) args.push("-no-state")
  if (features.includes("no-notices")) args.push("-no-notices")
  if (features.includes("headless")) args.push("-headless")
  return args
}

export function buildPlayCommand(target) {
  const { scenario, options } = target
  const quote = (value) =>
    /[\s"'`$]/.test(value) ? `"${String(value).replaceAll('"', '\\"')}"` : String(value)
  const parts = ["pnpm", "verify:ui", "--scenario", quote(scenario)]
  if (options.session) parts.push("--session", quote(options.session))
  if (options.part) parts.push("--part", quote(options.part))
  if (options.shell) parts.push("--shell")
  if (options.bare && options.hasExplicitSize) parts.push("--bare")
  if (options.hasExplicitSize && options.width > 0 && options.height > 0)
    parts.push("--size", `${options.width}x${options.height}`)
  if (options.update && options.update !== "none") parts.push("--update", quote(options.update))
  for (const step of options.steps ?? []) {
    parts.push(`--${step.action}`, quote(step.value))
  }
  parts.push("--play")
  if (options.diff) parts.push("--diff")
  if (options.base) parts.push("--base", quote(options.base))
  return parts.join(" ")
}

export function captureKey(options, scenario, features, platform = process.platform) {
  const { session, scale, update, steps, frames = [] } = options
  const canBare = features.includes("bare") && Boolean(options.bare)
  const canPart = features.includes("part") && Boolean(options.part)
  const fallbackSize = Boolean(options.bare) && !canBare
  const width = options.width > 0 ? options.width : fallbackSize ? DEFAULT_WIDTH : 0
  const height = options.height > 0 ? options.height : fallbackSize ? DEFAULT_HEIGHT : 0
  const pixelFeatures = features
    .filter((name) => name !== "control" && name !== "render" && name !== "render-steps")
    .sort()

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
        frames,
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
  if (!isLabShellScenario(target.scenario)) return false
  const steps = target.options.steps ?? []
  const frames = target.options.frames ?? []
  if (steps.some((step) => step.action === "press")) return false
  if (steps.length > 0 || frames.length > 0)
    return features.includes("render") && features.includes("render-steps")
  return features.includes("render") || features.includes("control")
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
    const steps = features.includes("render-steps") ? (options.steps ?? []) : []
    const frames = features.includes("render-steps") ? (options.frames ?? []) : []
    for (const theme of options.themes) {
      jobs.push({
        id,
        page: scenario,
        theme,
        bare,
        part,
        width: options.width > 0 ? options.width : 0,
        height: options.height > 0 ? options.height : 0,
        ...(steps.length > 0 ? { steps } : {}),
        ...(frames.length > 0 ? { frames } : {}),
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

async function runPool(items, concurrency, fn) {
  if (items.length === 0) return
  const limit = Math.min(Math.max(1, concurrency), items.length)
  let next = 0
  const workers = Array.from({ length: limit }, async () => {
    while (next < items.length) {
      const index = next++
      await fn(items[index], index)
    }
  })
  await Promise.all(workers)
}

async function captureScenario({
  binPath,
  options,
  scenario,
  features,
  workDir,
  dir,
  warnings,
  themeConcurrency,
}) {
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
  const batchSize = headless ? (themeConcurrency ?? THEME_CONCURRENCY) : 1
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

function createBefore(warnings) {
  const bases = new Map()
  const warned = new Set()
  const currentHead = () => git("rev-parse", "HEAD")
  const resolveBase = (baseRef, wanted) => {
    const ref = baseRef ?? "HEAD"
    let entry = bases.get(ref)
    if (!entry) {
      const rev = git("rev-parse", "--verify", `${ref}^{commit}`)
      const hash = git("rev-parse", `${rev}:apps/desktop`)
      const mainSource = git("show", `${rev}:apps/desktop/cmd/designlab/main.go`)
      let renderSource = ""
      try {
        renderSource = git("show", `${rev}:apps/desktop/cmd/designlab/render.go`)
      } catch {}
      const supported = supportedFeatures(mainSource, renderSource)
      entry = { rev, hash, supported }
      bases.set(ref, entry)
    }
    const { rev, hash, supported } = entry
    const features = wanted.filter((name) => supported.includes(name))
    const missing = wanted.filter(
      (name) =>
        name !== "headless" &&
        name !== "control" &&
        name !== "render" &&
        name !== "render-steps" &&
        name !== "live" &&
        name !== "no-notices" &&
        !features.includes(name),
    )
    if (missing.length) {
      const msg = `${rev.slice(0, 8)} 的 designlab 没有 ${missing.map((name) => `-${name}`).join("、")}，两侧都不传`
      if (!warned.has(msg)) {
        warned.add(msg)
        warnings.push(msg)
      }
    }
    if (wanted.includes("render-steps") && !features.includes("render-steps")) {
      const msg = `${rev.slice(0, 8)} 的 designlab 不支持离屏交互与动效胶片条，Before 将降级或跳过胶片条`
      if (!warned.has(msg)) {
        warned.add(msg)
        warnings.push(msg)
      }
    }
    if (wanted.includes("headless") && !features.includes("headless")) {
      const msg = `${rev.slice(0, 8)} 的 designlab 不支持离屏截图，两侧都改用真实窗口，会弹到桌面`
      if (!warned.has(msg)) {
        warned.add(msg)
        warnings.push(msg)
      }
    }
    return { rev, hash, features }
  }

  return {
    plan(target) {
      const { scenario, options: targetOptions } = target
      const wanted = wantedFeatures(targetOptions)
      const baselineDir = join(outDir, "baseline", captureKey(targetOptions, scenario, wanted))
      const baseline = shotsIn(baselineDir, targetOptions.themes)
      const metaFile = join(baselineDir, "meta.json")
      if (!targetOptions.base && complete(baseline) && existsSync(metaFile)) {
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

      const { rev, hash, features } = resolveBase(targetOptions.base, wanted)
      const source = `commit ${rev.slice(0, 8)}`
      const dir = join(outDir, "cache/before", hash, captureKey(targetOptions, scenario, features))
      const cached = shotsIn(dir, targetOptions.themes)
      if (complete(cached))
        return {
          target,
          rev,
          hash,
          shots: cached,
          features,
          source: `${source}（缓存）`,
          supportsLive:
            bases.get(targetOptions.base ?? "HEAD")?.supported.includes("live") ?? false,
        }
      return {
        target,
        rev,
        hash,
        features,
        dir,
        source,
        pending: true,
        supportsLive: bases.get(targetOptions.base ?? "HEAD")?.supported.includes("live") ?? false,
      }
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
  const features = wantedFeatures(target.options)
  if (options.play && options.diff) {
    const rev = git("rev-parse", "--verify", `${options.base ?? "HEAD"}^{commit}`)
    const hash = git("rev-parse", `${rev}:apps/desktop`)
    const baseMain = git("show", `${rev}:apps/desktop/cmd/designlab/main.go`)
    const baseSupported = supportedFeatures(baseMain)
    const baseFeatures = features.filter((name) => baseSupported.includes(name))
    const baseBin = buildBase(rev, hash, workDir)
    const gap = 24
    const estWidth =
      target.options.width > 0 ? target.options.width : target.options.bare ? 960 : 1160
    const leftX = 32
    const rightX = Math.min(leftX + estWidth + gap, 960)
    const [beforeApp, afterApp] = await Promise.all([
      openApp({
        binPath: baseBin,
        args: appArgs(target.options, target.scenario, theme, baseFeatures, {
          titlePrefix: `Before (${rev.slice(0, 7)})`,
          x: leftX,
          y: 48,
        }),
        stateDir: mkdtempSync(join(workDir, "state-before-")),
        steps: options.steps,
      }),
      openApp({
        binPath,
        args: appArgs(target.options, target.scenario, theme, features, {
          titlePrefix: "After",
          x: rightX,
          y: 48,
        }),
        stateDir: mkdtempSync(join(workDir, "state-after-")),
        steps: options.steps,
      }),
    ])
    console.log(
      JSON.stringify({
        mode: "play-diff",
        scenario: target.scenario,
        theme,
        before: { pid: beforeApp.pid, socket: beforeApp.address, rev: rev.slice(0, 8) },
        after: { pid: afterApp.pid, socket: afterApp.address },
      }),
    )
    await Promise.race([beforeApp.exited, afterApp.exited])
    await Promise.allSettled([beforeApp.close(), afterApp.close()])
    return
  }

  const app = await openApp({
    binPath,
    args: appArgs(target.options, target.scenario, theme, features, {
      titlePrefix: options.play ? "试玩" : undefined,
    }),
    stateDir: mkdtempSync(join(workDir, "state-")),
    steps: options.steps,
  })
  console.log(
    JSON.stringify({
      pid: app.pid,
      socket: app.address,
      scenario: target.scenario,
      theme,
      ...(options.play ? { mode: "play" } : {}),
    }),
  )
  await app.exited
}

async function verify(options, binPath, workDir, batchPlan = null) {
  const generatedAt = new Date().toISOString()
  const runId = `${generatedAt.replace(/\D/g, "").slice(0, 14)}-${process.pid}`
  const runDir = join(outDir, "runs", runId)
  const warnings = []
  const targets = batchPlan ? batchPlan.targets : expandTargets(options)
  const concurrency = batchPlan ? batchPlan.concurrency : BATCH_CONCURRENCY
  const needsBefore = targets.some((target) => target.options.diff)
  const before = needsBefore ? createBefore(warnings) : null
  const beforePlans = new Map()
  const beforeResults = new Map()
  const baseBins = new Map()

  if (before) {
    const pendingByBase = new Map()
    for (const target of targets) {
      if (!target.options.diff) continue
      const plan = before.plan(target)
      if (target.options.frames?.length > 0 && !plan.features.includes("render-steps")) {
        warnings.push(`${target.id} 跳过 Before：${plan.source} 不支持动效胶片条`)
        continue
      }
      beforePlans.set(target.id, plan)
      if (!plan.pending) continue
      const key = `${plan.rev}:${plan.hash}`
      if (!pendingByBase.has(key))
        pendingByBase.set(key, { rev: plan.rev, hash: plan.hash, plans: [] })
      pendingByBase.get(key).plans.push(plan)
    }
    for (const { rev, hash, plans } of pendingByBase.values()) {
      const baseBin = buildBase(rev, hash, workDir)
      baseBins.set(`${rev}:${hash}`, baseBin)
      const reusableGroups = new Map()
      const isolated = []
      for (const plan of plans) {
        if (canReuseSession(plan.target, plan.features)) {
          const key = [...plan.features].sort().join(",")
          if (!reusableGroups.has(key))
            reusableGroups.set(key, { features: plan.features, plans: [] })
          reusableGroups.get(key).plans.push(plan)
        } else {
          isolated.push(plan)
        }
      }
      for (const { features, plans: groupPlans } of reusableGroups.values()) {
        log(`截 Before ${groupPlans.map((plan) => plan.target.id).join("、")}`)
        try {
          const captured = await captureBatch({
            binPath: baseBin,
            tasks: groupPlans,
            features,
            workDir,
            warnings,
          })
          for (const [id, result] of captured) beforeResults.set(id, result)
        } catch (error) {
          for (const plan of groupPlans)
            warnings.push(`${plan.target.id} 没有 Before：${error.message}`)
        }
      }
      const isoConcurrency = isolated.every((plan) => plan.features.includes("headless"))
        ? concurrency
        : 1
      await runPool(isolated, isoConcurrency, async (plan) => {
        log(`截 Before ${plan.target.id}`)
        try {
          const result = await captureScenario({
            binPath: baseBin,
            options: plan.target.options,
            scenario: plan.target.scenario,
            features: plan.features,
            workDir,
            dir: plan.dir,
            warnings,
            themeConcurrency: isoConcurrency > 1 ? 1 : THEME_CONCURRENCY,
          })
          beforeResults.set(plan.target.id, result)
        } catch (error) {
          warnings.push(`${plan.target.id} 没有 Before：${error.message}`)
        }
      })
    }
  }

  const afterFeaturesFor = (target) =>
    beforePlans.get(target.id)?.features ?? wantedFeatures(target.options)
  const afterGroups = new Map()
  const afterIsolated = []
  for (const target of targets) {
    const features = afterFeaturesFor(target)
    const dir = join(runDir, target.id, "after")
    if (canReuseSession(target, features)) {
      const key = [
        target.options.scale,
        target.options.lightTheme ?? "",
        target.options.darkTheme ?? "",
        ...[...features].sort(),
      ].join(",")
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
  const afterConcurrency =
    afterIsolated.length > 1 && afterIsolated.every((entry) => entry.features.includes("headless"))
      ? concurrency
      : 1
  await runPool(afterIsolated, afterConcurrency, async ({ target, features, dir }) => {
    log(`截 ${options.baseline ? "baseline" : "After"} ${target.id}`)
    const result = await captureScenario({
      binPath,
      options: target.options,
      scenario: target.scenario,
      features,
      workDir,
      dir,
      warnings,
      themeConcurrency: afterConcurrency > 1 ? 1 : THEME_CONCURRENCY,
    })
    afterResults.set(target.id, result)
  })

  const items = []
  for (const target of targets) {
    const { id, scenario, suffix, titleOverride } = target
    const targetOptions = target.options
    const features = afterFeaturesFor(target)
    const { shots, title } = afterResults.get(id)
    const scaled = features.includes("scale")
    const item = {
      id,
      title: titleOverride ?? `${title}${suffix}`,
      scale: scaled ? targetOptions.scale : 1,
      after: describeShots(shots),
    }

    const plan = beforePlans.get(id)
    const previousShots = plan?.shots ?? beforeResults.get(id)?.shots
    if (previousShots) {
      const copies = shotsIn(join(runDir, id, "before"), targetOptions.themes)
      mkdirSync(join(runDir, id, "before"), { recursive: true })
      for (const theme of targetOptions.themes) copyFileSync(previousShots[theme], copies[theme])
      item.before = describeShots(copies)
      item.beforeSource = plan.source
      for (const theme of targetOptions.themes) {
        const [a, b] = [item.before[theme], item.after[theme]]
        b.identical = readFileSync(a.path).equals(readFileSync(b.path))
        if (a.width !== b.width || a.height !== b.height)
          warnings.push(
            `${id} ${theme} 尺寸不同：Before ${a.width}x${a.height}，After ${b.width}x${b.height}`,
          )
      }
    }
    if (options.baseline) {
      const dir = join(
        outDir,
        "baseline",
        captureKey(targetOptions, scenario, wantedFeatures(targetOptions)),
      )
      const saved = shotsIn(dir, targetOptions.themes)
      rmSync(dir, { recursive: true, force: true })
      mkdirSync(dir, { recursive: true })
      for (const theme of targetOptions.themes) copyFileSync(shots[theme], saved[theme])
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
    title: batchPlan?.title ?? `Piggy ${options.scenarios.join("、")}`,
    generatedAt,
    items: items.map((item, idx) => ({
      id: item.id,
      title: item.title,
      scale: item.scale,
      subtitle:
        [
          targets[idx].options.session,
          targets[idx].options.frames?.length
            ? `动效 ${targets[idx].options.frames.map((ms) => `${ms}ms`).join("→")}`
            : null,
          item.beforeSource,
        ]
          .filter(Boolean)
          .join(" · ") || undefined,
      playCommand: buildPlayCommand(targets[idx]),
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
  if (options.live) {
    if (!reviewHtml)
      throw new Error("--live 需要生成 review.html，请确认全局 render-review.mjs 可用")
    const beforeSources = new Map()
    for (const target of targets) {
      const plan = beforePlans.get(target.id)
      if (!plan?.rev || !plan?.hash) continue
      const key = `${plan.rev}:${plan.hash}`
      let baseBin = baseBins.get(key)
      if (!baseBin && plan.supportsLive) {
        baseBin = buildBase(plan.rev, plan.hash, workDir)
        baseBins.set(key, baseBin)
      }
      beforeSources.set(target.id, {
        binPath: baseBin ?? null,
        rev: plan.rev,
        supportsLive: Boolean(plan.supportsLive),
        reason: plan.supportsLive
          ? null
          : `${plan.rev.slice(0, 8)} 尚不支持 -live，左侧显示 Before 静态图，右侧实时交互`,
      })
    }
    let activeNativeApps = []
    const closeNativeApps = async () => {
      const prev = activeNativeApps
      activeNativeApps = []
      await Promise.allSettled(prev.map((app) => app.close()))
    }
    const onPlayNative = async (target, theme) => {
      await closeNativeApps()
      const playOpts = { ...target.options, play: true }
      const playFeatures = wantedFeatures(playOpts)
      const beforeInfo = beforeSources.get(target.id)
      const estWidth = playOpts.width > 0 ? playOpts.width : playOpts.bare ? 960 : 1160
      if (beforeInfo?.rev && playOpts.diff) {
        const key = `${beforeInfo.rev}:${beforePlans.get(target.id).hash}`
        const baseBin =
          baseBins.get(key) ?? buildBase(beforeInfo.rev, beforePlans.get(target.id).hash, workDir)
        baseBins.set(key, baseBin)
        const baseSupported = supportedFeatures(
          git("show", `${beforeInfo.rev}:apps/desktop/cmd/designlab/main.go`),
        )
        const baseFeatures = playFeatures.filter((name) => baseSupported.includes(name))
        activeNativeApps = await Promise.all([
          openApp({
            binPath: baseBin,
            args: appArgs(playOpts, target.scenario, theme, baseFeatures, {
              titlePrefix: `Before (${beforeInfo.rev.slice(0, 7)})`,
              x: 32,
              y: 48,
            }),
            stateDir: mkdtempSync(join(workDir, "native-before-")),
            steps: target.options.steps ?? [],
          }),
          openApp({
            binPath,
            args: appArgs(playOpts, target.scenario, theme, playFeatures, {
              titlePrefix: "After",
              x: Math.min(32 + estWidth + 24, 960),
              y: 48,
            }),
            stateDir: mkdtempSync(join(workDir, "native-after-")),
            steps: target.options.steps ?? [],
          }),
        ])
      } else {
        activeNativeApps = [
          await openApp({
            binPath,
            args: appArgs(playOpts, target.scenario, theme, playFeatures, { titlePrefix: "试玩" }),
            stateDir: mkdtempSync(join(workDir, "native-after-")),
            steps: target.options.steps ?? [],
          }),
        ]
      }
    }

    const live = await startLiveServer({
      reviewHtmlPath: reviewHtml,
      targets,
      afterBin: binPath,
      beforeSources,
      workDir,
      onPlayNative,
    })
    console.log(
      JSON.stringify(
        { liveUrl: live.url, runDir, reviewHtml, manifestPath, warnings, items },
        null,
        2,
      ),
    )
    log(`Live Review 已启动：${live.url}（按 Ctrl+C 结束）`)
    if (!options.noOpen) openInBrowser(live.url)
    await new Promise((resolve) => {
      const done = async () => {
        await closeNativeApps()
        await live.close()
        resolve()
      }
      process.once("SIGINT", done)
      process.once("SIGTERM", done)
      process.once("SIGHUP", done)
      process.once("SIGBREAK", done)
    })
    return
  }

  console.log(JSON.stringify({ runDir, reviewHtml, manifestPath, warnings, items }, null, 2))
}

async function main() {
  const options = parseOptions(process.argv.slice(2))
  if (options.help) {
    console.log(HELP)
    return
  }
  let batchPlan = null
  if (options.batch) {
    batchPlan = expandBatchPlan(JSON.parse(readFileSync(resolve(options.batch), "utf8")), options)
  } else if (options.changed) {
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
    process.once(signal, () => {
      if (!options.live) process.exit(options.keepOpen || options.play ? 0 : 130)
    })

  const binPath = buildCurrent(workDir)
  await (options.keepOpen || options.play
    ? keepOpen(options, binPath, workDir)
    : verify(options, binPath, workDir, batchPlan))
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  try {
    await main()
  } catch (error) {
    console.error(error.message)
    process.exitCode = 1
  }
}
