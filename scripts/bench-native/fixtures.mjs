import { execFileSync } from "node:child_process"
import { mkdir, writeFile } from "node:fs/promises"
import { join } from "node:path"

import { assistantMsg, seedSession, toolResultMsg } from "../e2e-native/seed.mjs"

export const NORMAL_SESSIONS = Array.from(
  { length: 8 },
  (_, i) => `基准会话 ${String(i + 1).padStart(2, "0")}`,
)
export const LONG_SESSION = "超长会话"
export const LONG_TURNS = 1000
export const GIT_FILES = 100
export const STREAM_START = "STREAM-START"
export const STREAM_END = "STREAM-END"

export const endMark = (name) => `END-${name}`

const reply = (i) =>
  [
    `### 第 ${i} 轮分析`,
    "",
    `1. 虚拟列表只构建视口内的行，第 ${i} 轮验证滚动时的布局成本。`,
    "2. 流式 Markdown 只增量解析未闭合的块。",
    "",
    "```go",
    `func step${i}(n int) int {`,
    "\treturn n * 2",
    "}",
    "```",
    "",
    "| 指标 | 数值 |",
    "| --- | --- |",
    `| 轮次 | ${i} |`,
  ].join("\n")

const toolOutput = (i) =>
  Array.from({ length: 18 }, (_, line) => `line ${line + 1}: bench-turn-${i} ok`).join("\n")

async function seedConversation(sessionDir, cwd, name, turns, { withTools = false } = {}) {
  const base = Date.now() - turns * 4000
  await seedSession(sessionDir, cwd, {
    name,
    build(mgr) {
      for (let i = 1; i <= turns; i++) {
        const ts = base + i * 4000
        mgr.appendMessage({
          role: "user",
          content: [{ type: "text", text: `第 ${i} 轮提问：请继续分析性能。` }],
          timestamp: ts,
        })
        if (withTools && i % 10 === 0) {
          const readId = `call-read-${i}`
          const editId = `call-edit-${i}`
          const bashId = `call-bash-${i}`
          const mod = `src/module-${String(i % GIT_FILES).padStart(3, "0")}.go`
          mgr.appendMessage(
            assistantMsg(
              [
                {
                  type: "thinking",
                  thinking: `第 ${i} 轮先读 ${mod}，检查热点布局与增量缓存路径。`,
                },
                { type: "toolCall", id: readId, name: "read", arguments: { path: mod } },
                {
                  type: "toolCall",
                  id: editId,
                  name: "edit",
                  arguments: { path: mod, oldText: "v1", newText: "v2" },
                },
                {
                  type: "toolCall",
                  id: bashId,
                  name: "bash",
                  arguments: { command: `go test ./src -run TestStep${i}` },
                },
              ],
              ts + 600,
              "toolUse",
            ),
          )
          mgr.appendMessage(toolResultMsg(readId, "read", toolOutput(i), ts + 1100))
          mgr.appendMessage(toolResultMsg(editId, "edit", `updated ${mod}`, ts + 1500))
          mgr.appendMessage(toolResultMsg(bashId, "bash", `PASS ok step ${i}`, ts + 1900))
        }
        const text = i === turns ? `${reply(i)}\n\n${endMark(name)}` : reply(i)
        const parts =
          withTools && i % 5 === 0
            ? [
                { type: "thinking", thinking: `汇总第 ${i} 轮测量结果。` },
                { type: "text", text },
              ]
            : [{ type: "text", text }]
        mgr.appendMessage(assistantMsg(parts, ts + 2500))
      }
    },
  })
}

export async function seedBenchSessions(sandbox) {
  for (const name of NORMAL_SESSIONS) {
    await seedConversation(sandbox.sessionDir, sandbox.cwd, name, 20)
  }
  await seedConversation(sandbox.sessionDir, sandbox.cwd, LONG_SESSION, LONG_TURNS, {
    withTools: true,
  })
}

export async function seedGitRepo(cwd) {
  const git = (...args) => execFileSync("git", args, { cwd, stdio: "ignore", windowsHide: true })
  await mkdir(join(cwd, "src"), { recursive: true })
  const files = Array.from(
    { length: GIT_FILES },
    (_, i) => `src/module-${String(i).padStart(3, "0")}.go`,
  )
  const body = (i, version) =>
    Array.from(
      { length: 120 },
      (_, line) => `// ${version} ${i}-${line}\nfunc f${i}_${line}() int { return ${line} }`,
    ).join("\n")
  for (const [i, file] of files.entries()) {
    await writeFile(join(cwd, file), `package src\n\n${body(i, "v1")}\n`, "utf8")
  }
  git("init", "-q", "-b", "main")
  git("config", "user.email", "bench@piggy.local")
  git("config", "user.name", "PiggyBench")
  git("config", "core.autocrlf", "false")
  git("add", ".")
  git("commit", "-q", "-m", "bench: baseline")
  for (const [i, file] of files.entries()) {
    await writeFile(join(cwd, file), `package src\n\n${body(i, "v2")}\n`, "utf8")
  }
  return files
}

export function streamingReply() {
  const sections = Array.from({ length: 12 }, (_, i) =>
    [
      `## 第 ${i + 1} 部分：架构分析`,
      "",
      "流式输出需要保持帧率稳定，前面的段落不能因为新增内容而重新排版。下面给出示例代码与对比表。",
      "",
      "- 增量解析只处理未闭合的块",
      "- 已完成的块复用排版结果",
      "- 长列表只构建可见行",
      "",
      "```ts",
      `export function render${i}(rows: number[]): number {`,
      "  return rows.reduce((sum, row) => sum + row * 2, 0)",
      "}",
      "```",
      "",
      "| 阶段 | 耗时 | 说明 |",
      "| --- | --- | --- |",
      `| 布局 | ${i + 1}ms | 增量 |`,
      `| 绘制 | ${i + 2}ms | 复用 |`,
    ].join("\n"),
  )
  return `${STREAM_START}\n\n${sections.join("\n\n")}\n\n${STREAM_END}`
}
