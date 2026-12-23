import { getShellConfig, SettingsManager } from "@earendil-works/pi-coding-agent"

const PI_DEFAULT_TOOLS = ["read", "bash", "edit", "write"]

export function defaultToolNames(cwd: string, agentDir?: string): string[] {
  return SettingsManager.create(cwd, agentDir).getDefaultTools() ?? PI_DEFAULT_TOOLS
}

export function shellToolsOption(cwd: string, agentDir?: string): { tools?: string[] } {
  if (process.platform !== "win32") return {}

  try {
    getShellConfig(SettingsManager.create(cwd, agentDir).getShellPath())
    return {}
  } catch {
    return { tools: ["-bash", "+powershell"] }
  }
}
