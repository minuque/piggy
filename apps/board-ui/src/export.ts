import {
  convertToExcalidrawElements,
  exportToCanvas,
  getCommonBounds,
} from "@excalidraw/excalidraw"
import type { AppState, BinaryFiles } from "@excalidraw/excalidraw/types"

import { prepareElements, type SceneElement, type SceneInput, type Theme } from "./scene.ts"

const MARGIN = 40
const MAX_SIDE = 2_000
const MAX_SCALE = 2
const MAX_LINES = 40
const LABEL_SIZE = 12
const PNG_MARGIN = 20

const GRID = {
  light: { line: "rgba(60, 72, 110, 0.16)", text: "#4a5270", plate: "rgba(255, 255, 255, 0.82)" },
  dark: { line: "rgba(190, 200, 235, 0.18)", text: "#b9c1dc", plate: "rgba(18, 18, 18, 0.82)" },
}

export interface BoardPicture {
  png: string
  width: number
  height: number
  gridStep: number
  bounds: { x: number; y: number; width: number; height: number }
}

interface Region {
  x: number
  y: number
  width: number
  height: number
}

function corner(x: number, y: number): SceneElement[] {
  return convertToExcalidrawElements([
    {
      type: "rectangle",
      x,
      y,
      width: 1,
      height: 1,
      opacity: 0,
      strokeWidth: 0.01,
      roughness: 0,
      roundness: null,
    },
  ])
}

function exportState(appState: Partial<AppState> | undefined, theme: Theme): Partial<AppState> {
  return {
    ...appState,
    exportBackground: true,
    exportWithDarkMode: theme === "dark",
    viewBackgroundColor: appState?.viewBackgroundColor ?? "#ffffff",
  }
}

async function drawRegion(
  elements: SceneElement[],
  scene: SceneInput,
  theme: Theme,
  region: Region,
  scale: number,
): Promise<HTMLCanvasElement> {
  return exportToCanvas({
    elements: [
      ...elements,
      ...corner(region.x, region.y),
      ...corner(region.x + region.width - 1, region.y + region.height - 1),
    ],
    appState: exportState(scene.appState, theme),
    files: (scene.files ?? null) as BinaryFiles | null,
    exportPadding: 0,
    getDimensions: (width: number, height: number) => ({
      width: width * scale,
      height: height * scale,
      scale,
    }),
  })
}

function drawGrid(
  canvas: HTMLCanvasElement,
  theme: Theme,
  region: Region,
  step: number,
  scale: number,
) {
  const context = canvas.getContext("2d")

  if (!context) throw new Error("The canvas has no 2d context")
  const colors = GRID[theme]
  const stops = (from: number, size: number) => {
    const found: number[] = []

    for (let at = Math.ceil(from / step) * step; at <= from + size; at += step) found.push(at)
    return found
  }
  const columns = stops(region.x, region.width)
  const rows = stops(region.y, region.height)

  context.setTransform(1, 0, 0, 1, 0, 0)
  context.globalAlpha = 1
  context.filter = "none"
  context.strokeStyle = colors.line
  context.lineWidth = 1
  context.beginPath()
  for (const x of columns) {
    const at = Math.round((x - region.x) * scale) + 0.5

    context.moveTo(at, 0)
    context.lineTo(at, canvas.height)
  }
  for (const y of rows) {
    const at = Math.round((y - region.y) * scale) + 0.5

    context.moveTo(0, at)
    context.lineTo(canvas.width, at)
  }
  context.stroke()
  context.font = `${LABEL_SIZE}px ui-monospace, Consolas, monospace`
  context.textBaseline = "top"
  context.textAlign = "left"
  const label = (text: string, x: number, y: number) => {
    const width = context.measureText(text).width

    context.fillStyle = colors.plate
    context.fillRect(x - 2, y - 1, width + 4, LABEL_SIZE + 2)
    context.fillStyle = colors.text
    context.fillText(text, x, y)
  }

  for (const x of columns) label(String(x), (x - region.x) * scale + 4, 2)
  for (const y of rows) {
    const at = (y - region.y) * scale + 4

    if (at > LABEL_SIZE + 6) label(String(y), 4, at)
  }
}

const pngBase64 = (canvas: HTMLCanvasElement) => canvas.toDataURL("image/png").split(",")[1] ?? ""

async function readScene(scene: SceneInput) {
  const elements = await prepareElements(scene.elements)

  if (elements.length === 0) throw new Error("The board is empty")
  const [minX, minY, maxX, maxY] = getCommonBounds(elements)

  return { elements, minX, minY, maxX, maxY }
}

export async function exportGridPng(
  scene: SceneInput,
  theme: Theme,
  gridStep = 100,
): Promise<BoardPicture> {
  const { elements, minX, minY, maxX, maxY } = await readScene(scene)
  let step = Math.max(10, Math.round(gridStep))

  while (Math.max(maxX - minX, maxY - minY) / step > MAX_LINES) step *= 2
  const x = Math.floor((minX - MARGIN) / step) * step
  const y = Math.floor((minY - MARGIN) / step) * step
  const region = {
    x,
    y,
    width: Math.ceil((maxX + MARGIN) / step) * step - x,
    height: Math.ceil((maxY + MARGIN) / step) * step - y,
  }
  const scale = Math.min(MAX_SCALE, MAX_SIDE / Math.max(region.width, region.height))
  const canvas = await drawRegion(elements, scene, theme, region, scale)

  drawGrid(canvas, theme, region, step, scale)
  return {
    png: pngBase64(canvas),
    width: canvas.width,
    height: canvas.height,
    gridStep: step,
    bounds: region,
  }
}

export async function exportPlainPng(scene: SceneInput, theme: Theme): Promise<string> {
  const elements = (await readScene(scene)).elements
  const canvas = await exportToCanvas({
    elements,
    appState: exportState(scene.appState, theme),
    files: (scene.files ?? null) as BinaryFiles | null,
    exportPadding: PNG_MARGIN,
    getDimensions: (width: number, height: number) => {
      const scale = Math.min(MAX_SCALE, 8_000 / Math.max(width, height))
      return { width: width * scale, height: height * scale, scale }
    },
  })

  return pngBase64(canvas)
}
