import { join } from "node:path"
import { pathToFileURL } from "node:url"
import { describe, expect, it } from "vitest"
import { installRoot, siblingModuleUrl } from "../src/infra/pi-loader.js"

const base = join(process.cwd(), "npm")
const url = (path: string) => pathToFileURL(join(base, path)).href

describe("Pi 安装目录内的相对引入直接拼地址", () => {
  it("安装根取到最外层 node_modules 或 .pnpm", () => {
    const pkg = "@earendil-works/pi-coding-agent"

    expect(installRoot(join(base, "node_modules", pkg))).toBe(`${url("node_modules")}/`)
    expect(installRoot(join(base, ".pnpm/pi@1/node_modules", pkg))).toBe(`${url(".pnpm")}/`)
    expect(installRoot(join(base, "pi"))).toBe(`${url("pi")}/`)
  })

  it("只管安装目录里带扩展名的 import，其余照走 Node 解析", () => {
    const roots = [`${url("node_modules")}/`]
    const parentURL = url("node_modules/a/dist/index.js")
    const resolve = (specifier: string, parent = parentURL, conditions = ["node", "import"]) =>
      siblingModuleUrl(specifier, { parentURL: parent, conditions }, roots)

    expect(resolve("../lib/b.js")).toBe(url("node_modules/a/lib/b.js"))
    expect(resolve("./b")).toBeUndefined()
    expect(resolve("./b.json")).toBeUndefined()
    expect(resolve("b")).toBeUndefined()
    expect(resolve("./b.js", parentURL, ["node", "require"])).toBeUndefined()
    expect(resolve("./b.js", url("extensions/mine/index.js"))).toBeUndefined()
  })
})
