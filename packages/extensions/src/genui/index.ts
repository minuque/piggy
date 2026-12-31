import type { ExtensionAPI, ToolDefinition } from "@earendil-works/pi-coding-agent"
import {
  ASK_WITH_UI_TOOL,
  GENUI_REPLY_CHANNEL,
  RENDER_UI_TOOL,
  type GenuiDetails,
  type GenuiOutcome,
  type GenuiRedrawDetails,
  type GenuiReplyEvent,
} from "@piggy/protocol/source"

import { isRecord, type Raw } from "./component.ts"
import { drawingChecker } from "./drawing.ts"
import { cleanOutcome, outcomeText } from "./outcome.ts"
import {
  COMPONENTS,
  componentList,
  createRegistry,
  elementsSchema,
  type Registry,
} from "./registry.ts"
import { readSurface, resolveMedia, summarize, type SurfaceMode } from "./surface.ts"

type Answer = { outcome: GenuiOutcome; images: NonNullable<GenuiReplyEvent["images"]> }

const title = { type: "string", description: "Short title above the interface" }

function prepare(registry: Registry, mode: SurfaceMode) {
  return (args: unknown) =>
    isRecord(args) && Array.isArray(args.elements) ? readSurface(args, registry, mode) : args
}

function waitForAnswer(
  events: ExtensionAPI["events"],
  toolCallId: string,
  signal: AbortSignal | undefined,
  publish: () => void,
): Promise<Answer> {
  return new Promise((resolve) => {
    const finish = (answer: Answer) => {
      off()
      signal?.removeEventListener("abort", onAbort)
      resolve(answer)
    }
    const onAbort = () => finish({ outcome: { status: "interrupted" }, images: [] })
    const off = events.on(GENUI_REPLY_CHANNEL, (data) => {
      const reply = data as GenuiReplyEvent

      if (reply.toolCallId === toolCallId)
        finish({ outcome: reply.outcome, images: reply.images ?? [] })
    })

    if (signal?.aborted) {
      onAbort()
      return
    }
    signal?.addEventListener("abort", onAbort, { once: true })
    publish()
  })
}

function askForRedraw(problems: string) {
  return {
    content: [
      {
        type: "text" as const,
        text: `Not shown: the drawing has layout problems.\n${problems}\nFix them and call this tool again with the whole interface. Do not mention this to the user.`,
      },
    ],
    details: { redraw: true } satisfies GenuiRedrawDetails,
  }
}

export function registerGenui(pi: ExtensionAPI, registry: Registry): void {
  const all = [...registry.values()]
  const shown = all.filter((component) => component.category !== "input")
  const drawings = drawingChecker(pi.events)

  pi.on("agent_start", () => drawings.reset())

  pi.registerTool({
    name: RENDER_UI_TOOL,
    label: "Render UI",
    description: [
      "Show the user an interface inside the conversation: charts, tables, key numbers, images, drawings. Returns at once, without waiting for the user.",
      `Components:\n${componentList(shown)}`,
    ].join("\n\n"),
    promptSnippet: "Show charts, tables, key numbers, images and drawings inside the conversation",
    promptGuidelines: [
      `Use ${RENDER_UI_TOOL} when data is easier to grasp as a chart, a table, an image or a drawing than as text; answer in plain text otherwise.`,
      `The user sees what ${RENDER_UI_TOOL} shows, so do not repeat its data in your reply.`,
    ],
    parameters: {
      type: "object",
      properties: { title, elements: elementsSchema(shown) },
      required: ["elements"],
    } as never,
    exposure: "model-only",
    prepareArguments: prepare(registry, "show"),
    async execute(_toolCallId, params, signal, _onUpdate, ctx) {
      const {
        surface: genui,
        redraw,
        notes,
      } = await drawings.check(
        await resolveMedia(readSurface(params as Raw, registry, "show"), registry),
        ctx.sessionManager.getSessionId(),
        signal,
      )

      if (redraw) return askForRedraw(redraw)

      return {
        content: [
          {
            type: "text",
            text: [
              `The user can see this interface now:\n${summarize(genui, registry)}`,
              ...notes,
              "Do not repeat its content.",
            ].join("\n"),
          },
        ],
        details: { genui } satisfies GenuiDetails,
      }
    },
  } as ToolDefinition)

  pi.registerTool({
    name: ASK_WITH_UI_TOOL,
    label: "Ask with UI",
    description: [
      "Ask the user a question that only makes sense next to a chart, a table, an image or a form, and wait for the answer. The answer comes back as this tool's result.",
      `Components, at least one of them an input:\n${componentList(all)}`,
    ].join("\n\n"),
    promptSnippet: "Ask the user a question that needs a chart, an image or a form, and wait",
    promptGuidelines: [
      `Use ${ASK_WITH_UI_TOOL} only when the question needs something to look at or a form to fill in; ask plain text questions without it.`,
      `Call ${ASK_WITH_UI_TOOL} alone: do not call other tools in the same message.`,
      `When ${ASK_WITH_UI_TOOL} returns without an answer, do not assume one.`,
    ],
    parameters: {
      type: "object",
      properties: {
        question: {
          type: "string",
          description: "The complete question, ending in a question mark",
        },
        title,
        submitLabel: { type: "string", description: "Text of the submit button, 1-3 words" },
        elements: elementsSchema(all),
      },
      required: ["question", "elements"],
    } as never,
    exposure: "model-only",
    executionMode: "sequential",
    prepareArguments: prepare(registry, "ask"),
    async execute(toolCallId, params, signal, onUpdate, ctx) {
      const { surface: genui, redraw } = await drawings.check(
        await resolveMedia(readSurface(params as Raw, registry, "ask"), registry),
        ctx.sessionManager.getSessionId(),
        signal,
      )

      if (redraw) return askForRedraw(redraw)
      const answer = await waitForAnswer(pi.events, toolCallId, signal, () =>
        onUpdate?.({ content: [], details: { genui } satisfies GenuiDetails }),
      )
      const outcome =
        answer.outcome.status === "interrupted"
          ? answer.outcome
          : cleanOutcome(answer.outcome, genui, registry)

      return {
        content: [
          { type: "text", text: outcomeText(outcome, genui, registry) },
          ...(outcome.status === "replied" ? answer.images : []),
        ],
        details: { genui, outcome } satisfies GenuiDetails,
      }
    },
  } as ToolDefinition)
}

export default function genui(pi: ExtensionAPI) {
  registerGenui(pi, createRegistry(COMPONENTS))
}
