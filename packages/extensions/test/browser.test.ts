import {
  createEventBus,
  type ExtensionAPI,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent"
import {
  HOST_CALL_CHANNEL,
  type BrowserTabSummary,
  type HostCallEnvelope,
} from "@piggy/protocol/source"
import { describe, expect, it } from "vitest"

import { createBrowserExtension } from "../src/browser/index.ts"

function harness(sessionId = "sess-1", cwd = "/repo") {
  const events = createEventBus()
  const tools = new Map<string, ToolDefinition>()
  const api = {
    events,
    registerTool(tool: ToolDefinition) {
      tools.set(tool.name, tool)
    },
    on() {},
    sendMessage() {},
  } as unknown as ExtensionAPI
  const ctx = {
    cwd,
    sessionManager: { getSessionId: () => sessionId },
  }

  createBrowserExtension()(api)

  const callTool = async (name: string, params: Record<string, unknown> = {}) => {
    const tool = tools.get(name)

    if (!tool) throw new Error(`missing tool ${name}`)
    return tool.execute(
      "call-1",
      params as never,
      undefined as never,
      undefined as never,
      ctx as never,
    )
  }

  return { events, tools, callTool }
}

describe("browser extension", () => {
  it("通过 HOST_CALL_CHANNEL 打开端口、抓取快照与截图，并尊重 human_control 报错", async () => {
    const h = harness()
    const tab: BrowserTabSummary = {
      id: "tab-1",
      sessionId: "sess-1",
      url: "http://localhost:5173/",
      title: "App",
      loading: false,
      canGoBack: false,
      canGoForward: false,
      byAgent: true,
      humanControl: false,
      epoch: 1,
      errorCount: 1,
    }

    h.events.on(HOST_CALL_CHANNEL, (data) => {
      const env = data as HostCallEnvelope

      if (env.call.op === "browser.open") {
        env.respond({ ok: true, result: { op: "browser.open", tab } })
      } else if (env.call.op === "browser.snapshot") {
        env.respond({
          ok: true,
          result: {
            op: "browser.snapshot",
            tab,
            snapshot: 'button "Increment" [ref=e1]',
            errors: [{ level: "error", message: "boom", timestamp: 1 }],
            screenshotBase64: "iVBORw0KGgo=",
          },
        })
      } else if (env.call.op === "browser.act") {
        env.respond({
          ok: false,
          error: { code: "human_control", message: "Human controls this tab" },
        })
      }
    })

    const opened = await h.callTool("browser_open", { port: 5173 })
    expect((opened.content[0] as { text: string }).text).toContain("tab-1 (App)")

    const snap = await h.callTool("browser_snapshot", { tabId: "tab-1", screenshot: true })
    expect((snap.content[0] as { text: string }).text).toContain('button "Increment" [ref=e1]')
    expect((snap.content[0] as { text: string }).text).toContain("[error] boom")
    expect(snap.content[1]).toEqual({
      type: "image",
      data: "iVBORw0KGgo=",
      mimeType: "image/png",
    })

    const acted = await h.callTool("browser_act", { tabId: "tab-1", action: "click", ref: "e1" })
    expect((acted.content[0] as { text: string }).text).toContain("human_control")
  })
})
