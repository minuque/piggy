import type { AgentConfigScope } from "@piggy/protocol"
import {
  createPrompt,
  isKnownPromptPath,
  isValidPromptName,
  listPrompts,
  readPromptFile,
  setPromptEnabled,
} from "../domains/extensions/index.js"
import type { PiHostService } from "../app/service.js"
import { HttpError, type HttpDeps, type HttpRouteTable } from "./router.js"

export type PromptRouteDeps = HttpDeps & { hostService: PiHostService }

interface PromptRouteHelpers {
  scopeOf: (raw: unknown, deps: PromptRouteDeps) => Promise<AgentConfigScope>
  changed: (deps: PromptRouteDeps, scope: AgentConfigScope) => void
}

function text(value: unknown): string {
  return typeof value === "string" ? value.trim() : ""
}

async function knownPrompt(deps: PromptRouteDeps, scope: AgentConfigScope, path: string) {
  if (!path || !(await isKnownPromptPath(deps.hostService.agentDir, scope, path))) {
    throw new HttpError(403, "FORBIDDEN")
  }

  return path
}

export function createPromptRoutes({ scopeOf, changed }: PromptRouteHelpers) {
  return {
    "GET /api/v1/platform/prompt-settings": async ({ url, deps }) =>
      listPrompts(deps.hostService.agentDir, await scopeOf(url.searchParams.get("scope"), deps)),

    "POST /api/v1/platform/prompt-settings": async (ctx) => {
      const payload = await ctx.json()
      const scope = await scopeOf(payload.scope, ctx.deps)
      const name = text(payload.name)

      if (!isValidPromptName(name)) throw new HttpError(400, "INVALID_REQUEST")
      const filePath = await createPrompt(ctx.deps.hostService.agentDir, scope, name)

      if (!filePath) throw new HttpError(409, "PROMPT_EXISTS")
      if (scope === "global") await ctx.deps.hostService.providers.reloadSettings()
      changed(ctx.deps, scope)
      return { filePath }
    },

    "GET /api/v1/platform/prompt-settings/file": async ({ url, deps }) => {
      const scope = await scopeOf(url.searchParams.get("scope"), deps)
      return readPromptFile(await knownPrompt(deps, scope, text(url.searchParams.get("path"))))
    },

    "PATCH /api/v1/platform/prompt-settings/enabled": async (ctx) => {
      const payload = await ctx.json()
      const scope = await scopeOf(payload.scope, ctx.deps)
      const path = await knownPrompt(ctx.deps, scope, text(payload.filePath))

      if (typeof payload.enabled !== "boolean") throw new HttpError(400, "INVALID_REQUEST")
      await setPromptEnabled(ctx.deps.hostService.agentDir, scope, path, payload.enabled)

      if (scope === "global") await ctx.deps.hostService.providers.reloadSettings()
      changed(ctx.deps, scope)
      return { ok: true }
    },
  } satisfies Partial<HttpRouteTable<PromptRouteDeps>>
}
