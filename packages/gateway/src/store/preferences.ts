import { watch, type FSWatcher } from "node:fs"
import { mkdir, readFile } from "node:fs/promises"
import { basename, dirname } from "node:path"
import type {
  ProjectIcon,
  UserPreferences,
  UserPreferencesPatch,
  UserRailLayout,
  UserRailSection,
} from "@piggy/protocol"
import { canonicalizePath } from "../infra/directory.js"
import { piggyHomeFile, writeJsonAtomic } from "../infra/piggy-file.js"

const DEBOUNCE_MS = 80
const THEME_MODES = ["auto", "light", "dark"] as const
const PALETTES = [
  "piggy",
  "catppuccin",
  "rose-pine",
  "solarized",
  "gruvbox",
  "nord",
  "tokyo-night",
  "dracula",
] as const
const CODE_THEMES = [
  "github",
  "catppuccin",
  "rose-pine",
  "solarized",
  "gruvbox",
  "one",
  "vitesse",
  "everforest",
  "kanagawa",
  "ayu",
  "night-owl",
  "material",
  "vscode",
  "tokyo-night",
] as const
const LOCALES = ["en", "zh-CN"] as const
const SIDEBAR_MODES = ["folders", "inbox"] as const
export const NOTIFY_POSITIONS = [
  "top-left",
  "top-center",
  "top-right",
  "bottom-left",
  "bottom-center",
  "bottom-right",
] as const
export const NOTIFY_SOUNDS = [
  "none",
  "zeron-done",
  "zeron-request",
  "zeron-attention",
  "qq-classic",
  "qq-modern",
  "wechat",
  "chime",
  "rise",
  "error-low",
] as const
export const NOTIFY_VOLUMES = Array.from({ length: 21 }, (_, index) => index * 5)
export const CHAT_MAX_WIDTHS = [0, ...Array.from({ length: 11 }, (_, index) => 640 + index * 64)]
export const UI_SIZES = [12, 13, 14, 15, 16] as const
export const MARKDOWN_SIZES = [12, 13, 14, 15, 16, 17, 18, 19, 20] as const
export const MARKDOWN_LINE_HEIGHTS = [1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 2] as const
export const CODE_SIZES = [10, 11, 12, 13, 14, 15, 16] as const
export const CONTRASTS = Array.from({ length: 31 }, (_, index) => 50 + index * 5)
export const RAIL_SECTIONS = ["environment", "git", "context", "tasks"] as const
export const DEFAULT_PREFERENCES: UserPreferences = {
  theme: "auto",
  palette: "piggy",
  codeTheme: "github",
  uiFont: "Geist",
  uiSize: 14,
  markdownFont: "Geist Mono",
  markdownSize: 14,
  markdownLineHeight: 1.6,
  codeFont: "Geist Mono",
  codeSize: 13,
  contrast: 100,
  locale: "zh-CN",
  chatMaxWidth: 832,
  notify: true,
  notifyComplete: true,
  notifyInput: true,
  notifyError: true,
  notifySound: true,
  notifyVolume: 70,
  notifyCompleteSound: "zeron-done",
  notifyInputSound: "zeron-request",
  notifyErrorSound: "zeron-attention",
  notifySessionPosition: "top-right",
  notifyToastPosition: "top-center",
  composerRichText: true,
  glass: true,
  userName: "",
  userAvatar: "",
  onboarded: false,
  clickSound: true,
  favoriteModels: [],
  railLayout: { closed: [], hidden: [] },
  sidebarMode: "folders",
  sidebarWorkingShelf: true,
  showMetrics: false,
  projectIcons: {},
  pinnedProjects: [],
  sidebarProjectFilter: [],
}

export class PreferencesError extends Error {}

export class PreferencesCorruptedError extends Error {
  constructor(message = "preferences.json 无法解析，拒绝覆写") {
    super(message)
  }
}

type Loaded =
  | { state: "missing" }
  | { state: "corrupt" }
  | { state: "ok"; raw: Record<string, unknown> }

function oneOf<T extends string>(value: unknown, allowed: readonly T[], fallback: T): T {
  return allowed.includes(value as T) ? (value as T) : fallback
}

function requiredOneOf<T extends string>(field: string, value: unknown, allowed: readonly T[]): T {
  if (!allowed.includes(value as T)) throw new PreferencesError(`${field} 取值不合法`)
  return value as T
}

function text(value: unknown, fallback: string): string {
  return typeof value === "string" ? value : fallback
}

function flag(value: unknown, fallback: boolean): boolean {
  return typeof value === "boolean" ? value : fallback
}

const AVATAR_MAX = 256 * 1024
const AVATAR_PATTERN = /^data:image\/(?:png|jpeg|webp);base64,[A-Za-z0-9+/]+={0,2}$/
const PROJECT_ICON_IMAGE_MAX = 128 * 1024
const PROJECT_ICON_IMAGE_PATTERN =
  /^data:image\/(?:png|jpeg|webp|svg\+xml);base64,[A-Za-z0-9+/]+={0,2}$/
const PROJECT_ICON_GLYPH_PATTERN = /^[a-z0-9-]{1,32}$/
const PROJECT_ICON_COLOR_PATTERN = /^#[0-9a-fA-F]{6}$/

function avatar(value: unknown): string | undefined {
  if (value === "") return ""
  return typeof value === "string" && value.length <= AVATAR_MAX && AVATAR_PATTERN.test(value)
    ? value
    : undefined
}

function normalizeProjectIcon(value: unknown): ProjectIcon | undefined {
  if (!value || typeof value !== "object" || Array.isArray(value)) return undefined
  const raw = value as Record<string, unknown>

  if (raw.kind === "glyph") {
    if (
      typeof raw.glyph === "string" &&
      PROJECT_ICON_GLYPH_PATTERN.test(raw.glyph) &&
      typeof raw.color === "string" &&
      PROJECT_ICON_COLOR_PATTERN.test(raw.color)
    ) {
      return { kind: "glyph", glyph: raw.glyph, color: raw.color }
    }

    return undefined
  }

  if (raw.kind === "emoji") {
    const emoji = typeof raw.emoji === "string" ? raw.emoji.trim() : ""

    if (emoji.length > 0 && emoji.length <= 16) return { kind: "emoji", emoji }
    return undefined
  }

  if (raw.kind === "image") {
    if (
      typeof raw.dataUrl === "string" &&
      raw.dataUrl.length <= PROJECT_ICON_IMAGE_MAX &&
      PROJECT_ICON_IMAGE_PATTERN.test(raw.dataUrl)
    ) {
      return { kind: "image", dataUrl: raw.dataUrl }
    }

    return undefined
  }

  return undefined
}

function normalizeProjectIcons(value: unknown): Record<string, ProjectIcon> {
  if (!value || typeof value !== "object" || Array.isArray(value)) return {}
  const out: Record<string, ProjectIcon> = {}

  for (const [rawKey, entry] of Object.entries(value as Record<string, unknown>)) {
    const trimmed = rawKey.trim()

    if (!trimmed) continue
    const icon = normalizeProjectIcon(entry)

    if (!icon) continue
    out[canonicalizePath(trimmed)] = icon
  }

  return out
}

function requiredProjectIcons(value: unknown): Record<string, ProjectIcon> {
  if (!value || typeof value !== "object" || Array.isArray(value))
    throw new PreferencesError("projectIcons 必须是对象")
  const out: Record<string, ProjectIcon> = {}

  for (const [rawKey, entry] of Object.entries(value as Record<string, unknown>)) {
    const trimmed = rawKey.trim()

    if (!trimmed) throw new PreferencesError("projectIcons 路径不能为空")
    const icon = normalizeProjectIcon(entry)

    if (!icon) throw new PreferencesError("projectIcons 图标定义不合法")
    out[canonicalizePath(trimmed)] = icon
  }

  return out
}

function normalizeProjectPaths(value: unknown): string[] {
  if (!Array.isArray(value)) return []
  const seen = new Set<string>()
  const out: string[] = []

  for (const item of value) {
    if (typeof item !== "string") continue
    const trimmed = item.trim()

    if (!trimmed) continue
    const key = canonicalizePath(trimmed)

    if (seen.has(key)) continue
    seen.add(key)
    out.push(key)
  }

  return out
}

function requiredProjectPaths(field: string, value: unknown): string[] {
  if (!Array.isArray(value) || value.some((item) => typeof item !== "string"))
    throw new PreferencesError(`${field} 必须是字符串数组`)
  return normalizeProjectPaths(value)
}

function modelKeys(value: unknown): string[] {
  if (!Array.isArray(value)) return []
  return [
    ...new Set(
      value.filter((item): item is string => typeof item === "string" && item.includes("/")),
    ),
  ]
}

function railSections(value: unknown): UserRailSection[] {
  if (!Array.isArray(value)) return []
  return [
    ...new Set(
      value.filter((item): item is UserRailSection =>
        RAIL_SECTIONS.includes(item as UserRailSection),
      ),
    ),
  ]
}

function railLayout(value: unknown): UserRailLayout {
  const raw = typeof value === "object" && value !== null ? (value as Partial<UserRailLayout>) : {}
  return { closed: railSections(raw.closed), hidden: railSections(raw.hidden) }
}

const FIRST_RUN = { onboarded: false }

function normalizeLineHeight(value: unknown): number | undefined {
  if (typeof value !== "number" || !Number.isFinite(value)) return undefined
  const rounded = Math.round(value * 10) / 10
  return MARKDOWN_LINE_HEIGHTS.find((item) => item === rounded)
}

function normalizeNotifyPositions(
  sessionValue: unknown,
  toastValue: unknown,
): {
  notifySessionPosition: UserPreferences["notifySessionPosition"]
  notifyToastPosition: UserPreferences["notifyToastPosition"]
} {
  const sessionPos = oneOf(
    sessionValue,
    NOTIFY_POSITIONS,
    DEFAULT_PREFERENCES.notifySessionPosition,
  )
  let toastPos = oneOf(toastValue, NOTIFY_POSITIONS, DEFAULT_PREFERENCES.notifyToastPosition)

  if (toastPos === sessionPos) {
    toastPos =
      sessionPos === DEFAULT_PREFERENCES.notifyToastPosition
        ? DEFAULT_PREFERENCES.notifySessionPosition
        : DEFAULT_PREFERENCES.notifyToastPosition
  }

  return { notifySessionPosition: sessionPos, notifyToastPosition: toastPos }
}

function normalizePreferences(raw: Record<string, unknown>): UserPreferences {
  const uiSize = UI_SIZES.find((size) => size === raw.uiSize)
  const markdownSize = MARKDOWN_SIZES.find((size) => size === raw.markdownSize)
  const markdownLineHeight = normalizeLineHeight(raw.markdownLineHeight)
  const codeSize = CODE_SIZES.find((size) => size === raw.codeSize)
  const contrast = CONTRASTS.find((value) => value === raw.contrast)
  const notifyVolume = NOTIFY_VOLUMES.find((value) => value === raw.notifyVolume)
  const notifyPositions = normalizeNotifyPositions(
    raw.notifySessionPosition,
    raw.notifyToastPosition,
  )
  return {
    theme: oneOf(raw.theme, THEME_MODES, DEFAULT_PREFERENCES.theme),
    palette: oneOf(raw.palette, PALETTES, DEFAULT_PREFERENCES.palette),
    codeTheme: oneOf(raw.codeTheme, CODE_THEMES, DEFAULT_PREFERENCES.codeTheme),
    uiFont: text(raw.uiFont, DEFAULT_PREFERENCES.uiFont),
    uiSize: uiSize ?? DEFAULT_PREFERENCES.uiSize,
    markdownFont: text(raw.markdownFont, DEFAULT_PREFERENCES.markdownFont),
    markdownSize: markdownSize ?? DEFAULT_PREFERENCES.markdownSize,
    markdownLineHeight: markdownLineHeight ?? DEFAULT_PREFERENCES.markdownLineHeight,
    codeFont: text(raw.codeFont, DEFAULT_PREFERENCES.codeFont),
    codeSize: codeSize ?? DEFAULT_PREFERENCES.codeSize,
    contrast: contrast ?? DEFAULT_PREFERENCES.contrast,
    locale: oneOf(raw.locale, LOCALES, DEFAULT_PREFERENCES.locale),
    chatMaxWidth:
      CHAT_MAX_WIDTHS.find((width) => width === raw.chatMaxWidth) ??
      DEFAULT_PREFERENCES.chatMaxWidth,
    notify: flag(raw.notify, DEFAULT_PREFERENCES.notify),
    notifyComplete: flag(raw.notifyComplete, DEFAULT_PREFERENCES.notifyComplete),
    notifyInput: flag(raw.notifyInput, DEFAULT_PREFERENCES.notifyInput),
    notifyError: flag(raw.notifyError, DEFAULT_PREFERENCES.notifyError),
    notifySound: flag(raw.notifySound, DEFAULT_PREFERENCES.notifySound),
    notifyVolume: notifyVolume ?? DEFAULT_PREFERENCES.notifyVolume,
    notifyCompleteSound: oneOf(
      raw.notifyCompleteSound,
      NOTIFY_SOUNDS,
      DEFAULT_PREFERENCES.notifyCompleteSound,
    ),
    notifyInputSound: oneOf(
      raw.notifyInputSound,
      NOTIFY_SOUNDS,
      DEFAULT_PREFERENCES.notifyInputSound,
    ),
    notifyErrorSound: oneOf(
      raw.notifyErrorSound,
      NOTIFY_SOUNDS,
      DEFAULT_PREFERENCES.notifyErrorSound,
    ),
    notifySessionPosition: notifyPositions.notifySessionPosition,
    notifyToastPosition: notifyPositions.notifyToastPosition,
    composerRichText: flag(raw.composerRichText, DEFAULT_PREFERENCES.composerRichText),
    glass: flag(raw.glass, DEFAULT_PREFERENCES.glass),
    userName: text(raw.userName, DEFAULT_PREFERENCES.userName),
    userAvatar: avatar(raw.userAvatar) ?? DEFAULT_PREFERENCES.userAvatar,
    onboarded: flag(raw.onboarded, true),
    clickSound: flag(raw.clickSound, DEFAULT_PREFERENCES.clickSound),
    favoriteModels: modelKeys(raw.favoriteModels),
    railLayout: railLayout(raw.railLayout),
    sidebarMode: oneOf(raw.sidebarMode, SIDEBAR_MODES, DEFAULT_PREFERENCES.sidebarMode),
    sidebarWorkingShelf: flag(raw.sidebarWorkingShelf, DEFAULT_PREFERENCES.sidebarWorkingShelf),
    showMetrics: flag(raw.showMetrics, DEFAULT_PREFERENCES.showMetrics),
    projectIcons: normalizeProjectIcons(raw.projectIcons),
    pinnedProjects: normalizeProjectPaths(raw.pinnedProjects),
    sidebarProjectFilter: normalizeProjectPaths(raw.sidebarProjectFilter),
  }
}

function patchEntry(input: Record<string, unknown>, key: string): boolean {
  return Object.hasOwn(input, key)
}

function pickPatch(input: Record<string, unknown>): UserPreferencesPatch {
  const patch: UserPreferencesPatch = {}
  const unknown = Object.keys(input).filter((key) => !Object.hasOwn(DEFAULT_PREFERENCES, key))

  if (unknown.length > 0) throw new PreferencesError(`未知偏好字段：${unknown.join(", ")}`)

  if (patchEntry(input, "theme")) patch.theme = requiredOneOf("theme", input.theme, THEME_MODES)

  if (patchEntry(input, "palette"))
    patch.palette = requiredOneOf("palette", input.palette, PALETTES)

  if (patchEntry(input, "codeTheme"))
    patch.codeTheme = requiredOneOf("codeTheme", input.codeTheme, CODE_THEMES)

  if (patchEntry(input, "uiFont")) patch.uiFont = requiredText("uiFont", input.uiFont)

  if (patchEntry(input, "uiSize")) {
    const size = UI_SIZES.find((item) => item === input.uiSize)

    if (size === undefined) throw new PreferencesError("uiSize 取值不合法")
    patch.uiSize = size
  }

  if (patchEntry(input, "markdownFont"))
    patch.markdownFont = requiredText("markdownFont", input.markdownFont)

  if (patchEntry(input, "markdownSize")) {
    const size = MARKDOWN_SIZES.find((item) => item === input.markdownSize)

    if (size === undefined) throw new PreferencesError("markdownSize 取值不合法")
    patch.markdownSize = size
  }

  if (patchEntry(input, "markdownLineHeight")) {
    const lineHeight = normalizeLineHeight(input.markdownLineHeight)

    if (lineHeight === undefined) throw new PreferencesError("markdownLineHeight 取值不合法")
    patch.markdownLineHeight = lineHeight
  }

  if (patchEntry(input, "codeFont")) patch.codeFont = requiredText("codeFont", input.codeFont)

  if (patchEntry(input, "codeSize")) {
    const size = CODE_SIZES.find((item) => item === input.codeSize)

    if (size === undefined) throw new PreferencesError("codeSize 取值不合法")
    patch.codeSize = size
  }

  if (patchEntry(input, "contrast")) {
    const contrast = CONTRASTS.find((item) => item === input.contrast)

    if (contrast === undefined) throw new PreferencesError("contrast 取值不合法")
    patch.contrast = contrast
  }

  if (patchEntry(input, "locale")) patch.locale = requiredOneOf("locale", input.locale, LOCALES)

  if (patchEntry(input, "chatMaxWidth")) {
    const width = CHAT_MAX_WIDTHS.find((item) => item === input.chatMaxWidth)

    if (width === undefined) throw new PreferencesError("chatMaxWidth 取值不合法")
    patch.chatMaxWidth = width
  }

  if (patchEntry(input, "notify")) patch.notify = requiredFlag("notify", input.notify)

  if (patchEntry(input, "notifyComplete"))
    patch.notifyComplete = requiredFlag("notifyComplete", input.notifyComplete)

  if (patchEntry(input, "notifyInput"))
    patch.notifyInput = requiredFlag("notifyInput", input.notifyInput)

  if (patchEntry(input, "notifyError"))
    patch.notifyError = requiredFlag("notifyError", input.notifyError)

  if (patchEntry(input, "notifySound"))
    patch.notifySound = requiredFlag("notifySound", input.notifySound)

  if (patchEntry(input, "notifyVolume")) {
    const volume = NOTIFY_VOLUMES.find((item) => item === input.notifyVolume)

    if (volume === undefined) throw new PreferencesError("notifyVolume 取值不合法")
    patch.notifyVolume = volume
  }

  if (patchEntry(input, "notifyCompleteSound"))
    patch.notifyCompleteSound = requiredOneOf(
      "notifyCompleteSound",
      input.notifyCompleteSound,
      NOTIFY_SOUNDS,
    )

  if (patchEntry(input, "notifyInputSound"))
    patch.notifyInputSound = requiredOneOf(
      "notifyInputSound",
      input.notifyInputSound,
      NOTIFY_SOUNDS,
    )

  if (patchEntry(input, "notifyErrorSound"))
    patch.notifyErrorSound = requiredOneOf(
      "notifyErrorSound",
      input.notifyErrorSound,
      NOTIFY_SOUNDS,
    )

  if (patchEntry(input, "notifySessionPosition"))
    patch.notifySessionPosition = requiredOneOf(
      "notifySessionPosition",
      input.notifySessionPosition,
      NOTIFY_POSITIONS,
    )

  if (patchEntry(input, "notifyToastPosition"))
    patch.notifyToastPosition = requiredOneOf(
      "notifyToastPosition",
      input.notifyToastPosition,
      NOTIFY_POSITIONS,
    )

  if (patchEntry(input, "composerRichText"))
    patch.composerRichText = requiredFlag("composerRichText", input.composerRichText)
  if (patchEntry(input, "glass")) patch.glass = requiredFlag("glass", input.glass)

  if (patchEntry(input, "userName"))
    patch.userName = requiredText("userName", input.userName).trim()

  if (patchEntry(input, "userAvatar")) {
    const value = avatar(input.userAvatar)

    if (value === undefined)
      throw new PreferencesError("userAvatar 必须是空串或不超过 256KB 的图片 data URL")
    patch.userAvatar = value
  }

  if (patchEntry(input, "onboarded")) patch.onboarded = requiredFlag("onboarded", input.onboarded)

  if (patchEntry(input, "clickSound"))
    patch.clickSound = requiredFlag("clickSound", input.clickSound)

  if (patchEntry(input, "favoriteModels")) {
    if (
      !Array.isArray(input.favoriteModels) ||
      input.favoriteModels.some((item) => typeof item !== "string")
    )
      throw new PreferencesError("favoriteModels 必须是字符串数组")
    patch.favoriteModels = modelKeys(input.favoriteModels)
  }

  if (patchEntry(input, "railLayout")) patch.railLayout = requiredRailLayout(input.railLayout)

  if (patchEntry(input, "sidebarMode"))
    patch.sidebarMode = requiredOneOf("sidebarMode", input.sidebarMode, SIDEBAR_MODES)

  if (patchEntry(input, "sidebarWorkingShelf"))
    patch.sidebarWorkingShelf = requiredFlag("sidebarWorkingShelf", input.sidebarWorkingShelf)

  if (patchEntry(input, "showMetrics"))
    patch.showMetrics = requiredFlag("showMetrics", input.showMetrics)

  if (patchEntry(input, "projectIcons"))
    patch.projectIcons = requiredProjectIcons(input.projectIcons)

  if (patchEntry(input, "pinnedProjects"))
    patch.pinnedProjects = requiredProjectPaths("pinnedProjects", input.pinnedProjects)

  if (patchEntry(input, "sidebarProjectFilter"))
    patch.sidebarProjectFilter = requiredProjectPaths(
      "sidebarProjectFilter",
      input.sidebarProjectFilter,
    )
  return patch
}

function requiredText(field: string, value: unknown): string {
  if (typeof value !== "string") throw new PreferencesError(`${field} 必须是字符串`)
  return value
}

function requiredFlag(field: string, value: unknown): boolean {
  if (typeof value !== "boolean") throw new PreferencesError(`${field} 必须是布尔值`)
  return value
}

function requiredRailLayout(value: unknown): UserRailLayout {
  const raw = typeof value === "object" && value !== null ? (value as Record<string, unknown>) : {}

  if (!Array.isArray(raw.closed) || !Array.isArray(raw.hidden))
    throw new PreferencesError("railLayout 必须是 { closed, hidden } 数组")

  for (const list of [raw.closed, raw.hidden]) {
    if (list.some((item) => !RAIL_SECTIONS.includes(item as UserRailSection)))
      throw new PreferencesError("railLayout 含未知分区")
  }

  return { closed: railSections(raw.closed), hidden: railSections(raw.hidden) }
}

export function preferencesFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("preferences.json", sessionDir, piggyHome)
}

export class PreferencesStore {
  private queue: Promise<unknown> = Promise.resolve()
  private snapshot: string | undefined
  private watcher: FSWatcher | undefined
  private timer: NodeJS.Timeout | undefined
  private onChange: ((preferences: UserPreferences) => void) | undefined
  private attaching: Promise<void> | undefined
  private closed = true

  constructor(readonly path: string) {}

  async read(): Promise<{ preferences: UserPreferences; exists: boolean }> {
    const loaded = await this.load().catch((error): Loaded => {
      console.error("preferences read failed:", error)
      return { state: "missing" }
    })

    if (loaded.state === "missing")
      return { preferences: normalizePreferences(FIRST_RUN), exists: false }

    if (loaded.state === "corrupt") {
      console.error("preferences.json 无法解析，回退默认值")
      return { preferences: normalizePreferences({}), exists: true }
    }

    return { preferences: normalizePreferences(loaded.raw), exists: true }
  }

  patch(input: Record<string, unknown>): Promise<UserPreferences> {
    const run = this.queue.then(async () => {
      const change = pickPatch(input)

      if (Object.keys(change).length === 0) return (await this.read()).preferences

      const loaded = await this.load()

      if (loaded.state === "corrupt") throw new PreferencesCorruptedError()
      const currentRaw = loaded.state === "ok" ? loaded.raw : FIRST_RUN
      const currentNormalized = normalizePreferences(currentRaw)
      const nextSessionPosition =
        change.notifySessionPosition ?? currentNormalized.notifySessionPosition
      const nextToastPosition = change.notifyToastPosition ?? currentNormalized.notifyToastPosition

      if (nextSessionPosition === nextToastPosition) {
        throw new PreferencesError("会话通知位置与普通提醒位置不能相同")
      }
      const merged = { ...currentRaw, ...change }

      await this.write(merged)
      return this.commit(normalizePreferences(merged))
    })

    this.queue = run.catch(() => undefined)
    return run
  }

  watch(onChange: (preferences: UserPreferences) => void): void {
    this.onChange = onChange
    this.closed = false
    void this.attach()
  }

  close(): void {
    this.closed = true

    if (this.timer) clearTimeout(this.timer)
    this.timer = undefined
    this.onChange = undefined

    if (this.watcher) this.watcher.close()
    this.watcher = undefined
  }

  private async load(): Promise<Loaded> {
    let text: string

    try {
      text = await readFile(this.path, "utf-8")
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code === "ENOENT") return { state: "missing" }
      throw error
    }

    try {
      const parsed: unknown = JSON.parse(text)

      if (!parsed || typeof parsed !== "object" || Array.isArray(parsed))
        return { state: "corrupt" }
      return { state: "ok", raw: parsed as Record<string, unknown> }
    } catch {
      return { state: "corrupt" }
    }
  }

  private async write(config: Record<string, unknown>): Promise<void> {
    await writeJsonAtomic(this.path, config)
    await this.attach()
  }

  private commit(preferences: UserPreferences): UserPreferences {
    const key = JSON.stringify(preferences)

    if (key === this.snapshot) return preferences
    this.snapshot = key
    this.notify(preferences)
    return preferences
  }

  private notify(preferences: UserPreferences): void {
    try {
      this.onChange?.(preferences)
    } catch (error) {
      console.error("preferences listener failed:", error)
    }
  }

  private attach(): Promise<void> {
    if (this.watcher || this.closed) return Promise.resolve()
    this.attaching ??= this.openWatcher().finally(() => {
      this.attaching = undefined
    })
    return this.attaching
  }

  private async openWatcher(): Promise<void> {
    await mkdir(dirname(this.path), { recursive: true }).catch(() => undefined)

    if (this.watcher || this.closed) return

    const name = basename(this.path).toLowerCase()
    const loaded = await this.load().catch(() => undefined)

    if (loaded?.state === "ok" && this.snapshot === undefined)
      this.snapshot = JSON.stringify(normalizePreferences(loaded.raw))

    try {
      const watcher = watch(dirname(this.path), (_event, filename) => {
        if (filename && filename.toString().toLowerCase() !== name) return
        this.schedule()
      })

      watcher.on("error", () => {
        watcher.close()

        if (this.watcher === watcher) this.watcher = undefined
      })
      watcher.unref()
      this.watcher = watcher
    } catch {
      this.watcher = undefined
    }
  }

  private schedule(): void {
    if (this.timer || this.closed) return
    this.timer = setTimeout(() => {
      this.timer = undefined
      void this.flush()
    }, DEBOUNCE_MS)
    this.timer.unref()
  }

  private flush(): Promise<void> {
    const run = this.queue.then(async () => {
      if (this.closed) return
      const loaded = await this.load().catch(() => undefined)

      if (loaded?.state !== "ok") return
      this.commit(normalizePreferences(loaded.raw))
    })

    this.queue = run.catch(() => undefined)
    return run
  }
}
