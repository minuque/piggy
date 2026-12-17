import { getShellConfig, SettingsManager } from "@earendil-works/pi-coding-agent"

export function shellToolsOption(cwd: string, agentDir?: string): { tools?: string[] } {
  if (process.platform !== "win32") return {}

  try {
    getShellConfig(SettingsManager.create(cwd, agentDir).getShellPath())
    return {}
  } catch {
    return { tools: ["-bash", "+powershell"] }
  }
}
