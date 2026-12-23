import { exportToCanvas, restoreElements } from "@excalidraw/excalidraw"
import type { ImportedDataState } from "@excalidraw/excalidraw/data/types"
import type { OrderedExcalidrawElement } from "@excalidraw/excalidraw/element/types"
import type { AppState, BinaryFiles } from "@excalidraw/excalidraw/types"

export type Theme = "light" | "dark"

type RawElements = NonNullable<ImportedDataState["elements"]>

export interface SceneInput {
  sessionId: string
  rev: string
  elements: RawElements
  appState?: Partial<AppState>
  files?: BinaryFiles
}

export type SceneElement = OrderedExcalidrawElement

export async function loadFonts(elements: readonly SceneElement[]): Promise<void> {
  const texts = elements.filter((item) => item.type === "text")

  if (texts.length === 0) return
  await exportToCanvas({
    elements: texts,
    files: null,
    getDimensions: () => ({ width: 1, height: 1, scale: 0.01 }),
  })
}

export async function prepareElements(raw: RawElements): Promise<SceneElement[]> {
  await loadFonts(restoreElements(raw, null))
  return restoreElements(raw, null, { refreshDimensions: true, repairBindings: true }).filter(
    (item) => !item.isDeleted,
  )
}

export type SceneSettings = Partial<
  Pick<AppState, "viewBackgroundColor" | "gridSize" | "gridStep" | "gridModeEnabled">
>

export function sceneSettings(appState: Partial<AppState> = {}): SceneSettings {
  const { viewBackgroundColor, gridSize, gridStep, gridModeEnabled } = appState

  return {
    ...(viewBackgroundColor ? { viewBackgroundColor } : {}),
    ...(gridSize ? { gridSize } : {}),
    ...(gridStep ? { gridStep } : {}),
    ...(gridModeEnabled === undefined ? {} : { gridModeEnabled }),
  }
}

export function usedFiles(elements: readonly SceneElement[], files: BinaryFiles): BinaryFiles {
  const used: BinaryFiles = {}

  for (const item of elements) {
    if (item.type !== "image" || !item.fileId) continue
    const file = files[item.fileId]

    if (file) used[item.fileId] = file
  }
  return used
}
