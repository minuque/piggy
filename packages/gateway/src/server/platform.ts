import type { IncomingMessage, ServerResponse } from "node:http"
import { localEnvironment } from "@piggy/environment"
import {
  AttachmentError,
  type AttachmentErrorCode,
  sanitizeMimeType,
} from "../domains/session/index.js"
import { UsageValidationError } from "../domains/usage/index.js"
import { GatewayError, SessionNotFoundError } from "../core/runtime-types.js"
import type { PiHostService } from "../app/service.js"
import type { DirectoryPort } from "../infra/directory.js"
import { readGitCommits, readGitDiff, readGitFileDiff } from "../infra/git-diff.js"
import { KeybindingsError, type KeybindingsStore } from "../store/keybindings.js"
import {
  PreferencesCorruptedError,
  PreferencesError,
  type PreferencesStore,
} from "../store/preferences.js"
import {
  SessionArchivesCorruptedError,
  SessionArchivesError,
  type SessionArchivesStore,
} from "../store/session-archives.js"
import type { SessionBoardsStore } from "../store/session-boards.js"
import type { DailyNotesStore } from "../store/daily-notes.js"
import type { A2a } from "./a2a.js"
import { boardError, boardRoutes } from "./boards.js"
import type { Dispatcher } from "./dispatcher.js"
import { dailyError, dailyRoutes } from "./daily.js"
import { FileListings } from "./file-listings.js"
import { fsRoutes } from "./fs-routes.js"
import { usageRoutes, type UsageRequestDeps } from "./usage.js"
import {
  HttpError,
  HttpRouter,
  type HttpRouteTable,
  type MapError,
  defaultMapError,
} from "./router.js"

export type PlatformRequestDeps = UsageRequestDeps & {
  hostService: PiHostService
  platformPort: DirectoryPort
  preferences: PreferencesStore
  sessionArchives: SessionArchivesStore
  a2a: Pick<A2a, "forget">
  dispatcher: Pick<Dispatcher, "forget">
  keybindings: KeybindingsStore
  dailyNotes: DailyNotesStore
  boards: SessionBoardsStore
  sessions: {
    evictSession(sessionId: string): Promise<void>
  }
}

function attachmentStatus(code: AttachmentErrorCode): number {
  return code === "PAYLOAD_TOO_LARGE" ? 413 : 400
}

const fileListings = new FileListings(localEnvironment)

function sessionIds({ ids }: Record<string, unknown>): string[] {
  if (!Array.isArray(ids) || ids.length === 0) throw new HttpError(400, "INVALID_REQUEST")
  return ids.map((id) => {
    if (typeof id !== "string" || !id) throw new HttpError(400, "INVALID_REQUEST")
    return id
  })
}

async function removeSessions(
  deps: PlatformRequestDeps,
  ids: readonly string[],
  discardFiles: boolean,
): Promise<{ deleted: string[]; failed: { id: string; message: string }[] }> {
  const plan = await deps.hostService.removalPlan(ids)

  if (plan.files > 0 && !discardFiles)
    throw new HttpError(409, "SESSION_FILES", `会话目录里还有 ${plan.files} 个文件`)
  const failures = new Map<readonly string[], string>()

  for (const group of plan.groups) {
    try {
      for (const id of group) await deps.sessions.evictSession(id)
    } catch (error) {
      if (!(error instanceof GatewayError)) throw error
      failures.set(group, error.message)
    }
  }

  const blocked = await deps.hostService.discardFolders(
    plan.groups.filter((group) => !failures.has(group)).flat(),
    { discardFiles },
  )

  for (const group of plan.groups) {
    const id = group.find((member) => blocked.has(member))
    if (id !== undefined) failures.set(group, blocked.get(id)!)
  }

  const ready = plan.groups.filter((group) => !failures.has(group)).flat()

  if (ready.length > 0) await deps.hostService.deleteSessions(ready, { discardFiles })
  await deps.sessionArchives.remove(ready)

  for (const id of ready) {
    await deps.a2a.forget(id)
    await deps.dispatcher.forget(id)
    await deps.boards.forget(id)
  }

  const requested = new Set(ids)

  return {
    deleted: ready,
    failed: [...failures].flatMap(([group, message]) =>
      group.filter((id) => requested.has(id)).map((id) => ({ id, message })),
    ),
  }
}

const platformRoutes = {
  "POST /api/v1/platform/authorize-workspace": async (ctx) => {
    const { hostService, platformPort } = ctx.deps
    const payload = await ctx.json()
    const raw = typeof payload.path === "string" ? payload.path.trim() : ""

    if (!raw) throw new HttpError(400, "INVALID_REQUEST")
    const valid = await platformPort.validateDirectory(raw)

    if (!valid) throw new HttpError(400, "INVALID_REQUEST")
    await hostService.authorizeWorkspace(valid)
    return { path: valid }
  },

  "GET /api/v1/platform/preferences": async ({ deps }) => ({
    ...(await deps.preferences.read()),
    file: deps.preferences.path,
  }),

  "PATCH /api/v1/platform/preferences": async (ctx) => ({
    preferences: await ctx.deps.preferences.patch(await ctx.json()),
  }),

  "GET /api/v1/platform/keybindings": async ({ deps }) => deps.keybindings.read(),

  "PATCH /api/v1/platform/keybindings": async (ctx) => ctx.deps.keybindings.patch(await ctx.json()),

  "DELETE /api/v1/platform/keybindings": async ({ deps }) => deps.keybindings.reset(),

  "GET /api/v1/platform/session-archives": async ({ deps }) => deps.sessionArchives.read(),

  "PATCH /api/v1/platform/session-archives": async (ctx) => ({
    archives: await ctx.deps.sessionArchives.patch(await ctx.json()),
  }),

  "GET /api/v1/platform/session-cards": async ({ deps }) => ({
    cards: await deps.hostService.listSessionCards(),
  }),

  "GET /api/v1/platform/context-usage": async ({ url, deps }) => {
    const sessionId = url.searchParams.get("sessionId") ?? ""
    const previewParam = url.searchParams.get("preview")

    if (!sessionId) throw new HttpError(400, "INVALID_REQUEST")

    if (previewParam !== null && previewParam !== "1") throw new HttpError(400, "INVALID_REQUEST")

    const usage = deps.hostService.contextUsage(sessionId, previewParam === "1")
    return { usage: usage ?? null, preview: usage?.preview ?? null }
  },

  "GET /api/v1/platform/transcript/item": async ({ url, deps }) => {
    const sessionId = url.searchParams.get("sessionId") ?? ""
    const id = url.searchParams.get("id") ?? ""

    if (!sessionId || !id) throw new HttpError(400, "INVALID_REQUEST")
    const item = await deps.hostService.transcriptItem(sessionId, id)

    if (!item) throw new HttpError(404, "NOT_FOUND")
    return { item }
  },

  "GET /api/v1/platform/transcript/image": async ({ url, res, deps }) => {
    const sessionId = url.searchParams.get("sessionId") ?? ""
    const itemId = url.searchParams.get("itemId") ?? ""
    const rawIndex = url.searchParams.get("index") ?? ""
    const index = Number(rawIndex)

    if (!sessionId || !itemId || rawIndex === "" || !Number.isInteger(index) || index < 0)
      throw new HttpError(400, "INVALID_REQUEST")
    const image = await deps.hostService.transcriptImage(sessionId, itemId, index)

    if (!image) throw new HttpError(404, "NOT_FOUND")
    res.writeHead(200, {
      "Content-Type": image.mimeType,
      "Content-Length": String(image.buffer.length),
      "Cache-Control": "private, max-age=3600, immutable",
      "Content-Security-Policy": "sandbox",
      "X-Content-Type-Options": "nosniff",
      "Referrer-Policy": "no-referrer",
    })
    res.end(image.buffer)
  },

  "GET /api/v1/platform/sessions/:sessionId/export": async ({ url, res, params, deps }) => {
    const format = url.searchParams.get("format")

    if (format !== "jsonl" && format !== "html") throw new HttpError(400, "INVALID_REQUEST")
    const file = await deps.hostService.exportSession(params.sessionId, format)

    res.writeHead(200, {
      "Content-Type": file.contentType,
      "Content-Disposition": `attachment; filename="${file.filename}"`,
      "Cache-Control": "no-store",
      "X-Content-Type-Options": "nosniff",
    })
    res.end(file.content)
  },

  "GET /api/v1/platform/transcript": async ({ url, deps }) => {
    const sessionId = url.searchParams.get("sessionId") ?? ""

    if (!sessionId) throw new HttpError(400, "INVALID_REQUEST")
    const known = url.searchParams.get("known") ?? undefined
    const after = url.searchParams.get("after") ?? undefined
    const before = url.searchParams.get("before") ?? undefined
    return deps.hostService.sessionTranscript(sessionId, { known, after, before })
  },

  "POST /api/v1/platform/rename-session": async (ctx) => {
    const payload = await ctx.json()
    const id = typeof payload.id === "string" ? payload.id : ""

    if (!id) throw new HttpError(400, "INVALID_REQUEST")
    await ctx.deps.hostService.renameSession(
      id,
      typeof payload.name === "string" ? payload.name : "",
    )
    return { ok: true }
  },

  "POST /api/v1/platform/session-removal": async (ctx) => {
    const { files, folder, subagents, sideChats } = await ctx.deps.hostService.removalPlan(
      sessionIds(await ctx.json()),
    )
    return { files, ...(folder ? { folder } : {}), subagents, sideChats }
  },

  "POST /api/v1/platform/delete-sessions": async (ctx) => {
    const payload = await ctx.json()
    return removeSessions(ctx.deps, sessionIds(payload), payload.discardFiles === true)
  },

  "GET /api/v1/platform/files": async ({ url, deps }) => {
    const cwd = url.searchParams.get("cwd")?.trim() ?? ""

    if (!cwd || !(await deps.hostService.isKnownWorkspace(cwd)))
      throw new HttpError(403, "FORBIDDEN")

    return { entries: await fileListings.search(cwd, url.searchParams.get("q") ?? "") }
  },

  "GET /api/v1/platform/skills": async ({ url, deps }) => {
    const cwd = url.searchParams.get("cwd")?.trim() ?? ""
    const sessionId = url.searchParams.get("sessionId")?.trim() || undefined

    if (cwd && !(await deps.hostService.isKnownWorkspace(cwd)))
      throw new HttpError(403, "FORBIDDEN")
    return deps.hostService.workspaceCommands(cwd || undefined, sessionId)
  },

  "GET /api/v1/platform/git/diff": async ({ url, deps }) => {
    const cwd = url.searchParams.get("cwd")?.trim() ?? ""

    if (!cwd || !(await deps.hostService.isKnownWorkspace(cwd)))
      throw new HttpError(403, "FORBIDDEN")
    const base = url.searchParams.get("base")?.trim() || undefined
    const commit = url.searchParams.get("commit")?.trim() || undefined
    const ignoreWhitespace = url.searchParams.get("ignoreWhitespace") === "1"
    if (!deps.hostService.workspace.showsGit(cwd)) return { diff: null }
    return { diff: await readGitDiff(cwd, { base, commit, ignoreWhitespace }) }
  },

  "GET /api/v1/platform/git/commits": async ({ url, deps }) => {
    const cwd = url.searchParams.get("cwd")?.trim() ?? ""

    if (!cwd || !(await deps.hostService.isKnownWorkspace(cwd)))
      throw new HttpError(403, "FORBIDDEN")
    const rawLimit = Number(url.searchParams.get("limit") ?? "")
    const limit = Number.isFinite(rawLimit) && rawLimit > 0 ? rawLimit : 60
    return readGitCommits(cwd, limit)
  },

  "GET /api/v1/platform/git/file": async ({ url, deps }) => {
    const cwd = url.searchParams.get("cwd")?.trim() ?? ""
    const filePath = url.searchParams.get("path")?.trim() ?? ""

    if (!cwd || !(await deps.hostService.isKnownWorkspace(cwd)))
      throw new HttpError(403, "FORBIDDEN")
    if (!filePath) throw new HttpError(400, "INVALID_REQUEST")
    const base = url.searchParams.get("base")?.trim() || undefined
    const commit = url.searchParams.get("commit")?.trim() || undefined
    const result = await readGitFileDiff(cwd, filePath, { base, commit })
    if (!result) throw new HttpError(400, "INVALID_REQUEST")
    return result
  },

  "POST /api/v1/platform/attachments/stage": async (ctx) => {
    const { attachments } = ctx.deps.hostService
    const params = ctx.url.searchParams

    try {
      const { id } = await attachments.stage({
        batch: params.get("batch") ?? "",
        name: params.get("name") ?? "",
        mimeType: sanitizeMimeType(params.get("mimeType") ?? ""),
        stream: ctx.req,
      })
      return { id }
    } catch (error) {
      if (error instanceof AttachmentError)
        throw new HttpError(attachmentStatus(error.code), error.code)
      throw error
    }
  },

  "POST /api/v1/platform/attachments/discard": async (ctx) => {
    const payload = await ctx.json()
    const batch = typeof payload.batch === "string" ? payload.batch : ""
    const ids: unknown = payload.ids

    if (!batch) throw new HttpError(400, "INVALID_REQUEST")
    if (ids !== undefined && !(Array.isArray(ids) && ids.every((id) => typeof id === "string")))
      throw new HttpError(400, "INVALID_REQUEST")
    await ctx.deps.hostService.attachments.discard(batch, ids)
    return { ok: true }
  },
} satisfies HttpRouteTable<PlatformRequestDeps>
const platformError: MapError = (error, route) => {
  if (error instanceof SessionNotFoundError) return new HttpError(404, "NOT_FOUND")

  if (error instanceof PreferencesError) return new HttpError(400, "INVALID_REQUEST")

  if (error instanceof PreferencesCorruptedError) return new HttpError(409, "PREFERENCES_CORRUPTED")

  if (error instanceof KeybindingsError)
    return error.code === "INVALID_REQUEST"
      ? new HttpError(400, "INVALID_REQUEST")
      : new HttpError(409, "INVALID_KEYBINDINGS_JSON")

  if (error instanceof SessionArchivesError) return new HttpError(400, "INVALID_REQUEST")

  if (error instanceof SessionArchivesCorruptedError)
    return new HttpError(409, "SESSION_ARCHIVES_CORRUPTED")

  if (error instanceof UsageValidationError)
    return new HttpError(400, "INVALID_REQUEST", error.message)

  const known = dailyError(error) ?? boardError(error)

  if (known) return known

  if (error instanceof GatewayError) {
    if (error.code === "busy") return new HttpError(409, "BUSY", error.message)

    if (error.code === "invalid_request") return new HttpError(400, "INVALID_REQUEST")
  }

  return defaultMapError(error, route)
}
const platformRouter = new HttpRouter<PlatformRequestDeps>(
  { ...platformRoutes, ...fsRoutes, ...dailyRoutes, ...boardRoutes, ...usageRoutes },
  platformError,
)

export function handlePlatformRequest(
  req: IncomingMessage,
  res: ServerResponse,
  url: URL,
  deps: PlatformRequestDeps,
): Promise<boolean> {
  return platformRouter.handle(req, res, url, deps)
}
