import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { createEventBus } from "@earendil-works/pi-coding-agent"
import { afterEach, describe, expect, it } from "vitest"

import { WorkspaceResources } from "../src/domains/extensions/index.js"

let temp: string | undefined
let resources: WorkspaceResources | undefined

afterEach(async () => {
  await resources?.dispose()
  resources = undefined

  if (temp) await rm(temp, { recursive: true, force: true, maxRetries: 5 })
  temp = undefined
})

async function setup() {
  temp = await mkdtemp(join(tmpdir(), "piggy-resources-"))
  const agentDir = join(temp, "agent")
  const workspace = join(temp, "ws")

  await mkdir(agentDir, { recursive: true })
  await mkdir(workspace, { recursive: true })
  resources = new WorkspaceResources({ agentDir, disabled: false }, createEventBus())
  return { agentDir, workspace, resources }
}

async function writeSkill(root: string, name: string) {
  const dir = join(root, "skills", name)

  await mkdir(dir, { recursive: true })
  await writeFile(join(dir, "SKILL.md"), `---\nname: ${name}\ndescription: test ${name}\n---\n`)
}

function skillNames(loader: { getSkills(): { skills: { name: string }[] } } | undefined) {
  return loader?.getSkills().skills.map((skill) => skill.name) ?? []
}

describe("WorkspaceResources.invalidate", () => {
  it("配置改动后清掉预热，下一次 take 读到新 Skill", async () => {
    const { agentDir, workspace, resources } = await setup()

    resources.prepare(workspace)
    await resources.peek(workspace)
    await writeSkill(agentDir, "fresh-skill")

    resources.invalidate()

    expect(skillNames(await resources.take(workspace))).toContain("fresh-skill")
  })

  it("用不到 MCP 的会话不加载 MCP 扩展，也不占用预热槽位", async () => {
    const { agentDir, workspace, resources } = await setup()

    await writeFile(
      join(agentDir, "mcp.json"),
      JSON.stringify({ mcpServers: { demo: { command: "node", args: ["-e", ""] } } }),
    )
    resources.prepare(workspace)
    const kept = await resources.peek(workspace)
    const commands = (loader: Awaited<ReturnType<typeof resources.take>>) =>
      loader!.getExtensions().extensions.flatMap((item) => [...item.commands.keys()])

    expect(commands(await resources.take(workspace, false))).not.toContain("mcp")
    expect(await resources.peek(workspace)).toBe(kept)
    expect(commands(await resources.take(workspace))).toContain("mcp")
  })

  it("只清指定工作区，其他工作区的预热保留", async () => {
    const { workspace, resources } = await setup()
    const other = join(temp!, "other")

    await mkdir(other)
    resources.prepare(workspace)
    resources.prepare(other)
    const kept = await resources.peek(other)

    resources.invalidate(workspace)

    expect(await resources.peek(workspace)).toBeUndefined()
    expect(await resources.peek(other)).toBe(kept)
  })

  it("invalidate 后按需 load 可读到新 Prompt 模板并回填槽位", async () => {
    const { agentDir, workspace, resources } = await setup()
    const promptsDir = join(agentDir, "prompts")

    resources.prepare(workspace)
    await resources.peek(workspace)
    await mkdir(promptsDir, { recursive: true })
    await writeFile(join(promptsDir, "fresh-prompt.md"), "---\ndescription: 新模板\n---\n\nHi\n")

    resources.invalidate()
    expect(await resources.peek(workspace)).toBeUndefined()

    const loaded = await resources.load(workspace)
    expect(loaded?.loader.getPrompts().prompts.map((prompt) => prompt.name)).toContain(
      "fresh-prompt",
    )
    expect(await resources.peek(workspace)).toBe(loaded)
  })

  it("take 消耗槽位后自动在后台回填下一个预热 loader", async () => {
    const { workspace, resources } = await setup()

    resources.prepare(workspace)
    const first = await resources.take(workspace)
    expect(first).toBeDefined()

    await new Promise((resolve) => setTimeout(resolve, 10))
    const refilled = await resources.peek(workspace)
    expect(refilled).toBeDefined()
    expect(refilled?.loader).not.toBe(first)
  })
})
