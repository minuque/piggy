export const BOARD_READ_TOOL = "board_read"
export const BOARD_ADD_TOOL = "board_add"
export const BOARD_UPDATE_TOOL = "board_update"
export const BOARD_REMOVE_TOOL = "board_remove"
export const BOARD_MERMAID_TOOL = "board_mermaid"
export const BOARD_VIEW_TOOL = "board_view"
export const BOARD_READ_TOOLS = [BOARD_READ_TOOL, BOARD_VIEW_TOOL] as const
export const BOARD_TOOLS = [
  BOARD_READ_TOOL,
  BOARD_ADD_TOOL,
  BOARD_UPDATE_TOOL,
  BOARD_REMOVE_TOOL,
  BOARD_MERMAID_TOOL,
  BOARD_VIEW_TOOL,
] as const
export const BOARD_ELEMENTS_MAX = 5_000
export const BOARD_BATCH_MAX = 500
export const BOARD_TEXT_MAX = 20_000
export const BOARD_MERMAID_MAX = 50_000
export const BOARD_GRID_STEP = 100

export const BOARD_SHAPES = [
  "rectangle",
  "ellipse",
  "diamond",
  "text",
  "arrow",
  "line",
  "frame",
] as const
export const BOARD_FILL_STYLES = ["hachure", "cross-hatch", "solid", "zigzag"] as const
export const BOARD_STROKE_STYLES = ["solid", "dashed", "dotted"] as const

export type BoardShape = (typeof BOARD_SHAPES)[number]
export type BoardFillStyle = (typeof BOARD_FILL_STYLES)[number]
export type BoardStrokeStyle = (typeof BOARD_STROKE_STYLES)[number]

export interface BoardStyle {
  strokeColor?: string
  backgroundColor?: string
  fillStyle?: BoardFillStyle
  strokeStyle?: BoardStrokeStyle
  /** 0 平直，1 手绘，2 潦草。 */
  roughness?: number
  fontSize?: number
}

export interface BoardSkeleton extends BoardStyle {
  type: BoardShape
  /** 同一批里互相引用的名字；没被占用时就是真实 id。 */
  id?: string
  x?: number
  y?: number
  width?: number
  height?: number
  /** 图形或连线上的文字；frame 的标题。 */
  label?: string
  /** 只给 text。 */
  text?: string
  fromId?: string
  toId?: string
  /** 相对 x/y 的折点，只给 arrow 与 line。 */
  points?: [number, number][]
  groupId?: string
  /** 只给 frame：框住的元素 id。 */
  children?: string[]
}

export interface BoardPatch extends BoardStyle {
  id: string
  x?: number
  y?: number
  width?: number
  height?: number
  /** 容器与连线改标签，空串删掉标签；frame 改标题。 */
  text?: string
}

/** 给模型看的精简元素：容器文字折叠进 text，绑定折叠成 fromId / toId。 */
export interface BoardSlimElement {
  id: string
  type: string
  x: number
  y: number
  width: number
  height: number
  text?: string
  fromId?: string
  toId?: string
  strokeColor?: string
  backgroundColor?: string
  groupIds?: string[]
}

/** 完整的 Excalidraw 元素；字段随 Excalidraw 走，这里只写用得到的。 */
export interface BoardElement {
  id: string
  type: string
  x: number
  y: number
  width: number
  height: number
  version: number
  versionNonce: number
  [field: string]: unknown
}

export interface SessionBoard {
  sessionId: string
  exists: boolean
  /** 文件内容 sha256 的前 16 位；不存在时为空串。 */
  rev: string
  elements: BoardElement[]
  appState?: Record<string, unknown>
  files?: Record<string, unknown>
  updatedAt?: number
}

export interface SessionBoardSummary {
  sessionId: string
  exists: boolean
  rev: string
  elementCount: number
  updatedAt?: number
}

export type BoardSource = "user" | "agent"

export type BoardSaveResult =
  | { status: "saved"; board: SessionBoardSummary }
  | { status: "conflict"; board: SessionBoard }

export type BoardEvent = {
  type: "session_board_updated"
  source: BoardSource
} & SessionBoardSummary

export type BoardCall =
  | { op: "board.read"; sessionId: string }
  | { op: "board.add"; sessionId: string; elements: BoardSkeleton[]; expectedRev?: string }
  | { op: "board.update"; sessionId: string; patches: BoardPatch[]; expectedRev?: string }
  | {
      op: "board.remove"
      sessionId: string
      ids?: string[]
      clear?: boolean
      expectedRev?: string
    }
  | {
      op: "board.apply_elements"
      sessionId: string
      elements: BoardElement[]
      files?: Record<string, unknown>
      replace?: boolean
      expectedRev?: string
    }

export type BoardCallResult =
  | { op: "board.read"; exists: boolean; rev: string; elements: BoardSlimElement[] }
  | {
      op: "board.add"
      rev: string
      elementCount: number
      ids: string[]
      /** 传入的 id 到真实 id。 */
      idMap: Record<string, string>
    }
  | { op: "board.update"; rev: string; elementCount: number; updated: string[] }
  | { op: "board.remove"; rev: string; elementCount: number; removed: string[] }
  | { op: "board.apply_elements"; rev: string; elementCount: number; ids: string[] }

export interface BoardBounds {
  x: number
  y: number
  width: number
  height: number
}

export type BoardHostCall =
  | { op: "board.view"; sessionId: string; gridStep?: number }
  | { op: "board.mermaid"; sessionId: string; code: string }
  | { op: "board.selection"; sessionId: string }

export type BoardHostCallResult =
  | {
      op: "board.view"
      pngBase64: string
      width: number
      height: number
      gridStep: number
      bounds: BoardBounds
    }
  | { op: "board.mermaid"; elements: BoardElement[]; files?: Record<string, unknown> }
  | { op: "board.selection"; selectedIds: string[] }

export function isBoardSessionId(value: unknown): value is string {
  return typeof value === "string" && /^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$/.test(value)
}
