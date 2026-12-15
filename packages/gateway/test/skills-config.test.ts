import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { dirname, join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import {
  isKnownSkillPath,
  listSkills,
  setSkillEnabled,
  updateSkillSettings,
} from "../src/pi/skills-config.js"

let temp: string
let home: string
let agentDir: string
let workspace: string
const saved = { HOME: process.env.HOME, USERPROFILE: process.env.USERPROFILE }

beforeEach(async () => {
  temp = await mkdtemp(join(tmpdir(), "piggy-skills-"))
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

async function skill(root: string, name: string, frontmatter = `description: about ${name}`) {
  const file = join(root, "skills", name, "SKILL.md")

  await mkdir(dirname(file), { recursive: true })
  await writeFile(file, `---\nname: ${name}\n${frontmatter}\n---\n\n# ${name}\n`)
  return file
}

const names = (items: { name: string }[]) => items.map((item) => item.name).sort()

describe("listSkills", () => {
  it("全局作用域列出 .pi 与 .agents 下的用户 Skill", async () => {
    await skill(agentDir, "alpha")
    await skill(join(home, ".agents"), "beta")
    await skill(join(workspace, ".pi"), "proj")

    const view = await listSkills(agentDir, "global")

    expect(names(view.skills)).toEqual(["alpha", "beta"])
    expect(view.inherited).toEqual([])
    expect(view.roots).toEqual([join(agentDir, "skills"), join(home, ".agents", "skills")])
  })

  it("工作区作用域列出项目 Skill，全局的算继承", async () => {
    await skill(agentDir, "alpha")
    await skill(join(workspace, ".pi"), "proj")
    await skill(join(workspace, ".agents"), "team")

    const view = await listSkills(agentDir, workspace)

    expect(names(view.skills)).toEqual(["proj", "team"])
    expect(names(view.inherited)).toEqual(["alpha"])
    expect(view.roots).toEqual([
      join(workspace, ".pi", "skills"),
      join(workspace, ".agents", "skills"),
    ])
  })

  it("Pi 没加载的 SKILL.md 进 broken 诊断，不进列表", async () => {
    const broken = await skill(agentDir, "draft", "")
    const view = await listSkills(agentDir, "global")

    expect(view.skills).toEqual([])
    expect(view.diagnostics).toEqual([
      expect.objectContaining({ kind: "broken", path: broken, name: "draft" }),
    ])
  })

  it("名字不规范只是警告，Skill 照样列出", async () => {
    await skill(agentDir, "Bad_Name")

    const view = await listSkills(agentDir, "global")

    expect(names(view.skills)).toEqual(["Bad_Name"])
    expect(view.diagnostics).toEqual([])
  })
})

describe("setSkillEnabled", () => {
  it("停用写入 -path 后仍列出且 enabled 为 false，其余设置不变", async () => {
    const file = await skill(agentDir, "alpha")

    await mkdir(agentDir, { recursive: true })
    await writeFile(join(agentDir, "settings.json"), JSON.stringify({ skills: ["~/extra"] }))

    await setSkillEnabled(agentDir, "global", file, false)
    const view = await listSkills(agentDir, "global")
    const settings = JSON.parse(await readFile(join(agentDir, "settings.json"), "utf8"))

    expect(view.skills).toEqual([expect.objectContaining({ name: "alpha", enabled: false })])
    expect(settings.skills).toEqual(["~/extra", `-${file}`])

    await setSkillEnabled(agentDir, "global", file, true)
    const again = JSON.parse(await readFile(join(agentDir, "settings.json"), "utf8"))

    expect(again.skills).toEqual(["~/extra"])
    expect((await listSkills(agentDir, "global")).skills[0]!.enabled).toBe(true)
  })

  it("工作区作用域写进项目 settings.json，用相对 .pi 的路径，换机器 clone 后仍生效", async () => {
    const proj = await skill(join(workspace, ".pi"), "proj")
    const team = await skill(join(workspace, ".agents"), "team")

    await setSkillEnabled(agentDir, workspace, proj, false)
    await setSkillEnabled(agentDir, workspace, team, false)
    const settings = JSON.parse(await readFile(join(workspace, ".pi", "settings.json"), "utf8"))

    expect(settings.skills).toEqual(["-skills/proj/SKILL.md", "-skills/team/SKILL.md"])
    expect((await listSkills(agentDir, workspace)).skills.map((s) => s.enabled)).toEqual([
      false,
      false,
    ])

    await setSkillEnabled(agentDir, workspace, proj, true)
    const again = JSON.parse(await readFile(join(workspace, ".pi", "settings.json"), "utf8"))

    expect(again.skills).toEqual(["-skills/team/SKILL.md"])
  })
})

describe("updateSkillSettings", () => {
  it("改技能命令开关与自定义目录，保留停用条目与其余设置，新目录里的 Skill 被加载", async () => {
    const shared = join(temp, "shared")
    const file = join(agentDir, "settings.json")

    await skill(shared, "extra")
    await mkdir(agentDir, { recursive: true })
    await writeFile(file, JSON.stringify({ theme: "dark", skills: ["old", "-skills/x/SKILL.md"] }))
    await updateSkillSettings(agentDir, "global", {
      enableSkillCommands: false,
      customDirs: [` ${join(shared, "skills")} `, join(shared, "skills")],
    })

    expect(JSON.parse(await readFile(file, "utf8"))).toEqual({
      theme: "dark",
      enableSkillCommands: false,
      skills: [join(shared, "skills"), "-skills/x/SKILL.md"],
    })

    const view = await listSkills(agentDir, "global")

    expect(view.enableSkillCommands).toBe(false)
    expect(view.customDirs).toEqual([join(shared, "skills")])
    expect(names(view.skills)).toContain("extra")
    await expect(updateSkillSettings(agentDir, "global", { customDirs: ["-x"] })).rejects.toThrow()
  })
})

describe("Skill 文件", () => {
  it("只认扫描结果里的路径和诊断路径", async () => {
    const file = await skill(agentDir, "alpha")
    const broken = await skill(agentDir, "draft", "")
    const single = join(agentDir, "skills", "review.md")

    await writeFile(single, "---\nname: review\ndescription: 单文件\n---\n")

    expect(await isKnownSkillPath(agentDir, "global", file)).toBe(true)
    expect(await isKnownSkillPath(agentDir, "global", broken)).toBe(true)
    expect(await isKnownSkillPath(agentDir, "global", single)).toBe(true)
    expect(await isKnownSkillPath(agentDir, "global", join(agentDir, "settings.json"))).toBe(false)
    expect(
      await isKnownSkillPath(agentDir, "global", join(dirname(file), "..", "..", "auth.json")),
    ).toBe(false)
  })
})
