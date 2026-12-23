import type { IncomingMessage } from "node:http"
import { GatewayError } from "../core/runtime-types.js"
import { BoardError } from "../store/board-skeleton.js"
import { boardSummary, type SessionBoardsStore } from "../store/session-boards.js"
import type { GatewayHandlers } from "./gateway-broker.js"
import { HttpError, type HttpDeps, type HttpRouteTable } from "./router.js"

const SCENE_MAX_BYTES = 64 * 1024 * 1024

type BoardDeps = HttpDeps & { boards: SessionBoardsStore }

async function readScene(req: IncomingMessage): Promise<Record<string, unknown>> {
  const chunks: Buffer[] = []
  let size = 0

  for await (const chunk of req as AsyncIterable<Buffer>) {
    size += chunk.length
    if (size > SCENE_MAX_BYTES) throw new HttpError(413, "PAYLOAD_TOO_LARGE")
    chunks.push(chunk)
  }

  try {
    const parsed: unknown = JSON.parse(Buffer.concat(chunks).toString("utf8"))

    if (parsed && typeof parsed === "object" && !Array.isArray(parsed))
      return parsed as Record<string, unknown>
  } catch {}
  throw new HttpError(400, "INVALID_REQUEST")
}

export const boardRoutes = {
  "GET /api/v1/platform/boards/:sessionId": async ({ params, deps }) => ({
    board: await deps.boards.read(params.sessionId),
  }),

  "PUT /api/v1/platform/boards/:sessionId": async ({ req, params, deps }) =>
    deps.boards.save(params.sessionId, await readScene(req)),

  "GET /api/v1/platform/boards/:sessionId/summary": async ({ params, deps }) => ({
    summary: boardSummary(await deps.boards.read(params.sessionId)),
  }),

  "GET /api/v1/platform/boards/:sessionId/elements": async ({ url, params, deps }) => {
    const ids = url.searchParams.get("ids")
    const { rev, elements } = await deps.boards.slim(
      params.sessionId,
      ids === null ? undefined : ids.split(",").filter(Boolean),
    )
    return { rev, elements }
  },

  "POST /api/v1/platform/boards/:sessionId/elements": async ({ req, params, deps }) => {
    const { elements, files, replace } = await readScene(req)
    return deps.boards.applyElements(params.sessionId, { elements, files, replace }, "user")
  },
} satisfies HttpRouteTable<BoardDeps>

export function boardError(error: unknown): HttpError | undefined {
  if (!(error instanceof BoardError)) return undefined
  const status = { INVALID_REQUEST: 400, NOT_FOUND: 404, BOARD_CORRUPTED: 409 }
  return new HttpError(status[error.code], error.code, error.message)
}

async function run<T>(work: Promise<T>): Promise<T> {
  try {
    return await work
  } catch (error) {
    if (!(error instanceof BoardError)) throw error
    const code = {
      INVALID_REQUEST: "invalid_request",
      NOT_FOUND: "not_found",
      BOARD_CORRUPTED: "internal_error",
    } as const
    throw new GatewayError(code[error.code], error.message)
  }
}

export function boardCalls(store: SessionBoardsStore): GatewayHandlers {
  return {
    "board.read": async ({ op, sessionId }) => ({ op, ...(await run(store.slim(sessionId))) }),
    "board.add": async ({ op, sessionId, elements, expectedRev }) => ({
      op,
      ...(await run(store.add(sessionId, elements, expectedRev))),
    }),
    "board.update": async ({ op, sessionId, patches, expectedRev }) => ({
      op,
      ...(await run(store.update(sessionId, patches, expectedRev))),
    }),
    "board.remove": async ({ op, sessionId, ids, clear, expectedRev }) => ({
      op,
      ...(await run(store.remove(sessionId, ids, clear === true, expectedRev))),
    }),
    "board.apply_elements": async ({ op, sessionId, ...input }) => ({
      op,
      ...(await run(store.applyElements(sessionId, input, "agent"))),
    }),
  }
}
