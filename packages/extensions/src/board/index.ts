import {
  resizeImage,
  type ExtensionAPI,
  type ExtensionContext,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  BOARD_ADD_TOOL,
  BOARD_BATCH_MAX,
  BOARD_FILL_STYLES,
  BOARD_GRID_STEP,
  BOARD_MERMAID_MAX,
  BOARD_MERMAID_TOOL,
  BOARD_READ_TOOL,
  BOARD_REMOVE_TOOL,
  BOARD_SHAPES,
  BOARD_STROKE_STYLES,
  BOARD_UPDATE_TOOL,
  BOARD_VIEW_TOOL,
  type BoardPatch,
  type BoardSkeleton,
  type BoardSlimElement,
} from "@piggy/protocol/source"

import { callGateway } from "../gateway-call.ts"
import { callHost } from "../host-call.ts"

interface ToolCall {
  sessionId: string
  signal: AbortSignal | undefined
}

type Content = { type: "text"; text: string } | { type: "image"; data: string; mimeType: string }

const HOST = {
  label: "Board",
  unavailable:
    "The piggy desktop window is not connected, so the board cannot be rendered. board_read and board_add still work",
}

const text = (value: string): Content[] => [{ type: "text", text: value }]
const number = (description: string) => ({ type: "number", description })
const string = (description: string) => ({ type: "string", description })

const style = {
  strokeColor: string("Hex color, e.g. #1971c2"),
  backgroundColor: string("Hex color or transparent, e.g. #a5d8ff"),
  fillStyle: { type: "string", enum: [...BOARD_FILL_STYLES] },
  strokeStyle: { type: "string", enum: [...BOARD_STROKE_STYLES] },
  roughness: { type: "integer", minimum: 0, maximum: 2, description: "0 clean, 1 hand-drawn" },
  fontSize: number("Default 20"),
}

const expectedRev = string("rev from board_read; the edit is refused if the board changed since")

const listItems = (items: Record<string, unknown>, required: string[]) => ({
  type: "array",
  minItems: 1,
  maxItems: BOARD_BATCH_MAX,
  items: { type: "object", properties: items, required },
})

function describeElement(element: BoardSlimElement): string {
  const { id, type, x, y, width, height, fromId, toId, strokeColor, backgroundColor, groupIds } =
    element

  return [
    `- ${id} ${type} at ${x},${y} size ${width}x${height}`,
    ...(element.text ? [JSON.stringify(element.text)] : []),
    ...((fromId ?? toId) ? [`${fromId ?? "(free)"} -> ${toId ?? "(free)"}`] : []),
    ...(strokeColor ? [`stroke ${strokeColor}`] : []),
    ...(backgroundColor ? [`fill ${backgroundColor}`] : []),
    ...(groupIds ? [`group ${groupIds.join("/")}`] : []),
  ].join(" · ")
}

export default function board(pi: ExtensionAPI) {
  const register = <P>(
    tool: Pick<ToolDefinition, "name" | "label" | "description"> & {
      promptSnippet?: string
      properties: Record<string, unknown>
      required?: string[]
      run(
        params: P,
        call: ToolCall,
      ): Promise<{ content: Content[]; details: Record<string, unknown> }>
    },
  ) => {
    const { properties, required = [], run, ...definition } = tool

    pi.registerTool({
      ...definition,
      parameters: { type: "object", properties, required } as never,
      execute: (_toolCallId, params, signal, _onUpdate, ctx: ExtensionContext) =>
        run(params as P, { sessionId: ctx.sessionManager.getSessionId(), signal }),
    } as ToolDefinition)
  }

  register<Record<string, never>>({
    name: BOARD_READ_TOOL,
    label: "Read board",
    description:
      "Read this session's Excalidraw board: every element with id, position, size, text and connections, the rev, and what the user has selected.",
    promptSnippet: "Read this session's whiteboard",
    properties: {},
    async run(_params, { sessionId, signal }) {
      const [{ exists, rev, elements }, selectedIds] = await Promise.all([
        callGateway<"board.read">(pi.events, { op: "board.read", sessionId }, signal),
        callHost<"board.selection">(
          pi.events,
          { op: "board.selection", sessionId },
          { ...HOST, signal },
        ).then(
          (result) => result.selectedIds,
          () => {
            signal?.throwIfAborted()
            return [] as string[]
          },
        ),
      ])

      return {
        content: text(
          [
            `rev: ${JSON.stringify(rev)}`,
            ...(selectedIds.length ? [`Selected by the user: ${selectedIds.join(", ")}`] : []),
            elements.length
              ? elements.map(describeElement).join("\n")
              : exists
                ? "(the board is empty)"
                : "(no board yet; board_add creates it)",
          ].join("\n\n"),
        ),
        details: { subject: { count: elements.length, selected: selectedIds.length } },
      }
    },
  })

  register<{ elements: BoardSkeleton[]; expectedRev?: string }>({
    name: BOARD_ADD_TOOL,
    label: "Add to board",
    description: [
      "Draw on this session's board. The user sees it live and can edit it.",
      "Coordinates are pixels with y pointing down; leave at least 60 between shapes so arrows stay readable.",
      "Give a shape an id and connect it from an arrow with fromId and toId, in the same call or later; connected arrows need no coordinates.",
      "Use label for text inside a shape or on an arrow; type text is free-standing text.",
      "A frame wraps the ids in children.",
    ].join(" "),
    promptSnippet: "Draw shapes, text and arrows on this session's whiteboard",
    properties: {
      elements: listItems(
        {
          type: { type: "string", enum: [...BOARD_SHAPES] },
          id: string("Name to refer to this element by"),
          x: number("Left edge; default is beside what is already there"),
          y: number("Top edge"),
          width: number("Default fits the label, at least 160"),
          height: number("Default 80"),
          label: string("Text inside a shape, on an arrow, or the frame's title"),
          text: string("Content of a text element"),
          fromId: string("Arrow only: element it starts at"),
          toId: string("Arrow only: element it points to"),
          points: {
            type: "array",
            items: { type: "array", items: { type: "number" }, minItems: 2, maxItems: 2 },
            description: "Arrow or line only: [x, y] corners relative to x and y",
          },
          groupId: string("Elements with the same groupId move together"),
          children: {
            type: "array",
            items: { type: "string" },
            description: "Frame only: ids to wrap",
          },
          ...style,
        },
        ["type"],
      ),
      expectedRev,
    },
    required: ["elements"],
    async run({ elements, ...rest }, { sessionId, signal }) {
      const { rev, elementCount, ids, idMap } = await callGateway<"board.add">(
        pi.events,
        { ...rest, op: "board.add", sessionId, elements },
        signal,
      )
      const renamed = Object.entries(idMap).filter(([name, id]) => name !== id)

      return {
        content: text(
          [
            `Added ${ids.length}: ${ids.join(", ")}`,
            ...(renamed.length
              ? [`Renamed, id was taken: ${renamed.map((pair) => pair.join(" -> ")).join(", ")}`]
              : []),
            `rev: ${JSON.stringify(rev)}`,
          ].join("\n"),
        ),
        details: { subject: { count: ids.length, total: elementCount } },
      }
    },
  })

  register<{ patches: BoardPatch[]; expectedRev?: string }>({
    name: BOARD_UPDATE_TOOL,
    label: "Update board",
    description:
      "Change elements on this session's board by id. Only the given fields change; labels and connected arrows follow a shape that moves.",
    properties: {
      patches: listItems(
        {
          id: string("Id from board_read or board_add"),
          x: number("Left edge"),
          y: number("Top edge"),
          width: number("Width"),
          height: number("Height"),
          text: string("Text, label or frame title; empty removes a label"),
          ...style,
        },
        ["id"],
      ),
      expectedRev,
    },
    required: ["patches"],
    async run({ patches, ...rest }, { sessionId, signal }) {
      const { rev, elementCount, updated } = await callGateway<"board.update">(
        pi.events,
        { ...rest, op: "board.update", sessionId, patches },
        signal,
      )

      return {
        content: text(`Updated ${updated.join(", ")}\nrev: ${JSON.stringify(rev)}`),
        details: { subject: { count: updated.length, total: elementCount } },
      }
    },
  })

  register<{ ids?: string[]; clear?: boolean; expectedRev?: string }>({
    name: BOARD_REMOVE_TOOL,
    label: "Remove from board",
    description:
      "Remove elements from this session's board by id. Their labels go too, and arrows that pointed at them stay but come loose. clear empties the whole board, including what the user drew; only use it when asked.",
    properties: {
      ids: { type: "array", items: { type: "string" }, maxItems: BOARD_BATCH_MAX },
      clear: { type: "boolean", description: "Empty the whole board" },
      expectedRev,
    },
    async run(params, { sessionId, signal }) {
      const { rev, elementCount, removed } = await callGateway<"board.remove">(
        pi.events,
        { ...params, op: "board.remove", sessionId },
        signal,
      )
      const cleared = params.clear === true

      return {
        content: text(
          `${cleared ? "Cleared the board" : `Removed ${removed.join(", ")}`}\nrev: ${JSON.stringify(rev)}`,
        ),
        details: {
          subject: {
            count: cleared ? removed.length : (params.ids?.length ?? 0),
            total: elementCount,
            ...(cleared ? { clear: true } : {}),
          },
        },
      }
    },
  })

  register<{ code: string; replace?: boolean }>({
    name: BOARD_MERMAID_TOOL,
    label: "Mermaid to board",
    description:
      "Turn Mermaid code into editable shapes on this session's board. Flowcharts, sequence, class, ER and state diagrams become shapes; other kinds may be placed as a picture. It is placed beside what is already there.",
    promptSnippet: "Lay out a Mermaid diagram on this session's whiteboard",
    properties: {
      code: { type: "string", minLength: 1, maxLength: BOARD_MERMAID_MAX },
      replace: { type: "boolean", description: "Replace everything on the board. Default false" },
    },
    required: ["code"],
    async run({ code, replace = false }, { sessionId, signal }) {
      const { elements, files } = await callHost<"board.mermaid">(
        pi.events,
        { op: "board.mermaid", sessionId, code },
        { ...HOST, signal },
      )
      const { rev, elementCount, ids } = await callGateway<"board.apply_elements">(
        pi.events,
        {
          op: "board.apply_elements",
          sessionId,
          elements,
          ...(files ? { files } : {}),
          replace,
        },
        signal,
      )

      return {
        content: text(
          `Placed ${ids.length} elements. Read their ids with ${BOARD_READ_TOOL}.\nrev: ${JSON.stringify(rev)}`,
        ),
        details: {
          subject: { count: ids.length, total: elementCount, ...(replace ? { replace } : {}) },
        },
      }
    },
  })

  register<{ gridStep?: number }>({
    name: BOARD_VIEW_TOOL,
    label: "View board",
    description:
      "See this session's board as a picture, with a coordinate grid whose labels match the x and y that board_add and board_update take. Use it to check a layout after drawing.",
    promptSnippet: "Look at this session's whiteboard as an image",
    properties: {
      gridStep: {
        type: "integer",
        minimum: 20,
        maximum: 1000,
        description: `Pixels between grid lines. Default ${BOARD_GRID_STEP}`,
      },
    },
    async run({ gridStep }, { sessionId, signal }) {
      const view = await callHost<"board.view">(
        pi.events,
        { op: "board.view", sessionId, ...(gridStep === undefined ? {} : { gridStep }) },
        { ...HOST, signal },
      )
      const { x, y, width, height } = view.bounds
      const image = await resizeImage(Buffer.from(view.pngBase64, "base64"), "image/png")
      const summary = `Board from ${Math.round(x)},${Math.round(y)} to ${Math.round(x + width)},${Math.round(y + height)}; grid every ${view.gridStep}.`

      return {
        content: [
          ...text(image ? summary : `${summary}\nThe picture is too large to show.`),
          ...(image
            ? [{ type: "image" as const, data: image.data, mimeType: image.mimeType }]
            : []),
        ],
        details: { subject: { width: view.width, height: view.height, gridStep: view.gridStep } },
      }
    },
  })
}
