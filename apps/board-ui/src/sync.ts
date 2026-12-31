import { CaptureUpdateAction, restoreElements } from "@excalidraw/excalidraw"
import type { AppState, ExcalidrawImperativeAPI } from "@excalidraw/excalidraw/types"

import { bridge } from "./bridge.ts"
import { mergeElements, signature, type Versioned } from "./merge.ts"
import {
  prepareElements,
  sceneSettings,
  usedFiles,
  type SceneElement,
  type SceneInput,
  type SceneSettings,
} from "./scene.ts"

const SAVE_DELAY_MS = 400
const RETRY_DELAY_MS = 3_000
const SELECT_DELAY_MS = 80

const versions = (elements: readonly SceneElement[]) =>
  new Map<string, Versioned>(
    elements.map(({ id, version, versionNonce }) => [id, { id, version, versionNonce }]),
  )

export class SceneSync {
  private sessionId = ""
  private rev = ""
  private base = new Map<string, Versioned>()
  private saved = ""
  private selected = ""
  private queue: Promise<unknown> = Promise.resolve()
  private saveTimer: number | undefined
  private selectTimer: number | undefined

  constructor(private readonly api: ExcalidrawImperativeAPI) {}

  load(sessionId: string, selected: string[]): Promise<void> {
    return this.run(async () => {
      if (sessionId === this.sessionId) {
        await this.pull()
        return this.select(selected)
      }
      await this.push().catch(() => undefined)
      const scene = await bridge.scene(sessionId)
      const elements = await prepareElements(scene.elements)

      this.cancelSave()
      this.sessionId = ""
      this.api.updateScene({
        elements,
        appState: {
          ...(sceneSettings(scene.appState) as Required<SceneSettings>),
          viewBackgroundColor: scene.appState?.viewBackgroundColor ?? "#ffffff",
          gridModeEnabled: scene.appState?.gridModeEnabled ?? false,
          selectedElementIds: {},
          selectedGroupIds: {},
        },
        captureUpdate: CaptureUpdateAction.NEVER,
      })
      this.api.addFiles(Object.values(scene.files ?? {}))
      this.api.history.clear()
      this.sessionId = scene.sessionId
      this.settle(scene.rev, this.api.getSceneElements())
      if (elements.length > 0)
        this.api.scrollToContent(elements, { fitToViewport: true, viewportZoomFactor: 0.8 })
      else this.api.updateScene({ appState: { scrollX: 0, scrollY: 0 } })
      this.select(selected)
    })
  }

  private select(ids: string[]): void {
    this.selected = [...ids].sort().join()
    this.api.updateScene({
      appState: {
        selectedElementIds: Object.fromEntries(ids.map((id) => [id, true as const])),
        selectedGroupIds: {},
      },
      captureUpdate: CaptureUpdateAction.NEVER,
    })
  }

  changed(elements: readonly SceneElement[], appState: AppState): void {
    if (!this.sessionId) return
    const ids = Object.keys(appState.selectedElementIds)
      .filter((id) => appState.selectedElementIds[id])
      .sort()

    if (ids.join() !== this.selected) {
      this.selected = ids.join()
      clearTimeout(this.selectTimer)
      this.selectTimer = window.setTimeout(() => {
        void bridge.select(this.sessionId, ids).catch(() => undefined)
      }, SELECT_DELAY_MS)
    }
    if (this.print(elements, appState) !== this.saved) this.scheduleSave(SAVE_DELAY_MS)
  }

  refresh(rev: string): Promise<void> {
    return this.run(async () => {
      if (this.sessionId && rev !== this.rev) await this.pull()
    })
  }

  flush(): Promise<void> {
    return this.run(() => this.push())
  }

  private run<T>(task: () => Promise<T>): Promise<T> {
    const done = this.queue.then(task)

    this.queue = done.catch(() => undefined)
    return done
  }

  private print(elements: readonly SceneElement[], appState: AppState): string {
    const live = elements.filter((item) => !item.isDeleted)

    return `${signature(live)}#${JSON.stringify(sceneSettings(appState))}`
  }

  private settle(rev: string, elements: readonly SceneElement[]): void {
    this.rev = rev
    this.base = versions(elements)
    this.saved = this.print(elements, this.api.getAppState())
  }

  private cancelSave(): void {
    clearTimeout(this.saveTimer)
    this.saveTimer = undefined
  }

  private scheduleSave(delay: number): void {
    this.cancelSave()
    this.saveTimer = window.setTimeout(() => {
      this.flush().catch(() => this.scheduleSave(RETRY_DELAY_MS))
    }, delay)
  }

  private async push(): Promise<void> {
    const { sessionId } = this

    for (let attempt = 0; sessionId && attempt < 5; attempt += 1) {
      const elements = this.api.getSceneElements()
      const appState = this.api.getAppState()
      const print = this.print(elements, appState)

      if (print === this.saved) return this.cancelSave()
      const base = versions(elements)
      const reply = await bridge.change({
        sessionId,
        rev: this.rev,
        elements,
        appState: { ...sceneSettings(appState) },
        files: usedFiles(elements, this.api.getFiles()),
      })

      if (reply.status === "saved") {
        this.rev = reply.rev
        this.base = base
        this.saved = print
      } else await this.adopt(reply.scene)
    }
  }

  private async pull(): Promise<void> {
    const scene = await bridge.scene(this.sessionId)

    if (scene.rev !== this.rev) await this.adopt(scene)
  }

  private async adopt(scene: SceneInput): Promise<void> {
    const remote = await prepareElements(scene.elements)
    const local = this.api.getSceneElements()
    const merged = restoreElements(mergeElements(this.base, local, remote), null, {
      repairBindings: true,
    })

    this.api.addFiles(Object.values(scene.files ?? {}))
    this.rev = scene.rev
    this.base = versions(remote)
    this.saved = `${signature(remote)}#${JSON.stringify(sceneSettings(this.api.getAppState()))}`
    this.api.updateScene({ elements: merged, captureUpdate: CaptureUpdateAction.NEVER })
  }
}
