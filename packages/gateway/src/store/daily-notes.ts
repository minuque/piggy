import { createHash, randomUUID } from "node:crypto"
import { watch, type FSWatcher } from "node:fs"
import { readdir, readFile, stat } from "node:fs/promises"
import { join } from "node:path"
import {
  DAILY_COMMENT_MAX,
  DAILY_CONTENT_MAX,
  isDailyDate,
  localDailyDate,
  type DailyComment,
  type DailyConflictCode,
  type DailyEdit,
  type DailyEvent,
  type DailyNote,
  type DailySaveResult,
  type DailySearchHit,
  type DailySource,
  type DailySummary,
} from "@piggy/protocol"
import { piggyHomeFile, writeJsonAtomic, writeTextAtomic } from "../infra/piggy-file.js"
import {
  appendMarkdown,
  fingerprint,
  normalizeMarkdown,
  preview,
  searchSnippets,
  segments,
  todos,
  todoText,
} from "./daily-markdown.js"

const DEBOUNCE_MS = 120
const FOCUS_TTL_MS = 8_000
const FOCUS_PARAGRAPHS = 32
const LIST_DEFAULT = 30
const LIST_MAX = 1_000
const COMMENTS_VERSION = 1
const NOTE_FILE = /^(\d{4}-\d{2}-\d{2})\.md$/

type ErrorCode = "INVALID_REQUEST" | "NOT_FOUND" | "DAILY_COMMENTS_CORRUPTED"

export class DailyNotesError extends Error {
  constructor(
    readonly code: ErrorCode,
    message: string,
  ) {
    super(message)
  }
}

const invalid = (message: string) => new DailyNotesError("INVALID_REQUEST", message)
const missingFile = (error: unknown) => (error as NodeJS.ErrnoException).code === "ENOENT"

const CONFLICTS: Record<DailyConflictCode, string> = {
  rev_mismatch: "The note changed since it was read. Read it again before editing.",
  human_editing_paragraph:
    "The user is typing in this paragraph right now. Leave it alone, append instead, or try again later.",
}

function checkDate(value: unknown): string {
  if (!isDailyDate(value)) throw invalid("date must be a calendar date like 2026-01-31")
  return value
}

function checkText(value: unknown, name: string, max: number): string {
  if (typeof value !== "string" || !value.trim()) throw invalid(`${name} is required`)
  if (value.length > max) throw invalid(`${name} is longer than ${max} characters`)
  return normalizeMarkdown(value)
}

function limitOf(value: unknown): number {
  return typeof value === "number" && value >= 1
    ? Math.min(Math.floor(value), LIST_MAX)
    : LIST_DEFAULT
}

function revOf(content: string): string {
  return createHash("sha256").update(content).digest("hex").slice(0, 16)
}

function isComment(value: unknown, date: string): value is DailyComment {
  if (typeof value !== "object" || value === null) return false
  const item = value as Record<string, unknown>
  return (
    ["id", "quote", "body"].every((key) => typeof item[key] === "string") &&
    item.date === date &&
    (item.sessionId === undefined || typeof item.sessionId === "string") &&
    (item.resolved === undefined || typeof item.resolved === "boolean") &&
    typeof item.createdAt === "number" &&
    typeof item.updatedAt === "number"
  )
}

function single<T>(found: T[], what: string): T {
  if (found.length === 0) throw invalid(`${what} was not found in the note`)
  if (found.length > 1) throw invalid(`${what} matches ${found.length} places; make it unique`)
  return found[0]!
}

function occurrences(content: string, text: string): number[] {
  const found: number[] = []

  for (let at = content.indexOf(text); at >= 0; at = content.indexOf(text, at + 1)) found.push(at)
  return found
}

export function dailyNotesDir(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("daily", sessionDir, piggyHome)
}

export class DailyNotesStore {
  private queue: Promise<unknown> = Promise.resolve()
  private readonly known = new Map<string, string>()
  private readonly touched = new Set<string>()
  private focus: { date: string; prints: Set<string>; until: number } | undefined
  private watcher: FSWatcher | undefined
  private timer: NodeJS.Timeout | undefined
  private onEvent: ((event: DailyEvent) => void) | undefined

  constructor(readonly dir: string) {}

  today(): string {
    return localDailyDate()
  }

  read(date: unknown): Promise<DailyNote> {
    return this.run(async () => this.remember(await this.load(checkDate(date))))
  }

  save(date: unknown, content: unknown, expectedRev: unknown): Promise<DailySaveResult> {
    return this.run(async () => {
      const day = checkDate(date)

      if (typeof content !== "string" || content.length > DAILY_CONTENT_MAX)
        throw invalid(`content must be a string of at most ${DAILY_CONTENT_MAX} characters`)
      if (typeof expectedRev !== "string") throw invalid("expectedRev is required")
      const note = await this.load(day)
      const next = normalizeMarkdown(content)

      if (next === note.content) return { status: "saved", note: this.remember(note) }
      if (expectedRev !== note.rev) return this.conflict("rev_mismatch", note)
      return this.store(day, next, "user")
    })
  }

  edit(date: unknown, edit: DailyEdit): Promise<DailySaveResult> {
    return this.run(async () => {
      const day = checkDate(date)
      const note = await this.load(day)

      if (edit.expectedRev === undefined ? edit.mode !== "append" : edit.expectedRev !== note.rev) {
        if (edit.expectedRev === undefined)
          throw invalid("expectedRev is required; read the note first")
        return this.conflict("rev_mismatch", note)
      }
      const { content, range } = this.apply(note.content, edit)

      if (content === note.content) return { status: "saved", note: this.remember(note) }
      if (content.length > DAILY_CONTENT_MAX) throw invalid("The note would become too long")
      if (range && this.editing(day, note.content, range))
        return this.conflict("human_editing_paragraph", note)
      return this.store(day, content, "agent")
    })
  }

  async summary(date: unknown): Promise<DailySummary> {
    const note = await this.read(date)
    const items = todos(note.content)
    const done = items.filter((item) => item.done).length
    const comments = await this.comments(note.date).catch((error: unknown) => {
      if (error instanceof DailyNotesError) return []
      throw error
    })

    return {
      date: note.date,
      updatedAt: note.updatedAt ?? 0,
      preview: preview(note.content),
      todoOpen: items.length - done,
      todoDone: done,
      commentOpen: comments.filter((item) => !item.resolved).length,
    }
  }

  async list(limit?: number): Promise<DailySummary[]> {
    const dates = (await this.dates()).slice(0, limitOf(limit))
    return Promise.all(dates.map((date) => this.summary(date)))
  }

  async search(query: unknown, limit?: number): Promise<DailySearchHit[]> {
    const text = checkText(query, "query", 1_000)
    const notes = await Promise.all((await this.dates()).map((date) => this.read(date)))

    return notes
      .map(({ date, content, updatedAt = 0 }) => ({
        date,
        updatedAt,
        snippets: searchSnippets(content, text),
      }))
      .filter((hit) => hit.snippets.length > 0)
      .slice(0, limitOf(limit))
  }

  setFocus(date: unknown, paragraphs: unknown): void {
    const day = checkDate(date)

    if (!Array.isArray(paragraphs) || !paragraphs.every((item) => typeof item === "string"))
      throw invalid("paragraphs must be a list of strings")
    const prints = new Set(paragraphs.slice(0, FOCUS_PARAGRAPHS).map(fingerprint).filter(Boolean))

    if (prints.size) this.focus = { date: day, prints, until: Date.now() + FOCUS_TTL_MS }
    else if (this.focus?.date === day) this.focus = undefined
  }

  comments(date: unknown): Promise<DailyComment[]> {
    return this.run(() => this.loadComments(checkDate(date)))
  }

  addComment(date: unknown, quote: unknown, body: unknown): Promise<DailyComment> {
    return this.run(async () => {
      const day = checkDate(date)
      const now = Date.now()
      const comment: DailyComment = {
        id: randomUUID(),
        date: day,
        quote: checkText(quote, "quote", DAILY_COMMENT_MAX),
        body: checkText(body, "body", DAILY_COMMENT_MAX).trim(),
        createdAt: now,
        updatedAt: now,
      }

      await this.storeComments(day, [...(await this.loadComments(day)), comment])
      return comment
    })
  }

  patchComment(
    date: unknown,
    id: unknown,
    patch: { resolved?: unknown; sessionId?: unknown },
  ): Promise<DailyComment> {
    return this.run(async () => {
      const day = checkDate(date)
      const { resolved, sessionId } = patch

      if (
        (resolved !== undefined && typeof resolved !== "boolean") ||
        (sessionId !== undefined && typeof sessionId !== "string")
      )
        throw invalid("resolved must be a boolean and sessionId a string")
      const comments = await this.loadComments(day)
      const current = this.comment(comments, id)
      const next = {
        ...current,
        ...(resolved === undefined ? {} : { resolved }),
        ...(sessionId === undefined ? {} : { sessionId }),
        updatedAt: Date.now(),
      }

      await this.storeComments(
        day,
        comments.map((item) => (item === current ? next : item)),
      )
      return next
    })
  }

  removeComment(date: unknown, id: unknown): Promise<void> {
    return this.run(async () => {
      const day = checkDate(date)
      const comments = await this.loadComments(day)
      const current = this.comment(comments, id)

      await this.storeComments(
        day,
        comments.filter((item) => item !== current),
      )
    })
  }

  restoreComment(date: unknown, id: unknown, value: unknown): Promise<DailyComment> {
    return this.run(async () => {
      const day = checkDate(date)

      if (!isComment(value, day) || value.id !== id) throw invalid("comment is not valid")
      const comments = await this.loadComments(day)
      const kept = comments.find((item) => item.id === id)

      if (kept) return kept
      const comment: DailyComment = {
        id: value.id,
        date: day,
        quote: checkText(value.quote, "quote", DAILY_COMMENT_MAX),
        body: checkText(value.body, "body", DAILY_COMMENT_MAX),
        ...(value.sessionId === undefined ? {} : { sessionId: value.sessionId }),
        ...(value.resolved === undefined ? {} : { resolved: value.resolved }),
        createdAt: value.createdAt,
        updatedAt: value.updatedAt,
      }

      await this.storeComments(
        day,
        [...comments, comment].sort((a, b) => a.createdAt - b.createdAt),
      )
      return comment
    })
  }

  watch(onEvent: (event: DailyEvent) => void): void {
    this.onEvent = onEvent
    this.openWatcher()
  }

  async close(): Promise<void> {
    this.onEvent = undefined
    clearTimeout(this.timer)
    this.timer = undefined
    this.watcher?.close()
    this.watcher = undefined
    await this.queue
  }

  private run<T>(work: () => Promise<T>): Promise<T> {
    const run = this.queue.then(work)

    this.queue = run.catch(() => undefined)
    return run
  }

  private apply(
    content: string,
    edit: DailyEdit,
  ): { content: string; range?: [start: number, end: number] } {
    switch (edit.mode) {
      case "append":
        return {
          content: appendMarkdown(content, checkText(edit.text, "text", DAILY_CONTENT_MAX)),
        }
      case "replace": {
        const oldText = checkText(edit.oldText, "oldText", DAILY_CONTENT_MAX)

        if (typeof edit.newText !== "string") throw invalid("newText is required")
        const start = single(occurrences(content, oldText), "oldText")
        const end = start + oldText.length
        return {
          content: content.slice(0, start) + normalizeMarkdown(edit.newText) + content.slice(end),
          range: [start, end],
        }
      }
      case "toggle_todo": {
        const text = checkText(edit.text, "text", DAILY_CONTENT_MAX).trim()
        const items = todos(content)
        const exact = items.filter((item) => item.text === text)
        const item = single(
          exact.length ? exact : items.filter((entry) => todoText(entry.text) === todoText(text)),
          "The todo",
        )
        const done = edit.done ?? !item.done

        return done === item.done
          ? { content }
          : {
              content: `${content.slice(0, item.mark)}${done ? "x" : " "}${content.slice(item.mark + 1)}`,
              range: [item.start, item.end],
            }
      }
      default:
        throw invalid("mode must be append, replace or toggle_todo")
    }
  }

  private editing(date: string, content: string, [start, end]: [number, number]): boolean {
    const { focus } = this

    if (!focus || focus.date !== date || focus.until < Date.now()) return false
    return segments(content).some(
      (item) => item.start <= end && item.end >= start && focus.prints.has(fingerprint(item.text)),
    )
  }

  private conflict(code: DailyConflictCode, note: DailyNote): DailySaveResult {
    return {
      status: "conflict",
      conflict: { code, message: CONFLICTS[code], rev: note.rev },
      note: this.remember(note),
    }
  }

  private file(date: string): string {
    return join(this.dir, `${date}.md`)
  }

  private commentsFile(date: string): string {
    return join(this.dir, ".meta", `${date}.comments.json`)
  }

  private async dates(): Promise<string[]> {
    const names = await readdir(this.dir).catch((error: unknown) => {
      if (missingFile(error)) return []
      throw error
    })

    this.openWatcher()
    return names
      .flatMap((name) => NOTE_FILE.exec(name)?.[1] ?? [])
      .filter(isDailyDate)
      .sort((a, b) => b.localeCompare(a))
  }

  private async load(date: string): Promise<DailyNote> {
    const path = this.file(date)

    try {
      const content = normalizeMarkdown(await readFile(path, "utf8"))
      const { mtimeMs } = await stat(path)
      return { date, exists: true, content, rev: revOf(content), updatedAt: Math.round(mtimeMs) }
    } catch (error) {
      if (!missingFile(error)) throw error
      return { date, exists: false, content: "", rev: "" }
    }
  }

  private remember(note: DailyNote): DailyNote {
    const known = this.known.get(note.date)

    this.known.set(note.date, note.rev)
    if (known !== undefined && known !== note.rev) this.announce(note, "external")
    this.openWatcher()
    return note
  }

  private async store(
    date: string,
    content: string,
    source: DailySource,
  ): Promise<DailySaveResult> {
    await writeTextAtomic(this.file(date), content)
    const note = await this.load(date)

    this.known.set(date, note.rev)
    this.openWatcher()
    this.announce(note, source)
    return { status: "saved", note }
  }

  private async loadComments(date: string): Promise<DailyComment[]> {
    const path = this.commentsFile(date)
    const corrupted = () =>
      new DailyNotesError("DAILY_COMMENTS_CORRUPTED", `Comments are corrupted: ${path}`)
    const text = await readFile(path, "utf8").catch((error: unknown) => {
      if (missingFile(error)) return undefined
      throw error
    })

    if (text === undefined) return []
    let data: { version?: unknown; comments?: unknown } | null

    try {
      data = JSON.parse(text)
    } catch {
      throw corrupted()
    }

    if (
      data?.version !== COMMENTS_VERSION ||
      !Array.isArray(data.comments) ||
      !data.comments.every((item): item is DailyComment => isComment(item, date))
    )
      throw corrupted()
    return data.comments
  }

  private async storeComments(date: string, comments: DailyComment[]): Promise<void> {
    await writeJsonAtomic(this.commentsFile(date), { version: COMMENTS_VERSION, comments })
    this.emit({ type: "daily_comments_updated", date, comments })
  }

  private comment(comments: DailyComment[], id: unknown): DailyComment {
    const found = comments.find((item) => item.id === id)

    if (!found) throw new DailyNotesError("NOT_FOUND", `No comment ${String(id)} on this date`)
    return found
  }

  private announce(note: DailyNote, source: DailySource): void {
    this.emit({ type: "daily_note_updated", source, ...note })
  }

  private emit(event: DailyEvent): void {
    try {
      this.onEvent?.(event)
    } catch (error) {
      console.error("daily notes listener failed:", error)
    }
  }

  private openWatcher(): void {
    if (this.watcher || !this.onEvent) return

    try {
      const watcher = watch(this.dir, (_event, filename) => {
        const date = filename ? NOTE_FILE.exec(filename)?.[1] : undefined

        if (date && isDailyDate(date)) this.touched.add(date)
        else if (!filename) for (const known of this.known.keys()) this.touched.add(known)
        if (this.touched.size) this.schedule()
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
    if (!this.onEvent) return
    clearTimeout(this.timer)
    this.timer = setTimeout(() => {
      this.timer = undefined
      const dates = [...this.touched]

      this.touched.clear()
      void this.run(async () => {
        for (const date of dates) {
          const note = await this.load(date)

          if (this.known.get(date) === note.rev) continue
          this.known.set(date, note.rev)
          this.announce(note, "external")
        }
      }).catch((error: unknown) => console.error("daily notes watcher failed:", error))
    }, DEBOUNCE_MS)
    this.timer.unref()
  }
}
