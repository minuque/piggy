import type {
  ExtensionAPI,
  ExtensionContext,
  ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  CLASSIFY_TOOL,
  GENERATE_IMAGES_TOOL,
  MODEL_LIST_TOOL,
  MODEL_TOOL_IMAGES_MAX,
  type ClassifyQuestion,
  type GeneratedImageResult,
  type ModelToolKind,
  type ModelToolProvider,
} from "@piggy/protocol/source"

import { callGateway } from "../gateway-call.ts"

const GENERATE_TIMEOUT_MS = 10 * 60 * 1_000
const CLASSIFY_TIMEOUT_MS = 2 * 60 * 1_000

type Content = { type: "text"; text: string } | { type: "image"; data: string; mimeType: string }

interface ToolCall {
  sessionId: string
  signal: AbortSignal | undefined
}

interface GenerateParams {
  provider: string
  model: string
  prompt: string
  referenceImages?: string[]
  aspectRatio?: string
  size?: string
  name?: string
}

interface ClassifyParams {
  provider: string
  model: string
  state: Record<string, unknown>
  images?: string[]
  questions: Record<string, ClassifyQuestion>
}

const text = (value: string): Content => ({ type: "text", text: value })

const provider = {
  type: "string",
  minLength: 1,
  description: `Provider id from ${MODEL_LIST_TOOL}`,
}
const model = { type: "string", minLength: 1, description: `Model id from ${MODEL_LIST_TOOL}` }
const imagePaths = (description: string) => ({
  type: "array",
  items: { type: "string" },
  maxItems: MODEL_TOOL_IMAGES_MAX,
  description,
})

const describeProvider = ({ provider: id, providerName, models }: ModelToolProvider) =>
  [
    `${id} (${providerName})`,
    ...models.map(
      (item) =>
        `- ${item.id} · ${item.name} · input: ${item.input.join(", ")}${item.output ? ` · output: ${item.output.join(", ")}` : ""}`,
    ),
  ].join("\n")

const describeImage = ({ path, mimeType, width, height, block }: GeneratedImageResult) =>
  [
    `- ${path}`,
    mimeType,
    ...(width && height ? [`${width}x${height}`] : []),
    ...(block ? [] : ["preview unavailable"]),
  ].join(" · ")

const describeStop = (result: { stopReason: string; errorMessage?: string }) => [
  `stopReason: ${result.stopReason}`,
  ...(result.errorMessage ? [`errorMessage: ${result.errorMessage}`] : []),
]

export default function modelTools(pi: ExtensionAPI) {
  const register = <P>(
    tool: Pick<ToolDefinition, "name" | "label" | "description"> & {
      promptSnippet?: string
      properties: Record<string, unknown>
      required: string[]
      run(
        params: P,
        call: ToolCall,
      ): Promise<{ content: Content[]; details: Record<string, unknown> }>
    },
  ) => {
    const { properties, required, run, ...definition } = tool

    pi.registerTool({
      ...definition,
      parameters: { type: "object", properties, required } as never,
      execute: (_toolCallId, params, signal, _onUpdate, ctx: ExtensionContext) =>
        run(params as P, { sessionId: ctx.sessionManager.getSessionId(), signal }),
    } as ToolDefinition)
  }

  register<{ type: ModelToolKind; query?: string }>({
    name: MODEL_LIST_TOOL,
    label: "List models",
    description: `List the image models for ${GENERATE_IMAGES_TOOL} or the classifier models for ${CLASSIFY_TOOL} that the user is signed in to, grouped by provider.`,
    properties: {
      type: { type: "string", enum: ["image", "classifier"] },
      query: { type: "string", description: "Words to match in provider and model names" },
    },
    required: ["type"],
    async run({ type, query }, { sessionId, signal }) {
      const { providers } = await callGateway<"model_tools.list">(
        pi.events,
        { op: "model_tools.list", sessionId, type, ...(query?.trim() ? { query } : {}) },
        signal,
      )
      const count = providers.reduce((sum, item) => sum + item.models.length, 0)

      return {
        content: [
          text(
            providers.map(describeProvider).join("\n\n") ||
              `No ${type} models ${query?.trim() ? "match" : "are available. The user has to sign in to a provider that offers them"}.`,
          ),
        ],
        details: { subject: { type, ...(query?.trim() ? { query } : {}), count } },
      }
    },
  })

  register<GenerateParams>({
    name: GENERATE_IMAGES_TOOL,
    label: "Generate images",
    description: [
      "Generate images with an image model, or edit images passed as referenceImages.",
      "Every image is saved to a local file and shown to you and the user, so there is no need to read it again.",
      "Each call is billed and can take minutes. Check stopReason: a provider error is reported there.",
    ].join(" "),
    promptSnippet: "Generate or edit images with an image model",
    properties: {
      provider,
      model,
      prompt: { type: "string", minLength: 1, description: "What to draw or change" },
      referenceImages: imagePaths(
        "Absolute paths of local PNG, JPEG, GIF or WebP files to edit or follow",
      ),
      aspectRatio: { type: "string", description: 'Such as "1:1" or "16:9"; depends on the model' },
      size: { type: "string", description: 'Such as "1K", "2K" or "4K"; depends on the model' },
      name: { type: "string", description: "Short file name for the images, without extension" },
    },
    required: ["provider", "model", "prompt"],
    async run(params, { sessionId, signal }) {
      const result = await callGateway<"model_tools.generate_images">(
        pi.events,
        { ...params, op: "model_tools.generate_images", sessionId },
        signal,
        GENERATE_TIMEOUT_MS,
      )
      const { images, stopReason, errorMessage } = result

      return {
        content: [
          text(
            [
              ...describeStop(result),
              ...(images.length ? ["Saved images:", ...images.map(describeImage)] : ["No images."]),
              ...(result.text ? ["", result.text] : []),
            ].join("\n"),
          ),
          ...images.flatMap(({ block }) => (block ? [block] : [])),
        ],
        details: {
          subject: {
            provider: result.provider,
            model: result.model,
            stopReason,
            ...(errorMessage ? { errorMessage } : {}),
            images: images.map(({ path, mimeType }) => ({ path, mimeType })),
          },
        },
      }
    },
  })

  register<ClassifyParams>({
    name: CLASSIFY_TOOL,
    label: "Classify",
    description: [
      "Ask a classifier model questions about a state (any JSON object) and optional images.",
      "A choice answers with its probabilities and confidence, a score with the expected level index and confidence, a bool with the probability of true.",
      "Call it once per item to classify several.",
    ].join(" "),
    properties: {
      provider,
      model,
      state: {
        type: "object",
        additionalProperties: true,
        description: "The facts to judge, as a JSON object",
      },
      images: imagePaths(
        "Absolute paths of local images to judge too; only for models whose input has image",
      ),
      questions: {
        type: "object",
        minProperties: 1,
        description: "Questions by an id of your choice",
        additionalProperties: {
          type: "object",
          properties: {
            type: { type: "string", enum: ["choice", "score", "bool"] },
            instructions: { type: "string", minLength: 1, description: "What to decide" },
            criteria: {
              description:
                "choice: { label: meaning }. score: [lowest level, ..., highest]. bool: { true: meaning, false: meaning }",
              anyOf: [
                { type: "object", additionalProperties: { type: "string" } },
                { type: "array", items: { type: "string" } },
              ],
            },
          },
          required: ["type", "instructions", "criteria"],
        },
      },
    },
    required: ["provider", "model", "state", "questions"],
    async run(params, { sessionId, signal }) {
      const result = await callGateway<"model_tools.classify">(
        pi.events,
        { ...params, op: "model_tools.classify", sessionId },
        signal,
        CLASSIFY_TIMEOUT_MS,
      )
      const { answers, stopReason, errorMessage } = result

      return {
        content: [text([...describeStop(result), JSON.stringify(answers, null, 2)].join("\n"))],
        details: {
          subject: {
            provider: result.provider,
            model: result.model,
            stopReason,
            ...(errorMessage ? { errorMessage } : {}),
            count: Object.keys(params.questions).length,
          },
        },
      }
    },
  })
}
