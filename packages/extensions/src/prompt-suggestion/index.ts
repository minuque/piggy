import {
  convertToLlm,
  getAgentDir,
  SettingsManager,
  type ContextWithSystemEvent,
  type ExtensionAPI,
  type ExtensionContext,
} from "@earendil-works/pi-coding-agent"
import { SUGGESTION_CHANNEL, type SuggestionRequest } from "@piggy/protocol/source"
import { configuredModel, readSettingsLayers } from "../model-call.ts"
import {
  cleanSuggestion,
  recentTurn,
  SUGGESTION_INSTRUCTION,
  SUGGESTION_SYSTEM_PROMPT,
} from "./prompt.ts"

const EXTENSION_ID = "prompt-suggestion"
const USAGE_KIND = "prompt_suggestion"
const TIMEOUT_MS = 30_000
const MAX_TOKENS = 200

type Messages = ContextWithSystemEvent["messages"]
type Model = NonNullable<ExtensionContext["model"]>

interface SentContext {
  messages: Messages
  model: Model
  thinking: ReturnType<ExtensionAPI["getThinkingLevel"]>
}

function modelSetting(cwd: string): string {
  return readSettingsLayers(EXTENSION_ID, cwd).reduce(
    (current, layer) => (typeof layer.model === "string" ? layer.model.trim() : current),
    "",
  )
}

function blocksImages(ctx: ExtensionContext): boolean {
  return SettingsManager.create(ctx.cwd, getAgentDir()).getBlockImages()
}

function isSame(model: Model, other: { provider: string; id: string }): boolean {
  return model.provider === other.provider && model.id === other.id
}

export default function promptSuggestion(pi: ExtensionAPI) {
  let context: ExtensionContext | undefined
  let sent: SentContext | undefined
  let cacheMissed = false

  const cachedRequest = (ctx: ExtensionContext, model: Model, last: SentContext | undefined) => {
    if (!last || cacheMissed || !isSame(model, last.model)) return undefined
    if (pi.getThinkingLevel() !== last.thinking) return undefined
    const reply = ctx.sessionManager
      .getBranch()
      .flatMap((entry) => (entry.type === "message" ? [entry.message] : []))
      .at(-1)

    if (reply?.role !== "assistant" || reply.usage.cacheRead <= 0) return undefined
    if (!isSame(model, { provider: reply.provider, id: reply.model }) || blocksImages(ctx))
      return undefined
    return {
      context: {
        messages: convertToLlm([
          ...last.messages,
          reply,
          { role: "user", content: SUGGESTION_INSTRUCTION, timestamp: Date.now() },
        ]),
      },
      options: {
        sessionId: ctx.sessionManager.getSessionId(),
        disableContinuation: true,
        ...(last.thinking === "off" ? {} : { reasoning: last.thinking }),
      },
    }
  }

  const recentRequest = (ctx: ExtensionContext, model: Model) => {
    const turn = recentTurn(ctx.sessionManager.getBranch())

    if (!turn) return undefined
    return {
      context: {
        systemPrompt: SUGGESTION_SYSTEM_PROMPT,
        messages: [{ role: "user" as const, content: turn, timestamp: Date.now() }],
      },
      options: model.reasoning ? { reasoning: "low" as const } : { maxTokens: MAX_TOKENS },
    }
  }

  const generate = async (
    ctx: ExtensionContext,
    last: SentContext | undefined,
    cancelled: AbortSignal,
  ): Promise<string | undefined> => {
    const chosen = configuredModel(ctx, modelSetting(ctx.cwd))
    const model = chosen ?? ctx.model

    if (!model) return undefined
    const cached = cachedRequest(ctx, model, last)
    const request = cached ?? recentRequest(ctx, model)

    if (!request) return undefined
    const signal = AbortSignal.any([cancelled, AbortSignal.timeout(TIMEOUT_MS)])
    const message = await ctx.modelRegistry
      .streamSimple(model, request.context, { ...request.options, maxRetries: 0, signal })
      .result()

    if (cancelled.aborted || message.stopReason === "error" || message.stopReason === "aborted")
      return undefined
    if (cached && message.usage.cacheRead <= 0) cacheMissed = true
    if (typeof pi.appendUsage === "function")
      pi.appendUsage({
        kind: USAGE_KIND,
        provider: message.provider,
        model: message.responseModel ?? message.model,
        usage: message.usage,
      })
    if (message.stopReason !== "stop") return undefined
    return cleanSuggestion(
      message.content.map((part) => (part.type === "text" ? part.text : "")).join(""),
    )
  }

  const off = pi.events.on(SUGGESTION_CHANNEL, (data) => {
    const request = data as SuggestionRequest
    const ctx = context

    if (!ctx || request.sessionId !== ctx.sessionManager.getSessionId()) return
    const last = sent
    sent = undefined
    void generate(ctx, last, request.signal).then(
      (text) => request.respond(text ?? ""),
      () => request.respond(""),
    )
  })

  pi.on("session_start", (_event, ctx) => {
    context = ctx
  })

  pi.on("context_with_system", (event, ctx) => {
    sent = ctx.model
      ? { messages: event.messages, model: ctx.model, thinking: pi.getThinkingLevel() }
      : undefined
  })

  pi.on("session_compact", () => {
    sent = undefined
  })

  pi.on("session_shutdown", () => {
    off()
    context = undefined
    sent = undefined
  })
}
