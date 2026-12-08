import { defaultTaskLogRoot } from "@piggy/environment/source"
import type { TaskChannels } from "@piggy/protocol"

export const taskConfig = {
  maxRunning: 8,
  outputTailChars: 8000,
  logMaxBytes: 10 * 1024 * 1024,
  logDir: defaultTaskLogRoot(),
}

export type TaskConfig = typeof taskConfig

export const TASKS_CHANNEL = "piggy:tasks" satisfies keyof TaskChannels
export const TASK_STOP_CHANNEL = "piggy:tasks:stop" satisfies keyof TaskChannels
export const TASK_MESSAGE = "piggy.task"
