import {
  A2A_TOOLS,
  ASK_TOOL,
  BOARD_READ_TOOLS,
  DAILY_READ_TOOLS,
  DAILY_TOOLS,
  DISPATCH_TOOLS,
  GENUI_TOOLS,
  MODEL_READ_TOOLS,
  READ_SESSION_TOOL,
  SUBAGENT_ANSWER_TOOL,
  SUBAGENT_LIST_TOOL,
  SUBAGENT_REPLY_TOOL,
  SUBAGENT_SEND_TOOL,
  type SubagentSpec,
  type WorkspaceAccess,
} from "@piggy/protocol"
import { MCP_TOOLS, subagentToolOptions, type ToolOptions } from "./subagent-session.js"

const READONLY_TOOLS = [
  "read",
  "grep",
  "find",
  "ls",
  READ_SESSION_TOOL,
  "context_search",
  "context_read",
  "context_handoff",
  ASK_TOOL,
  ...GENUI_TOOLS,
  SUBAGENT_ANSWER_TOOL,
  SUBAGENT_LIST_TOOL,
  ...BOARD_READ_TOOLS,
  ...DAILY_READ_TOOLS,
  ...MODEL_READ_TOOLS,
  ...A2A_TOOLS,
]
const READONLY_SUBAGENT_TOOLS = [...READONLY_TOOLS, SUBAGENT_SEND_TOOL, SUBAGENT_REPLY_TOOL]

function mainToolOptions(dispatcher: boolean, shell: { tools?: string[] }): ToolOptions {
  return dispatcher ? shell : { ...shell, excludeTools: [...DISPATCH_TOOLS] }
}

export function sessionToolOptions(
  access: WorkspaceAccess,
  subagent: SubagentSpec | undefined,
  shell: { tools?: string[] },
  dispatcher = false,
): ToolOptions {
  const options = subagent
    ? subagentToolOptions(subagent, shell)
    : mainToolOptions(dispatcher, shell)

  if (access === "write") return options
  const allowed = subagent
    ? READONLY_SUBAGENT_TOOLS
    : [...READONLY_TOOLS, ...(dispatcher ? [...DISPATCH_TOOLS, ...DAILY_TOOLS] : [])]
  const picked = subagent?.tools ? options.tools : undefined

  return {
    ...options,
    tools: picked ? allowed.filter((name) => picked.includes(name)) : allowed,
    excludeTools: [...(options.excludeTools ?? []), MCP_TOOLS],
  }
}

export function reachesMcp({ excludeTools }: ToolOptions): boolean {
  return !excludeTools?.includes(MCP_TOOLS)
}

export function occupancyMode(
  access: WorkspaceAccess,
  subagent: Pick<SubagentSpec, "tools"> | undefined,
): WorkspaceAccess {
  if (access === "readonly") return "readonly"
  return subagent?.tools?.every((name) => READONLY_SUBAGENT_TOOLS.includes(name))
    ? "readonly"
    : "write"
}
