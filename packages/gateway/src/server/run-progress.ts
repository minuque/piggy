import {
  RUN_PROGRESS_STEPS_MAX,
  RUN_PROGRESS_TARGET_MAX,
  type RunProgress,
  type RunProgressStep,
  type TranscriptProgress,
} from "@piggy/protocol"

const TARGET_KEYS = [
  "file_path",
  "filePath",
  "path",
  "file",
  "paths",
  "files",
  "command",
  "cmd",
  "query",
  "pattern",
  "url",
  "urls",
  "target",
  "name",
  "prompt",
  "task",
  "description",
]

const DEFAULT_THROTTLE_MS = 500

function firstLine(value: unknown, maxLen: number): string | undefined {
  if (typeof value === "string") {
    for (const raw of value.split(/\r?\n/)) {
      const line = raw.trim()
      if (line) return line.length > maxLen ? line.slice(0, maxLen) : line
    }
    return undefined
  }

  if (Array.isArray(value)) {
    for (const item of value) {
      const line = firstLine(item, maxLen)
      if (line) return line
    }
  }

  return undefined
}

export function extractToolTarget(
  args: unknown,
  maxLen = RUN_PROGRESS_TARGET_MAX,
): string | undefined {
  if (!args || typeof args !== "object" || Array.isArray(args)) return firstLine(args, maxLen)
  const record = args as Record<string, unknown>

  for (const key of TARGET_KEYS) {
    const found = firstLine(record[key], maxLen)
    if (found) return found
  }

  for (const value of Object.values(record)) {
    const found = firstLine(value, maxLen)
    if (found) return found
  }

  return undefined
}

export function startedStep(progress: TranscriptProgress): RunProgressStep | undefined {
  if (progress.type !== "item_started" || progress.item.role !== "tool") return undefined
  const { status, input, toolName, timestamp } = progress.item

  if (status !== "running") return undefined
  const target = extractToolTarget(input)
  return { tool: toolName, ...(target ? { target } : {}), at: timestamp }
}

function signature(steps: readonly RunProgressStep[]): string {
  return JSON.stringify(steps.map((step) => [step.tool, step.target ?? ""]))
}

export class RunProgressTracker {
  private readonly steps = new Map<string, RunProgressStep[]>()
  private readonly lastEmitAt = new Map<string, number>()
  private readonly lastEmitted = new Map<string, string>()
  private readonly timers = new Map<string, ReturnType<typeof setTimeout>>()

  constructor(
    private readonly emit: (sessionId: string) => void,
    private readonly throttleMs = DEFAULT_THROTTLE_MS,
  ) {}

  record(sessionId: string, step: RunProgressStep): void {
    const current = this.steps.get(sessionId) ?? []
    const last = current.at(-1)

    if (last && last.tool === step.tool && last.target === step.target) return
    const next = [...current, step].slice(-RUN_PROGRESS_STEPS_MAX)

    this.steps.set(sessionId, next)
    const sig = signature(next)

    if (this.lastEmitted.get(sessionId) === sig) return
    const elapsed = Date.now() - (this.lastEmitAt.get(sessionId) ?? Number.NEGATIVE_INFINITY)

    if (elapsed >= this.throttleMs) {
      this.flush(sessionId)
      return
    }

    if (this.timers.has(sessionId)) return
    const timer = setTimeout(() => this.flush(sessionId), this.throttleMs - elapsed)

    timer.unref?.()
    this.timers.set(sessionId, timer)
  }

  get(sessionId: string): RunProgress | undefined {
    const list = this.steps.get(sessionId)
    return list?.length ? { steps: [...list] } : undefined
  }

  clear(sessionId: string): void {
    const timer = this.timers.get(sessionId)

    if (timer) clearTimeout(timer)
    this.timers.delete(sessionId)
    this.steps.delete(sessionId)
    this.lastEmitAt.delete(sessionId)
    this.lastEmitted.delete(sessionId)
  }

  clearAll(): void {
    for (const timer of this.timers.values()) clearTimeout(timer)
    this.timers.clear()
    this.steps.clear()
    this.lastEmitAt.clear()
    this.lastEmitted.clear()
  }

  private flush(sessionId: string): void {
    const timer = this.timers.get(sessionId)

    if (timer) clearTimeout(timer)
    this.timers.delete(sessionId)
    const list = this.steps.get(sessionId)

    if (!list?.length) return
    const sig = signature(list)

    if (this.lastEmitted.get(sessionId) === sig) return
    this.lastEmitted.set(sessionId, sig)
    this.lastEmitAt.set(sessionId, Date.now())
    this.emit(sessionId)
  }
}
