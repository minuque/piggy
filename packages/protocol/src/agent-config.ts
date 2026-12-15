import type { ExtensionDiagnostic } from "./extension-ui.js"

export type McpExposure = "codemode" | "deferred" | "direct" | "hidden"

export type AgentConfigScope = "global" | (string & {})

export interface McpServerView {
  name: string
  transport: "stdio" | "http"
  enabled: boolean
  exposure: McpExposure
  override: boolean
  config: Record<string, unknown>
}

export interface McpInvalidEntry {
  name: string
  message: string
}

export interface McpScopeView {
  file: string
  servers: McpServerView[]
  inherited: McpServerView[]
  invalid: McpInvalidEntry[]
}

export interface SkillView {
  name: string
  description: string
  filePath: string
  enabled: boolean
  disableModelInvocation: boolean
}

export interface SkillDiagnosticView {
  kind: "broken" | "collision"
  path: string
  message: string
  name?: string
}

export interface SkillScopeView {
  roots: string[]
  skills: SkillView[]
  inherited: SkillView[]
  diagnostics: SkillDiagnosticView[]
  enableSkillCommands: boolean
  customDirs: string[]
}

export interface SkillFileView {
  raw: string
  files: string[]
}

export interface McpToolAnnotations {
  title?: string
  readOnlyHint?: boolean
  destructiveHint?: boolean
  idempotentHint?: boolean
  openWorldHint?: boolean
}

export interface McpToolView {
  name: string
  title?: string
  description?: string
  inputSchema?: Record<string, unknown>
  outputSchema?: Record<string, unknown>
  annotations?: McpToolAnnotations
}

export interface McpProbe {
  status: "connected" | "needs-auth" | "failed" | "disabled"
  tools: McpToolView[]
  error?: string
}

export interface McpProbeReport {
  probes: Record<string, McpProbe>
  note?: string
}

export type ExtensionSettingType = "boolean" | "select" | "string" | "number" | "model"

export interface ExtensionSettingOption {
  value: string
  label: string
}

export interface ExtensionSettingField {
  key: string
  type: ExtensionSettingType
  title: string
  description?: string
  default?: boolean | string | number
  options?: ExtensionSettingOption[]
  placeholder?: string
}

export type ExtensionOrigin = "piggy" | "pi" | "builtin"

export interface ExtensionView {
  path: string
  name: string
  displayName?: string
  description?: string
  source: string
  origin?: ExtensionOrigin
  core?: boolean
  experimental?: boolean
  piEnabled?: boolean
  enabled: boolean
  loaded?: boolean
  configurable?: boolean
  tools?: string[]
  commands?: string[]
  error?: string
  diagnostics?: ExtensionDiagnostic[]
}

export interface ExtensionScopeView {
  piggyDir: string
  piDir: string
  piggy: ExtensionView[]
  pi: ExtensionView[]
}

export interface ExtensionCapability {
  name: string
  description: string
}

export interface ExtensionDetailView {
  readme: string
  files: string[]
  entry: string
  loaded: boolean
  tools: ExtensionCapability[]
  commands: ExtensionCapability[]
  error?: string
  diagnostics?: ExtensionDiagnostic[]
  settings?: ExtensionSettingField[]
  config?: Record<string, unknown>
  inheritedConfig?: Record<string, unknown>
  overridden?: string[]
  configFile?: string
}

export interface PromptTemplateView {
  name: string
  description: string
  argumentHint?: string
  filePath: string
  enabled: boolean
}

export interface PromptDiagnosticView {
  kind: "broken" | "collision"
  path: string
  name: string
  message: string
}

export interface PromptScopeView {
  roots: string[]
  prompts: PromptTemplateView[]
  inherited: PromptTemplateView[]
  diagnostics: PromptDiagnosticView[]
  customDirs: string[]
}

export interface PromptFileView {
  raw: string
}

export type ProjectInstructionId = "agents" | "append-system"

export interface ProjectInstructionFile {
  id: ProjectInstructionId
  name: string
  path: string
  exists: boolean
  content: string
}

export interface ProjectInstructionsView {
  files: ProjectInstructionFile[]
}
