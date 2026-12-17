import type { ExtensionCapability, ExtensionDiagnostic, ExtensionView } from "@piggy/protocol"

export interface LoadedCapabilities {
  loaded: boolean
  tools: ExtensionCapability[]
  commands: ExtensionCapability[]
  error?: string
  diagnostics?: ExtensionDiagnostic[]
}

export interface ExtensionDirs {
  agentDir: string
  piggyDir: string
}

export interface ExtensionSource {
  view: ExtensionView
  root: string
  single: boolean
  packaged?: boolean
}
