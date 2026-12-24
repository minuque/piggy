import { randomUUID } from "node:crypto"
import { stripVTControlCharacters } from "node:util"
import {
  Theme,
  type ExtensionUIContext,
  type ExtensionUIDialogOptions,
  type ExtensionWidgetOptions,
  type ThemeBg,
  type ThemeColor,
  type ThemeStyle,
} from "@earendil-works/pi-coding-agent"
import type {
  ExtensionDiagnostic,
  ExtensionUiDialog,
  ExtensionUiRequest,
  ExtensionUiResponse,
  ExtensionUiSnapshot,
  ExtensionUiWidget,
} from "@piggy/protocol"

const STATUS_LIMIT = 200
const WIDGET_LINE_LIMIT = 240
const WIDGET_MAX_LINES = 5

const CONTROL_CHARS = /[\u0000-\u0008\u000b-\u001f\u007f]/g

const BLANK_FOREGROUND = {
  accent: "",
  border: "",
  borderAccent: "",
  borderMuted: "",
  success: "",
  error: "",
  warning: "",
  muted: "",
  dim: "",
  text: "",
  thinkingText: "",
  userMessageText: "",
  customMessageText: "",
  customMessageLabel: "",
  toolTitle: "",
  toolOutput: "",
  mdHeading: "",
  mdLink: "",
  mdLinkUrl: "",
  mdCode: "",
  mdCodeBlock: "",
  mdCodeBlockBorder: "",
  mdQuote: "",
  mdQuoteBorder: "",
  mdHr: "",
  mdListBullet: "",
  toolDiffAdded: "",
  toolDiffRemoved: "",
  toolDiffContext: "",
  syntaxComment: "",
  syntaxKeyword: "",
  syntaxFunction: "",
  syntaxVariable: "",
  syntaxString: "",
  syntaxNumber: "",
  syntaxType: "",
  syntaxOperator: "",
  syntaxPunctuation: "",
  thinkingOff: "",
  thinkingMinimal: "",
  thinkingLow: "",
  thinkingMedium: "",
  thinkingHigh: "",
  thinkingXhigh: "",
  bashMode: "",
}

const BLANK_BACKGROUND = {
  selectedBg: "",
  userMessageBg: "",
  customMessageBg: "",
  toolPendingBg: "",
  toolSuccessBg: "",
  toolErrorBg: "",
}

class PlainTheme extends Theme {
  constructor() {
    super(BLANK_FOREGROUND, BLANK_BACKGROUND, "truecolor", { name: "piggy-plain" })
  }

  override style(text: string, _options: ThemeStyle): string {
    return text
  }

  override fg(_color: ThemeColor, text: string): string {
    return text
  }

  override bg(_color: ThemeBg, text: string): string {
    return text
  }

  override bold(text: string): string {
    return text
  }

  override italic(text: string): string {
    return text
  }

  override underline(text: string): string {
    return text
  }

  override inverse(text: string): string {
    return text
  }

  override strikethrough(text: string): string {
    return text
  }

  override getFgAnsi(_color: ThemeColor): string {
    return ""
  }

  override getBgAnsi(_color: ThemeBg): string {
    return ""
  }
}

const PLAIN_THEME = new PlainTheme()

const DIAGNOSTIC_NOTES = {
  custom: "Piggy 不支持终端自定义组件，调用已忽略",
  setWidget: "组件型 widget 只在终端显示，已忽略；改传字符串数组即可在 Piggy 显示",
  setFooter: "终端页脚不在 Piggy 显示，调用已忽略",
  setHeader: "终端页头不在 Piggy 显示，调用已忽略",
  setEditorComponent: "Piggy 不支持替换输入框组件，调用已忽略",
  onTerminalInput: "Piggy 不转发终端按键，监听不会触发",
} as const

type DiagnosticApi = keyof typeof DIAGNOSTIC_NOTES

export interface ExtensionUiDiagnostic extends ExtensionDiagnostic {
  extension?: string
}

type Pending = { request: ExtensionUiDialog; resolve: (response: ExtensionUiResponse) => void }

type DistributiveOmit<T, K extends PropertyKey> = T extends unknown ? Omit<T, K> : never

function sanitizeLine(text: string, limit: number): string {
  const clean = stripVTControlCharacters(text)
    .replace(/\r?\n/g, " ")
    .replace(CONTROL_CHARS, "")
    .trim()
  return clean.length > limit ? `${clean.slice(0, limit - 1)}…` : clean
}

function sanitizeLines(lines: readonly string[]): string[] {
  const split = lines.flatMap((line) => String(line).split(/\r?\n/))
  const kept = split.slice(0, WIDGET_MAX_LINES).map((line) => sanitizeLine(line, WIDGET_LINE_LIMIT))

  if (split.length > WIDGET_MAX_LINES) kept[WIDGET_MAX_LINES - 1] = "…"
  return kept
}

function placementOf(options: ExtensionWidgetOptions | undefined) {
  const placement = options?.placement
  return placement === "aboveEditor" || placement === "belowEditor" ? { placement } : {}
}

function timeout(opts: ExtensionUIDialogOptions | undefined) {
  return opts?.timeout ? { timeout: opts.timeout } : {}
}

export class ExtensionUiBridge {
  private readonly pending = new Map<string, Pending>()
  private readonly statuses = new Map<string, string>()
  private readonly widgets = new Map<string, ExtensionUiWidget>()
  private readonly recorded = new Map<string, ExtensionUiDiagnostic>()
  private title: string | undefined
  private workingMessage: string | undefined

  constructor(
    private readonly send: (request: ExtensionUiRequest) => void,
    private readonly onStateChange: () => void = () => {},
    private readonly attribute: (stack: string) => string | undefined = () => undefined,
  ) {}

  dialogs(): ExtensionUiDialog[] {
    return [...this.pending.values()].map((entry) => entry.request)
  }

  question(): string | undefined {
    const [dialog] = this.dialogs()

    if (!dialog) return undefined
    return [dialog.title, dialog.method === "confirm" ? dialog.message : ""]
      .map((text) => text.trim())
      .filter(Boolean)
      .join(" · ")
  }

  snapshot(): ExtensionUiSnapshot | undefined {
    if (
      this.title === undefined &&
      this.workingMessage === undefined &&
      this.statuses.size === 0 &&
      this.widgets.size === 0 &&
      this.pending.size === 0
    )
      return undefined
    return {
      ...(this.title === undefined ? {} : { title: this.title }),
      ...(this.workingMessage === undefined ? {} : { workingMessage: this.workingMessage }),
      statuses: Object.fromEntries(this.statuses),
      widgets: [...this.widgets.values()],
      dialogs: this.dialogs(),
    }
  }

  diagnostics(): ExtensionUiDiagnostic[] {
    return [...this.recorded.values()].map((item) => ({ ...item }))
  }

  respond(response: ExtensionUiResponse) {
    this.pending.get(response.id)?.resolve(response)
  }

  cancelAll() {
    for (const [id, entry] of this.pending) entry.resolve({ id, cancelled: true })
  }

  reset() {
    this.cancelAll()
    this.title = undefined
    this.workingMessage = undefined
    this.statuses.clear()
    this.widgets.clear()
    this.recorded.clear()
  }

  readonly context: ExtensionUIContext = {
    select: (title, options, opts) =>
      this.dialog(opts, undefined, { method: "select", title, options, ...timeout(opts) }, (r) =>
        "value" in r ? r.value : undefined,
      ),
    confirm: (title, message, opts) =>
      this.dialog(opts, false, { method: "confirm", title, message, ...timeout(opts) }, (r) =>
        "confirmed" in r ? r.confirmed : false,
      ),
    input: (title, placeholder, opts) =>
      this.dialog(
        opts,
        undefined,
        { method: "input", title, ...(placeholder ? { placeholder } : {}), ...timeout(opts) },
        (r) => ("value" in r ? r.value : undefined),
      ),
    editor: (title, prefill) =>
      this.dialog(
        undefined,
        undefined,
        { method: "editor", title, ...(prefill ? { prefill } : {}) },
        (r) => ("value" in r ? r.value : undefined),
      ),
    notify: (message, type) =>
      this.emit({ method: "notify", message, ...(type ? { notifyType: type } : {}) }),
    onTerminalInput: () => {
      this.record("onTerminalInput")
      return () => {}
    },
    setStatus: (key, text) => {
      const clean = text === undefined ? "" : sanitizeLine(text, STATUS_LIMIT)

      if (clean) this.statuses.set(key, clean)
      else this.statuses.delete(key)
      this.onStateChange()
    },
    setWorkingMessage: (message) => {
      const clean = message === undefined ? "" : sanitizeLine(message, STATUS_LIMIT)
      this.workingMessage = clean || undefined
      this.onStateChange()
    },
    setWorkingVisible: () => {},
    setWorkingIndicator: () => {},
    setHiddenThinkingLabel: () => {},
    setWidget: (key: string, content: unknown, options?: ExtensionWidgetOptions) => {
      if (content !== undefined && !Array.isArray(content)) {
        this.record("setWidget")
        return
      }

      const lines = content === undefined ? [] : sanitizeLines(content.map(String))
      const placement = placementOf(options)

      if (lines.length > 0) this.widgets.set(key, { key, lines, ...placement })
      else this.widgets.delete(key)
      this.onStateChange()
    },
    setFooter: (factory) => {
      if (factory) this.record("setFooter")
    },
    setHeader: (factory) => {
      if (factory) this.record("setHeader")
    },
    setTitle: (title) => {
      const clean = sanitizeLine(title, STATUS_LIMIT)
      this.title = clean || undefined
      this.onStateChange()
    },
    custom: <T>() => {
      this.record("custom")
      return Promise.resolve(undefined as T)
    },
    pasteToEditor: (text) => this.emit({ method: "set_editor_text", text, mode: "insert" }),
    setEditorText: (text) => this.emit({ method: "set_editor_text", text, mode: "replace" }),
    getEditorText: () => "",
    addAutocompleteProvider: () => {},
    setEditorComponent: (factory) => {
      if (factory) this.record("setEditorComponent")
    },
    getEditorComponent: () => undefined,
    get theme() {
      return PLAIN_THEME
    },
    getAllThemes: () => [],
    getTheme: () => undefined,
    setTheme: () => ({ success: false, error: "Theme switching is not supported in piggy" }),
    getToolsExpanded: () => false,
    setToolsExpanded: () => {},
  }

  private record(api: DiagnosticApi) {
    const extension = this.attribute(new Error().stack ?? "")
    const key = `${extension ?? ""}\u0000${api}`
    const current = this.recorded.get(key)

    if (current) {
      current.count += 1
      return
    }

    this.recorded.set(key, {
      api,
      count: 1,
      note: DIAGNOSTIC_NOTES[api],
      ...(extension ? { extension } : {}),
    })
  }

  private emit(request: DistributiveOmit<ExtensionUiRequest, "id">) {
    this.send({ id: randomUUID(), ...request })
  }

  private dialog<T>(
    opts: ExtensionUIDialogOptions | undefined,
    fallback: T,
    request: DistributiveOmit<ExtensionUiDialog, "id">,
    parse: (response: ExtensionUiResponse) => T,
  ): Promise<T> {
    if (opts?.signal?.aborted) return Promise.resolve(fallback)
    const id = randomUUID()
    return new Promise<T>((resolve) => {
      let timer: ReturnType<typeof setTimeout> | undefined
      const finish = (value: T) => {
        if (!this.pending.delete(id)) return
        clearTimeout(timer)
        opts?.signal?.removeEventListener("abort", onAbort)
        resolve(value)
        this.onStateChange()
      }
      const onAbort = () => finish(fallback)
      opts?.signal?.addEventListener("abort", onAbort, { once: true })

      if (opts?.timeout) timer = setTimeout(() => finish(fallback), opts.timeout)
      const full: ExtensionUiDialog = { id, ...request }
      this.pending.set(id, {
        request: full,
        resolve: (response) => finish("cancelled" in response ? fallback : parse(response)),
      })
      this.send(full)
      this.onStateChange()
    })
  }
}

function normalizeFrame(text: string): string {
  const plain = text.replace(/file:\/\/\/?/g, "").replace(/\\/g, "/")
  const decoded = (() => {
    try {
      return decodeURI(plain)
    } catch {
      return plain
    }
  })()
  return process.platform === "win32" ? decoded.toLowerCase() : decoded
}

export function attributeStack(
  stack: string,
  extensionPaths: readonly string[],
): string | undefined {
  const frames = normalizeFrame(stack)
  let best: { path: string; length: number } | undefined

  for (const path of extensionPaths) {
    const file = normalizeFrame(path)
    const isIndex = /\/index\.[cm]?[jt]s$/.test(file)
    const needle = isIndex ? file.slice(0, file.lastIndexOf("/") + 1) : file

    if (frames.includes(needle) && (!best || needle.length > best.length))
      best = { path, length: needle.length }
  }

  return best?.path
}
