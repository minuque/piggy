import {
  A2A_TOOLS,
  ASK_TOOL,
  READ_SESSION_TOOL,
  SUBAGENT_ANSWER_TOOL,
  SUBAGENT_LIST_TOOL,
  SUBAGENT_REPLY_TOOL,
  SUBAGENT_SEND_TOOL,
  type SubagentSpec,
  type WorkspaceAccess,
} from "@piggy/protocol"
import { subagentToolOptions, type ToolOptions } from "./subagent-session.js"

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
  SUBAGENT_ANSWER_TOOL,
  SUBAGENT_LIST_TOOL,
  ...A2A_TOOLS,
]
const READONLY_SUBAGENT_TOOLS = [...READONLY_TOOLS, SUBAGENT_SEND_TOOL, SUBAGENT_REPLY_TOOL]

export function sessionToolOptions(
  access: WorkspaceAccess,
  subagent: SubagentSpec | undefined,
  shell: { tools?: string[] },
): ToolOptions {
  const options: ToolOptions = subagent ? subagentToolOptions(subagent, shell) : shell

  if (access === "write") return options
  const allowed = subagent ? READONLY_SUBAGENT_TOOLS : READONLY_TOOLS
  const picked = subagent?.tools ? options.tools : undefined

  return {
    ...options,
    tools: picked ? allowed.filter((name) => picked.includes(name)) : allowed,
    excludeTools: [...(options.excludeTools ?? []), "mcp__*"],
  }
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
