import type { BinaryFiles } from "@excalidraw/excalidraw/types"

import type { SceneElement, SceneInput } from "./scene.ts"

export interface ChangeRequest {
  sessionId: string
  rev: string
  elements: readonly SceneElement[]
  appState: Record<string, unknown>
  files: BinaryFiles
}

export type ChangeReply =
  | { status: "saved"; rev: string }
  | { status: "conflict"; scene: SceneInput }

async function post<T>(path: string, body: unknown): Promise<T> {
  const response = await fetch(`/bridge/${path}`, { method: "POST", body: JSON.stringify(body) })

  if (!response.ok) throw new Error(`bridge ${path}: ${response.status}`)
  return (await response.json()) as T
}

export const bridge = {
  async scene(sessionId: string): Promise<SceneInput> {
    const response = await fetch(`/bridge/scene?session=${encodeURIComponent(sessionId)}`)

    if (!response.ok) throw new Error(`bridge scene: ${response.status}`)
    return (await response.json()) as SceneInput
  },
  ready: () => post("ready", {}),
  change: (request: ChangeRequest) => post<ChangeReply>("change", request),
  select: (sessionId: string, selectedIds: string[]) => post("select", { sessionId, selectedIds }),
  openLink: (url: string) => post("link", { url }),
}
