import { readdir, readFile, stat } from "node:fs/promises"
import { join } from "node:path"
import { fileURLToPath } from "node:url"
import { describe, expect, it } from "vitest"

const SRC_ROOT = fileURLToPath(new URL("../src", import.meta.url))
const MAX_SVG_BYTES = 512 * 1024
const VALID_TONES = new Set(["neutral", "accent", "cyan", "success", "warning", "danger"])
const VALID_PREVIEW_KINDS = new Set(["chat", "board", "doc", "terminal"])

async function listExtensionDirs(): Promise<string[]> {
  const entries = await readdir(SRC_ROOT, { withFileTypes: true })
  return entries
    .filter((entry) => entry.isDirectory())
    .map((entry) => entry.name)
    .sort()
}

function assertLocalizedText(value: unknown, path: string): void {
  if (typeof value === "string") {
    expect(value.trim(), path).not.toBe("")
    return
  }
  expect(typeof value === "object" && value !== null && !Array.isArray(value), path).toBe(true)
  const record = value as Record<string, unknown>
  expect(typeof record.zh === "string" && record.zh.trim().length > 0, `${path}.zh`).toBe(true)
  expect(typeof record.en === "string" && record.en.trim().length > 0, `${path}.en`).toBe(true)
}

describe("内置扩展 Overview 资产全量校验", () => {
  it("全部 11 个内置扩展具备完整中英 README、合规 diagram.svg 与双语 overview.json", async () => {
    const dirs = await listExtensionDirs()
    expect(dirs.length).toBeGreaterThanOrEqual(11)

    for (const name of dirs) {
      const dir = join(SRC_ROOT, name)

      for (const file of ["README.md", "README.en.md"]) {
        const text = await readFile(join(dir, file), "utf8")
        expect(text, `${name}/${file}`).toMatch(
          /^# .+\r?\n\r?\n.+\r?\n\r?\n!\[[^\]]+\]\(\.\/diagram\.svg\)/,
        )
        expect(text, `${name}/${file} 应使用 details 折叠底层细节`).toMatch(
          /<details>[\s\S]*?<summary>[\s\S]*?<\/summary>[\s\S]*?<\/details>/i,
        )
      }

      const svgPath = join(dir, "diagram.svg")
      const svgInfo = await stat(svgPath)
      expect(svgInfo.size, `${name}/diagram.svg 大小`).toBeLessThanOrEqual(MAX_SVG_BYTES)
      const svg = await readFile(svgPath, "utf8")
      expect(svg, `${name}/diagram.svg viewBox`).toMatch(/viewBox="0 0 \d+ \d+"/)
      expect(svg, `${name}/diagram.svg 禁用标签与外链`).not.toMatch(
        /<script|<filter|<pattern|<foreignObject|https?:\/\/(?!www\.w3\.org)/i,
      )
      expect(svg, `${name}/diagram.svg 明暗主题`).toContain("prefers-color-scheme")

      const rawOverview = JSON.parse(await readFile(join(dir, "overview.json"), "utf8")) as Record<
        string,
        unknown
      >
      assertLocalizedText(rawOverview.summary, `${name}.summary`)

      const interactive = rawOverview.interactive as Record<string, unknown>
      expect(["flow", "walkthrough"], `${name}.interactive.kind`).toContain(interactive?.kind)
      const steps = interactive.steps as Array<Record<string, unknown>>
      expect(Array.isArray(steps) && steps.length >= 2, `${name}.interactive.steps`).toBe(true)

      const nodeIds = new Set<string>()
      if (interactive.kind === "flow") {
        const nodes = interactive.nodes as Array<Record<string, unknown>>
        expect(Array.isArray(nodes) && nodes.length >= 3, `${name}.interactive.nodes`).toBe(true)
        for (const node of nodes) {
          expect(typeof node.id === "string" && node.id.length > 0, `${name}.node.id`).toBe(true)
          nodeIds.add(node.id as string)
          expect(Number.isInteger(node.col) && (node.col as number) >= 0).toBe(true)
          expect(Number.isInteger(node.row) && (node.row as number) >= 0).toBe(true)
          assertLocalizedText(node.title, `${name}.node.${node.id}.title`)
          assertLocalizedText(node.detail, `${name}.node.${node.id}.detail`)
          if (node.tone !== undefined) expect(VALID_TONES.has(node.tone as string)).toBe(true)
        }
        const edges = (interactive.edges as Array<Record<string, unknown>>) ?? []
        for (const edge of edges) {
          expect(nodeIds.has(edge.from as string), `${name}.edge.from:${edge.from}`).toBe(true)
          expect(nodeIds.has(edge.to as string), `${name}.edge.to:${edge.to}`).toBe(true)
          if (edge.tone !== undefined) expect(VALID_TONES.has(edge.tone as string)).toBe(true)
        }
      }

      for (const step of steps) {
        expect(typeof step.id === "string" && step.id.length > 0).toBe(true)
        assertLocalizedText(step.label, `${name}.step.${step.id}.label`)
        assertLocalizedText(step.title, `${name}.step.${step.id}.title`)
        assertLocalizedText(step.description, `${name}.step.${step.id}.description`)
        if (step.activeNodes !== undefined) {
          for (const id of step.activeNodes as string[]) {
            expect(nodeIds.has(id), `${name}.step.${step.id}.activeNodes:${id}`).toBe(true)
          }
        }
        if (step.preview !== undefined) {
          const preview = step.preview as Record<string, unknown>
          expect(VALID_PREVIEW_KINDS.has(preview.kind as string), `${name}.preview.kind`).toBe(true)
          assertLocalizedText(preview.header, `${name}.preview.header`)
        }
      }

      if (interactive.sandbox !== undefined) {
        const sandbox = interactive.sandbox as Record<string, unknown>
        expect(["choice", "actions"]).toContain(sandbox.kind)
        assertLocalizedText(sandbox.prompt, `${name}.sandbox.prompt`)
        const options = sandbox.options as Array<Record<string, unknown>>
        expect(Array.isArray(options) && options.length >= 2).toBe(true)
        for (const opt of options) {
          assertLocalizedText(opt.label, `${name}.sandbox.${opt.id}.label`)
          assertLocalizedText(opt.resultTitle, `${name}.sandbox.${opt.id}.resultTitle`)
          assertLocalizedText(opt.resultText, `${name}.sandbox.${opt.id}.resultText`)
          if (opt.resultTone !== undefined) {
            expect(VALID_TONES.has(opt.resultTone as string)).toBe(true)
          }
        }
      }

      const arch = rawOverview.architecture as Record<string, unknown>
      assertLocalizedText(arch?.title, `${name}.architecture.title`)
      assertLocalizedText(arch?.mermaid, `${name}.architecture.mermaid`)

      const highlights = rawOverview.highlights as Array<Record<string, unknown>>
      expect(Array.isArray(highlights) && highlights.length === 3, `${name}.highlights`).toBe(true)
      for (let i = 0; i < highlights.length; i++) {
        assertLocalizedText(highlights[i]?.kicker, `${name}.highlights[${i}].kicker`)
        assertLocalizedText(highlights[i]?.title, `${name}.highlights[${i}].title`)
        assertLocalizedText(highlights[i]?.description, `${name}.highlights[${i}].description`)
      }
    }
  })
})
