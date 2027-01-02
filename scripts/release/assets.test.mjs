import assert from "node:assert/strict"
import { createHash } from "node:crypto"
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import test from "node:test"

import { archiveName, collectReleaseFiles, installerName, manifestName } from "./assets.mjs"

const sha256 = (text) => createHash("sha256").update(text).digest("hex")

async function withUnixDirs(check) {
  const root = await mkdtemp(join(tmpdir(), "piggy-assets-"))
  const dirs = {}

  try {
    for (const target of ["darwin-arm64", "darwin-amd64", "linux-amd64"]) {
      const dir = (dirs[target] = join(root, target))

      await mkdir(dir)
      for (const name of [
        installerName(target, "0.7.0"),
        archiveName(target, "0.7.0"),
        "install.sh",
        "piggy-app.tgz",
      ])
        await writeFile(join(dir, name), name === "install.sh" ? "same" : `${target}:${name}`)
      await writeFile(join(dir, manifestName(target)), '{"version":"0.7.0"}')
    }
    await check(dirs, root)
  } finally {
    await rm(root, { recursive: true, force: true })
  }
}

test("macOS 与 Linux 共用一份安装脚本，合并生成 SHA256SUMS，更新清单排在最后", async () => {
  await withUnixDirs(async (dirs, root) => {
    const checksumsPath = join(root, "SHA256SUMS")
    const files = await collectReleaseFiles(dirs, "0.7.0", { checksumsPath })

    assert.deepEqual(
      files.map(({ name }) => name),
      [
        "piggy-0.7.0-arm64.dmg",
        "piggy-0.7.0-darwin-arm64.tar.gz",
        "piggy-0.7.0-amd64.dmg",
        "piggy-0.7.0-darwin-amd64.tar.gz",
        "piggy_0.7.0_amd64.deb",
        "piggy-0.7.0-linux-amd64.tar.gz",
        "install.sh",
        "SHA256SUMS",
        "update-darwin-arm64.json",
        "update-darwin-amd64.json",
        "update-linux-amd64.json",
      ],
    )
    const sums = await readFile(checksumsPath, "utf8")
    assert.equal(
      sums,
      [
        `${sha256("same")}  install.sh`,
        `${sha256("darwin-amd64:piggy-0.7.0-amd64.dmg")}  piggy-0.7.0-amd64.dmg`,
        `${sha256("darwin-arm64:piggy-0.7.0-arm64.dmg")}  piggy-0.7.0-arm64.dmg`,
        `${sha256("darwin-amd64:piggy-0.7.0-darwin-amd64.tar.gz")}  piggy-0.7.0-darwin-amd64.tar.gz`,
        `${sha256("darwin-arm64:piggy-0.7.0-darwin-arm64.tar.gz")}  piggy-0.7.0-darwin-arm64.tar.gz`,
        `${sha256("linux-amd64:piggy-0.7.0-linux-amd64.tar.gz")}  piggy-0.7.0-linux-amd64.tar.gz`,
        `${sha256("linux-amd64:piggy_0.7.0_amd64.deb")}  piggy_0.7.0_amd64.deb`,
        "",
      ].join("\n"),
    )
  })
})

test("同名文件内容不同、缺文件或版本不对时不发布", async () => {
  await withUnixDirs(async (dirs) => {
    await writeFile(join(dirs["darwin-amd64"], "install.sh"), "other")
    await assert.rejects(() => collectReleaseFiles(dirs, "0.7.0"), /内容不同/)
    await writeFile(join(dirs["darwin-amd64"], "install.sh"), "same")
    await writeFile(join(dirs["darwin-amd64"], manifestName("darwin-amd64")), '{"version":"0.6.9"}')
    await assert.rejects(() => collectReleaseFiles(dirs, "0.7.0"), /0\.6\.9/)
    await writeFile(join(dirs["darwin-amd64"], manifestName("darwin-amd64")), '{"version":"0.7.0"}')
    await rm(join(dirs["linux-amd64"], installerName("linux-amd64", "0.7.0")))
    await assert.rejects(() => collectReleaseFiles(dirs, "0.7.0"), /缺少发布产物/)
  })
})
