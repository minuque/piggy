import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { CODEMAP_SECTIONS, auditCodemap, auditRoutes, buildCodemap } from "./codemap.mjs"

const registeredFiles = CODEMAP_SECTIONS.flatMap((section) =>
  section.entries.map((entry) => `${entry.dir}/index.ts`),
)

describe("codemap", () => {
  it("检出未登记目录与已删除目录", () => {
    const files = [...registeredFiles.filter((file) => !file.startsWith(".husky/")), "newdir/a.ts"]
    const problems = auditCodemap({ files, existing: "" })

    assert.equal(problems.length, 2)
    assert.match(problems[0], /^未登记目录: newdir/)
    assert.match(problems[1], /^已删除目录: \.husky/)
  })

  it("未折叠目录下的新子目录必须登记，折叠目录、包根与测试目录不用", () => {
    const covered = [
      "package.json",
      "packages/gateway/package.json",
      "packages/gateway/test/a.test.ts",
      "packages/extensions/src/new-extension/index.ts",
    ]
    const existing = buildCodemap()

    assert.deepEqual(auditCodemap({ files: [...registeredFiles, ...covered], existing }), [])

    const problems = auditCodemap({
      files: [...registeredFiles, "apps/desktop/nativeui/newpanel/view.go"],
      existing,
    })

    assert.equal(problems.length, 1)
    assert.match(problems[0], /^未登记目录: apps\/desktop\/nativeui\/newpanel/)
  })

  it("新增文件不影响索引，内容不一致才算过期", () => {
    const files = [...registeredFiles, "packages/gateway/src/app/new-service.ts"]
    const existing = buildCodemap()

    assert.deepEqual(auditCodemap({ files, existing }), [])
    assert.deepEqual(auditCodemap({ files, existing: existing.replaceAll("\n", "\r\n") }), [])
    assert.match(auditCodemap({ files, existing: `${existing}extra` })[0], /已过期/)
    assert.match(auditCodemap({ files, existing: undefined })[0], /已过期/)
  })

  it("检出场景表里失效的路径", () => {
    const files = ["src/session/hub_queue.go", "src/composer/card.go", "a/release-win.mjs"]
    const routes = [
      ["队列", "`composer/`、`session/hub_queue*.go`、`session/queued.go`（跑 `pnpm test`）"],
      ["发版", "`a/release-*.mjs`、`a/card/`"],
    ]
    const problems = auditRoutes(files, routes)

    assert.equal(problems.length, 2)
    assert.match(problems[0], /^失效路径: session\/queued\.go/)
    assert.match(problems[1], /^失效路径: a\/card\//)
  })
})
