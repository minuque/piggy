import { readFile } from "node:fs/promises"
import { fileURLToPath } from "node:url"
import { expect, it } from "vitest"

const STATIC_IMPORT = /^(?:import|export)\s(?!type\s)(?:[^"]*?\sfrom\s)?"([^"]+)"/gm

async function staticPackages(entry: URL, seen = new Set<string>()): Promise<string[]> {
  if (seen.has(entry.href)) return []
  seen.add(entry.href)
  const text = await readFile(fileURLToPath(entry), "utf8")
  const found = [...text.matchAll(STATIC_IMPORT)].map((match) => match[1]!)
  const nested = found
    .filter((name) => name.startsWith("."))
    .map((name) => staticPackages(new URL(name.replace(/\.js$/, ".ts"), entry), seen))

  return [
    ...found.filter((name) => !name.startsWith(".") && !name.startsWith("node:")),
    ...(await Promise.all(nested)).flat(),
  ]
}

it("入口在注册 Pi 解析钩子之前不静态引入任何包，免得先加载另一份 Pi", async () => {
  expect(await staticPackages(new URL("../src/desktop-entry.ts", import.meta.url))).toEqual([])
})
