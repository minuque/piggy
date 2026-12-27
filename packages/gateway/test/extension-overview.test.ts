import { mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { afterEach, beforeEach, describe, expect, it } from "vitest"

import { readExtensionOverview } from "../src/domains/extensions/extension-overview.js"

describe("extension overview", () => {
  let dir: string

  beforeEach(async () => {
    dir = await mkdtemp(join(tmpdir(), "piggy-overview-"))
  })

  afterEach(async () => {
    await rm(dir, { recursive: true, force: true })
  })

  it("按语言取文案，缺失时回退到另一种语言", async () => {
    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        summary: { zh: "中文摘要", en: "English summary" },
        highlights: [{ kicker: "K", title: { zh: "仅中文" }, description: { en: "English only" } }],
      }),
    )

    expect(await readExtensionOverview(dir, "zh-CN")).toMatchObject({
      summary: "中文摘要",
      highlights: [{ title: "仅中文", description: "English only" }],
    })
    expect(await readExtensionOverview(dir, "en-US")).toMatchObject({
      summary: "English summary",
      highlights: [{ title: "仅中文", description: "English only" }],
    })
  })

  it("过滤非法枚举、非法字段和空节点，合法字段仍保留", async () => {
    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        summary: "  保留摘要  ",
        interactive: {
          kind: "flow",
          nodes: [
            { id: "ok", col: 0, row: 1, title: "OK", tone: "bogus", detail: "good" },
            { id: "bad", col: "0", row: 1, title: "Bad", detail: "bad" },
          ],
          edges: [
            { from: "ok", to: "ok", tone: "invalid", dashed: "yes" },
            { from: "", to: "ok" },
          ],
          steps: [
            {
              id: "s1",
              label: "L",
              title: "T",
              description: "D",
              activeNodes: ["ok", "", 123],
              activeEdges: [0, -1, 1.5, "0"],
              preview: { kind: "unknown", header: "H", lines: [] },
            },
            {},
          ],
          sandbox: {
            kind: "actions",
            prompt: "empty",
            options: [{ id: "only-id" }],
          },
        },
        architecture: { title: "missing mermaid" },
        highlights: [
          { kicker: "K", title: "T", description: "D" },
          { kicker: "K", title: "Missing desc" },
        ],
      }),
    )

    const overview = await readExtensionOverview(dir, "zh-CN")
    expect(overview).toEqual({
      summary: "保留摘要",
      interactive: {
        kind: "flow",
        nodes: [{ id: "ok", col: 0, row: 1, title: "OK", detail: "good" }],
        edges: [{ from: "ok", to: "ok" }],
        steps: [
          {
            id: "s1",
            label: "L",
            title: "T",
            description: "D",
            activeNodes: ["ok"],
            activeEdges: [0],
          },
        ],
      },
      highlights: [{ kicker: "K", title: "T", description: "D" }],
    })
  })

  it("文件缺失、JSON 损坏、非对象或空内容时安全返回 undefined", async () => {
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(join(dir, "overview.json"), "{broken")
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(join(dir, "overview.json"), "[]")
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(join(dir, "overview.json"), "null")
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()

    await writeFile(
      join(dir, "overview.json"),
      JSON.stringify({
        summary: "   ",
        interactive: { kind: "flow", steps: [] },
        architecture: { mermaid: "" },
        highlights: [{}],
      }),
    )
    expect(await readExtensionOverview(dir, "zh")).toBeUndefined()
  })
})
