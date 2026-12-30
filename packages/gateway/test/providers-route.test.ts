import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { createServer, type IncomingHttpHeaders } from "node:http"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, describe, expect, it } from "vitest"

import Gateway from "../src/index.js"

const model = {
  provider: "anthropic",
  id: "claude-sonnet",
  name: "Claude Sonnet",
  api: "anthropic-messages",
  reasoning: true,
  input: ["text"],
  contextWindow: 200_000,
  maxTokens: 32_000,
  cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 },
}
const provider = {
  id: "anthropic",
  name: "Anthropic",
  baseUrl: "https://api.test.local",
  auth: { apiKey: { login: async () => undefined } },
  getModels: () => [model],
}

function fakeRuntime() {
  return {
    getProviders: () => [provider],
    getProvider: () => provider,
    getProviderAuthStatus: () => ({ configured: true, source: "stored" }),
    getModels: () => [model],
    getAvailable: async () => [model],
    hasConfiguredAuth: () => true,
    getModel: () => undefined,
  }
}

let gateway: Gateway | undefined
let tempDir: string | undefined

afterEach(async () => {
  await gateway?.stop()
  gateway = undefined

  if (tempDir) await rm(tempDir, { recursive: true, force: true, maxRetries: 5 })
  tempDir = undefined
})

async function start(
  runtime: Record<string, unknown> = fakeRuntime(),
  settings?: Record<string, unknown>,
) {
  tempDir = await mkdtemp(join(tmpdir(), "piggy-providers-"))

  if (settings) {
    const agentDir = join(tempDir, "agent")

    await mkdir(agentDir, { recursive: true })
    await writeFile(join(agentDir, "settings.json"), JSON.stringify(settings))
  }

  gateway = new Gateway({
    createRuntime: async () => runtime as never,
    sessionDir: join(tempDir, "sessions"),
    agentDir: join(tempDir, "agent"),
  })
  const base = `http://127.0.0.1:${await gateway.start()}`
  return { base, auth: gateway.authorizationHeader() }
}

describe("provider routes", () => {
  it("POST /providers/refresh 先刷新 runtime 再返回新目录", async () => {
    const models = [model]
    let refreshed = 0
    const extra = { ...model, id: "claude-opus", name: "Claude Opus" }
    const base = fakeRuntime()
    const { base: url, auth } = await start({
      ...base,
      getProviders: () => [{ ...provider, getModels: () => models }],
      getModels: () => models,
      refresh: async () => {
        refreshed += 1
        models.push(extra)
        return { aborted: false, errors: new Map() }
      },
    })
    const response = await fetch(`${url}/api/v1/platform/providers/refresh`, {
      method: "POST",
      headers: { authorization: auth },
    })

    expect(response.status).toBe(200)
    expect(refreshed).toBe(1)

    const body = (await response.json()) as {
      providers: Array<{ models: Array<{ id: string }> }>
      defaultModel: unknown
    }

    expect(body.defaultModel).toBeNull()
    expect(body.providers[0]?.models.map((item) => item.id)).toEqual([
      "claude-sonnet",
      "claude-opus",
    ])
  })

  it("PUT /models/:id/enabled 写入开放列表", async () => {
    const extra = { ...model, id: "claude-opus", name: "Claude Opus" }
    const base = fakeRuntime()
    const { base: url, auth } = await start({
      ...base,
      getProviders: () => [{ ...provider, getModels: () => [model, extra] }],
      getModels: () => [model, extra],
      getAvailable: async () => [model, extra],
    })
    const toggle = await fetch(
      `${url}/api/v1/platform/providers/anthropic/models/claude-sonnet/enabled`,
      {
        method: "PUT",
        body: JSON.stringify({ enabled: false }),
        headers: { authorization: auth, "content-type": "application/json" },
      },
    )

    expect(toggle.status).toBe(200)

    const list = await fetch(`${url}/api/v1/platform/providers`, {
      headers: { authorization: auth },
    })
    const body = (await list.json()) as {
      providers: Array<{ models: Array<{ id: string; enabled: boolean }> }>
    }

    expect(body.providers[0]?.models).toEqual([
      expect.objectContaining({ id: "claude-sonnet", enabled: false }),
      expect.objectContaining({ id: "claude-opus", enabled: true }),
    ])
  })

  it("列表只给 Key 末四位，复制端点单独回明文", async () => {
    const { base, auth } = await start()
    const agentDir = join(tempDir!, "agent")
    const storedKey = "sk-ant-test-4f2a"

    await mkdir(agentDir, { recursive: true })
    await writeFile(
      join(agentDir, "auth.json"),
      JSON.stringify({ anthropic: { type: "api_key", key: storedKey } }),
    )

    const list = await fetch(`${base}/api/v1/platform/providers`, {
      headers: { authorization: auth },
    })
    const body = (await list.json()) as {
      providers: Array<{ status: Record<string, unknown> }>
    }

    expect(body.providers[0]?.status).toEqual({
      configured: true,
      source: "stored",
      hint: storedKey.slice(-4),
    })
    expect(JSON.stringify(body)).not.toContain(storedKey)

    const copy = await fetch(`${base}/api/v1/platform/providers/anthropic/key`, {
      headers: { authorization: auth },
    })

    expect(copy.status).toBe(200)
    expect(await copy.json()).toEqual({ key: storedKey })

    const missing = await fetch(`${base}/api/v1/platform/providers/openai/key`, {
      headers: { authorization: auth },
    })

    expect(missing.status).toBe(404)
  })
})

describe("POST /providers/probe-models", () => {
  async function probe(body: unknown) {
    const seen: IncomingHttpHeaders[] = []
    const upstream = createServer((req, res) => {
      seen.push(req.headers)
      res.end(JSON.stringify({ data: [{ id: "m" }] }))
    })
    await new Promise<void>((resolve) => upstream.listen(0, "127.0.0.1", resolve))
    const saved = `http://127.0.0.1:${(upstream.address() as { port: number }).port}/v1`
    const { base, auth } = await start({
      ...fakeRuntime(),
      getProvider: () => ({ ...provider, baseUrl: saved }),
      getAuth: async () => ({ auth: { apiKey: "sk-saved" } }),
    })
    const response = await fetch(`${base}/api/v1/platform/providers/probe-models`, {
      method: "POST",
      headers: { authorization: auth, "content-type": "application/json" },
      body: JSON.stringify(typeof body === "function" ? body(saved) : body),
    })
    const result = { status: response.status, seen }
    upstream.close()
    return result
  }

  const input = { providerId: "anthropic", api: "openai-completions" }

  it("地址和已存的一致才带上已存 Key", async () => {
    const same = await probe((saved: string) => ({ ...input, baseUrl: `${saved}/` }))
    expect(same.seen[0]?.authorization).toBe("Bearer sk-saved")
  })

  it("改了地址不发已存 Key", async () => {
    const moved = await probe((saved: string) => ({ ...input, baseUrl: `${saved}/other` }))
    expect(moved.seen[0]?.authorization).toBeUndefined()
  })

  it("自己给了鉴权头时不注入已存 Key", async () => {
    const own = await probe((saved: string) => ({
      ...input,
      baseUrl: saved,
      headers: { "X-API-KEY": "mine" },
    }))
    expect(own.seen[0]?.authorization).toBeUndefined()
    expect(own.seen[0]?.["x-api-key"]).toBe("mine")
  })

  it("缺字段或请求头类型不对时拒绝", async () => {
    expect((await probe({ api: "openai-completions" })).status).toBe(400)
    await gateway?.stop()
    expect((await probe({ ...input, baseUrl: "http://x.test", headers: { a: 1 } })).status).toBe(
      400,
    )
  })
})
