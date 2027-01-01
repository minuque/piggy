import assert from "node:assert/strict"
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import test from "node:test"

import { archiveName, collectReleaseFiles, installerName, manifestName } from "./assets.mjs"

async function withMacDirs(check) {
  const root = await mkdtemp(join(tmpdir(), "piggy-assets-"))
  const dirs = {}

  try {
    for (const target of ["darwin-arm64", "darwin-amd64"]) {
      const dir = (dirs[target] = join(root, target))

      await mkdir(dir)
      for (const name of [
        installerName(target, "0.7.0"),
        archiveName(target, "0.7.0"),
        "install.sh",
        "SHA256SUMS",
        "piggy-app.tgz",
      ])
        await writeFile(join(dir, name), "same")
      await writeFile(join(dir, manifestName(target)), '{"version":"0.7.0"}')
    }
    await check(dirs)
  } finally {
    await rm(root, { recursive: true, force: true })
  }
}

test("两种 Mac 芯片共用一份安装脚本，更新清单排在安装包之后", async () => {
  await withMacDirs(async (dirs) => {
    const files = await collectReleaseFiles(dirs, "0.7.0")

    assert.deepEqual(
      files.map(({ name }) => name),
      [
        "piggy-0.7.0-arm64.dmg",
        "piggy-0.7.0-darwin-arm64.tar.gz",
        "piggy-0.7.0-amd64.dmg",
        "piggy-0.7.0-darwin-amd64.tar.gz",
        "install.sh",
        "update-darwin-arm64.json",
        "update-darwin-amd64.json",
      ],
    )
  })
})

test("同名文件内容不同、缺文件或版本不对时不发布", async () => {
  await withMacDirs(async (dirs) => {
    await writeFile(join(dirs["darwin-amd64"], "install.sh"), "other")
    await assert.rejects(() => collectReleaseFiles(dirs, "0.7.0"), /内容不同/)
    await writeFile(join(dirs["darwin-amd64"], manifestName("darwin-amd64")), '{"version":"0.6.9"}')
    await assert.rejects(() => collectReleaseFiles(dirs, "0.7.0"), /0\.6\.9/)
    await rm(join(dirs["darwin-arm64"], installerName("darwin-arm64", "0.7.0")))
    await assert.rejects(() => collectReleaseFiles(dirs, "0.7.0"), /缺少发布产物/)
  })
})
