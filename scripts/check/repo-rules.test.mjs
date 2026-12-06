import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { auditRepo } from "./repo-rules.mjs"

function audit(contents, dirs = []) {
  return auditRepo({
    files: Object.keys(contents),
    read: (file) => contents[file],
    isDir: (dir) => dirs.includes(dir),
  })
}

describe("repo-rules", () => {
  it("拦截超长功能代码、本地补丁与非精确版本", () => {
    const problems = audit({
      "packages/gateway/src/big.ts": "x\n".repeat(1000),
      "apps/desktop/nativeui/sidebar/big.go": "x\n".repeat(600),
      "apps/desktop/nativeui/app_test.go": "x\n".repeat(1200),
      "package.json": JSON.stringify({
        devDependencies: { a: "^1.0.0", "patch-package": "8.0.0", b: "1.2.3" },
        peerDependencies: { c: "*" },
      }),
      "patches/a.patch": "",
    })

    assert.deepEqual(
      problems.map((problem) => problem.split(":")[0]),
      [
        "packages/gateway/src/big.ts",
        "apps/desktop/nativeui/sidebar/big.go",
        "package.json",
        "package.json",
        "patches/a.patch",
      ],
    )
  })
})
