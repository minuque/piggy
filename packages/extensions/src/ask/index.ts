import type { ExtensionAPI, ToolDefinition } from "@earendil-works/pi-coding-agent"

import {
  ASK_DECLINED_TEXT,
  ASK_REPLY_CHANNEL,
  ASK_TOOL,
  type AskReplyEvent,
} from "@piggy/protocol/source"

export { ASK_TOOL }

const option = {
  type: "object",
  properties: {
    label: {
      type: "string",
      maxLength: 60,
      description:
        "MAX 60 CHARACTERS. The display text for this option that the user will see and select. Should be concise (1-5 words) and clearly describe the choice.",
    },
    description: {
      type: "string",
      description:
        "Explanation of what this option means or what will happen if chosen. Useful for providing context about trade-offs or implications.",
    },
  },
  required: ["label", "description"],
}
const question = {
  type: "object",
  properties: {
    question: {
      type: "string",
      description:
        'The complete question to ask the user. Should be clear, specific, and end with a question mark. If multiSelect is true, phrase it accordingly, e.g. "Which features do you want to enable?"',
    },
    header: {
      type: "string",
      maxLength: 16,
      description:
        'MAX 16 CHARACTERS. Very short chip/tag shown next to the question. Examples: "Auth method", "Library", "Approach".',
    },
    options: {
      type: "array",
      items: option,
      minItems: 2,
      maxItems: 4,
      description:
        "The available choices for this question. Must have 2-4 options. Each option should be a distinct, mutually exclusive choice (unless multiSelect is enabled). Do NOT author an 'Other' option; the user can always answer in their own words unless allowCustom is false.",
    },
    multiSelect: {
      type: "boolean",
      description:
        "Set to true to allow the user to select multiple options instead of just one. Use when choices are not mutually exclusive.",
    },
    allowCustom: {
      type: "boolean",
      description:
        "Whether the user may answer in their own words instead of picking an option. Defaults to true.",
    },
  },
  required: ["question", "header", "options"],
}

export default function ask(pi: ExtensionAPI) {
  pi.registerTool({
    name: ASK_TOOL,
    label: "Ask user question",
    description:
      "Ask the user 1-4 structured questions and wait for their answers. The answers come back as this tool's result.",
    promptSnippet: "Ask the user up to 4 structured questions when requirements are ambiguous",
    promptGuidelines: [
      "Call ask_user_question alone: do not call other tools in the same message.",
      "Do not assume or invent the answer: act on the answers in the tool result.",
    ],
    parameters: {
      type: "object",
      properties: {
        questions: {
          type: "array",
          items: question,
          minItems: 1,
          maxItems: 4,
          description: "Questions to ask the user (1-4 questions)",
        },
      },
      required: ["questions"],
    } as never,
    exposure: "model-only",
    executionMode: "sequential",
    execute: (toolCallId, _params, signal) =>
      new Promise((resolve, reject) => {
        if (signal?.aborted) {
          reject(new Error("Aborted"))
          return
        }
        const onAbort = () => {
          off()
          reject(new Error("Aborted"))
        }
        const off = pi.events.on(ASK_REPLY_CHANNEL, (data) => {
          const reply = data as AskReplyEvent

          if (reply.toolCallId !== toolCallId) return
          off()
          signal?.removeEventListener("abort", onAbort)
          resolve(
            "cancelled" in reply
              ? {
                  content: [{ type: "text", text: ASK_DECLINED_TEXT }],
                  details: { cancelled: true },
                }
              : {
                  content: [{ type: "text", text: reply.text }, ...reply.images],
                  details: { answers: reply.answers },
                },
          )
        })

        signal?.addEventListener("abort", onAbort, { once: true })
      }),
  } as ToolDefinition)
}
