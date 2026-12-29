import assert from "node:assert/strict"
import { readdir, readFile } from "node:fs/promises"
import { join } from "node:path"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const MAIN_REPLY = "主线回复：先写盘再广播。"
const SIDE_PROMPT = "侧聊问题一"
const SIDE_REPLY = "侧聊回复一"
const SIDE_TITLE = "侧聊专属标题"
const CHIP = "\uFFFC"
const TITLE = "侧聊验证"

async function waitUntil(check, message, timeoutMs = 20_000) {
  const deadline = performance.now() + timeoutMs
  while (performance.now() < deadline) {
    const result = await check()
    if (result) return result
    await sleep(100)
  }
  throw new Error(`timeout: ${message}`)
}

async function sessionFiles(dir) {
  const names = await readdir(dir, { recursive: true })
  return Promise.all(
    names
      .filter((name) => name.endsWith(".jsonl"))
      .map((name) => readFile(join(dir, name), "utf8")),
  )
}

const textOf = (node) => node.label || node.value || ""
const chips = (node) => (node.value ?? "").split(CHIP).length - 1

export async function runSidechatScenario(binPath) {
  const sandbox = await createSandbox("sidechat")
  const seeded = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: TITLE,
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "给个改法" }],
        timestamp: Date.now() - 60_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: MAIN_REPLY }], Date.now() - 50_000))
    },
  })

  let mainPrompt = ""
  const reply = (context) => {
    const { content } = context.messages.findLast((m) => m.role === "user")
    const text = typeof content === "string" ? content : content.map((c) => c.text ?? "").join("")
    if (text.includes("Create a concise session title")) {
      assert.ok(
        text.includes(SIDE_PROMPT),
        `auto-rename prompt should include side prompt: ${text}`,
      )
      assert.ok(
        !text.includes("给个改法"),
        `auto-rename prompt must not include parent prompt: ${text}`,
      )
      return fauxAssistantMessage(fauxText(SIDE_TITLE))
    }
    if (text.includes(SIDE_PROMPT)) return fauxAssistantMessage(fauxText(SIDE_REPLY))
    mainPrompt = text
    return fauxAssistantMessage(fauxText("主线收到引用"))
  }
  const gw = await startFauxGateway(sandbox, {
    responses: Array.from({ length: 6 }, () => reply),
  })

  try {
    await launchNativeWindow(
      binPath,
      {
        PIGGY_GATEWAY_URL: gw.origin,
        PIGGY_GATEWAY_TOKEN: gw.token,
        PIGGY_SESSION_DIR: sandbox.sessionDir,
        PIGGY_HOME: sandbox.piggyHome,
        PIGGY_CWD: sandbox.cwd,
      },
      async (app) => {
        const composers = async () =>
          (await app.getNodes())
            .filter((node) => node.key === "composer-input")
            .sort((a, b) => a.bounds.x - b.bounds.x)
        const mainComposer = async () => (await composers())[0]
        const sideComposer = async () => (await composers())[1]
        const waitForSplit = () =>
          waitUntil(async () => {
            const inputs = await composers()
            if (inputs.length !== 2) return false
            const [main, side] = inputs
            return main.bounds.x + main.bounds.width <= side.bounds.x
          }, "main and side composers sit side by side")
        const waitForMainDraft = (value) =>
          waitUntil(
            async () => (await mainComposer()).value?.trim() === value,
            `main composer reads ${JSON.stringify(value)}`,
          )
        const closeDock = async () => {
          await app.pressKey("dock-close")
          await app.waitForNoKey("side-chat")
        }

        await app.waitForText(TITLE, 20_000)
        await app.clickText(TITLE)
        await app.waitForText(MAIN_REPLY, 20_000)

        await app.pressKey("view-sidechat")
        await app.waitForKey("side-chat")
        await app.waitForKey("transcript-list")
        await waitForSplit()
        await closeDock()
        await app.key("Ctrl+L")
        await app.waitForKey("side-chat")
        await waitForSplit()
        assert.equal((await sessionFiles(sandbox.sessionDir)).length, 1, "opening does not fork")

        await app.call("act", {
          window: app.windowId,
          id: (await sideComposer()).id,
          action: "focus",
        })
        await app.type(SIDE_PROMPT)
        await app.key("Enter")
        await app.waitForText(SIDE_REPLY, 30_000)
        const sideLeft = (await app.waitForKey("side-chat")).bounds.x
        for (const node of await app.getNodes())
          if (textOf(node).includes(SIDE_REPLY))
            assert.ok(node.bounds.x >= sideLeft, "the side reply stays in the side panel")

        const forked = await waitUntil(async () => {
          const files = await sessionFiles(sandbox.sessionDir)
          return files.length === 2 && files.find((file) => file.includes(SIDE_REPLY))
        }, "the side chat is forked into its own session")
        assert.ok(forked.includes(MAIN_REPLY), "the fork carries the main history")
        assert.ok(forked.includes(SIDE_PROMPT))
        const main = await readFile(seeded.file, "utf8")
        assert.ok(!main.includes(SIDE_PROMPT) && !main.includes(SIDE_REPLY), "main stays clean")

        await app.waitForText(SIDE_TITLE, 10_000)
        const addReply = await waitUntil(
          async () =>
            (await app.keysWithPrefix("add:")).sort((a, b) => a.bounds.y - b.bounds.y).at(-1),
          "the side reply offers add to chat",
        )
        await app.pressKey(addReply.key)
        await waitForMainDraft(CHIP)
        await app.pressKey("side-add-to-chat")
        await waitForMainDraft(`${CHIP} ${CHIP}`)
        assert.equal(chips(await sideComposer()), 0)
        const callsBeforeMain = gw.faux.state.callCount
        assert.ok(callsBeforeMain >= 1 && callsBeforeMain <= 2, "adding to chat does not send")

        await closeDock()
        await app.waitForNoText(SIDE_REPLY)
        const [child] = await waitUntil(async () => {
          const rows = await app.keysWithPrefix("side:")
          return rows.length === 1 && rows
        }, "the sidebar lists the side chat under its parent")
        assert.ok(
          textOf(child).includes(SIDE_TITLE),
          `side chat child should use its own title, got ${textOf(child)}`,
        )
        assert.ok(
          !textOf(child).includes(TITLE),
          `side chat child must not inherit parent title ${TITLE}`,
        )
        await app.call("input", {
          window: app.windowId,
          events: [
            {
              type: "click",
              x: child.bounds.x + child.bounds.width / 2,
              y: child.bounds.y + child.bounds.height / 2,
              button: "left",
            },
          ],
        })
        await app.waitForKey("side-chat")
        await app.waitForText(SIDE_REPLY)
        await waitForSplit()
        await app.waitForText(MAIN_REPLY)
        await waitForMainDraft(`${CHIP} ${CHIP}`)

        const notice = await app.waitForKey("side-context-notice", 10_000)
        assert.ok(notice.bounds.x >= sideLeft, "inherited context notice sits in the side panel")
        const sideNodes = (await app.getNodes()).filter((node) => node.bounds.x >= sideLeft)
        assert.ok(
          !sideNodes.some((node) => node.key === "load-older-history"),
          "side chat must not show Load earlier turns for parent history",
        )
        const rings = await waitUntil(async () => {
          const found = (await app.getNodes()).filter((node) => node.key === "context-ring")
          return found.length >= 2 && found.some((node) => node.bounds.x >= sideLeft) && found
        }, "side chat composer shows context usage ring")
        assert.ok(rings.length >= 2)

        await app.hoverText(SIDE_TITLE)
        await waitUntil(async () => {
          const all = await app.getNodes()
          return (
            all.some((n) => n.key?.startsWith("rename-side:")) &&
            all.some((n) => n.key?.startsWith("delete-side:")) &&
            all.some((n) => n.key?.startsWith("more-side:"))
          )
        }, "hovering side chat child row shows rename, delete, and more actions")

        await closeDock()
        const [ask] = await app.keysWithPrefix("ask:")
        assert.ok(ask, "the main reply offers ask side chat")
        await app.pressKey(ask.key)
        await app.waitForKey("side-chat")
        await waitForSplit()
        await waitUntil(
          async () => chips(await sideComposer()) === 1,
          "the side composer quotes the main reply",
        )
        await waitForMainDraft(`${CHIP} ${CHIP}`)
        assert.equal(gw.faux.state.callCount, callsBeforeMain, "quoting does not send")

        await app.call("act", {
          window: app.windowId,
          id: (await mainComposer()).id,
          action: "focus",
        })
        await app.key("Enter")
        await app.waitForText("主线收到引用", 30_000)
        assert.ok(mainPrompt.includes(SIDE_REPLY), "the quoted side reply reaches the model")
        const sideId = JSON.parse(forked.split("\n")[0]).id
        assert.ok(
          mainPrompt.includes(
            `kind="session" id="ctx-2">\ntitle: ${SIDE_TITLE}\nsessionId: ${sideId}`,
          ),
          "the side chat reference reaches the model",
        )
      },
    )
    console.log("e2e: 20-sidechat passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
