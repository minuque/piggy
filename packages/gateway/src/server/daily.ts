import type { DailyEdit } from "@piggy/protocol"
import { GatewayError } from "../core/runtime-types.js"
import { DailyNotesError, type DailyNotesStore } from "../store/daily-notes.js"
import type { GatewayHandlers } from "./gateway-broker.js"
import { HttpError, type HttpDeps, type HttpRouteTable } from "./router.js"

type DailyDeps = HttpDeps & { dailyNotes: DailyNotesStore }

const dateOf = (url: URL) => url.searchParams.get("date")

export const dailyRoutes = {
  "GET /api/v1/platform/daily/note": async ({ url, deps }) => ({
    note: await deps.dailyNotes.read(dateOf(url)),
    comments: await deps.dailyNotes.comments(dateOf(url)),
  }),

  "PUT /api/v1/platform/daily/note": async (ctx) => {
    const { date, content, expectedRev } = await ctx.json()
    return ctx.deps.dailyNotes.save(date, content, expectedRev)
  },

  "GET /api/v1/platform/daily/summary": async ({ url, deps }) => ({
    summary: await deps.dailyNotes.summary(dateOf(url)),
  }),

  "GET /api/v1/platform/daily/notes": async ({ url, deps }) => ({
    summaries: await deps.dailyNotes.list(Number(url.searchParams.get("limit") ?? "") || undefined),
  }),

  "GET /api/v1/platform/daily/search": async ({ url, deps }) => ({
    hits: await deps.dailyNotes.search(url.searchParams.get("q")),
  }),

  "PUT /api/v1/platform/daily/focus": async (ctx) => {
    const { date, paragraphs } = await ctx.json()

    ctx.deps.dailyNotes.setFocus(date, paragraphs)
    return { ok: true }
  },

  "POST /api/v1/platform/daily/comments": async (ctx) => {
    const { date, quote, body } = await ctx.json()
    return { comment: await ctx.deps.dailyNotes.addComment(date, quote, body) }
  },

  "PATCH /api/v1/platform/daily/comments/:commentId": async (ctx) => {
    const { date, resolved, sessionId } = await ctx.json()
    return {
      comment: await ctx.deps.dailyNotes.patchComment(date, ctx.params.commentId, {
        resolved,
        sessionId,
      }),
    }
  },

  "PUT /api/v1/platform/daily/comments/:commentId": async (ctx) => {
    const { date, comment } = await ctx.json()
    return {
      comment: await ctx.deps.dailyNotes.restoreComment(date, ctx.params.commentId, comment),
    }
  },

  "DELETE /api/v1/platform/daily/comments/:commentId": async ({ url, params, deps }) => {
    await deps.dailyNotes.removeComment(dateOf(url), params.commentId)
    return { ok: true }
  },
} satisfies HttpRouteTable<DailyDeps>

export function dailyError(error: unknown): HttpError | undefined {
  if (!(error instanceof DailyNotesError)) return undefined
  const status = { INVALID_REQUEST: 400, NOT_FOUND: 404, DAILY_COMMENTS_CORRUPTED: 409 }
  return new HttpError(status[error.code], error.code, error.message)
}

async function run<T>(work: Promise<T>): Promise<T> {
  try {
    return await work
  } catch (error) {
    if (!(error instanceof DailyNotesError)) throw error
    const code = {
      INVALID_REQUEST: "invalid_request",
      NOT_FOUND: "not_found",
      DAILY_COMMENTS_CORRUPTED: "internal_error",
    } as const
    throw new GatewayError(code[error.code], error.message)
  }
}

export function dailyCalls(store: DailyNotesStore): GatewayHandlers {
  return {
    "daily.read": ({ date = store.today() }) =>
      run(
        (async () => ({
          op: "daily.read" as const,
          note: await store.read(date),
          comments: (await store.comments(date)).filter((item) => !item.resolved),
        }))(),
      ),
    "daily.list": async ({ limit }) => ({
      op: "daily.list",
      summaries: await run(store.list(limit)),
    }),
    "daily.search": async ({ query, limit }) => ({
      op: "daily.search",
      hits: await run(store.search(query, limit)),
    }),
    "daily.edit": async ({ op, sessionId: _sessionId, date = store.today(), ...edit }) => ({
      op,
      ...(await run(store.edit(date, edit as DailyEdit))),
    }),
    "daily.comment_resolve": async ({ op, commentId, date = store.today() }) => ({
      op,
      comment: await run(store.patchComment(date, commentId, { resolved: true })),
    }),
  }
}
