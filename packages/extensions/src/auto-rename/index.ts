import {
  getAgentDir,
  SettingsManager,
  type ExtensionAPI,
  type ExtensionContext,
} from "@earendil-works/pi-coding-agent"

import {
  loadAutoRenameConfig,
  parseModelSpec,
  type AutoRenameConfig,
  type AutoRenameLanguage,
} from "./config.ts"

const MAX_SNIPPET_CHARS = 1200
const MAX_TITLE_CHARS = 48
const TITLE_MAX_TOKENS = 64

type ContentBlock = { type?: unknown; text?: unknown }

function extractMessageText(content: unknown): string {
  if (typeof content === "string") return content.replace(/\s+/g, " ").trim()

  if (!Array.isArray(content)) return ""
  const parts: string[] = []

  for (const block of content as ContentBlock[]) {
    if (block && block.type === "text" && typeof block.text === "string") {
      parts.push(block.text)
    }
  }

  return parts.join(" ").replace(/\s+/g, " ").trim()
}

function truncate(text: string, limit: number): string {
  return text.length > limit ? `${text.slice(0, limit)}…` : text
}

export function collectSnippet(
  ctx: Pick<ExtensionContext, "sessionManager">,
  options: { includeAssistant: boolean; fallbackUserText?: string },
): { userCount: number; snippet: string } {
  const branch = ctx.sessionManager.getBranch()
  const users: string[] = []
  const assistants: string[] = []

  for (const entry of branch) {
    if (entry.type !== "message") continue

    if (entry.message.role === "user") {
      const text = extractMessageText(entry.message.content)

      if (text) users.push(text)
    } else if (options.includeAssistant && entry.message.role === "assistant") {
      const text = extractMessageText(entry.message.content)

      if (text) assistants.push(text)
    }
  }

  if (users.length === 0 && options.fallbackUserText?.trim()) {
    users.push(options.fallbackUserText.replace(/\s+/g, " ").trim())
  }

  const parts: string[] = []

  if (users[0]) parts.push(`User: ${truncate(users[0], MAX_SNIPPET_CHARS)}`)

  if (options.includeAssistant && assistants[0]) {
    parts.push(`Assistant: ${truncate(assistants[0], Math.floor(MAX_SNIPPET_CHARS / 2))}`)
  }

  return { userCount: users.length, snippet: parts.join("\n") }
}

function hasAssistantReply(ctx: Pick<ExtensionContext, "sessionManager">): boolean {
  return ctx.sessionManager
    .getBranch()
    .some(
      (entry) =>
        entry.type === "message" &&
        entry.message.role === "assistant" &&
        extractMessageText(entry.message.content) !== "",
    )
}

export function buildTitlePrompt(
  snippet: string,
  language: AutoRenameLanguage,
): {
  systemPrompt: string
  userPrompt: string
} {
  const langRule =
    language === "zh"
      ? "Output in Simplified Chinese (6 to 18 characters)."
      : language === "en"
        ? "Output in English (3 to 7 words)."
        : "Match the user's language (6 to 18 characters for Chinese, 3 to 7 words for English)."

  return {
    systemPrompt: `You generate short, descriptive titles for developer chat sessions. ${langRule} Return only the plain title text on a single line with no quotes, markdown, numbering, or trailing period.`,
    userPrompt: `Create a concise session title for this conversation:\n\n${snippet}`,
  }
}

export function cleanTitle(raw: string): string | undefined {
  const firstLine = raw
    .split(/\r?\n/)
    .map((line) => line.trim())
    .find((line) => line.length > 0)

  if (!firstLine) return undefined
  const stripped = firstLine
    .replace(/^#+\s*/, "")
    .replace(/^["'“”‘’`「」]+|["'“”‘’`「」]+$/g, "")
    .replace(/^(?:title|标题)\s*[:：]\s*/i, "")
    .replace(/^["'“”‘’`「」]+|["'“”‘’`「」]+$/g, "")
    .replace(/[。．.!！?？:：;；]+$/g, "")
    .replace(/\s+/g, " ")
    .trim()

  if (!stripped) return undefined
  return stripped.length > MAX_TITLE_CHARS ? stripped.slice(0, MAX_TITLE_CHARS).trim() : stripped
}

function usableModel(ctx: ExtensionContext, provider: string | undefined, id: string | undefined) {
  if (!provider || !id) return undefined
  const found = ctx.modelRegistry.find(provider, id)
  return found && ctx.modelRegistry.hasConfiguredAuth(found) ? found : undefined
}

function defaultModel(ctx: ExtensionContext) {
  try {
    const settings = SettingsManager.create(ctx.cwd, getAgentDir())
    return usableModel(ctx, settings.getDefaultProvider(), settings.getDefaultModel())
  } catch {
    return undefined
  }
}

function resolveNamingModel(ctx: ExtensionContext, spec: string) {
  const parsed = parseModelSpec(spec)
  return usableModel(ctx, parsed?.provider, parsed?.id) ?? defaultModel(ctx) ?? ctx.model
}

async function generateTitle(
  ctx: ExtensionContext,
  cfg: AutoRenameConfig,
  snippet: string,
  signal: AbortSignal,
): Promise<string | undefined> {
  const model = resolveNamingModel(ctx, cfg.model)

  if (!model) return undefined
  const { systemPrompt, userPrompt } = buildTitlePrompt(snippet, cfg.language)

  try {
    const stream = ctx.modelRegistry.streamSimple(
      model,
      {
        systemPrompt,
        messages: [{ role: "user", content: userPrompt, timestamp: Date.now() }],
      },
      model.reasoning && cfg.thinking !== "off"
        ? { reasoning: cfg.thinking, signal }
        : { maxTokens: TITLE_MAX_TOKENS, signal },
    )
    const message = await stream.result()

    if (signal.aborted || message.stopReason === "error" || message.stopReason === "aborted") {
      return undefined
    }

    return cleanTitle(extractMessageText(message.content))
  } catch {
    return undefined
  }
}

export default function autoRename(pi: ExtensionAPI) {
  let attempted = false
  let inflight: AbortController | undefined

  const cancelInflight = () => {
    inflight?.abort()
    inflight = undefined
  }

  const runAuto = (
    ctx: ExtensionContext,
    cfg: AutoRenameConfig,
    snippet: string,
    options: { overwrite: boolean; notify: boolean },
  ): Promise<string | undefined> => {
    cancelInflight()
    const controller = new AbortController()
    inflight = controller

    return generateTitle(ctx, cfg, snippet, controller.signal)
      .then((title) => {
        if (inflight === controller) inflight = undefined

        if (!title || controller.signal.aborted) return undefined

        if (!options.overwrite && pi.getSessionName()) return undefined
        pi.setSessionName(title)

        if (options.notify && ctx.hasUI) ctx.ui.notify(title, "info")
        return title
      })
      .catch(() => {
        if (inflight === controller) inflight = undefined
        return undefined
      })
  }

  pi.on("session_start", (_event, ctx) => {
    cancelInflight()
    const { userCount, snippet } = collectSnippet(ctx, { includeAssistant: true })
    attempted = Boolean(pi.getSessionName()) || userCount > 0

    if (pi.getSessionName() || userCount !== 1 || !hasAssistantReply(ctx)) return
    void runAuto(ctx, loadAutoRenameConfig(ctx.cwd), snippet, { overwrite: false, notify: false })
  })

  pi.on("message_end", (event, ctx) => {
    if (event.message.role !== "user" || attempted || pi.getSessionName()) return
    const cfg = loadAutoRenameConfig(ctx.cwd)

    if (cfg.timing !== "on_first_message") return
    const text = extractMessageText(event.message.content)

    if (!text) return
    const { userCount, snippet } = collectSnippet(ctx, {
      includeAssistant: false,
      fallbackUserText: text,
    })

    if (userCount > 1 || !snippet) {
      attempted = true
      return
    }

    attempted = true
    void runAuto(ctx, cfg, snippet, { overwrite: false, notify: false })
  })

  pi.on("agent_settled", (event, ctx) => {
    if (event.aborted || attempted || pi.getSessionName()) return
    const cfg = loadAutoRenameConfig(ctx.cwd)

    if (cfg.timing !== "after_first_turn") return
    const { userCount, snippet } = collectSnippet(ctx, { includeAssistant: true })

    if (userCount !== 1 || !snippet) {
      if (userCount > 1) attempted = true
      return
    }

    attempted = true
    void runAuto(ctx, cfg, snippet, { overwrite: false, notify: false })
  })

  pi.on("session_shutdown", () => {
    cancelInflight()
  })

  pi.registerCommand("auto-rename", {
    description: "Generate or set the current session title",
    handler: async (args, ctx) => {
      const explicit = args.trim()

      if (explicit) {
        const cleaned = cleanTitle(explicit)

        if (cleaned) {
          pi.setSessionName(cleaned)
          attempted = true

          if (ctx.hasUI) ctx.ui.notify(cleaned, "info")
        }

        return
      }

      const { snippet } = collectSnippet(ctx, { includeAssistant: true })

      if (!snippet) return
      const cfg = loadAutoRenameConfig(ctx.cwd)
      attempted = true
      await runAuto(ctx, cfg, snippet, { overwrite: true, notify: true })
    },
  })
}
