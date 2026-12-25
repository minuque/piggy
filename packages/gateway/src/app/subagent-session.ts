import type { CreateAgentSessionOptions, ToolDefinition } from "@earendil-works/pi-coding-agent"
import {
  A2A_TOOLS,
  ASK_TOOL,
  DISPATCH_TOOLS,
  GENUI_TOOLS,
  SUBAGENT_ANSWER_TOOL,
  SUBAGENT_LIST_TOOL,
  SUBAGENT_REPLY_TOOL,
  SUBAGENT_SEND_TOOL,
  SUBAGENT_SPAWN_TOOL,
  SUBAGENT_STOP_TOOL,
  type SubagentSpec,
} from "@piggy/protocol"

export type ToolOptions = Pick<CreateAgentSessionOptions, "tools" | "excludeTools" | "customTools">

const WITHHELD = [
  SUBAGENT_SPAWN_TOOL,
  SUBAGENT_STOP_TOOL,
  ASK_TOOL,
  ...GENUI_TOOLS,
  ...A2A_TOOLS,
  ...DISPATCH_TOOLS,
]
const ALWAYS = [SUBAGENT_SEND_TOOL, SUBAGENT_ANSWER_TOOL, SUBAGENT_LIST_TOOL]
const MCP_PREFIX = "mcp__"
export const MCP_TOOLS = `${MCP_PREFIX}*`

function replyTool(schema: Record<string, unknown>): ToolDefinition {
  return {
    name: SUBAGENT_REPLY_TOOL,
    label: "Reply",
    description: "Give your final answer in the required structure. Calling it ends your work.",
    promptGuidelines: [
      `Finish by calling ${SUBAGENT_REPLY_TOOL} once, alone; a plain text answer is not accepted.`,
    ],
    parameters: schema as never,
    execute: async () => ({
      content: [{ type: "text", text: "Reply accepted." }],
      details: {},
      terminate: true,
    }),
  }
}

export function subagentToolOptions(
  { tools, schema }: Pick<SubagentSpec, "tools" | "schema">,
  shell: { tools?: string[] },
): ToolOptions {
  const custom = schema ? { customTools: [replyTool(schema)] } : {}

  if (!tools) return { ...shell, ...custom, excludeTools: WITHHELD }
  const powershell = shell.tools?.includes("+powershell")
  const picked = tools.map((name) => (powershell && name === "bash" ? "powershell" : name))
  const mcp = picked.some((name) => name.startsWith(MCP_PREFIX))

  return {
    ...custom,
    tools: [...new Set([...picked, ...ALWAYS, ...(schema ? [SUBAGENT_REPLY_TOOL] : [])])],
    excludeTools: [...WITHHELD, ...(mcp ? [] : [MCP_TOOLS])],
  }
}

export function missingTools(tools: readonly string[], registered: readonly string[]): string[] {
  const known = new Set([...registered, ...WITHHELD])
  return tools.filter(
    (name) =>
      !name.includes("*") &&
      !name.startsWith(MCP_PREFIX) &&
      !known.has(name) &&
      !(name === "bash" && known.has("powershell")),
  )
}
