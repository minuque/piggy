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

describe("probeModels 边界", () => {
  it("各类接口各自的地址与鉴权头", async () => {
    const base = await serve(200, JSON.stringify({ data: [{ id: "models/x" }] }))

    for (const [api, url] of [
      ["anthropic-messages", "/v1/models?limit=1000"],
      ["mistral-conversations", "/v1/models"],
      ["openai-responses", "/models"],
    ] as const) {
      expect(await probeModels({ baseUrl: base, api, apiKey: "k" })).toEqual({
        ok: true,
        models: ["models/x"],
      })
      expect(seen?.url).toBe(url)
      expect(seen?.headers["x-api-key"]).toBe(api === "anthropic-messages" ? "k" : undefined)
      expect(seen?.headers.authorization).toBe(
        api === "anthropic-messages" ? undefined : "Bearer k",
      )
    }
  })

  it("地址带查询参数时 /models 仍接在路径上", async () => {
    const base = await serve(200, JSON.stringify({ data: [] }))

    await probeModels({ baseUrl: `${base}/v1/?api-version=2`, api: "openai-completions" })
    expect(seen?.url).toBe("/v1/models?api-version=2")
  })

  it("自定义鉴权头不分大小写地盖掉内置头", async () => {
    const base = await serve(200, JSON.stringify({ data: [] }))

    await probeModels({
      baseUrl: base,
      api: "openai-completions",
      apiKey: "saved",
      headers: { Authorization: "Token mine" },
    })
    expect(seen?.headers.authorization).toBe("Token mine")
    await probeModels({
      baseUrl: base,
      api: "openai-completions",
      apiKey: "saved",
      headers: { "X-Api-Key": "mine" },
    })
    expect(seen?.headers["x-api-key"]).toBe("mine")
    expect(seen?.headers.authorization).toBeUndefined()
  })

  it("重定向目标收不到请求和 Key", async () => {
    let hits = 0
    const target = createServer((_req, res) => {
      hits += 1
      res.end("{}")
    })
    await new Promise<void>((resolve) => target.listen(0, "127.0.0.1", resolve))
    const { port } = target.address() as { port: number }
    server = createServer((_req, res) => {
      res.writeHead(302, { location: `http://127.0.0.1:${port}/models` })
      res.end()
    })
    await new Promise<void>((resolve) => server!.listen(0, "127.0.0.1", resolve))
    const base = `http://127.0.0.1:${(server.address() as { port: number }).port}`
    const result = await probeModels({ baseUrl: base, api: "openai-completions", apiKey: "k" })

    target.close()
    expect(result).toEqual({ ok: false, reason: "network" })
    expect(hits).toBe(0)
  })

  it("超过上限、正文超时和坏响应", async () => {
    const big = await serve(200, JSON.stringify({ data: [{ id: "x".repeat(2000) }] }))
    expect(
      await probeModels({ baseUrl: big, api: "openai-completions" }, { maxBytes: 100 }),
    ).toEqual({ ok: false, reason: "bad_response" })
    server?.close()

    server = createServer((_req, res) => {
      res.writeHead(200, { "content-type": "application/json" })
      res.write('{"data":[')
    })
    await new Promise<void>((resolve) => server!.listen(0, "127.0.0.1", resolve))
    const slow = `http://127.0.0.1:${(server.address() as { port: number }).port}`
    expect(
      await probeModels({ baseUrl: slow, api: "openai-completions" }, { timeoutMs: 200 }),
    ).toEqual({ ok: false, reason: "timeout" })
    server.closeAllConnections()
    server.close()

    const broken = await serve(200, "<html>")
    expect(await probeModels({ baseUrl: broken, api: "openai-completions" })).toEqual({
      ok: false,
      reason: "bad_response",
    })
  })
})
