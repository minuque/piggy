export type RuntimeRowStatus = "idle" | "running" | "success" | "warning" | "error"

export interface RuntimeRowItem {
  key: "node" | "pi" | "shell"
  label: string
  version: string
  detail: string
  status: RuntimeRowStatus
  required: boolean
  progress: number
}

export interface RuntimePreviewState {
  ready: boolean
  installing: boolean
  failed: boolean
  statusText: string
  note: string
  logs: DesktopRuntimeLogLine[]
}
