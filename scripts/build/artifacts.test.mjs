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
]

test("Windows 发布产物保持原来的那几样，平台目录外生成的校验文件不在这里匹配", () => {
  assert.deepEqual(selectReleaseArtifacts("windows", [...WINDOWS, "SHA256SUMS"]), WINDOWS.slice(1))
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

test("macOS 收磁盘镜像、压缩包、安装脚本和更新清单，不带应用目录和校验文件", () => {
  const names = [
    "piggy.app",
    "piggy-0.7.0-arm64.dmg",
    "piggy-0.7.0-darwin-arm64.tar.gz",
    "update-darwin-arm64.json",
    "install.sh",
    "SHA256SUMS",
  ]

  assert.deepEqual(selectReleaseArtifacts("darwin", names), names.slice(1, 5))
  assert.deepEqual(
    selectReleaseArtifacts("darwin", names.toSpliced(1, 1), { installer: false }),
    names.slice(2, 5),
  )
})

test("没签名的包只有明说不签时才放行", () => {
  assert.throws(() => selectReleaseArtifacts("linux", LINUX), /签名更新清单/)
  assert.equal(selectReleaseArtifacts("linux", LINUX, { signed: false }).length, 3)
})

test("缺安装包或平台不支持时直接报错", () => {
  assert.throws(() => selectReleaseArtifacts("linux", ["install.sh"]), /deb/)
  assert.throws(() => selectReleaseArtifacts("darwin", ["piggy.app"]), /磁盘镜像/)
  assert.throws(() => selectReleaseArtifacts("freebsd", []), /freebsd/)
})
