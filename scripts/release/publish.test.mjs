import assert from "node:assert/strict"
import test from "node:test"

import { verifyPublishedRelease } from "./publish.mjs"

function jsonResponse(body, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json" },
  })
}

function partResponse(size) {
  return new Response("x", { status: 206, headers: { "content-range": `bytes 0-0/${size}` } })
}

const notFound = () => new Response(null, { status: 404 })

test("verifyPublishedRelease checks GitHub and R2 manifest, signature, and downloadable assets", async () => {
  const seen = []
  let mirrorAttempts = 0
  const fetchImpl = async (url) => {
    seen.push(url)
    if (url.endsWith("/v0.6.2/update-windows-amd64.json")) {
      return jsonResponse({
        version: "0.6.2",
        url: "https://github.com/minuque/piggy/releases/download/v0.6.2/piggy-0.6.2-windows-amd64.tar.gz",
        size: 1024,
        signature: "sig-ok",
      })
    }
    if (url === "https://dl.pipiggy.com/update-windows-amd64.json") {
      mirrorAttempts += 1
      if (mirrorAttempts === 1) {
        return jsonResponse({ version: "0.6.1", signature: "sig-old" })
      }
      return jsonResponse({ version: "0.6.2", size: 1024, signature: "sig-ok" })
    }
    if (url.endsWith(".tar.gz")) return partResponse(1024)
    if (url.endsWith(".exe")) return partResponse(2048)
    return notFound()
  }

  const result = await verifyPublishedRelease({
    version: "0.6.2",
    mirrorSynced: true,
    expectedSignature: "sig-ok",
    fetchImpl,
    retryDelaysMs: [0, 0],
    sleep: async () => {},
  })

  assert.equal(mirrorAttempts, 2)
  assert.equal(result.checked.length, 6)
  assert.ok(seen.includes("https://dl.pipiggy.com/piggy-setup-0.6.2-amd64.exe"))
})

test("镜像文件大小和更新清单对不上时发布检查不通过", async () => {
  const fetchImpl = async (url) =>
    url.endsWith(".json")
      ? jsonResponse({ version: "0.6.2", size: 1024, signature: "sig-ok" })
      : partResponse(url.startsWith("https://dl.") ? 0 : 1024)

  await assert.rejects(
    () =>
      verifyPublishedRelease({
        version: "0.6.2",
        mirrorSynced: true,
        fetchImpl,
        retryDelaysMs: [],
      }),
    /大小不匹配：期望 1024，实际 0/,
  )
})

test("verifyPublishedRelease fails clearly when signature or asset status mismatches", async () => {
  const badSigFetch = async (url) => {
    if (url.endsWith("/update-windows-amd64.json")) {
      return jsonResponse({ version: "0.6.2", signature: "sig-wrong" })
    }
    return partResponse(1)
  }

  await assert.rejects(
    () =>
      verifyPublishedRelease({
        version: "0.6.2",
        expectedSignature: "sig-ok",
        fetchImpl: badSigFetch,
        retryDelaysMs: [],
      }),
    /签名与本地产物不一致/,
  )

  const missingExeFetch = async (url) => {
    if (url.endsWith("/update-windows-amd64.json")) {
      return jsonResponse({ version: "0.6.2", size: 512, signature: "sig-ok" })
    }
    if (url.endsWith(".tar.gz")) return partResponse(512)
    return notFound()
  }

  await assert.rejects(
    () =>
      verifyPublishedRelease({
        version: "0.6.2",
        expectedSignature: "sig-ok",
        fetchImpl: missingExeFetch,
        retryDelaysMs: [],
      }),
    /HTTP 404/,
  )
})
