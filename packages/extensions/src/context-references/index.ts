import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"
import { projectContextForAgent } from "@piggy/protocol/source"

import {
  createContextReadTool,
  createContextSearchTool,
  registerContextHandoff,
} from "./context-tools.ts"
import { createReadSessionTool } from "./read-session.ts"

export default function contextReferences(pi: ExtensionAPI) {
  pi.on("input", (event) => {
    const text = projectContextForAgent(event.text)
    return text === event.text ? undefined : { action: "transform", text }
  })

  pi.registerTool(createReadSessionTool())
  pi.registerTool(createContextSearchTool(pi.events))
  pi.registerTool(createContextReadTool(pi.events))
  registerContextHandoff(pi)
}
