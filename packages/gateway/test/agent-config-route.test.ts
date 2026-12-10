import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { dirname, join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import Gateway from "../src/index.js"

let gateway: Gateway | undefined
let temp: string
let agentDir: string
let workspace: string
let base: string
const saved = { HOME: process.env.HOME, USERPROFILE: process.env.USERPROFILE }

beforeEach(async () => {
  temp = await mkdtemp(join(tmpdir(), "piggy-agent-config-"))
  agentDir = join(temp, "home", ".pi", "agent")
  workspace = join(temp, "ws")
  process.env.HOME = join(temp, "home")
  process.env.USERPROFILE = join(temp, "home")
  await mkdir(agentDir, { recursive: true })
  await mkdir(join(workspace, ".git"), { recursive: true })
  gateway = new Gateway({
    platformPort: {
      selectDirectory: async () => workspace,
      validateDirectory: async (path) => path,
    },
    createRuntime: async () =>
      ({
        getAvailable: async () => [],
        hasConfiguredAuth: () => false,
        getModel: (provider: string, id: string) =>
          provider === "openai" && id === "gpt-5" ? { provider, id } : undefined,
      }) as never,
    sessionDir: join(temp, "sessions"),
    agentDir,
  })
  base = `http://127.0.0.1:${await gateway.start()}`
  await call("POST", "/api/v1/platform/select-directory")
})

afterEach(async () => {
  await gateway?.stop()
  gateway = undefined
  process.env.HOME = saved.HOME
  process.env.USERPROFILE = saved.USERPROFILE
  await rm(temp, { recursive: true, force: true, maxRetries: 5 })
})

function call(method: string, path: string, body?: unknown) {
  return fetch(`${base}${path}`, {
    method,
    headers: {
      authorization: gateway?.authorizationHeader() ?? "",
      "content-type": "application/json",
    },
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  })
}

const scoped = (path: string, scope: string, extra: Record<string, string> = {}) =>
  `${path}?${new URLSearchParams({ scope, ...extra }).toString()}`

describe("MCP 路由", () => {
  it("未知工作区一律 403", async () => {
    const other = join(temp, "other")

    expect((await call("GET", scoped("/api/v1/platform/mcp", other))).status).toBe(403)
    expect(
      (
        await call("PUT", "/api/v1/platform/mcp/server", {
          scope: other,
          name: "x",
          config: { command: "npx" },
        })
      ).status,
    ).toBe(403)
  })

  it("工作区新增 server 后列表能读到，写进工作区 mcp.json", async () => {
    const put = await call("PUT", "/api/v1/platform/mcp/server", {
      scope: workspace,
      name: "fs",
      config: { command: "npx", args: ["fs"] },
    })

    expect(await put.json()).toEqual({ ok: true })
    const view = await (await call("GET", scoped("/api/v1/platform/mcp", workspace))).json()

    expect(view.servers.map((s: { name: string }) => s.name)).toEqual(["fs"])
    expect(JSON.parse(await readFile(join(workspace, ".pi", "mcp.json"), "utf8"))).toEqual({
      mcpServers: { fs: { command: "npx", args: ["fs"] } },
    })
  })

  it("无效配置不写入并返回原因", async () => {
    const put = await call("PUT", "/api/v1/platform/mcp/server", {
      scope: "global",
      name: "bad",
      config: { type: "sse", url: "https://x" },
    })
    const body = await put.json()

    expect(body.ok).toBe(false)
    expect(body.error).toMatch(/SSE/i)
    expect(
      (await (await call("GET", scoped("/api/v1/platform/mcp", "global"))).json()).servers,
    ).toEqual([])
  })

  it("同名条目不覆盖，除非明确要求", async () => {
    const put = (body: Record<string, unknown>) =>
      call("PUT", "/api/v1/platform/mcp/server", { scope: "global", ...body }).then((r) => r.json())

    await put({ name: "gh", config: { command: "a" } })
    await put({ name: "github", config: { command: "b" } })

    expect((await put({ name: "github", config: { command: "c" } })).ok).toBe(false)
    expect((await put({ name: "github", previousName: "gh", config: { command: "c" } })).ok).toBe(
      false,
    )
    expect(
      (await put({ name: "github", previousName: "github", config: { command: "d" } })).ok,
    ).toBe(true)
    expect((await put({ name: "github", config: { command: "e" }, overwrite: true })).ok).toBe(true)

    const servers = JSON.parse(await readFile(join(agentDir, "mcp.json"), "utf8")).mcpServers

    expect(servers).toEqual({ gh: { command: "a" }, github: { command: "e" } })
  })

  it("工作区改继承来的全局条目时写成项目覆盖，全局文件不动；全局作用域没有的条目 404", async () => {
    const globalFile = join(agentDir, "mcp.json")
    const globalText = JSON.stringify({ mcpServers: { g: { command: "npx" } } })

    await writeFile(globalFile, globalText)

    const patch = await call("PATCH", "/api/v1/platform/mcp/server", {
      scope: workspace,
      name: "g",
      toolExposure: { search: "hidden" },
    })
    const view = await (await call("GET", scoped("/api/v1/platform/mcp", workspace))).json()

    expect(patch.status).toBe(200)
    expect(view.servers).toMatchObject([
      { name: "g", override: true, config: { toolExposure: { search: "hidden" } } },
    ])
    expect(view.inherited).toEqual([])
    expect(await readFile(globalFile, "utf8")).toBe(globalText)
    expect(
      (
        await call("PATCH", "/api/v1/platform/mcp/server", {
          scope: "global",
          name: "missing",
          enabled: false,
        })
      ).status,
    ).toBe(404)
    expect(
      (
        await call("PATCH", "/api/v1/platform/mcp/server", {
          scope: workspace,
          name: "g",
          toolExposure: { search: "bogus" },
        })
      ).status,
    ).toBe(400)
  })
})

describe("Skill 设置路由", () => {
  it("改技能命令开关与自定义目录后列表读到新值，非法目录 400", async () => {
    const patch = await call("PATCH", "/api/v1/platform/skill-settings/config", {
      scope: workspace,
      enableSkillCommands: false,
      customDirs: ["../shared-skills"],
    })
    const view = await (
      await call("GET", scoped("/api/v1/platform/skill-settings", workspace))
    ).json()

    expect(patch.status).toBe(200)
    expect(view).toMatchObject({ enableSkillCommands: false, customDirs: ["../shared-skills"] })
    expect(
      (
        await call("PATCH", "/api/v1/platform/skill-settings/config", {
          scope: workspace,
          customDirs: ["-x"],
        })
      ).status,
    ).toBe(400)
  })
})

describe("Skills 路由", () => {
  async function skill(name: string) {
    const file = join(agentDir, "skills", name, "SKILL.md")

    await mkdir(dirname(file), { recursive: true })
    await writeFile(file, `---\nname: ${name}\ndescription: about ${name}\n---\n\nbody\n`)
    return file
  }

  it("读取已知 Skill，未知路径 403", async () => {
    const file = await skill("alpha")
    const ok = await call(
      "GET",
      scoped("/api/v1/platform/skill-settings/file", "global", { path: file }),
    )
    const bad = await call(
      "GET",
      scoped("/api/v1/platform/skill-settings/file", "global", {
        path: join(agentDir, "auth.json"),
      }),
    )

    expect((await ok.json()).raw).toContain("name: alpha")
    expect(bad.status).toBe(403)
  })

  it("frontmatter 的 YAML 解析失败时不写入，带回 Pi 的报错", async () => {
    const file = await skill("alpha")
    const res = await call("PUT", "/api/v1/platform/skill-settings/file", {
      scope: "global",
      path: file,
      raw: "---\ndescription: a: b\n---\n",
    })
    const body = await res.json()

    expect(body.ok).toBe(false)
    expect(body.error).toContain("line 1")
    expect(await readFile(file, "utf8")).toContain("name: alpha")
  })

  it("新建后出现在列表里，停用后仍在且 enabled 为 false", async () => {
    const created = await call("POST", "/api/v1/platform/skill-settings", {
      scope: "global",
      name: "fresh",
      description: "新建",
    })
    const { filePath } = await created.json()

    await call("PATCH", "/api/v1/platform/skill-settings/enabled", {
      scope: "global",
      filePath,
      enabled: false,
    })

    const view = await (
      await call("GET", scoped("/api/v1/platform/skill-settings", "global"))
    ).json()

    expect(view.skills).toEqual([expect.objectContaining({ name: "fresh", enabled: false })])
  })

  it("读取 Skill 附属文件时校验归属、路径边界与存在性", async () => {
    const file = await skill("alpha")

    await mkdir(join(dirname(file), "scripts"), { recursive: true })
    await writeFile(join(dirname(file), "scripts", "check.sh"), "echo ok\n")
    await writeFile(join(agentDir, "secret.txt"), "secret")

    const ok = await call(
      "GET",
      scoped("/api/v1/platform/skill-settings/asset", "global", {
        path: file,
        file: "scripts/check.sh",
      }),
    )

    expect(ok.status).toBe(200)
    expect(await ok.json()).toEqual({
      content: "echo ok\n",
      size: 8,
      binary: false,
      tooLarge: false,
    })

    const traversal = await call(
      "GET",
      scoped("/api/v1/platform/skill-settings/asset", "global", {
        path: file,
        file: "../secret.txt",
      }),
    )
    const missing = await call(
      "GET",
      scoped("/api/v1/platform/skill-settings/asset", "global", {
        path: file,
        file: "scripts/missing.sh",
      }),
    )
    const unknownSkill = await call(
      "GET",
      scoped("/api/v1/platform/skill-settings/asset", "global", {
        path: join(agentDir, "unknown", "SKILL.md"),
        file: "scripts/check.sh",
      }),
    )

    expect(traversal.status).toBe(403)
    expect(missing.status).toBe(404)
    expect(unknownSkill.status).toBe(403)
  })
})

describe("Pi 设置路由", () => {
  it("读写 Pi 全局设置并返回 400/409 错误", async () => {
    const initial = await call("GET", "/api/v1/platform/pi-settings")

    expect(initial.status).toBe(200)
    expect(await initial.json()).toMatchObject({
      file: join(agentDir, "settings.json"),
      steeringMode: "one-at-a-time",
      cacheWarming: "idle",
      transport: "auto",
      httpProxy: "",
    })

    const patched = await call("PATCH", "/api/v1/platform/pi-settings", {
      compaction: { enabled: false, reserveTokens: 12_000 },
      steeringMode: "all",
      cacheWarming: "off",
      transport: "sse",
      httpProxy: "http://127.0.0.1:7890",
      httpIdleTimeoutMs: 120_000,
      defaultTools: ["read", "bash", "codemode"],
      shellPath: "~/bin/bash",
    })

    expect(patched.status).toBe(200)
    expect(await patched.json()).toMatchObject({
      compaction: { enabled: false, reserveTokens: 12_000, keepRecentTokens: 20_000 },
      steeringMode: "all",
      cacheWarming: "off",
      transport: "sse",
      httpProxy: "http://127.0.0.1:7890",
      httpIdleTimeoutMs: 120_000,
      defaultTools: ["read", "bash", "codemode"],
      shellPath: "~/bin/bash",
    })

    const reread = await call("GET", "/api/v1/platform/pi-settings")

    expect(await reread.json()).toMatchObject({
      steeringMode: "all",
      httpProxy: "http://127.0.0.1:7890",
      httpIdleTimeoutMs: 120_000,
    })

    const bad = await call("PATCH", "/api/v1/platform/pi-settings", {
      httpProxy: "ftp://bad",
    })

    expect(bad.status).toBe(400)

    const reset = await call("PATCH", "/api/v1/platform/pi-settings", {
      httpProxy: null,
      httpIdleTimeoutMs: null,
    })

    expect(reset.status).toBe(200)

    await writeFile(join(agentDir, "settings.json"), "{bad", "utf8")
    const corrupt = await call("GET", "/api/v1/platform/pi-settings")

    expect(corrupt.status).toBe(409)
  })

  it("修改 Pi 设置后修改默认模型不会用旧缓存覆盖", async () => {
    const firstModel = await call("PUT", "/api/v1/platform/providers/default-model", {
      provider: "openai",
      modelId: "gpt-5",
      thinkingLevel: "low",
    })

    expect(firstModel.status).toBe(200)

    const patched = await call("PATCH", "/api/v1/platform/pi-settings", {
      steeringMode: "all",
    })

    expect(patched.status).toBe(200)

    const secondModel = await call("PUT", "/api/v1/platform/providers/default-model", {
      thinkingLevel: "high",
    })

    expect(secondModel.status).toBe(200)

    const disk = JSON.parse(await readFile(join(agentDir, "settings.json"), "utf8"))

    expect(disk).toMatchObject({
      defaultProvider: "openai",
      defaultModel: "gpt-5",
      defaultThinkingLevel: "high",
      steeringMode: "all",
    })
  })

  it("支持按项目目录读写 .pi/settings.json 覆写并拒绝全局专属字段", async () => {
    await call("PATCH", "/api/v1/platform/pi-settings", {
      defaultProvider: "anthropic",
      defaultModel: "claude-sonnet-4-5",
      defaultThinkingLevel: "medium",
    })

    const patched = await call("PATCH", "/api/v1/platform/pi-settings", {
      scope: workspace,
      defaultProvider: "openai",
      defaultModel: "gpt-5",
      defaultThinkingLevel: "high",
      defaultTools: ["+codemode", "-bash"],
      shellCommandPrefix: "direnv exec .",
    })

    expect(patched.status).toBe(200)
    const body = await patched.json()

    expect(body).toMatchObject({
      file: join(workspace, ".pi", "settings.json"),
      defaultProvider: "openai",
      defaultModel: "gpt-5",
      defaultThinkingLevel: "high",
      projectTools: ["+codemode", "-bash"],
      shellCommandPrefix: "direnv exec .",
    })
    expect(body.overridden).toEqual(
      expect.arrayContaining(["defaultProvider", "defaultModel", "defaultThinkingLevel"]),
    )

    const globalOnly = await call("PATCH", "/api/v1/platform/pi-settings", {
      scope: workspace,
      httpProxy: "http://127.0.0.1:7890",
    })

    expect(globalOnly.status).toBe(400)

    const reset = await call("PATCH", "/api/v1/platform/pi-settings", {
      scope: workspace,
      defaultProvider: null,
      defaultModel: null,
      defaultThinkingLevel: null,
    })

    expect(reset.status).toBe(200)
    expect(await reset.json()).toMatchObject({
      defaultProvider: "anthropic",
      defaultModel: "claude-sonnet-4-5",
      defaultThinkingLevel: "medium",
    })
  })
})

describe("项目指令文件路由", () => {
  it("读取并写入 AGENTS.md 与 .pi/APPEND_SYSTEM.md，未知工作区 403", async () => {
    const unknown = await call(
      "GET",
      scoped("/api/v1/platform/project-instructions", join(temp, "other")),
    )

    expect(unknown.status).toBe(403)

    const initial = await call("GET", scoped("/api/v1/platform/project-instructions", workspace))

    expect(initial.status).toBe(200)
    expect(await initial.json()).toEqual({
      files: [
        expect.objectContaining({ id: "agents", name: "AGENTS.md", exists: false, content: "" }),
        expect.objectContaining({
          id: "append-system",
          name: ".pi/APPEND_SYSTEM.md",
          exists: false,
          content: "",
        }),
      ],
    })

    const saved = await call("PUT", "/api/v1/platform/project-instructions", {
      scope: workspace,
      id: "append-system",
      content: "保持改动最小",
    })

    expect(saved.status).toBe(200)
    expect(await readFile(join(workspace, ".pi", "APPEND_SYSTEM.md"), "utf8")).toBe("保持改动最小")

    const reread = await call("GET", scoped("/api/v1/platform/project-instructions", workspace))

    expect(await reread.json()).toMatchObject({
      files: [
        { id: "agents", exists: false },
        { id: "append-system", exists: true, content: "保持改动最小" },
      ],
    })
  })
})

describe("Prompts 路由", () => {
  it("校验未知工作区与未知路径为 403，非法自定义目录返回 400", async () => {
    const other = join(temp, "other")

    expect((await call("GET", scoped("/api/v1/platform/prompt-settings", other))).status).toBe(403)
    expect(
      (
        await call(
          "GET",
          scoped("/api/v1/platform/prompt-settings/file", "global", {
            path: join(agentDir, "auth.json"),
          }),
        )
      ).status,
    ).toBe(403)
    expect(
      (
        await call("PATCH", "/api/v1/platform/prompt-settings/config", {
          scope: workspace,
          customDirs: ["-x"],
        })
      ).status,
    ).toBe(400)
  })

  it("支持创建、读写校验、启停、删除单个文件，且修改全局模板配置后不覆盖默认模型", async () => {
    await call("PUT", "/api/v1/platform/providers/default-model", {
      provider: "openai",
      modelId: "gpt-5",
      thinkingLevel: "medium",
    })

    const created = await call("POST", "/api/v1/platform/prompt-settings", {
      scope: "global",
      name: "review",
      description: "代码审查",
      argumentHint: "<file>",
    })
    const { filePath } = await created.json()

    expect(created.status).toBe(200)
    expect(filePath).toBe(join(agentDir, "prompts", "review.md"))

    const invalidWrite = await call("PUT", "/api/v1/platform/prompt-settings/file", {
      scope: "global",
      path: filePath,
      raw: "---\ndescription: a: b\n---\n",
    })

    expect(await invalidWrite.json()).toEqual({
      ok: false,
      error: expect.stringContaining("line 1"),
    })

    await call("PATCH", "/api/v1/platform/prompt-settings/enabled", {
      scope: "global",
      filePath,
      enabled: false,
    })

    const view = await (
      await call("GET", scoped("/api/v1/platform/prompt-settings", "global"))
    ).json()

    expect(view.prompts).toEqual([
      expect.objectContaining({
        name: "review",
        description: "代码审查",
        argumentHint: "<file>",
        enabled: false,
      }),
    ])

    await call("PUT", "/api/v1/platform/providers/default-model", {
      thinkingLevel: "high",
    })

    const disk = JSON.parse(await readFile(join(agentDir, "settings.json"), "utf8")) as {
      defaultModel?: string
      prompts?: string[]
    }

    expect(disk.defaultModel).toBe("gpt-5")
    expect(disk.prompts).toEqual([`-${filePath}`])

    const deleted = await call("DELETE", "/api/v1/platform/prompt-settings", {
      scope: "global",
      path: filePath,
    })

    expect(deleted.status).toBe(200)
    expect(await readFile(join(agentDir, "settings.json"), "utf8")).toContain(
      '"defaultModel": "gpt-5"',
    )
  })
})

describe("扩展配置与创建路由", () => {
  it("内置 auto-rename 支持详情配置读写、项目覆盖与重置，并可新建本地扩展", async () => {
    const listRes = await (
      await call("GET", scoped("/api/v1/platform/extensions", "global", { locale: "zh-Hans" }))
    ).json()

    expect(listRes.dir).toBe(join(agentDir, "extensions"))
    const autoRename = listRes.builtin.find((item: { name: string }) => item.name === "auto-rename")
    expect(autoRename).toMatchObject({
      name: "auto-rename",
      displayName: "自动重命名会话",
      configurable: true,
      enabled: true,
    })

    const detail0 = await (
      await call(
        "GET",
        scoped("/api/v1/platform/extensions/detail", "global", {
          path: autoRename.path,
          locale: "zh-Hans",
        }),
      )
    ).json()

    expect(detail0.settings.map((s: { key: string }) => s.key)).toEqual([
      "timing",
      "model",
      "language",
    ])
    expect(detail0.config).toEqual({
      timing: "after_first_turn",
      model: "",
      language: "auto",
    })

    const patchedGlobal = await (
      await call("PATCH", "/api/v1/platform/extensions/config", {
        scope: "global",
        path: autoRename.path,
        locale: "zh-Hans",
        values: { timing: "on_first_message", language: "zh" },
      })
    ).json()

    expect(patchedGlobal.ok).toBe(true)
    expect(patchedGlobal.config).toEqual({
      timing: "on_first_message",
      model: "",
      language: "zh",
    })

    const patchedProject = await (
      await call("PATCH", "/api/v1/platform/extensions/config", {
        scope: workspace,
        path: autoRename.path,
        locale: "zh-Hans",
        values: { timing: "after_first_turn" },
      })
    ).json()

    expect(patchedProject.config.timing).toBe("after_first_turn")
    expect(patchedProject.inheritedConfig.timing).toBe("on_first_message")
    expect(patchedProject.overridden).toEqual(["timing"])

    const resetProject = await (
      await call("PATCH", "/api/v1/platform/extensions/config", {
        scope: workspace,
        path: autoRename.path,
        locale: "zh-Hans",
        values: { timing: null },
      })
    ).json()

    expect(resetProject.config.timing).toBe("on_first_message")
    expect(resetProject.overridden).toEqual([])

    const created = await (
      await call("POST", "/api/v1/platform/extensions", {
        scope: "global",
        name: "my-tool",
      })
    ).json()

    expect(created.ok).toBe(true)
    expect(created.path).toBe(join(agentDir, "extensions", "my-tool", "index.ts"))

    const afterCreate = await (
      await call("GET", scoped("/api/v1/platform/extensions", "global", { locale: "zh-Hans" }))
    ).json()

    expect(afterCreate.extensions).toEqual(
      expect.arrayContaining([expect.objectContaining({ name: "my-tool", enabled: true })]),
    )
  })
})
