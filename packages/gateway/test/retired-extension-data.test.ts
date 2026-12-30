import { mkdir, readdir, writeFile } from "node:fs/promises"
import { join } from "node:path"
import { SessionManager } from "@earendil-works/pi-coding-agent"
import { expect, it } from "vitest"

import { startFauxGateway } from "./faux-gateway.js"

it("已下线扩展留下的开关与会话记录不妨碍打开和续聊旧会话", async () => {
  const first = await startFauxGateway("retired")
  first.on("旧问题", "旧回答")
  const { id } = await first.session()
  await first.request({ command: "prompt", sessionId: id, message: "旧问题", requestId: "old" })
  await expect.poll(() => first.service.liveSession(id)?.snapshot().phase).toBe("idle")
  await first.stop({ keep: true })

  const sessions = join(first.root, "sessions")
  const files = await readdir(sessions, { recursive: true })
  const file = files.find((name) => name.endsWith(".jsonl") && name.includes(id))!
  SessionManager.open(join(sessions, file)).appendCustomMessageEntry(
    "retired.extension",
    '<sender kind="agent">\n旧消息\n</sender>',
    true,
    { subject: { sessionId: "gone" } },
  )
  await mkdir(join(first.root, "home"), { recursive: true })
  const retired = join(first.root, "retired-extension", "index.ts")
  await writeFile(
    join(first.root, "home", "extensions.json"),
    JSON.stringify({ enabled: [retired], disabled: [retired] }),
  )

  const second = await startFauxGateway("retired", first.root)

  try {
    const attached = await second.request({ command: "attach_session", sessionId: id })

    expect(attached.ok).toBe(true)
    await second.request({ command: "sync_history", sessionId: id })

    expect(JSON.stringify(second.events)).toContain("旧回答")
    expect(JSON.stringify(second.events)).toContain("旧消息")
    second.on("新问题", "新回答")
    const sent = await second.request({
      command: "prompt",
      sessionId: id,
      message: "新问题",
      requestId: "new",
    })

    expect(sent.ok).toBe(true)
    await expect
      .poll(() => JSON.stringify(second.service.liveSession(id)?.branch()))
      .toContain("新回答")
  } finally {
    await second.stop()
  }
})
