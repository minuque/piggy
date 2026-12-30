import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { dirname, join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import {
  isKnownPromptPath,
  listPrompts,
  readPromptFile,
  setPromptEnabled,
} from "../src/domains/extensions/index.js"

let temp: string
let home: string
let agentDir: string
let workspace: string
const saved = { HOME: process.env.HOME, USERPROFILE: process.env.USERPROFILE }

beforeEach(async () => {
  temp = await mkdtemp(join(tmpdir(), "piggy-prompts-"))
  home = join(temp, "home")
  agentDir = join(home, ".pi", "agent")
  workspace = join(temp, "ws")
  await mkdir(join(workspace, ".git"), { recursive: true })
  process.env.HOME = home
  process.env.USERPROFILE = home
})

afterEach(async () => {
  process.env.HOME = saved.HOME
  process.env.USERPROFILE = saved.USERPROFILE
  await rm(temp, { recursive: true, force: true, maxRetries: 5 })
})

async function writePrompt(
  root: string,
  name: string,
  content = `---\ndescription: about ${name}\nargument-hint: "<file>"\n---\n\nbody of ${name}\n`,
) {
  const file = join(root, "prompts", `${name}.md`)

  await mkdir(dirname(file), { recursive: true })
  await writeFile(file, content)
  return file
}

const names = (items: { name: string }[]) => items.map((item) => item.name).sort()

describe("listPrompts", () => {
  it("区分全局与项目模板，全局模板在工作区作用域算继承", async () => {
    await writePrompt(agentDir, "review")
    await writePrompt(join(workspace, ".pi"), "deploy")

    const globalView = await listPrompts(agentDir, "global")

    expect(names(globalView.prompts)).toEqual(["review"])
    expect(globalView.inherited).toEqual([])
    expect(globalView.roots).toEqual([join(agentDir, "prompts")])

    const projectView = await listPrompts(agentDir, workspace)

    expect(names(projectView.prompts)).toEqual(["deploy"])
    expect(names(projectView.inherited)).toEqual(["review"])
    expect(projectView.roots).toEqual([join(workspace, ".pi", "prompts")])
  })

  it("支持自定义目录，并将失效 YAML 与同名冲突记入 diagnostics", async () => {
    const customDir = join(temp, "shared-prompts")

    await mkdir(customDir, { recursive: true })
    await writePrompt(agentDir, "dup")
    await writeFile(join(customDir, "dup.md"), "---\ndescription: extra\n---\n\nhi\n")
    await writePrompt(agentDir, "broken", "---\ndescription: a: b\n---\n\nbody\n")
    await mkdir(agentDir, { recursive: true })
    await writeFile(join(agentDir, "settings.json"), JSON.stringify({ prompts: [customDir] }))

    const view = await listPrompts(agentDir, "global")

    expect(names(view.prompts)).toEqual(["dup", "dup"])
    expect(view.prompts.map((item) => item.description).sort()).toEqual(["about dup", "extra"])
    expect(view.customDirs).toEqual([customDir])
    expect(view.diagnostics.map(({ kind, name }) => [kind, name]).sort()).toEqual([
      ["broken", "broken"],
      ["collision", "dup"],
    ])
  })

  it("被本项目同名模板盖住的全局模板仍列在继承里，并记一条冲突", async () => {
    const global = await writePrompt(agentDir, "review")
    await writePrompt(join(workspace, ".pi"), "review")

    const view = await listPrompts(agentDir, workspace)

    expect(view.inherited.map((item) => item.filePath)).toEqual([global])
    expect(view.diagnostics).toEqual([
      expect.objectContaining({ kind: "collision", path: global, name: "review" }),
    ])
  })

  it("只认扫描结果里的路径", async () => {
    const file = await writePrompt(agentDir, "review")

    expect(await isKnownPromptPath(agentDir, "global", file)).toBe(true)
    expect(await isKnownPromptPath(agentDir, "global", join(agentDir, "auth.json"))).toBe(false)
    expect((await readPromptFile(file)).raw).toContain("about review")
  })
})

describe("setPromptEnabled", () => {
  it("停用后仍列出并保留其余 settings，重新启用后清理空的 prompts 数组", async () => {
    const file = await writePrompt(agentDir, "review", "First non-empty line\nSecond line\n")

    await mkdir(agentDir, { recursive: true })
    await writeFile(
      join(agentDir, "settings.json"),
      JSON.stringify({ steeringMode: "all" }, null, 2),
    )

    await setPromptEnabled(agentDir, "global", file, false)
    const disabledView = await listPrompts(agentDir, "global")

    expect(disabledView.prompts).toEqual([
      expect.objectContaining({
        name: "review",
        description: "First non-empty line",
        enabled: false,
      }),
    ])

    await setPromptEnabled(agentDir, "global", file, true)
    const rawSettings = JSON.parse(
      await readFile(join(agentDir, "settings.json"), "utf8"),
    ) as Record<string, unknown>

    expect(rawSettings).toEqual({ steeringMode: "all" })
  })
})
