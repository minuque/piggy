import assert from "node:assert/strict"
import { existsSync } from "node:fs"
import { readFile } from "node:fs/promises"
import { join } from "node:path"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxToolCall,
  getFreePort,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"
import { connectWebview, webviewTargets } from "./webview.mjs"

const SLEEP_MS = 4_000
const INSPECTABLE = process.platform === "win32"
const SKELETON = [
  { type: "rectangle", id: "client", x: 0, y: 0, label: "客户端" },
  { type: "rectangle", id: "server", x: 400, y: 0, label: "服务端" },
  { type: "arrow", id: "call", fromId: "client", toId: "server", label: "请求" },
]

function lastText({ messages }) {
  const { content } = messages.at(-1)
  return typeof content === "string" ? content : content.map((part) => part.text ?? "").join("")
}

async function waitUntil(check, message, timeoutMs = 20_000) {
  const deadline = performance.now() + timeoutMs
  while (performance.now() < deadline) {
    if (await check()) return
    await sleep(100)
  }
  throw new Error(`timeout: ${message}`)
}

export async function runBoardScenario(binPath) {
  const sandbox = await createSandbox("board")
  const seeded = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "画板验证",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "画个流程" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "流程如下" }], Date.now() - 50_000))
    },
  })
  const file = join(sandbox.piggyHome, "boards", `${seeded.id}.excalidraw`)
  const elements = async () =>
    existsSync(file) ? JSON.parse(await readFile(file, "utf8")).elements : []
  const shapes = async (type) => (await elements()).filter((item) => item.type === type)
  let viewed

  const reply = async (context) => {
    const last = context.messages.at(-1)
    if (last.role === "toolResult") {
      if (last.toolName === "board_view") viewed = last
      return fauxAssistantMessage(`${last.toolName} 完成`)
    }
    const call = lastText(context).includes("看看")
      ? fauxToolCall("board_view", {})
      : fauxToolCall("board_add", { elements: SKELETON })
    return fauxAssistantMessage(call, { stopReason: "toolUse" })
  }

  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: Array.from({ length: 6 }, () => reply),
  })
  const debugPort = await getFreePort()
  let page

  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_GATEWAY_URL: gw.origin,
        PIGGY_GATEWAY_TOKEN: gw.token,
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PIGGY_CWD: sandbox.cwd,
        WEBVIEW2_USER_DATA_FOLDER: join(sandbox.dir, "webview"),
        WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS: `--remote-debugging-port=${debugPort}`,
      },
      async (app) => {
        const ask = async (text) => {
          await app.focusKey("composer-input")
          await app.type(text)
          await app.key("Enter")
        }
        const noWebview = async (when) => {
          const nodes = await app.getNodes()
          assert.ok(!nodes.some((node) => node.webView), `no web view element ${when}`)
          if (INSPECTABLE)
            assert.equal(existsSync(join(sandbox.dir, "webview")), false, `no WebView2 ${when}`)
        }

        await app.clickText("画板验证")
        await app.waitForText("流程如下", 20_000)
        await noWebview("at start")

        await ask("画两个框连起来")
        await app.waitForText("board_add 完成", 20_000)
        assert.equal((await shapes("rectangle")).length, 2)
        const [arrow] = await shapes("arrow")
        assert.equal(arrow.startBinding.elementId, "client")
        assert.equal(arrow.endBinding.elementId, "server")
        await noWebview("after the agent drew")

        await app.pressText("调用 1 次工具")
        await app.pressText("已画到画板 3 个元素")
        await app.waitForText("打开画板")
        await ask("看看画板")
        await app.waitForText("board_view 完成", 40_000)
        const image = viewed.content.find((part) => part.type === "image")
        assert.ok(image, `board_view returns a picture: ${JSON.stringify(viewed.content)}`)
        assert.match(image.mimeType, /^image\//)
        assert.ok(image.data.length > 2_000)
        assert.equal(JSON.stringify(viewed.details ?? {}).includes(image.data.slice(0, 60)), false)
        await noWebview("after the agent looked at the board")

        await app.pressText("打开画板")
        await app.waitForKey("board-canvas", 20_000)
        await app.waitForKey("board-clear")
        await app.waitForKey("board-export")
        await app.pressKey("board-canvas")
        await app.waitForKey("board-cite")
        await app.pressKey("board-zoom-in")
        await app.pressKey("board-zoom-reset")
        await gw.gateway.boards.add(seeded.id, [
          { type: "ellipse", id: "seen", x: 0, y: 160, label: "查看中" },
        ])
        await app.waitForKey("board-canvas")
        await noWebview("while the board is only looked at")

        await app.pressKey("board-edit")
        await app.waitForKey("board-webview", 20_000)
        await app.waitForNoKey("board-canvas", 20_000)

        if (INSPECTABLE) {
          page = await connectWebview(debugPort, "piggy-board")
          await waitUntil(
            () => page.eval(`document.querySelectorAll(".excalidraw canvas").length > 0`),
            "Excalidraw renders",
          )
          await waitUntil(
            () =>
              page.eval(`(() => {
                const canvas = document.querySelector("canvas.static")
                const { data } = canvas.getContext("2d").getImageData(0, 0, canvas.width, canvas.height)
                const background = data.slice(0, 3).join()
                let drawn = 0
                for (let i = 0; i < data.length; i += 4)
                  if (data.slice(i, i + 3).join() !== background) drawn += 1
                return drawn > 500
              })()`),
            "the shapes are on the canvas",
          )
          const origins = await page.eval(
            `[...new Set(performance.getEntriesByType("resource").map((item) => new URL(item.name).protocol + new URL(item.name).host))]`,
          )
          for (const origin of origins)
            assert.match(origin, /piggy-board|^(?:data|blob):$/, "the page stays offline")

          await page.key("r", "KeyR", 82)
          const { x, y } = await page.eval(`({ x: innerWidth / 2 - 60, y: innerHeight - 220 })`)
          await page.drag([x, y], [x + 120, y + 60])
          await waitUntil(
            async () => (await shapes("rectangle")).length === 3,
            "a shape drawn by hand is saved",
          )
          await app.waitForText("引用选区（1）")

          await gw.gateway.boards.add(seeded.id, [
            { type: "ellipse", id: "live", x: 0, y: 300, label: "实时" },
          ])
          await waitUntil(async () => {
            await page.eval(`window.piggyBoard.flush()`)
            const ids = (await elements()).map((item) => item.id)
            return ids.includes("live") && ids.length === new Set(ids).size
          }, "the agent's shape survives the page's saves")
          assert.equal((await shapes("rectangle")).length, 3)

          await app.pressKey("board-cite")
          await waitUntil(
            async () => (await app.waitForKey("composer-input")).value === "\uFFFC ",
            "the selection is cited as one chip",
          )
          await app.focusKey("composer-input")
          await app.key("Backspace")
          await app.key("Backspace")
          await waitUntil(
            async () => !(await app.waitForKey("composer-input")).value,
            "one backspace removes the chip",
          )
          await app.waitForKey("board-panel")
        }

        await app.pressKey("board-done")
        await app.waitForKey("board-canvas", 20_000)
        await app.waitForNoKey("board-webview")

        await app.pressKey("board-annotate")
        await app.waitForKey("annotate-done", 20_000)
        await app.pressKey("annotate-done")
        await app.waitForNoKey("annotate-done", 20_000)
        const [attached] = await app.keysWithPrefix("att-rm:")
        assert.ok(attached, "the annotated board is attached")
        await app.pressKey(attached.key)

        if (INSPECTABLE) {
          await page.eval(`(() => {
            window.longestNap = 0
            let last = Date.now()
            setInterval(() => {
              window.longestNap = Math.max(window.longestNap, Date.now() - last)
              last = Date.now()
            }, 100)
          })()`)
        }
        await app.pressKey("dock-close")
        await app.waitForNoKey("board-panel")
        await sleep(SLEEP_MS)
        await app.key("Ctrl+4")
        await app.waitForKey("board-canvas")
        await app.pressKey("board-edit")
        await app.waitForKey("board-webview")
        if (INSPECTABLE) {
          await waitUntil(
            async () => (await page.eval(`window.longestNap`)) > SLEEP_MS - 1_500,
            "the closed board was suspended",
          )
          assert.equal((await webviewTargets(debugPort)).length, 1, "one web view for the app")
        }

        await app.pressKey("board-clear")
        await app.waitForText("清空画板？")
        await app.pressText(/^清空$/)
        await waitUntil(async () => (await elements()).length === 0, "the board is cleared")
        await app.waitForNoKey("board-clear")
      },
    )
    console.log("e2e: 16-board passed")
  } finally {
    page?.close()
    await gw.stop()
    await sandbox.cleanup()
  }
}
