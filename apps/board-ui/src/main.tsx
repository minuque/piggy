import { Excalidraw, MainMenu, THEME } from "@excalidraw/excalidraw"
import type { ExcalidrawImperativeAPI, ExcalidrawProps } from "@excalidraw/excalidraw/types"
import { useCallback, useState } from "react"
import { createRoot } from "react-dom/client"

import "@excalidraw/excalidraw/index.css"
import "./main.css"
import { bridge } from "./bridge.ts"
import { exportGridPng, exportPlainPng } from "./export.ts"
import { convertMermaid } from "./mermaid.ts"
import type { Theme } from "./scene.ts"
import { SceneSync } from "./sync.ts"

const query = new URLSearchParams(location.search)
const langCode = query.get("lang") ?? "en"
const themeOf = (value: unknown): Theme => (value === "dark" ? "dark" : "light")

let sync: SceneSync | undefined
let applyTheme: (theme: Theme) => void = () => {}

const uiOptions = {
  canvasActions: {
    changeViewBackgroundColor: true,
    clearCanvas: false,
    export: false,
    loadScene: false,
    saveToActiveFile: false,
    saveAsImage: false,
    toggleTheme: false,
  },
} satisfies ExcalidrawProps["UIOptions"]

const openLink: NonNullable<ExcalidrawProps["onLinkOpen"]> = (element, event) => {
  event.preventDefault()
  if (element.link) void bridge.openLink(element.link).catch(() => undefined)
}

let announced = false

const onChange: NonNullable<ExcalidrawProps["onChange"]> = (elements, appState) => {
  if (sync && !announced) {
    announced = true
    void bridge.ready()
  }
  sync?.changed(elements, appState)
}

function Board() {
  const [theme, setTheme] = useState(themeOf(query.get("theme")))
  const attach = useCallback((api: ExcalidrawImperativeAPI) => {
    applyTheme = setTheme
    sync = new SceneSync(api)
  }, [])

  return (
    <Excalidraw
      excalidrawAPI={attach}
      theme={theme === "dark" ? THEME.DARK : THEME.LIGHT}
      langCode={langCode}
      onChange={onChange}
      onLinkOpen={openLink}
      UIOptions={uiOptions}
      aiEnabled={false}
      validateEmbeddable={false}
      autoFocus
    >
      <MainMenu>
        <MainMenu.DefaultItems.SearchMenu />
        <MainMenu.DefaultItems.Help />
        <MainMenu.Separator />
        <MainMenu.DefaultItems.ChangeCanvasBackground />
      </MainMenu>
    </Excalidraw>
  )
}

const PAINT_LIMIT_MS = 1_000

const painted = () =>
  new Promise<void>((resolve) => {
    if (document.hidden) return resolve()
    const timer = setTimeout(resolve, PAINT_LIMIT_MS)
    requestAnimationFrame(() =>
      requestAnimationFrame(() => {
        clearTimeout(timer)
        resolve()
      }),
    )
  })

const current = () => {
  if (!sync) throw new Error("The board is still loading")
  return sync
}

Object.assign(window, {
  piggyBoard: {
    async loadScene(sessionId: string, theme: Theme) {
      applyTheme(themeOf(theme))
      await current().load(sessionId)
      await painted()
      return true
    },
    async refresh(rev: string) {
      await current().refresh(rev)
      return true
    },
    setTheme(theme: Theme) {
      applyTheme(themeOf(theme))
      return true
    },
    async flush() {
      await current().flush()
      return true
    },
    reveal(ids: string[]) {
      current().reveal(ids)
      return true
    },
    exportViewPng: async (sessionId: string, theme: Theme, gridStep?: number) =>
      exportGridPng(await bridge.scene(sessionId), themeOf(theme), gridStep),
    exportPng: async (sessionId: string, theme: Theme) =>
      exportPlainPng(await bridge.scene(sessionId), themeOf(theme)),
    convertMermaid,
  },
})

createRoot(document.getElementById("root")!).render(<Board />)
