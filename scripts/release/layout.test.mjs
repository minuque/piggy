import assert from "node:assert/strict"
import { mkdir, mkdtemp, readdir, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import test from "node:test"

import { platformDir, pruneLocalReleases } from "./layout.mjs"

async function withReleases(names, check) {
  const root = await mkdtemp(join(tmpdir(), "piggy-layout-"))

  try {
    for (const name of names)
      await mkdir(platformDir(root, name, "windows-amd64"), { recursive: true })
    await writeFile(join(root, "release", "0.1.0"), "")
    await check(root, async () => (await readdir(join(root, "release"))).sort())
  } finally {
    await rm(root, { recursive: true, force: true })
  }
}

test("只留当前和上一个版本，按版本号而不是字母排序", async () => {
  await withReleases(["0.8.0", "0.9.0", "0.10.0"], async (root, left) => {
    assert.deepEqual(await pruneLocalReleases(root, "0.10.0"), ["0.8.0"])
    assert.deepEqual(await left(), ["0.1.0", "0.10.0", "0.9.0"])
  })
})

test("重打旧版本时不会把它自己清掉", async () => {
  await withReleases(["0.7.0", "0.8.0", "0.9.0"], async (root, left) => {
    assert.deepEqual(await pruneLocalReleases(root, "0.7.0"), ["0.8.0"])
    assert.deepEqual(await left(), ["0.1.0", "0.7.0", "0.9.0"])
  })
})

test("不是版本号的目录和文件一律不动", async () => {
  await withReleases(["notes", "sandbox-0.1.0", "0.9.0"], async (root, left) => {
    assert.deepEqual(await pruneLocalReleases(root, "0.9.0", 1), [])
    assert.deepEqual(await left(), ["0.1.0", "0.9.0", "notes", "sandbox-0.1.0"])
  })
})
