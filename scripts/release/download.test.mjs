import assert from "node:assert/strict"
import { mkdtemp, readFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import test from "node:test"

import { downloadInParts } from "./download.mjs"

test("分段下载按顺序拼回原文件，断掉的一段会重试", async () => {
  const dir = await mkdtemp(join(tmpdir(), "piggy-download-"))
  const source = Buffer.from(Array.from({ length: 1003 }, (_, index) => index % 251))
  let broken = false
  const fetchImpl = async (_url, { headers }) => {
    const [start, end] = headers.range.slice("bytes=".length).split("-").map(Number)

    if (start === 200 && !broken) {
      broken = true
      throw new Error("连接断开")
    }
    return new Response(source.subarray(start, end + 1), { status: 206 })
  }

  try {
    const file = join(dir, "out.bin")

    await downloadInParts("https://example.test/file", source.length, file, {
      fetchImpl,
      partBytes: 100,
    })
    assert.ok(broken)
    assert.ok(source.equals(await readFile(file)))
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})
