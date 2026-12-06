/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_GATEWAY_TARGET?: string
}

declare module "*.css"

declare module "*.svg?url" {
  const src: string
  export default src
}

interface ScrollIntoViewOptions {
  container?: "all" | "nearest"
}

declare const __PIG_VERSION__: string

type DesktopUpdatePhase =
  | "idle"
  | "checking"
  | "latest"
  | "available"
  | "downloading"
  | "ready"
  | "error"

interface DesktopUpdateState {
  supported: boolean
  auto: boolean
  phase: DesktopUpdatePhase
  failure?: "check" | "download"
  version: string
  latest?: string
  progress: number
  checkedAt?: number
  updatedFrom?: string
}

interface DesktopRuntimeCheckItem {
  id: "node" | "pi" | "pi-exports" | "session-version" | "shell"
  ok: boolean
  summary: string
  detail?: string
}

interface DesktopRuntimePreflightReport {
  ok: boolean
  nodeVersion?: string
  nodePath?: string
  pi?: {
    packageDir: string
    nodeModulesDir: string
    version: string
    source: string
  }
  sessionVersion?: number
  checks: DesktopRuntimeCheckItem[]
}

interface DesktopRuntimeLogLine {
  level: "cmd" | "info" | "ok" | "error"
  text: string
  target?: string
}

interface DesktopRuntimeState {
  report: DesktopRuntimePreflightReport
  installing: boolean
  activeTarget?: string
  progress: number
  mirror: "official" | "cn"
  error?: string
  justInstalled: boolean
  commands: Record<string, string>
  logs: DesktopRuntimeLogLine[]
}

interface Window {
  pigDesktop?: {
    setThemeColor(color: string): void
    openPath?(path: string): Promise<boolean>
    runtime?: {
      getState(): Promise<DesktopRuntimeState | undefined>
      check(): Promise<DesktopRuntimeState | undefined>
      install(
        targets: string[],
        mirror: "official" | "cn",
      ): Promise<DesktopRuntimeState | undefined>
      cancel(): Promise<void>
      launch(): Promise<void>
      onState(listener: (state: DesktopRuntimeState) => void): () => void
      onLog(listener: (line: DesktopRuntimeLogLine) => void): () => void
    }
    update?: {
      getState(): Promise<DesktopUpdateState | undefined>
      check(): Promise<void>
      download(): Promise<void>
      install(): Promise<void>
      setAuto(value: boolean): Promise<void>
      onChange(listener: (state: DesktopUpdateState) => void): () => void
    }
    window: {
      minimize(): void
      toggleMaximize(): void
      close(): void
      forceClose(): void
      setCloseGuard(guarded: boolean): void
      onCloseRequested(listener: () => void): () => void
      isMaximized(): Promise<boolean>
      onMaximizedChange(listener: (maximized: boolean) => void): () => void
    }
  }
}
