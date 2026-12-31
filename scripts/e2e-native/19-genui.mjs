import assert from "node:assert/strict"
import { writeFile } from "node:fs/promises"
import { join } from "node:path"
import { deflateSync } from "node:zlib"

import { SessionManager } from "@earendil-works/pi-coding-agent"

import {
  createSandbox,
  fauxAssistantMessage,
  fauxText,
  fauxToolCall,
  launchNativeWindow,
  sleep,
  startFauxGateway,
} from "./harness.mjs"
import { assistantMsg, seedSession } from "./seed.mjs"

const INPUT = "消息输入框"

const CHART = {
  id: "chart",
  type: "chart",
  kind: "bar",
  unit: "ms",
  alt: "三种方案的延迟",
  labels: ["内存", "Redis", "不缓存"],
  series: [{ name: "P95", values: [3, 11, 96] }],
}

const TABLE = {
  id: "table",
  type: "table",
  columns: [{ label: "服务" }, { label: "请求", align: "end" }],
  rows: Array.from({ length: 200 }, (_, i) => [`服务编号-${i + 1}`, 100_000 + i]),
}

const drawing = (label, width) => ({
  elements: [
    {
      id: "flow",
      type: "svg",
      alt: "请求经过网关",
      svg: `<svg viewBox="0 0 680 100"><rect x="20" y="20" width="${width}" height="50" rx="8" fill="var(--surface)" stroke="var(--border)"/><text x="${20 + width / 2}" y="50" font-size="14" text-anchor="middle">${label}</text></svg>`,
    },
  ],
})

const SURFACES = {
  cramped: drawing("把请求转发给本机网关再写入会话文件", 80),
  drawn: drawing("本机网关", 160),
  shown: { title: "延迟对比", elements: [CHART, { ...TABLE, rows: TABLE.rows.slice(0, 3) }] },
  form: {
    title: "缓存方案",
    question: "按压测结果选哪种方案？",
    submitLabel: "就用它",
    elements: [
      {
        id: "tabs",
        type: "tabs",
        tabs: [
          { label: "数据", children: ["chart", "table"] },
          { label: "选择", children: ["plan", "scope"] },
        ],
      },
      CHART,
      TABLE,
      {
        id: "plan",
        type: "choice",
        label: "用哪种缓存",
        options: [{ label: "内存缓存" }, { label: "Redis 缓存" }],
      },
      {
        id: "scope",
        type: "choice",
        label: "覆盖哪些接口",
        multiple: true,
        required: false,
        options: [{ label: "列表接口" }, { label: "详情接口" }],
      },
      { id: "note", type: "input", label: "补充说明" },
    ],
  },
  reply: {
    question: "预热策略怎么定？",
    elements: [{ id: "when", type: "input", label: "预热时间", required: true }],
  },
  skip: {
    question: "要不要先灰度？",
    elements: [
      { id: "gray", type: "choice", label: "灰度", options: [{ label: "要" }, { label: "不要" }] },
    ],
  },
}

function crc32(bytes) {
  let crc = ~0
  for (const byte of bytes) {
    crc ^= byte
    for (let bit = 0; bit < 8; bit++) crc = (crc >>> 1) ^ (crc & 1 ? 0xedb88320 : 0)
  }
  return ~crc >>> 0
}

function solidPng(side) {
  const chunk = (type, data) => {
    const body = Buffer.concat([Buffer.from(type), data])
    const out = Buffer.alloc(body.length + 8)
    out.writeUInt32BE(data.length)
    body.copy(out, 4)
    out.writeUInt32BE(crc32(body), body.length + 4)
    return out
  }
  const head = Buffer.alloc(13)
  head.writeUInt32BE(side)
  head.writeUInt32BE(side, 4)
  head.set([8, 2], 8)
  const row = Buffer.concat([Buffer.from([0]), Buffer.alloc(side * 3, 0x7a)])
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", head),
    chunk("IDAT", deflateSync(Buffer.concat(Array.from({ length: side }, () => row)))),
    chunk("IEND", Buffer.alloc(0)),
  ])
}

const call = (name, id, surface) => () =>
  fauxAssistantMessage(fauxToolCall(name, surface, { id }), { stopReason: "toolUse" })

const toolText = (context) =>
  context.messages
    .at(-1)
    .content.filter((part) => part.type === "text")
    .map((part) => part.text)
    .join("")

async function waitFor(what, check, timeoutMs = 10_000) {
  const deadline = performance.now() + timeoutMs
  while (performance.now() < deadline) {
    const hit = await check()
    if (hit) return hit
    await sleep(80)
  }
  throw new Error(`timeout waiting for ${what}`)
}

export async function runGenuiScenario(binPath) {
  const sandbox = await createSandbox("genui")
  const image = join(sandbox.dir, "clipboard.png")
  await writeFile(image, solidPng(48))
  const main = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "界面提问会话",
    build(mgr) {
      const base = Date.now() - 3_600_000
      for (let i = 1; i <= 30; i++) {
        mgr.appendMessage({
          role: "user",
          content: [{ type: "text", text: `早前第 ${i} 问` }],
          timestamp: base + i * 60_000,
        })
        mgr.appendMessage(
          assistantMsg([{ type: "text", text: `早前第 ${i} 答` }], base + i * 60_000 + 1_000),
        )
      }
    },
  })
  const side = await seedSession(sandbox.sessionDir, sandbox.cwd, {
    name: "旁边的会话",
    build(mgr) {
      mgr.appendMessage({
        role: "user",
        content: [{ type: "text", text: "旁边的提问" }],
        timestamp: Date.now() - 90_000,
      })
      mgr.appendMessage(assistantMsg([{ type: "text", text: "旁边的回答" }], Date.now() - 80_000))
    },
  })

  const seen = []
  const after = (next) => (context) => {
    seen.push({ text: toolText(context), content: context.messages.at(-1).content })
    return next(context)
  }
  const gw = await startFauxGateway(sandbox, {
    tokensPerSecond: 1000,
    responses: [
      call("render_ui", "ui-shown", SURFACES.shown),
      after(call("ask_with_ui", "ui-form", SURFACES.form)),
      after(call("ask_with_ui", "ui-reply", SURFACES.reply)),
      after(call("ask_with_ui", "ui-skip", SURFACES.skip)),
      after(() => fauxAssistantMessage(fauxText("三个问题都处理完了"))),
      call("render_ui", "ui-cramped", SURFACES.cramped),
      after(call("render_ui", "ui-drawn", SURFACES.drawn)),
      after(() => fauxAssistantMessage(fauxText("结构图画好了"))),
    ],
  })
  const env = {
    PIGGY_GATEWAY_URL: gw.origin,
    PIGGY_GATEWAY_TOKEN: gw.token,
    PIGGY_SESSION_DIR: sandbox.sessionDir,
    PIGGY_HOME: sandbox.piggyHome,
    PIGGY_CWD: sandbox.cwd,
    PIGGY_E2E_CLIPBOARD_IMAGE: image,
  }
  const key = (callId, element, name) => `genui:${callId}:${element}:${name}`
  const submit = key("ui-form", "", "submit")

  try {
    await launchNativeWindow(binPath, env, async (app) => {
      const node = async (nodeKey) => (await app.getNodes()).find((n) => n.key === nodeKey)
      const stateOf = async (nodeKey) => (await app.waitForKey(nodeKey)).states ?? []
      const send = async (text) => {
        await app.focusText(INPUT)
        await app.type(text)
        await app.key("Enter")
      }

      await app.waitForText("界面提问会话", 20_000)
      await app.pressKey(main.id)
      await app.waitForText("早前第 30 答")
      await send("比较三种缓存")

      await app.waitForText("延迟对比", 15_000)
      await app.waitForText("服务编号-3")
      await app.waitForKey("genui-hint", 15_000)
      await app.waitForText("等你回答 按压测结果选哪种方案？")
      await app.waitForText(/还差 1 项必填/)
      assert.ok((await stateOf(submit)).includes("disabled"))

      await app.focusKey("transcript-list")
      await app.key("Home")
      await app.waitForNoKey(submit)
      await app.pressKey("genui-hint")
      await app.waitForKey(submit)

      await app.pressText("去填写「用哪种缓存」")
      const plan = key("ui-form", "plan", "option:Redis 缓存")
      const list = key("ui-form", "scope", "option:列表接口")
      await app.pressKey(plan)
      await app.focusKey(list)
      await app.key("Space")
      await waitFor("Space toggles the option", async () =>
        (await stateOf(list)).includes("checked"),
      )
      assert.equal((await node("composer-input")).value ?? "", "")
      await app.focusKey(key("ui-form", "note", "field"))
      await app.type("过期时间十分钟")
      await app.key("Enter")
      await app.idle().catch(() => {})
      assert.ok(!(await stateOf(submit)).includes("disabled"), "Enter must not submit the form")

      await app.focusText(INPUT)
      await app.type("/tree")
      await app.idle().catch(() => {})
      assert.ok(!(await app.getTexts()).some((text) => text.includes("浏览会话树")))
      await app.pressKey(side.id)
      await app.waitForText("旁边的回答")
      await app.waitForNoKey("genui-hint")
      assert.equal((await node("composer-input")).value ?? "", "")
      await app.pressKey(main.id)
      await app.waitForKey("genui-hint")
      await app.waitForText("/tree")
      assert.equal((await app.waitForKey("send-btn")).label, "回复")
      await app.focusText(INPUT)
      await app.key("Ctrl+A")
      await app.key("Backspace")
      await app.waitForNoKey("send-btn")
      assert.ok((await stateOf(plan)).includes("checked"), "the form draft survives switching away")
      assert.equal((await node(key("ui-form", "note", "field"))).value, "过期时间十分钟")
      await app.pressKey(submit)

      await app.waitForText("等你回答 预热策略怎么定？", 15_000)
      await app.waitForNoKey(submit)
      assert.equal(
        seen[1].text,
        "用哪种缓存: Redis 缓存\n覆盖哪些接口: 列表接口\n补充说明: 过期时间十分钟",
      )

      await app.focusText(INPUT)
      await app.key("Ctrl+V")
      await app.waitForText(/clipboard-\d+\.png/)
      await app.type("!先别预热，看图")
      await app.key("Enter")
      await app.waitForText("等你回答 要不要先灰度？", 15_000)
      assert.match(
        seen[2].text,
        /replied with this message instead:\n\n!先别预热，看图\n\n<attached_files>/,
      )
      assert.ok(seen[2].content.some((part) => part.type === "image"))
      await app.waitForText("你的回复")
      await app.waitForText(/!先别预热，看图/)
      const texts = await app.getTexts()
      assert.ok(!texts.some((text) => /attached_files|条待发/.test(text)))

      await app.pressKey(key("ui-skip", "", "skip"))
      await app.waitForText("三个问题都处理完了", 15_000)
      assert.match(seen[3].text, /skipped this form without answering/)
      await app.waitForText("已跳过")
      await app.waitForNoKey("genui-hint")

      await send("画出请求怎么走")
      await app.waitForText("结构图画好了", 15_000)
      assert.match(seen[4].text, /^Not shown:[^]*"flow"/)
      assert.doesNotMatch(seen[5].text, /Not shown|layout/)
      await app.waitForKey(key("ui-drawn", "flow", "svg-toggle"))
      assert.equal(await node(key("ui-cramped", "flow", "svg-toggle")), undefined)
      await app.pressKey(key("ui-drawn", "flow", "svg-toggle"))
      await app.waitForText(/viewBox="0 0 680 100"/)
    })

    const results = SessionManager.open(main.file)
      .getEntries()
      .filter((entry) => entry.type === "message" && entry.message.role === "toolResult")
      .map((entry) => entry.message)
    assert.deepEqual(
      results.map((message) => message.details.outcome?.status),
      [undefined, "submitted", "replied", "declined", undefined, undefined],
    )
    assert.deepEqual(results[4].details, { redraw: true })
    assert.equal(results[5].details.genui.elements[0].check, undefined)
    assert.ok(JSON.stringify(results[1].details).length > 4096)
    assert.equal(results[1].details.genui.elements.find((el) => el.id === "table").rows.length, 200)
    assert.deepEqual(results[1].details.outcome.values, {
      plan: { kind: "choice", selected: ["Redis 缓存"] },
      scope: { kind: "choice", selected: ["列表接口"] },
      note: { kind: "text", text: "过期时间十分钟" },
    })

    await launchNativeWindow(binPath, env, async (app) => {
      await app.waitForText("界面提问会话", 20_000)
      await app.pressKey(main.id)
      await app.waitForText("结构图画好了")
      await app.waitForKey(key("ui-drawn", "flow", "svg-toggle"))
      assert.equal(
        await app
          .getNodes()
          .then((nodes) => nodes.some((n) => String(n.key).startsWith("genui:ui-cramped"))),
        false,
      )
      await app.waitForText("三个问题都处理完了")
      await app.waitForText("已跳过")
      await app.waitForText(/!先别预热，看图/)
      await waitFor("the submitted card", async () => {
        const texts = await app.getTexts()
        if (texts.some((text) => text.includes("过期时间十分钟"))) return texts
        await app.focusKey("transcript-list")
        await app.key("PageUp")
        return undefined
      })
      await app.waitForText("已回答")
      await app.waitForNoKey(submit)
      await app.waitForNoKey("genui-hint")
    })
    console.log("e2e: 19-genui passed")
  } finally {
    await gw.stop()
    await sandbox.cleanup()
  }
}
