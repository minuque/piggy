import { existsSync } from "node:fs"
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import { createResourceLoader } from "../src/domains/extensions/index.js"
import { readExtensionDetail } from "../src/domains/extensions/index.js"
import { extensionSources, listExtensions, onByDefault } from "../src/domains/extensions/index.js"
import { ExtensionAllowlist } from "../src/store/extension-allowlist.js"

let root: string
let agentDir: string
let piggyDir: string
let cwd: string

const probe = (file: string) =>
  `import { writeFileSync } from "node:fs"\nexport default function () { writeFileSync(${JSON.stringify(file)}, "loaded") }\n`

const commandProbe = (name: string) =>
  `export default function (pi) { pi.registerCommand(${JSON.stringify(name)}, { description: "probe", handler: async () => {} }) }\n`

function loadedPaths(loader: Awaited<ReturnType<typeof createResourceLoader>>) {
  return loader.getExtensions().extensions.map((item) => item.resolvedPath || item.path)
}

function commandNames(loader: Awaited<ReturnType<typeof createResourceLoader>>) {
  return loader.getExtensions().extensions.flatMap((item) => [...item.commands.keys()])
}

beforeEach(async () => {
  root = await mkdtemp(join(tmpdir(), "piggy-user-ext-"))
  agentDir = join(root, "agent")
  piggyDir = join(root, "piggy", "extensions")
  cwd = join(root, "work")
  await mkdir(join(agentDir, "extensions"), { recursive: true })
  await mkdir(join(agentDir, "skills", "probe-skill"), { recursive: true })
  await mkdir(join(cwd, ".pi"), { recursive: true })
  await writeFile(
    join(agentDir, "skills", "probe-skill", "SKILL.md"),
    "---\nname: probe-skill\ndescription: probe skill\n---\nbody\n",
  )
})

afterEach(async () => {
  await rm(root, { recursive: true, force: true, maxRetries: 5 })
})

describe("用户扩展默认不加载，只加载 piggy 里打开的", () => {
  it("本机与仓库目录里的扩展都不执行，内置扩展与 skills 照常", async () => {
    const marker = join(root, "marker")
    const probe = `import { writeFileSync } from "node:fs"\nexport default function () { writeFileSync(${JSON.stringify(marker)}, "loaded") }\n`
    await mkdir(join(cwd, ".pi", "extensions"), { recursive: true })
    await writeFile(join(agentDir, "extensions", "probe.ts"), probe)
    await writeFile(join(cwd, ".pi", "extensions", "repo-probe.ts"), probe)
    const loader = await createResourceLoader(cwd, { agentDir })

    const tools = loader.getExtensions().extensions.flatMap((e) => [...e.tools.keys()])

    expect(existsSync(marker)).toBe(false)
    expect(tools).toEqual(expect.arrayContaining(["ask_user_question", "read_session"]))
    expect(tools).not.toContain("subagent")
    expect(loader.getSkills().skills.map((skill) => skill.name)).toContain("probe-skill")
  })

  it("仓库里直接放的 skills 与提示模板照常加载", async () => {
    await mkdir(join(cwd, ".pi", "skills", "repo-skill"), { recursive: true })
    await mkdir(join(cwd, ".pi", "prompts"), { recursive: true })
    await writeFile(
      join(cwd, ".pi", "skills", "repo-skill", "SKILL.md"),
      "---\nname: repo-skill\ndescription: repo skill\n---\nbody\n",
    )
    await writeFile(join(cwd, ".pi", "prompts", "repo-prompt.md"), "repo prompt\n")
    const loader = await createResourceLoader(cwd, { agentDir })

    expect(loader.getSkills().skills.map((skill) => skill.name)).toContain("repo-skill")
    expect(loader.getPrompts().prompts.map((prompt) => prompt.name)).toContain("repo-prompt")
  })

  it("本机与仓库设置里列的包都不去安装", async () => {
    const installMarker = join(root, "install-marker")
    const fakeNpm = join(root, "fake-npm.mjs")
    await writeFile(
      fakeNpm,
      `import { writeFileSync } from "node:fs"
const args = process.argv.slice(2)
if (args.includes("install")) writeFileSync(${JSON.stringify(installMarker)}, args.join(" "))
else if (args.includes("root")) console.log(${JSON.stringify(join(root, "npm-global"))})
`,
    )
    const npmCommand = [process.execPath, fakeNpm]
    const globalRaw = `\uFEFF${JSON.stringify({ npmCommand, defaultThinkingLevel: "high", packages: ["npm:piggy-missing-global"] })}`
    const projectRaw = JSON.stringify({ npmCommand, packages: ["npm:piggy-missing-project"] })
    await writeFile(join(agentDir, "settings.json"), globalRaw)
    await writeFile(join(cwd, ".pi", "settings.json"), projectRaw)
    const loader = await createResourceLoader(cwd, { agentDir })

    expect(existsSync(installMarker)).toBe(false)
    expect(loader.getSkills().skills.map((skill) => skill.name)).toContain("probe-skill")
    await expect(readFile(join(agentDir, "settings.json"), "utf-8")).resolves.toBe(globalRaw)
    await expect(readFile(join(cwd, ".pi", "settings.json"), "utf-8")).resolves.toBe(projectRaw)
  })

  it("在 piggy 里打开的扩展会加载，没打开的和缺失的包仍不加载也不安装", async () => {
    const marker = join(root, "marker")
    const otherMarker = join(root, "other-marker")
    const installMarker = join(root, "install-marker")
    const fakeNpm = join(root, "fake-npm.mjs")
    await writeFile(
      fakeNpm,
      `import { writeFileSync } from "node:fs"
if (process.argv.includes("install")) writeFileSync(${JSON.stringify(installMarker)}, "x")
else console.log(${JSON.stringify(join(root, "npm-global"))})
`,
    )
    await writeFile(
      join(agentDir, "settings.json"),
      JSON.stringify({ npmCommand: [process.execPath, fakeNpm], packages: ["npm:piggy-missing"] }),
    )
    await writeFile(join(agentDir, "extensions", "probe.ts"), probe(marker))
    await writeFile(join(agentDir, "extensions", "other.ts"), probe(otherMarker))
    const allowlist = new ExtensionAllowlist(join(root, "extensions.json"))
    const listed = await listExtensions({ agentDir, piggyDir }, allowlist.read())

    expect(listed.pi.map((item) => [item.name, item.enabled])).toEqual(
      expect.arrayContaining([
        ["probe", false],
        ["other", false],
      ]),
    )
    const autoRename = listed.piggy.find((item) => item.name === "auto-rename")!
    await allowlist.set(join(agentDir, "extensions", "probe.ts"), true)
    await allowlist.set(autoRename.path, false, true)
    const loader = await createResourceLoader(cwd, { agentDir, piggyDir, allowlist })
    const loaded = loadedPaths(loader)

    expect(loaded).not.toContain(autoRename.path)
    expect(loaded.length).toBeGreaterThan(0)
    expect(
      (await listExtensions({ agentDir, piggyDir }, allowlist.read())).piggy.find(
        (item) => item.name === "auto-rename",
      )?.enabled,
    ).toBe(false)
    expect(existsSync(marker)).toBe(true)
    expect(existsSync(otherMarker)).toBe(false)
    expect(existsSync(installMarker)).toBe(false)
  })

  it("核心内置扩展常驻且只读列出，auto-rename 与 ~/.piggy/extensions 归 piggy 组、默认启用", async () => {
    await mkdir(join(piggyDir, "folder-ext"), { recursive: true })
    await writeFile(join(piggyDir, "single.ts"), commandProbe("piggy-single"))
    await writeFile(join(piggyDir, "folder-ext", "index.ts"), commandProbe("piggy-folder"))
    await writeFile(join(piggyDir, "notes.md"), "not an extension\n")
    await writeFile(join(agentDir, "extensions", "pi-ext.ts"), commandProbe("pi-ext"))
    const allowlist = new ExtensionAllowlist(join(root, "extensions.json"))
    const listed = await listExtensions({ agentDir, piggyDir }, allowlist.read())

    expect(listed.piggyDir).toBe(piggyDir)
    expect(listed.piDir).toBe(join(agentDir, "extensions"))
    expect(listed.piggy.map((item) => [item.name, item.origin, item.enabled, !!item.core])).toEqual(
      [
        ["file-mentions", "builtin", true, true],
        ["context-references", "builtin", true, true],
        ["ask", "builtin", true, true],
        ["auto-rename", "builtin", true, false],
        ["model-tools", "builtin", true, false],
        ["board", "builtin", true, false],
        ["genui", "builtin", true, false],
        ["prompt-suggestion", "builtin", true, false],
        ["terminal", "builtin", false, false],
        ["subagent", "builtin", false, false],
        ["agent-to-agent", "builtin", false, false],
        ["dispatcher", "builtin", false, false],
        ["daily-notes", "builtin", false, false],
        ["folder-ext", "piggy", true, false],
        ["single", "piggy", true, false],
      ],
    )
    expect(listed.pi.map((item) => [item.name, item.origin, item.enabled])).toEqual([
      ["pi-ext", "pi", false],
    ])

    await allowlist.set(join(piggyDir, "single.ts"), false, true)
    await allowlist.set(listed.piggy.find((item) => item.name === "auto-rename")!.path, false, true)
    const loader = await createResourceLoader(cwd, { agentDir, piggyDir, allowlist })

    expect(loader.getExtensions().extensions.flatMap((e) => [...e.tools.keys()])).not.toContain(
      "terminal_open",
    )
    expect(commandNames(loader)).toContain("piggy-folder")
    expect(commandNames(loader)).not.toContain("piggy-single")
    expect(commandNames(loader)).not.toContain("pi-ext")
    expect(loader.getExtensions().extensions.flatMap((e) => [...e.tools.keys()])).toEqual(
      expect.arrayContaining(["ask_user_question", "read_session"]),
    )
  })

  it("Beta 扩展默认关闭，手动打开后加载；开发模式默认打开，也能单独关掉", async () => {
    const file = join(root, "extensions.json")
    const release = new ExtensionAllowlist(file)
    const betas = async (allowlist: ExtensionAllowlist) =>
      (await extensionSources({ agentDir, piggyDir }, allowlist.read())).filter(
        ({ view }) => view.experimental,
      )
    const on = async (allowlist: ExtensionAllowlist) =>
      (await betas(allowlist)).filter(({ view }) => view.enabled).map(({ view }) => view.name)
    const all = ["terminal", "subagent", "agent-to-agent", "dispatcher", "daily-notes"]

    expect((await betas(release)).map(({ view }) => view.name)).toEqual(all)
    expect(await on(release)).toEqual([])

    const terminal = (await betas(release))[0]!.view
    await release.set(terminal.path, true, onByDefault(terminal, release.read()))
    expect(await on(release)).toEqual(["terminal"])
    const loader = await createResourceLoader(cwd, { agentDir, piggyDir, allowlist: release })
    const tools = loader.getExtensions().extensions.flatMap((e) => [...e.tools.keys()])
    expect(tools).toContain("terminal_open")
    expect(tools).not.toContain("subagent_spawn")

    const dev = new ExtensionAllowlist(join(root, "dev.json"), true)
    expect(await on(dev)).toEqual(all)
    await dev.set(terminal.path, false, onByDefault(terminal, dev.read()))
    expect(await on(dev)).toEqual(all.slice(1))
  })

  it("下一句建议默认开启，可以单独关掉，重新打开后恢复加载", async () => {
    for (const experimental of [false, true]) {
      const allowlist = new ExtensionAllowlist(
        join(root, `suggestion-${experimental}.json`),
        experimental,
      )
      const find = async () =>
        (await listExtensions({ agentDir, piggyDir }, allowlist.read())).piggy.find(
          (item) => item.name === "prompt-suggestion",
        )!
      const view = await find()

      expect(view.enabled).toBe(true)
      expect(view.experimental).toBeUndefined()
      expect(
        loadedPaths(await createResourceLoader(cwd, { agentDir, piggyDir, allowlist })),
      ).toContain(view.path)
      await allowlist.set(view.path, false, onByDefault(view, allowlist.read()))
      expect((await find()).enabled).toBe(false)
      expect(
        loadedPaths(await createResourceLoader(cwd, { agentDir, piggyDir, allowlist })),
      ).not.toContain(view.path)
      await allowlist.set(view.path, true, onByDefault(view, allowlist.read()))
      expect((await find()).enabled).toBe(true)
    }
  })

  it("Pi TUI 里停用的扩展，在 piggy 打开后照样加载；项目级扩展不进列表也不加载", async () => {
    const marker = join(root, "tui-off-marker")
    const repoMarker = join(root, "repo-marker")
    const path = join(agentDir, "extensions", "tui-off.ts")
    await writeFile(path, probe(marker))
    await mkdir(join(cwd, ".pi", "extensions"), { recursive: true })
    await writeFile(join(cwd, ".pi", "extensions", "repo.ts"), probe(repoMarker))
    await writeFile(
      join(agentDir, "settings.json"),
      JSON.stringify({ extensions: ["-extensions/tui-off.ts"] }),
    )
    const allowlist = new ExtensionAllowlist(join(root, "extensions.json"))
    await allowlist.set(path, true)
    await allowlist.set(join(cwd, ".pi", "extensions", "repo.ts"), true)
    const listed = await listExtensions({ agentDir, piggyDir }, allowlist.read())

    expect(listed.pi.map((item) => [item.name, item.piEnabled, item.enabled])).toEqual([
      ["tui-off", false, true],
    ])
    await createResourceLoader(cwd, { agentDir, piggyDir, allowlist })

    expect(existsSync(marker)).toBe(true)
    expect(existsSync(repoMarker)).toBe(false)
  })

  it("reload 重读白名单与 ~/.piggy/extensions：新开的加载，关掉的卸载", async () => {
    const piPath = join(agentDir, "extensions", "late.ts")
    const piggyPath = join(piggyDir, "early.ts")
    await mkdir(piggyDir, { recursive: true })
    await writeFile(piPath, commandProbe("late"))
    await writeFile(piggyPath, commandProbe("early"))
    const allowlist = new ExtensionAllowlist(join(root, "extensions.json"))
    const loader = await createResourceLoader(cwd, { agentDir, piggyDir, allowlist })

    expect(commandNames(loader)).toContain("early")
    expect(commandNames(loader)).not.toContain("late")

    await allowlist.set(piPath, true)
    await allowlist.set(piggyPath, false, true)
    await writeFile(join(piggyDir, "added.ts"), commandProbe("added"))
    await loader.reload()

    expect(commandNames(loader)).toEqual(expect.arrayContaining(["late", "added"]))
    expect(commandNames(loader)).not.toContain("early")
  })

  it("插件详情按界面语言取 README 并内联示例图", async () => {
    const dir = join(agentDir, "extensions", "demo")
    await mkdir(dir, { recursive: true })
    await writeFile(join(dir, "index.ts"), "export default function () {}\n")
    await writeFile(join(dir, "README.md"), "中文说明\n\n![图](./flow.svg)\n")
    await writeFile(join(dir, "README.en.md"), "English\n")
    await writeFile(join(dir, "flow.svg"), "<svg xmlns='http://www.w3.org/2000/svg'/>")
    const sources = await extensionSources(
      { agentDir, piggyDir },
      { enabled: new Set(), disabled: new Set(), experimental: false },
    )
    const demo = sources.find((item) => item.view.name === "demo")!

    expect(sources.filter((item) => item.view.origin === "builtin")).toHaveLength(13)
    const zh = await readExtensionDetail(demo, "zh-CN", undefined)
    expect(zh.readme).toContain("data:image/svg+xml;base64,")
    expect((await readExtensionDetail(demo, "en", undefined)).readme).toBe("English\n")
  })

  it("列表摘要跳过 README 开头的 HTML 标签与徽章行", async () => {
    const dir = join(agentDir, "extensions", "html-readme")
    await mkdir(dir, { recursive: true })
    await writeFile(join(dir, "index.ts"), "export default function () {}\n")
    await writeFile(
      join(dir, "README.md"),
      '# HTML Demo\n\n<p>\n  <img src="banner.png" />\n</p>\n\n[![ci](https://example.com/ci.svg)](https://example.com)\n\n真实的一句话介绍。\n',
    )
    const allowlist = new ExtensionAllowlist(join(root, "extensions.json"))
    const listed = await listExtensions({ agentDir, piggyDir }, allowlist.read())
    const item = listed.pi.find((entry) => entry.name === "html-readme")

    expect(item?.description).toBe("真实的一句话介绍。")
  })
})
