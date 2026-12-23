export const MODEL_LIST_TOOL = "model_list"
export const GENERATE_IMAGES_TOOL = "generate_images"
export const CLASSIFY_TOOL = "classify"
export const MODEL_READ_TOOLS = [MODEL_LIST_TOOL, CLASSIFY_TOOL] as const
export const MODEL_TOOLS = [MODEL_LIST_TOOL, GENERATE_IMAGES_TOOL, CLASSIFY_TOOL] as const
export const MODEL_TOOL_IMAGE_MAX_BYTES = 20 * 1024 * 1024
export const MODEL_TOOL_IMAGES_MAX = 8

export type ModelToolKind = "image" | "classifier"

export type ModelToolStopReason = "stop" | "error" | "aborted"

export interface ModelToolModel {
  id: string
  name: string
  input: string[]
  /** 只有生图模型有。 */
  output?: string[]
}

export interface ModelToolProvider {
  provider: string
  providerName: string
  models: ModelToolModel[]
}

export interface GeneratedImage {
  path: string
  mimeType: string
}

export interface GeneratedImageResult extends GeneratedImage {
  width?: number
  height?: number
  /** 给模型看的图，已按 Pi 的上限缩小；解码不了时没有。 */
  block?: { type: "image"; data: string; mimeType: string }
}

export type ClassifyQuestion =
  | { type: "choice"; instructions: string; criteria: Record<string, string> }
  | { type: "score"; instructions: string; criteria: string[] }
  | { type: "bool"; instructions: string; criteria: { true: string; false: string } }

export type ClassifyAnswer =
  | {
      type: "choice"
      choice: string
      probabilities: Record<string, number>
      confidence: number
    }
  | { type: "score"; score: number; confidence: number }
  | { type: "bool"; probability: number }

/** 图片参数都是本机绝对路径，由网关读取。 */
export type ModelToolsCall =
  | { op: "model_tools.list"; sessionId: string; type: ModelToolKind; query?: string }
  | {
      op: "model_tools.generate_images"
      sessionId: string
      provider: string
      model: string
      prompt: string
      referenceImages?: string[]
      aspectRatio?: string
      size?: string
      name?: string
    }
  | {
      op: "model_tools.classify"
      sessionId: string
      provider: string
      model: string
      state: Record<string, unknown>
      images?: string[]
      questions: Record<string, ClassifyQuestion>
    }

interface ModelToolOutcome {
  provider: string
  model: string
  stopReason: ModelToolStopReason
  errorMessage?: string
}

export type ModelToolsCallResult =
  | { op: "model_tools.list"; providers: ModelToolProvider[] }
  | ({
      op: "model_tools.generate_images"
      text?: string
      images: GeneratedImageResult[]
    } & ModelToolOutcome)
  | ({ op: "model_tools.classify"; answers: Record<string, ClassifyAnswer> } & ModelToolOutcome)
