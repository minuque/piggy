import { mkdir, writeFile } from "node:fs/promises"
import { join } from "node:path"

import { SessionManager } from "@earendil-works/pi-coding-agent"

const USAGE = {
  input: 120,
  output: 80,
  cacheRead: 0,
  cacheWrite: 0,
  totalTokens: 200,
  cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0, total: 0 },
}

export async function seedSession(sessionDir, cwd, { name, parentSession, build }) {
  await mkdir(cwd, { recursive: true })
  const mgr = SessionManager.create(cwd, sessionDir)
  if (parentSession) {
    mgr.newSession({ parentSession })
  }
  mgr.appendModelChange("faux", "faux-1")
  if (name) {
    mgr.appendSessionInfo(name)
  }
  if (build) {
    await build(mgr)
  }
  const file = mgr.getSessionFile()
  const id = mgr.getSessionId()
  return { id, file, manager: mgr }
}

export function assistantMsg(content, timestamp, stopReason = "stop") {
  return {
    role: "assistant",
    content,
    api: "faux",
    provider: "faux",
    model: "faux-1",
    usage: USAGE,
    stopReason,
    timestamp,
  }
}

export function toolResultMsg(toolCallId, toolName, text, timestamp, isError = false) {
  return {
    role: "toolResult",
    toolCallId,
    toolName,
    content: [{ type: "text", text }],
    isError,
    timestamp,
  }
}

export async function seedRichHistorySession(sessionDir, cwd) {
  const bigOutput = Array.from(
    { length: 175 },
    (_, i) => `line-${i + 1}: FULL_OUTPUT_SENTINEL`,
  ).join("\n")
  await mkdir(join(cwd, "src"), { recursive: true })
  await writeFile(join(cwd, "src", "main.go"), "package main\nfunc main() {}\n", "utf8")

  const base = Date.now() - 60_000
  return seedSession(sessionDir, cwd, {
    name: "复杂历史会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "请读取并修改 src/main.go" }],
        timestamp: base,
      })
      mgr.appendMessage(
        assistantMsg(
          [
            { type: "thinking", thinking: "先检查 main.go 的内容" },
            {
              type: "toolCall",
              id: "call-read-1",
              name: "read",
              arguments: { path: "src/main.go" },
            },
            {
              type: "toolCall",
              id: "call-edit-1",
              name: "edit",
              arguments: { path: "src/main.go", oldText: "old", newText: "new1\nnew2" },
            },
          ],
          base + 500,
          "toolUse",
        ),
      )
      mgr.appendMessage(toolResultMsg("call-read-1", "read", bigOutput, base + 1200))
      mgr.appendMessage(toolResultMsg("call-edit-1", "edit", "updated", base + 1600))
      mgr.appendMessage(
        assistantMsg(
          [{ type: "text", text: "历史改动已完成，等待下一步指令。" }],
          base + 2200,
          "stop",
        ),
      )
    },
  })
}
