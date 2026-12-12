import type { ExtensionAPI } from "@earendil-works/pi-coding-agent"

import { expandFileMentions } from "./expand.ts"

export default function fileMentions(pi: ExtensionAPI) {
  pi.on("input", async (event, ctx) => {
    const text = await expandFileMentions(event.text, ctx.cwd)
    return text === event.text ? undefined : { action: "transform", text }
  })
}
