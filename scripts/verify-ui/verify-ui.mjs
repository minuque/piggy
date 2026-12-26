import { createHash } from "node:crypto"
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  renameSync,
  rmSync,
  writeFileSync,
} from "node:fs"
import { join, relative, resolve } from "node:path"
import { pathToFileURL } from "node:url"
import { parseArgs } from "node:util"

import { run } from "../run.mjs"
import { killAllApps, openApp } from "./app.mjs"
import { renderReviewHtml } from "./review-html.mjs"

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
  ...Object.keys(SCHEME_FLAGS),
]
const THEME_CONCURRENCY = 2
const STEPS = ["press", "click-text", "wait-text"]
const HELP = `用法: pnpm verify:ui [选项]

  --scenario <key>      场景，逗号分隔或重复传入，默认 full
  --session <id>        工作台打开的会话
  --themes <list>       默认 light,dark
  --light-theme <id>    浅色主题，默认 piggy-light
  --dark-theme <id>     深色主题，默认 piggy-dark
  --size <WxH>          逗号分隔或重复传入，默认 1440x900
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

export function parseOptions(argv) {
  const text = { type: "string" }
  const flag = { type: "boolean", default: false }
  const many = { type: "string", multiple: true }
  const { values, tokens } = parseArgs({
    args: argv[0] === "--" ? argv.slice(1) : argv,
    tokens: true,
    options: {
      scenario: many,
      session: text,
      themes: { type: "string", default: "light,dark" },
      size: many,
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
  const sizes = parseSizes(values.size ?? ["1440x900"])
  const scale = Number(choices(values.scale, ["1", "2", "3", "4"], "scale")[0])
  const scenarios = [
    ...new Set((values.scenario ?? ["full"]).flatMap((item) => item.split(",")).filter(Boolean)),
  ]

  if (scenarios.length === 0) throw new Error("--scenario 不能为空")
  if (values.update) choices(values.update, ["none", "available", "installed"], "update")
  if (values.base && !values.diff) throw new Error("--base 要和 --diff 一起用")
  if ([values.baseline, values.diff, values["keep-open"]].filter(Boolean).length > 1)
    throw new Error("--baseline、--diff、--keep-open 只能选一个")
  if (values["keep-open"] && scenarios.length > 1) throw new Error("--keep-open 只能打开一个场景")
  if (values["keep-open"] && sizes.length > 1) throw new Error("--keep-open 只能用一个尺寸")

  return {
    scenarios,
    session: values.session,
    themes: choices(values.themes, ["light", "dark"], "themes"),
    sizes,
    ...sizes[0],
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
  return FEATURES.filter(
    (name) =>
      (!["headless", "scale"].includes(name) || !(visible || keepOpen)) &&
      (!(name in SCHEME_FLAGS) || options[SCHEME_FLAGS[name]]),
  )
}

export function expandTargets(options) {
  const { scenarios, sizes } = options
  return scenarios.flatMap((scenario) =>
    sizes.map(({ width, height }) => ({
      id: sizes.length > 1 ? `${scenario}@${width}x${height}` : scenario,
      suffix: sizes.length > 1 ? ` (${width}×${height})` : "",
      scenario,
      options: { ...options, width, height },
    })),
  )
}

export function appArgs(options, scenario, theme, features) {
  const args = ["-scenario", scenario, "-theme", theme]
  if (options.session) args.push("-session", options.session)
  if (options.update) args.push("-update", options.update)
  for (const [name, key] of Object.entries(SCHEME_FLAGS)) {
    if (features.includes(name) && options[key]) args.push(`-${name}`, options[key])
  }
  if (features.includes("width")) args.push("-width", String(options.width))
  if (features.includes("height")) args.push("-height", String(options.height))
  if (features.includes("scale")) args.push("-scale", String(options.scale))
  if (features.includes("freeze-time")) args.push("-freeze-time")
  if (features.includes("no-state")) args.push("-no-state")
  if (features.includes("headless")) args.push("-headless")
  return args
}

export function captureKey(options, scenario, features, platform = process.platform) {
  const { session, width, height, scale, update, steps } = options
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
        steps.map(({ action, value }) => [action, value]),
        [...features].sort(),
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

const log = (message) => process.stderr.write(`${message}\n`)
const git = (...args) => run("git", args, { cwd: root, capture: true }).trim()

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
    const missing = wanted.filter((name) => name !== "headless" && !features.includes(name))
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

  return async ({ id, scenario, options }) => {
    const baselineDir = join(outDir, "baseline", captureKey(options, scenario, wanted))
    const baseline = shotsIn(baselineDir, options.themes)
    const metaFile = join(baselineDir, "meta.json")
    if (!options.base && complete(baseline) && existsSync(metaFile)) {
      const meta = JSON.parse(readFileSync(metaFile, "utf8"))
      if (baselineMatchesHead(meta, currentHead())) {
        return {
          shots: baseline,
          features: wanted,
          source: `baseline ${meta.head.slice(0, 8)} ${meta.createdAt}`,
        }
      }
    }

    const { rev, hash, features } = resolveBase()
    const source = `commit ${rev.slice(0, 8)}`
    const dir = join(outDir, "cache/before", hash, captureKey(options, scenario, features))
    const cached = shotsIn(dir, options.themes)
    if (complete(cached)) return { shots: cached, features, source: `${source}（缓存）` }

    const binPath = buildBase(rev, hash, workDir)
    log(`截 Before ${id}`)
    try {
      const { shots } = await captureScenario({
        binPath,
        options,
        scenario,
        features,
        workDir,
        dir,
        warnings,
      })
      return { shots, features, source }
    } catch (error) {
      warnings.push(`${id} 没有 Before：${error.message}`)
      return { features }
    }
  }
}

function describeShots(shots) {
  return Object.fromEntries(
    Object.entries(shots).map(([theme, path]) => [theme, { path, ...pngSize(readFileSync(path)) }]),
  )
}

async function keepOpen(options, binPath, workDir) {
  const [scenario] = options.scenarios
  const [theme] = options.themes
  const app = await openApp({
    binPath,
    args: appArgs(options, scenario, theme, wantedFeatures(options)),
    stateDir: mkdtempSync(join(workDir, "state-")),
    steps: options.steps,
  })
  console.log(JSON.stringify({ pid: app.pid, socket: app.address, scenario, theme }))
  await app.exited
}

async function verify(options, binPath, workDir) {
  const generatedAt = new Date().toISOString()
  const runId = `${generatedAt.replace(/\D/g, "").slice(0, 14)}-${process.pid}`
  const runDir = join(outDir, "runs", runId)
  const warnings = []
  const before = options.diff ? createBefore(options, workDir, warnings) : null
  const items = []
  const wanted = wantedFeatures(options)

  for (const target of expandTargets(options)) {
    const { id, scenario, suffix } = target
    const previous = await before?.(target)
    const itemDir = join(runDir, id)
    log(`截 ${options.baseline ? "baseline" : "After"} ${id}`)
    const { shots, title } = await captureScenario({
      binPath,
      options: target.options,
      scenario,
      features: previous?.features ?? wanted,
      workDir,
      dir: join(itemDir, "after"),
      warnings,
    })
    const scaled = (previous?.features ?? wanted).includes("scale")
    const item = {
      id,
      title: `${title}${suffix}`,
      scale: scaled ? options.scale : 1,
      after: describeShots(shots),
    }

    if (previous?.shots) {
      const copies = shotsIn(join(itemDir, "before"), options.themes)
      mkdirSync(join(itemDir, "before"), { recursive: true })
      for (const theme of options.themes) copyFileSync(previous.shots[theme], copies[theme])
      item.before = describeShots(copies)
      item.beforeSource = previous.source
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
  const reviewHtml = options.review ? join(runDir, "review.html") : null
  writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`)
  if (reviewHtml) writeFileSync(reviewHtml, renderReviewHtml(manifest, { baseDir: runDir }))
  console.log(JSON.stringify({ runDir, reviewHtml, manifestPath, warnings, items }, null, 2))
}

async function main() {
  const options = parseOptions(process.argv.slice(2))
  if (options.help) {
    console.log(HELP)
    return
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

  const binPath = join(workDir, `designlab${exe}`)
  log("编译 designlab")
  buildLab(desktopDir, binPath)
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
