import assert from "node:assert/strict"
import test from "node:test"

import { selectReleaseArtifacts } from "./artifacts.mjs"

const LINUX = [
  "piggy",
  "piggy.desktop",
  "piggy_0.7.0_amd64.deb",
  "piggy-0.7.0-linux-amd64.tar.gz",
  "install.sh",
]
const WINDOWS = [
  "piggy.exe",
  "piggy-setup-0.7.0-amd64.exe",
  "piggy-0.7.0-windows-amd64.tar.gz",
  "piggy-0.6.3-to-0.7.0-windows-amd64.delta",
  "update-windows-amd64.json",
  "install.ps1",
  "SHA256SUMS",
]

test("Windows 发布产物保持原来的那几样", () => {
  assert.deepEqual(selectReleaseArtifacts("win32", WINDOWS), WINDOWS.slice(1))
})

test("Linux 只收 deb、压缩包、安装脚本和更新清单，不带会与 Windows 重名的校验文件", () => {
  const signed = [...LINUX, "update-linux-amd64.json", "SHA256SUMS"]

  assert.deepEqual(selectReleaseArtifacts("linux", signed), [
    "piggy_0.7.0_amd64.deb",
    "piggy-0.7.0-linux-amd64.tar.gz",
    "install.sh",
    "update-linux-amd64.json",
  ])
})

test("没签名的包只有明说不签时才放行", () => {
  assert.throws(() => selectReleaseArtifacts("linux", LINUX), /签名更新清单/)
  assert.equal(selectReleaseArtifacts("linux", LINUX, { signed: false }).length, 3)
})

test("缺安装包或平台不支持时直接报错", () => {
  assert.throws(() => selectReleaseArtifacts("linux", ["install.sh"]), /deb/)
  assert.throws(() => selectReleaseArtifacts("darwin", []), /darwin/)
})
