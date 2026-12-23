import { convertToExcalidrawElements } from "@excalidraw/excalidraw"
import type { BinaryFiles } from "@excalidraw/excalidraw/types"

import { loadFonts, type SceneElement } from "./scene.ts"

export async function convertMermaid(
  code: string,
): Promise<{ elements: SceneElement[]; files: BinaryFiles }> {
  const { parseMermaidToExcalidraw } = await import("@excalidraw/mermaid-to-excalidraw")
  const { elements: skeleton, files = {} } = await parseMermaidToExcalidraw(code)
  const convert = () => convertToExcalidrawElements(skeleton, { regenerateIds: true })

  await loadFonts(convert())
  return { elements: convert(), files }
}
