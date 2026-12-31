import { ASK_TOOL } from "./extension-ui.js"

export const RENDER_UI_TOOL = "render_ui"

export const ASK_WITH_UI_TOOL = "ask_with_ui"

export const GENUI_TOOLS: readonly string[] = [RENDER_UI_TOOL, ASK_WITH_UI_TOOL]

/** 挂起等用户回应的工具；"等你回答"的状态识别都认这一组。 */
export const WAITING_TOOLS: readonly string[] = [ASK_TOOL, ASK_WITH_UI_TOOL]

export const GENUI_REPLY_CHANNEL = "piggy:genui:reply"

export const GENUI_VERSION = 1

/** 两端共用的上限；depth 从顶层元素算第 1 层，surfaceBytes 按归一化后 JSON 的 UTF-8 字节数算。 */
export const GENUI_LIMITS = {
  elements: 40,
  depth: 4,
  tableColumns: 12,
  tableRows: 200,
  chartLabels: 100,
  chartSeries: 8,
  pieSeries: 1,
  pieSlices: 8,
  choiceOptionsMin: 2,
  choiceOptionsMax: 8,
  tabsMin: 2,
  tabsMax: 6,
  surfaceBytes: 64 * 1024,
  imageBytes: 20 * 1024 * 1024,
} as const

export interface GenuiElementBase {
  id: string
  type: string
  alt?: string
}

/** kind 是判别字段，以后的 url 等来源在这里加分支；mimeType 由归一化按文件头填写。 */
export type GenuiMediaSource = { kind: "file"; path: string; mimeType?: string }

export interface GenuiMediaElement extends GenuiElementBase {
  alt: string
  source: GenuiMediaSource
}

export interface GenuiInputElementBase extends GenuiElementBase {
  label: string
  /** 归一化后总是写明：choice 默认 true，input 默认 false。 */
  required?: boolean
}

export interface GenuiText extends GenuiElementBase {
  type: "text"
  text: string
}

export type GenuiTone = "default" | "info" | "success" | "warning" | "danger"

export interface GenuiStat extends GenuiElementBase {
  type: "stat"
  label: string
  value: string
  delta?: string
  tone?: GenuiTone
}

export interface GenuiTableColumn {
  label: string
  align?: "start" | "end"
}

export type GenuiCell = string | number | boolean | null

export interface GenuiTable extends GenuiElementBase {
  type: "table"
  columns: GenuiTableColumn[]
  rows: GenuiCell[][]
}

export interface GenuiChartSeries {
  name: string
  values: (number | null)[]
}

export interface GenuiChart extends GenuiElementBase {
  type: "chart"
  kind: "bar" | "line" | "pie"
  labels: string[]
  series: GenuiChartSeries[]
  stacked?: boolean
  unit?: string
}

export interface GenuiImage extends GenuiMediaElement {
  type: "image"
}

export interface GenuiSvg extends GenuiElementBase {
  type: "svg"
  svg: string
  /** 由工具在排版检查后填写：skipped 是桌面没连上，failed 是退回次数用完仍有问题。 */
  check?: "skipped" | "failed"
}

export interface GenuiRow extends GenuiElementBase {
  type: "row"
  children: string[]
}

export interface GenuiGroup extends GenuiElementBase {
  type: "group"
  title?: string
  children: string[]
}

export interface GenuiTab {
  label: string
  children: string[]
}

export interface GenuiTabs extends GenuiElementBase {
  type: "tabs"
  tabs: GenuiTab[]
}

export interface GenuiOption {
  label: string
  description?: string
}

export interface GenuiChoice extends GenuiInputElementBase {
  type: "choice"
  options: GenuiOption[]
  multiple?: boolean
}

export interface GenuiInput extends GenuiInputElementBase {
  type: "input"
  placeholder?: string
  multiline?: boolean
}

export type GenuiElement =
  | GenuiText
  | GenuiStat
  | GenuiTable
  | GenuiChart
  | GenuiImage
  | GenuiSvg
  | GenuiRow
  | GenuiGroup
  | GenuiTabs
  | GenuiChoice
  | GenuiInput

/** elements 是扁平数组；没被容器引用的元素按数组顺序纵向排在顶层。 */
export interface GenuiSurface {
  version: typeof GENUI_VERSION
  title?: string
  question?: string
  submitLabel?: string
  elements: GenuiElement[]
}

export type GenuiValue = { kind: "choice"; selected: string[] } | { kind: "text"; text: string }

export type GenuiOutcome =
  | { status: "submitted"; values: Record<string, GenuiValue> }
  | { status: "declined" }
  | { status: "replied"; text: string }
  | { status: "interrupted" }

/** 用户能给出的回应；interrupted 只由工具自己在中止时产生。 */
export type GenuiReply = Exclude<GenuiOutcome, { status: "interrupted" }>

export interface GenuiReplyEvent {
  toolCallId: string
  outcome: GenuiReply
  images?: { type: "image"; data: string; mimeType: string }[]
}

/** 两个 genui 工具结果的 details；等待期间的 partial 只有 genui。 */
export interface GenuiDetails {
  genui: GenuiSurface
  outcome?: GenuiOutcome
}

/** 图没通过排版检查、退回给模型重画时的 details；界面没有展示。 */
export interface GenuiRedrawDetails {
  redraw: true
}
