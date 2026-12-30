import { mkdir, writeFile } from "node:fs/promises"
import { join } from "node:path"
import { afterAll, beforeAll, expect, it } from "vitest"
import { startFauxGateway, type FauxGateway } from "./faux-gateway.js"

let gw: FauxGateway

beforeAll(async () => {
  gw = await startFauxGateway("skill-commands")
  const skill = join(gw.workspace, ".pi", "skills", "demo")

  await mkdir(skill, { recursive: true })
  await writeFile(join(skill, "SKILL.md"), "---\nname: demo\ndescription: 演示\n---\n内容\n")
})

afterAll(() => gw.stop())

async function listed() {
  const { skills } = await gw.service.workspaceCommands(gw.workspace)
  return skills.map(({ name }) => name)
}

async function project(enableSkillCommands: boolean) {
  await writeFile(
    join(gw.workspace, ".pi", "settings.json"),
    JSON.stringify({ enableSkillCommands }),
  )
}

it("关掉技能斜杠命令后不再列出技能命令，项目级设置生效", async () => {
  expect(await listed()).toContain("demo")
  await project(false)
  expect(await listed()).not.toContain("demo")
  await project(true)
  expect(await listed()).toContain("demo")
})
