import { randomUUID } from "node:crypto"
import { mkdir, readFile, stat, writeFile } from "node:fs/promises"
import { isAbsolute, join } from "node:path"
import {
  detectSupportedImageMimeTypeFromFile,
  resizeImage,
  type ModelRuntime,
} from "@earendil-works/pi-coding-agent"
import {
  INLINE_IMAGE_MIME_PATTERN,
  MODEL_LIST_TOOL,
  MODEL_TOOL_IMAGE_MAX_BYTES,
  MODEL_TOOL_IMAGES_MAX,
  type ClassifyQuestion,
  type GeneratedImageResult,
  type ModelToolKind,
  type ModelToolProvider,
} from "@piggy/protocol"
import { GatewayError } from "../core/runtime-types.js"
import { sanitizeFileName } from "../domains/session/index.js"
import { piggyHomeFile } from "../infra/piggy-file.js"
import type { GatewayHandlers } from "./gateway-broker.js"

export type ModelToolsRuntime = Pick<
  ModelRuntime,
  "getProvider" | "getModelOfType" | "getAvailableOfType" | "generateImages" | "classify"
>

type ClassifierContext = Parameters<ModelToolsRuntime["classify"]>[1]

type ImageBlock = NonNullable<ClassifierContext["images"]>[number]

export interface ModelToolsOptions {
  runtime(): Promise<ModelToolsRuntime>
  isLive(sessionId: string): boolean
  imagesDir: string
}

const IMAGE_EXTENSIONS: Record<string, string> = {
  "image/png": "png",
  "image/jpeg": "jpg",
  "image/jpg": "jpg",
  "image/gif": "gif",
  "image/webp": "webp",
  "image/svg+xml": "svg",
}

const invalid = (message: string) => new GatewayError("invalid_request", message)

export function generatedImagesDir(sessionDir?: string, piggyHome?: string): string {
  return piggyHomeFile("generated-images", sessionDir, piggyHome)
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

function requireText(value: unknown, name: string): string {
  if (typeof value !== "string" || !value.trim()) throw invalid(`${name} is required`)
  return value
}

async function listModels(
  runtime: ModelToolsRuntime,
  type: ModelToolKind,
  query = "",
): Promise<ModelToolProvider[]> {
  if (type !== "image" && type !== "classifier") throw invalid("type must be image or classifier")
  const words = query.toLowerCase().split(/\s+/).filter(Boolean)
  const groups = new Map<string, ModelToolProvider>()

  for (const model of await runtime.getAvailableOfType(type)) {
    const providerName = runtime.getProvider(model.provider)?.name ?? model.provider
    const haystack = [model.provider, providerName, model.id, model.name].join("\n").toLowerCase()

    if (!words.every((word) => haystack.includes(word))) continue
    const group = groups.get(model.provider) ?? {
      provider: model.provider,
      providerName,
      models: [],
    }

    group.models.push({
      id: model.id,
      name: model.name,
      input: [...model.input],
      ...("output" in model ? { output: [...model.output] } : {}),
    })
    groups.set(model.provider, group)
  }

  return [...groups.values()]
}

async function findModel<Kind extends ModelToolKind>(
  runtime: ModelToolsRuntime,
  type: Kind,
  providerId: unknown,
  modelId: unknown,
) {
  const provider = requireText(providerId, "provider")
  const id = requireText(modelId, "model")
  const model = runtime.getModelOfType(type, provider, id)

  if (!model)
    throw new GatewayError(
      "not_found",
      `No ${type} model ${provider}/${id}; use ${MODEL_LIST_TOOL} to see what is available`,
    )
  const available = await runtime.getAvailableOfType(type, provider)

  if (!available.some((item) => item.id === id))
    throw invalid(
      `Provider ${provider} has no credentials for ${id}; the user has to sign in first`,
    )
  return model
}

async function readImage(path: unknown): Promise<ImageBlock> {
  if (typeof path !== "string" || !isAbsolute(path))
    throw invalid(`Image path must be absolute: ${String(path)}`)
  const info = await stat(path).catch(() => undefined)

  if (!info?.isFile()) throw invalid(`Image file not found: ${path}`)
  if (info.size > MODEL_TOOL_IMAGE_MAX_BYTES)
    throw invalid(`Image is larger than ${MODEL_TOOL_IMAGE_MAX_BYTES / 1024 / 1024} MB: ${path}`)

  try {
    const mimeType = await detectSupportedImageMimeTypeFromFile(path)

    if (!mimeType || !INLINE_IMAGE_MIME_PATTERN.test(mimeType))
      throw invalid(`Not a supported image (PNG, JPEG, GIF or WebP): ${path}`)
    return { type: "image", data: (await readFile(path)).toString("base64"), mimeType }
  } catch (error) {
    if (error instanceof GatewayError) throw error
    throw invalid(`Cannot read image ${path}: ${(error as Error).message}`)
  }
}

async function readImages(paths: unknown): Promise<ImageBlock[]> {
  if (paths === undefined) return []
  if (!Array.isArray(paths)) throw invalid("Images must be a list of paths")
  if (paths.length > MODEL_TOOL_IMAGES_MAX)
    throw invalid(`At most ${MODEL_TOOL_IMAGES_MAX} images are allowed`)
  return Promise.all(paths.map(readImage))
}

async function saveImage(
  dir: string,
  name: string | undefined,
  image: ImageBlock,
): Promise<GeneratedImageResult> {
  const bytes = Buffer.from(image.data, "base64")
  const mimeType = image.mimeType.split(";")[0]!.trim().toLowerCase()
  const stem = name?.trim()
    ? sanitizeFileName(name).replace(/\.(png|jpe?g|gif|webp|svg)$/i, "")
    : "image"
  const path = join(
    dir,
    `${stem}-${randomUUID().slice(0, 8)}.${IMAGE_EXTENSIONS[mimeType] ?? "img"}`,
  )

  await mkdir(dir, { recursive: true })
  await writeFile(path, bytes, { flag: "wx" })
  const resized = await resizeImage(bytes, mimeType).catch(() => null)

  return {
    path,
    mimeType,
    ...(resized
      ? {
          width: resized.originalWidth,
          height: resized.originalHeight,
          block: { type: "image", data: resized.data, mimeType: resized.mimeType },
        }
      : {}),
  }
}

function checkQuestion(id: string, question: unknown): void {
  const { type, instructions, criteria } = isRecord(question) ? question : {}
  const texts = (values: unknown[]) => values.every((value) => typeof value === "string")

  requireText(instructions, `questions.${id}.instructions`)

  switch (type as ClassifyQuestion["type"]) {
    case "choice":
      if (isRecord(criteria) && Object.keys(criteria).length >= 2 && texts(Object.values(criteria)))
        return
      throw invalid(`questions.${id}.criteria must map at least two labels to their meanings`)
    case "score":
      if (Array.isArray(criteria) && criteria.length >= 2 && texts(criteria)) return
      throw invalid(`questions.${id}.criteria must list at least two levels, lowest first`)
    case "bool":
      if (isRecord(criteria) && texts([criteria.true, criteria.false])) return
      throw invalid(`questions.${id}.criteria must describe true and false`)
    default:
      throw invalid(`questions.${id}.type must be choice, score or bool`)
  }
}

export function modelToolCalls(options: ModelToolsOptions): GatewayHandlers {
  return {
    "model_tools.list": async ({ op, type, query }) => ({
      op,
      providers: await listModels(await options.runtime(), type, query),
    }),

    "model_tools.generate_images": async (call, signal) => {
      if (!options.isLive(call.sessionId))
        throw new GatewayError("not_found", `Session is not live: ${call.sessionId}`)
      const prompt = requireText(call.prompt, "prompt")
      const runtime = await options.runtime()
      const model = await findModel(runtime, "image", call.provider, call.model)
      const references = await readImages(call.referenceImages)

      if (references.length && !model.input.includes("image"))
        throw invalid(`Model ${call.provider}/${call.model} does not accept reference images`)
      const made = await runtime.generateImages(
        model,
        { input: [{ type: "text", text: prompt }, ...references] },
        {
          signal,
          ...(call.aspectRatio ? { aspectRatio: call.aspectRatio } : {}),
          ...(call.size ? { size: call.size } : {}),
        },
      )
      const dir = join(options.imagesDir, call.sessionId)
      const images: GeneratedImageResult[] = []
      const texts: string[] = []

      for (const part of made.output) {
        if (part.type === "image") images.push(await saveImage(dir, call.name, part))
        else if (part.text.trim()) texts.push(part.text)
      }

      return {
        op: call.op,
        provider: call.provider,
        model: call.model,
        stopReason: made.stopReason,
        ...(made.errorMessage ? { errorMessage: made.errorMessage } : {}),
        ...(texts.length ? { text: texts.join("\n") } : {}),
        images,
      }
    },

    "model_tools.classify": async (call, signal) => {
      if (!isRecord(call.state)) throw invalid("state must be a JSON object")
      if (!isRecord(call.questions) || !Object.keys(call.questions).length)
        throw invalid("questions must have at least one question")
      for (const [id, question] of Object.entries(call.questions)) checkQuestion(id, question)
      const runtime = await options.runtime()
      const model = await findModel(runtime, "classifier", call.provider, call.model)

      if (call.images?.length && !model.input.includes("image"))
        throw invalid(`Model ${call.provider}/${call.model} does not accept images`)
      const images = await readImages(call.images)
      const judged = await runtime.classify(
        model,
        {
          state: call.state as ClassifierContext["state"],
          questions: call.questions,
          ...(images.length ? { images } : {}),
        },
        { signal },
      )

      return {
        op: call.op,
        provider: call.provider,
        model: call.model,
        stopReason: judged.stopReason,
        ...(judged.errorMessage ? { errorMessage: judged.errorMessage } : {}),
        answers: judged.answers,
      }
    },
  }
}
