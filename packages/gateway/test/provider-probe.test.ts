import { createServer, type IncomingHttpHeaders, type Server } from "node:http"
import { afterEach, describe, expect, it } from "vitest"

import { probeModels } from "../src/domains/providers/model-probe.js"

let server: Server | undefined
let seen: { url: string; headers: IncomingHttpHeaders } | undefined

afterEach(() => {
  server?.close()
  server = undefined
  seen = undefined
})

async function serve(status: number, body: string): Promise<string> {
  server = createServer((req, res) => {
    seen = { url: req.url ?? "", headers: req.headers }
    res.writeHead(status, { "content-type": "application/json" })
    res.end(body)
  })
  await new Promise<void>((resolve) => server!.listen(0, "127.0.0.1", resolve))
  const address = server.address() as { port: number }
  return `http://127.0.0.1:${address.port}`
}

describe("probeModels", () => {
  it("按 OpenAI 协议带 Bearer 拉模型列表", async () => {
    const base = await serve(200, JSON.stringify({ data: [{ id: "b" }, { id: "a" }] }))
    const result = await probeModels({
      baseUrl: `${base}/v1/`,
      api: "openai-completions",
      apiKey: "sk-secret",
    })

    expect(result).toEqual({ ok: true, models: ["a", "b"] })
    expect(seen?.url).toBe("/v1/models")
    expect(seen?.headers.authorization).toBe("Bearer sk-secret")
  })

  it("Google 协议用自己的请求头，并去掉 models/ 前缀", async () => {
    const base = await serve(200, JSON.stringify({ models: [{ name: "models/gemini" }] }))
    const result = await probeModels({
      baseUrl: base,
      api: "google-generative-ai",
      apiKey: "g-key",
    })

    expect(result).toEqual({ ok: true, models: ["gemini"] })
    expect(seen?.headers["x-goog-api-key"]).toBe("g-key")
    expect(seen?.headers.authorization).toBeUndefined()
  })

  it("失败只返回原因和状态码，不带回 Key 和响应正文", async () => {
    const base = await serve(401, JSON.stringify({ error: "bad key sk-secret" }))
    const result = await probeModels({
      baseUrl: base,
      api: "openai-responses",
      apiKey: "sk-secret",
    })

    expect(result).toEqual({ ok: false, reason: "auth", status: 401 })
  })

  it("地址里夹账号密码或不支持的协议直接拒绝", async () => {
    expect(await probeModels({ baseUrl: "https://u:p@x.test", api: "openai-responses" })).toEqual({
      ok: false,
      reason: "invalid_url",
    })
    expect(await probeModels({ baseUrl: "https://x.test", api: "google-vertex" })).toEqual({
      ok: false,
      reason: "unsupported",
    })
  })
})
