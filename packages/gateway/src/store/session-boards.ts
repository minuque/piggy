import { createHash } from "node:crypto"
import { readFile, rm, stat } from "node:fs/promises"
import { join } from "node:path"
import {
  isBoardSessionId,
  type BoardElement,
  type BoardEvent,
  type BoardSaveResult,
  type BoardSlimElement,
  type BoardSource,
  type SessionBoard,
  type SessionBoardSummary,
} from "@piggy/protocol"
import { piggyHomeFile, writeTextAtomic } from "../infra/piggy-file.js"
import {
  BoardError,
  BoardScene,
  invalidBoard,
  readElements,
  slimElements,
} from "./board-skeleton.js"

const APP_STATE_KEYS = ["viewBackgroundColor", "gridSize", "gridStep", "gridModeEnabled"]

type Fields = Record<string, unknown>

export interface BoardChange {
  rev: string
  elementCount: number
}

const isRecord = (value: unknown): value is Fields =>
  typeof value === "object" && value !== null && !Array.isArray(value)

const missingFile = (error: unknown) => (error as NodeJS.ErrnoException).code === "ENOENT"

function readFields(value: unknown, name: string): Fields {
  if (value === undefined || value === null) return {}
  if (!isRecord(value)) throw invalidBoard(`${name} must be an object`)
  return value
}

function usedFiles(elements: readonly BoardElement[], files: Fields): Fields {
  const used = new Set(elements.map((element) => element.fileId))
  return Object.fromEntries(Object.entries(files).filter(([id]) => used.has(id)))
}

export function sessionBoardsDir(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("boards", sessionDir, piggyHome)
}

export function boardSummary({
  sessionId,
  exists,
  rev,
  elements,
  updatedAt,
}: SessionBoard): SessionBoardSummary {
  return {
    sessionId,
    exists,
    rev,
    elementCount: slimElements(elements).length,
    ...(updatedAt === undefined ? {} : { updatedAt }),
  }
}

export class SessionBoardsStore {
  private queue: Promise<unknown> = Promise.resolve()
  private readonly forgotten = new Set<string>()
  private onEvent: ((event: BoardEvent) => void) | undefined

  constructor(readonly dir: string) {}

  read(sessionId: unknown): Promise<SessionBoard> {
    return this.run(() => this.load(sessionId))
  }

  async slim(
    sessionId: unknown,
    ids?: readonly string[],
  ): Promise<{ exists: boolean; rev: string; elements: BoardSlimElement[] }> {
    const { exists, rev, elements } = await this.read(sessionId)
    return { exists, rev, elements: slimElements(elements, ids) }
  }

  save(
    sessionId: unknown,
    scene: { elements?: unknown; appState?: unknown; files?: unknown; expectedRev?: unknown },
  ): Promise<BoardSaveResult> {
    return this.run(async () => {
      if (typeof scene.expectedRev !== "string") throw invalidBoard("expectedRev is required")
      const board = await this.load(sessionId)

      if (scene.expectedRev !== board.rev) return { status: "conflict", board }
      const elements = readElements(scene.elements)

      if (!board.exists && elements.length === 0)
        return { status: "saved", board: boardSummary(board) }
      const saved = await this.store(
        board,
        {
          elements,
          appState: readFields(scene.appState, "appState"),
          files: readFields(scene.files, "files"),
        },
        "user",
      )
      return { status: "saved", board: saved }
    })
  }

  add(sessionId: unknown, skeletons: unknown, expectedRev?: string) {
    return this.edit(sessionId, expectedRev, "agent", (scene) => scene.add(skeletons))
  }

  async update(sessionId: unknown, patches: unknown, expectedRev?: string) {
    return this.edit(sessionId, expectedRev, "agent", (scene) => ({
      updated: scene.update(patches),
    }))
  }

  remove(sessionId: unknown, ids: unknown, clear?: boolean, expectedRev?: string) {
    return this.edit(sessionId, expectedRev, "agent", (scene) => ({
      removed: scene.remove(ids, clear),
    }))
  }

  applyElements(
    sessionId: unknown,
    input: { elements?: unknown; files?: unknown; replace?: unknown; expectedRev?: string },
    source: BoardSource,
  ) {
    const files = readFields(input.files, "files")

    return this.edit(
      sessionId,
      input.expectedRev,
      source,
      (scene) => ({ ids: scene.apply(input.elements, input.replace === true) }),
      files,
    )
  }

  forget(sessionId: string): Promise<void> {
    return this.run(async () => {
      if (!isBoardSessionId(sessionId)) return
      this.forgotten.add(sessionId)
      await rm(this.file(sessionId), { force: true })
    })
  }

  watch(onEvent: (event: BoardEvent) => void): void {
    this.onEvent = onEvent
  }

  async close(): Promise<void> {
    this.onEvent = undefined
    await this.queue
  }

  private run<T>(work: () => Promise<T>): Promise<T> {
    const run = this.queue.then(work)

    this.queue = run.catch(() => undefined)
    return run
  }

  private edit<T extends object>(
    sessionId: unknown,
    expectedRev: string | undefined,
    source: BoardSource,
    change: (scene: BoardScene) => T,
    files: Fields = {},
  ): Promise<T & BoardChange> {
    return this.run(async () => {
      const board = await this.load(sessionId)

      if (expectedRev !== undefined && expectedRev !== board.rev)
        throw invalidBoard(
          `The board changed since it was read (now rev ${board.rev || "empty"}). Read it again before editing.`,
        )
      const scene = new BoardScene(board.elements)
      const result = change(scene)
      const elements = scene.finish()

      if (!board.exists && elements.length === 0) return { ...result, rev: "", elementCount: 0 }
      const { rev, elementCount } = await this.store(
        board,
        { elements, appState: board.appState ?? {}, files: { ...board.files, ...files } },
        source,
      )
      return { ...result, rev, elementCount }
    })
  }

  private file(sessionId: string): string {
    return join(this.dir, `${sessionId}.excalidraw`)
  }

  private async load(sessionId: unknown): Promise<SessionBoard> {
    if (!isBoardSessionId(sessionId)) throw invalidBoard("sessionId is not valid")
    if (this.forgotten.has(sessionId))
      throw new BoardError("NOT_FOUND", `Session was deleted: ${sessionId}`)
    const path = this.file(sessionId)
    const text = await readFile(path, "utf8").catch((error: unknown) => {
      if (missingFile(error)) return undefined
      throw error
    })

    if (text === undefined) return { sessionId, exists: false, rev: "", elements: [] }

    try {
      const data: unknown = JSON.parse(text)

      if (!isRecord(data) || data.type !== "excalidraw") throw invalidBoard("not a scene")
      return {
        sessionId,
        exists: true,
        rev: createHash("sha256").update(text).digest("hex").slice(0, 16),
        elements: readElements(data.elements),
        appState: readFields(data.appState, "appState"),
        files: readFields(data.files, "files"),
        updatedAt: Math.round((await stat(path)).mtimeMs),
      }
    } catch (error) {
      if (!(error instanceof SyntaxError || error instanceof BoardError)) throw error
      throw new BoardError("BOARD_CORRUPTED", `The board file is corrupted: ${path}`)
    }
  }

  private async store(
    { sessionId, rev }: SessionBoard,
    scene: { elements: BoardElement[]; appState: Fields; files: Fields },
    source: BoardSource,
  ): Promise<SessionBoardSummary> {
    const text = `${JSON.stringify(
      {
        type: "excalidraw",
        version: 2,
        source: "piggy",
        elements: scene.elements,
        appState: Object.fromEntries(
          Object.entries(scene.appState).filter(([key]) => APP_STATE_KEYS.includes(key)),
        ),
        files: usedFiles(scene.elements, scene.files),
      },
      null,
      2,
    )}\n`

    await writeTextAtomic(this.file(sessionId), text, { mode: 0o600 })
    const summary = boardSummary(await this.load(sessionId))

    if (summary.rev !== rev) this.emit({ type: "session_board_updated", source, ...summary })
    return summary
  }

  private emit(event: BoardEvent): void {
    try {
      this.onEvent?.(event)
    } catch (error) {
      console.error("session boards listener failed:", error)
    }
  }
}
