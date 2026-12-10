import { watch, type FSWatcher } from "node:fs"
import { mkdir, readFile } from "node:fs/promises"
import { basename, dirname } from "node:path"
import {
  KEYBINDING_IDS,
  type KeybindingId,
  type KeybindingsPatch,
  type KeybindingsView,
} from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic } from "./piggy-file.js"

const DEBOUNCE_MS = 80
const KEY_PATTERN =
  /^(?!.*(?:ctrl\+.*ctrl\+|shift\+.*shift\+|alt\+.*alt\+|super\+.*super\+))(?:(?:ctrl|shift|alt|super)\+){0,4}(?:[a-z0-9]|escape|esc|enter|return|tab|space|backspace|delete|insert|clear|home|end|pageUp|pageDown|up|down|left|right|f[1-9]|f1[0-2]|`|-|=|\[|\]|\\|;|'|,|\.|\/|!|@|#|\$|%|\^|&|\*|\(|\)|_|\+|\||~|\{|\}|:|<|>|\?)$/

function useWindowsKeybindings(
  platform: NodeJS.Platform = process.platform,
  env: NodeJS.ProcessEnv = process.env,
): boolean {
  return (
    platform === "win32" ||
    (platform === "linux" && Boolean(env.WSL_DISTRO_NAME || env.WSL_INTEROP))
  )
}

export function keybindingDefaults(
  windows = useWindowsKeybindings(),
): Record<KeybindingId, string[]> {
  return {
    "piggy.search": ["ctrl+k", "super+k"],
    "piggy.session.new": ["ctrl+n", "super+n"],
    "piggy.sidebar.toggle": ["ctrl+b", "super+b"],
    "piggy.settings.toggle": ["ctrl+,", "super+,"],
    "piggy.view.chat": ["ctrl+1", "super+1"],
    "piggy.view.files": ["ctrl+2", "super+2"],
    "piggy.view.git": ["ctrl+3", "super+3"],
    "piggy.terminal.toggle": ["ctrl+`", "super+`"],
    "piggy.browser.toggle": ["shift+ctrl+b", "shift+super+b"],
    "piggy.view.previous": ["ctrl+left"],
    "piggy.view.next": ["ctrl+right"],
    "piggy.session.previousActive": ["ctrl+up"],
    "piggy.session.nextActive": ["ctrl+down"],
    "piggy.interrupt": ["escape"],
    "piggy.model.next": ["ctrl+p"],
    "piggy.model.previous": [windows ? "alt+p" : "shift+ctrl+p"],
    "piggy.thinking.cycle": ["shift+tab"],
  }
}

export class KeybindingsError extends Error {
  constructor(readonly code: "INVALID_REQUEST" | "INVALID_KEYBINDINGS_JSON") {
    super(code)
  }
}

type Loaded =
  | { state: "missing" }
  | { state: "corrupt" }
  | { state: "ok"; raw: Record<string, unknown> }

function isKeybindingId(value: unknown): value is KeybindingId {
  return KEYBINDING_IDS.includes(value as KeybindingId)
}

function keyList(value: unknown): string[] | undefined {
  const list = typeof value === "string" ? [value] : value

  if (!Array.isArray(list)) return undefined
  if (!list.every((key) => typeof key === "string" && KEY_PATTERN.test(key))) return undefined
  return list as string[]
}

export function projectKeybindings(
  file: string,
  raw: Record<string, unknown>,
  defaults = keybindingDefaults(),
): KeybindingsView {
  return {
    file,
    bindings: KEYBINDING_IDS.map((id) => ({
      id,
      keys: keyList(raw[id]) ?? defaults[id],
      defaults: defaults[id],
    })),
  }
}

export function validateKeybindingsPatch(input: unknown): KeybindingsPatch {
  const raw = typeof input === "object" && input !== null ? (input as Record<string, unknown>) : {}

  if (!isKeybindingId(raw.id)) throw new KeybindingsError("INVALID_REQUEST")
  if (raw.keys === null) return { id: raw.id, keys: null }

  const keys = Array.isArray(raw.keys) ? keyList(raw.keys) : undefined

  if (!keys) throw new KeybindingsError("INVALID_REQUEST")
  return { id: raw.id, keys: [...new Set(keys)] }
}

export function keybindingsFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("keybindings.json", sessionDir, piggyHome)
}

export class KeybindingsStore {
  private queue: Promise<unknown> = Promise.resolve()
  private snapshot: string | undefined
  private watcher: FSWatcher | undefined
  private timer: NodeJS.Timeout | undefined
  private onChange: ((view: KeybindingsView) => void) | undefined
  private closed = true

  constructor(readonly path: string) {}

  async read(): Promise<KeybindingsView> {
    const loaded = await this.load()
    return projectKeybindings(this.path, loaded.state === "ok" ? loaded.raw : {})
  }

  patch(input: unknown): Promise<KeybindingsView> {
    const run = this.queue.then(async () => {
      const change = validateKeybindingsPatch(input)
      const loaded = await this.load()

      if (loaded.state === "corrupt") throw new KeybindingsError("INVALID_KEYBINDINGS_JSON")
      const raw = loaded.state === "ok" ? { ...loaded.raw } : {}
      const defaults = keybindingDefaults()[change.id]

      if (change.keys === null || sameKeys(change.keys, defaults)) delete raw[change.id]
      else raw[change.id] = change.keys.length === 1 ? change.keys[0] : change.keys

      await writeJsonAtomic(this.path, raw)
      return this.commit(projectKeybindings(this.path, raw))
    })

    this.queue = run.catch(() => undefined)
    return run
  }

  watch(onChange: (view: KeybindingsView) => void): void {
    this.onChange = onChange
    this.closed = false
    void this.openWatcher()
  }

  close(): void {
    this.closed = true

    if (this.timer) clearTimeout(this.timer)
    this.timer = undefined
    this.onChange = undefined
    this.watcher?.close()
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
      const parsed: unknown = JSON.parse(text.replace(/^﻿/, ""))

      if (!parsed || typeof parsed !== "object" || Array.isArray(parsed))
        return { state: "corrupt" }
      return { state: "ok", raw: parsed as Record<string, unknown> }
    } catch {
      return { state: "corrupt" }
    }
  }

  private commit(view: KeybindingsView): KeybindingsView {
    const key = JSON.stringify(view)

    if (key === this.snapshot) return view
    this.snapshot = key

    try {
      this.onChange?.(view)
    } catch (error) {
      console.error("keybindings listener failed:", error)
    }

    return view
  }

  private async openWatcher(): Promise<void> {
    const dir = dirname(this.path)

    await mkdir(dir, { recursive: true }).catch(() => undefined)

    if (this.watcher || this.closed) return
    this.snapshot ??= JSON.stringify(await this.read().catch(() => undefined))

    const name = basename(this.path).toLowerCase()

    try {
      const watcher = watch(dir, (_event, filename) => {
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
      const run = this.queue.then(async () => {
        if (this.closed) return
        const loaded = await this.load().catch(() => undefined)

        if (loaded?.state === "corrupt") return
        this.commit(projectKeybindings(this.path, loaded?.state === "ok" ? loaded.raw : {}))
      })

      this.queue = run.catch(() => undefined)
    }, DEBOUNCE_MS)
    this.timer.unref()
  }
}

function sameKeys(a: readonly string[], b: readonly string[]): boolean {
  return a.length === b.length && a.every((key, index) => key === b[index])
}
