import { access } from "node:fs/promises"
import { join } from "node:path"
import { pathToFileURL } from "node:url"
import { describe, expect, it } from "vitest"

import { resolveAppIcon } from "../src/main/paths.js"

describe("resolveAppIcon", () => {
  it("开发模式指向 web/public/logo.png 且文件可读", async () => {
    const moduleUrl = pathToFileURL(join(import.meta.dirname, "../src/main/index.ts")).href
    const iconPath = resolveAppIcon(false, moduleUrl, "C:/resources")

    await expect(access(iconPath)).resolves.toBeUndefined()
  })

  it("打包模式指向 resources/web/logo.png", () => {
    const iconPath = resolveAppIcon(true, "file:///app/out/main/index.js", "C:/resources")

    expect(iconPath).toBe(join("C:/resources", "web", "logo.png"))
  })
})
