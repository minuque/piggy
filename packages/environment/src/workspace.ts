import { homedir } from "node:os"
import { join, resolve } from "node:path"

export function defaultPiggyHome(env: NodeJS.ProcessEnv = process.env): string {
  const configured = env.PIGGY_HOME?.trim()
  return configured ? resolve(configured) : join(homedir(), ".piggy")
}

export const defaultTaskLogRoot = () => join(defaultPiggyHome(), "tasks")
