import { readFile } from "node:fs/promises"
import {
  KEYBINDING_IDS,
  type KeybindingId,
  type KeybindingsPatch,
  type KeybindingsView,
} from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic } from "../infra/piggy-file.js"
import { FileWatcher } from "./file-watcher.js"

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
  platform: NodeJS.Platform = process.platform,
  env: NodeJS.ProcessEnv = process.env,
): Record<KeybindingId, string> {
  const windows = useWindowsKeybindings(platform, env)
  const mod = platform === "darwin" ? "super" : "ctrl"
  return {
    "piggy.search": `${mod}+k`,
    "piggy.session.new": `${mod}+n`,
    "piggy.sidebar.toggle": `${mod}+b`,
    "piggy.settings.toggle": `${mod}+,`,
    "piggy.view.chat": `${mod}+1`,
    "piggy.view.files": `${mod}+2`,
    "piggy.view.git": `${mod}+3`,
    "piggy.terminal.toggle": `${mod}+\``,
    "piggy.browser.toggle": `shift+${mod}+b`,
    "piggy.board.toggle": `${mod}+4`,
    "piggy.daily.toggle": `shift+${mod}+d`,
    "piggy.usage.toggle": `shift+${mod}+u`,
    "piggy.view.previous": "ctrl+left",
    "piggy.view.next": "ctrl+right",
    "piggy.session.previousActive": "ctrl+up",
    "piggy.session.nextActive": "ctrl+down",
    "piggy.interrupt": "escape",
    "piggy.model.next": `${mod}+p`,
    "piggy.model.previous": windows ? "alt+p" : `shift+${mod}+p`,
    "piggy.thinking.cycle": "shift+tab",
    "piggy.composer.stash": `${mod}+s`,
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

function keyValue(value: unknown, allowEmpty: boolean): string | undefined {
  if (typeof value !== "string") return undefined
  if (value === "") return allowEmpty ? "" : undefined
  return KEY_PATTERN.test(value) ? value : undefined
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
      key: keyValue(raw[id], true) ?? defaults[id],
      default: defaults[id],
    })),
  }
}

export function validateKeybindingsPatch(input: unknown): KeybindingsPatch {
  const raw = typeof input === "object" && input !== null ? (input as Record<string, unknown>) : {}

  if (!isKeybindingId(raw.id)) throw new KeybindingsError("INVALID_REQUEST")
  if (raw.key === null) return { id: raw.id, key: null }

  const key = keyValue(raw.key, true)

  if (key === undefined) throw new KeybindingsError("INVALID_REQUEST")
  return { id: raw.id, key }
}

export function keybindingsFile(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("keybindings.json", sessionDir, piggyHome)
}

export class KeybindingsStore {
  private queue: Promise<unknown> = Promise.resolve()
  private snapshot: string | undefined
  private onChange: ((view: KeybindingsView) => void) | undefined
  private readonly watcher: FileWatcher

  constructor(readonly path: string) {
    this.watcher = new FileWatcher(path, {
      prime: async () => {
        this.snapshot ??= JSON.stringify(await this.read().catch(() => undefined))
      },
      changed: () => void this.flush(),
    })
  }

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

      if (change.key === null || change.key === defaults) delete raw[change.id]
      else raw[change.id] = change.key

      await writeJsonAtomic(this.path, raw)
      return this.commit(projectKeybindings(this.path, raw))
    })

    this.queue = run.catch(() => undefined)
    return run
  }

  reset(): Promise<KeybindingsView> {
    const run = this.queue.then(async () => {
      const loaded = await this.load()

      if (loaded.state === "corrupt") throw new KeybindingsError("INVALID_KEYBINDINGS_JSON")
      const defaults = keybindingDefaults()
      const raw = Object.fromEntries(
        Object.entries(loaded.state === "ok" ? loaded.raw : {}).filter(([id]) => !(id in defaults)),
      )

      await writeJsonAtomic(this.path, raw)
      return this.commit(projectKeybindings(this.path, raw))
    })

    this.queue = run.catch(() => undefined)
    return run
  }

  watch(onChange: (view: KeybindingsView) => void): void {
    this.onChange = onChange
    this.watcher.start()
  }

  close(): void {
    this.onChange = undefined
    this.watcher.close()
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

  private flush(): Promise<void> {
    const run = this.queue.then(async () => {
      if (this.watcher.closed) return
      const loaded = await this.load().catch(() => undefined)

      if (loaded?.state === "corrupt") return
      this.commit(projectKeybindings(this.path, loaded?.state === "ok" ? loaded.raw : {}))
    })

    this.queue = run.catch(() => undefined)
    return run
  }
}
