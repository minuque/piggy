import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { CODEMAP_SECTIONS, auditCodemap, buildCodemap } from "./codemap.mjs"

function allRegisteredFiles() {
  const files = []

  for (const section of CODEMAP_SECTIONS) {
    for (const entry of section.entries) {
      files.push(entry.dir === "." ? "package.json" : `${entry.dir}/index.ts`)
    }
  }

  return files
}

describe("codemap", () => {
  it("检出未登记目录与已删除目录", () => {
    const files = [
      ...allRegisteredFiles().filter((file) => !file.startsWith(".husky/")),
      "newdir/a.ts",
    ]
    const problems = auditCodemap({ files, existing: "" })

    assert.equal(problems.length, 2)
    assert.match(problems[0], /^未登记目录: newdir/)
    assert.match(problems[1], /^已删除目录: \.husky/)
  })

  it("检出过期的 CODEMAP.md，同步后通过校验", () => {
    const files = allRegisteredFiles()
    const { markdown, missingDirs, staleDirs } = buildCodemap(files)

    assert.deepEqual(missingDirs, [])
    assert.deepEqual(staleDirs, [])
    assert.deepEqual(auditCodemap({ files, existing: markdown }), [])
    assert.deepEqual(auditCodemap({ files, existing: markdown.replaceAll("\n", "\r\n") }), [])

    const stale = auditCodemap({ files, existing: `${markdown}\nextra` })

    assert.equal(stale.length, 1)
    assert.match(stale[0], /docs\/CODEMAP\.md 已过期/)
  })

  it("折叠测试文件与扩展文档资产并按 ASCII 稳定排序", () => {
    const files = [
      ...allRegisteredFiles(),
      "apps/desktop/resources/CHANGELOG.md",
      "apps/desktop/resources/changelog.go",
      "apps/desktop/nativeui/kit/buttons.go",
      "apps/desktop/nativeui/kit/buttons_test.go",
      "packages/extensions/src/ask/README.md",
      "packages/extensions/src/ask/diagram.svg",
    ]
    const { markdown } = buildCodemap(files)

    assert.match(markdown, /`CHANGELOG\.md`、`changelog\.go`/)
    assert.match(
      markdown,
      /`apps\/desktop\/nativeui\/kit\/` `L2` \| .* \| `buttons\.go`、`index\.ts`（\+1 测试）/,
    )
    assert.match(
      markdown,
      /`packages\/extensions\/src\/ask\/` \| .* \| `index\.ts`（含文档\/图示）/,
    )
  })
})
