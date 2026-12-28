import assert from "node:assert/strict"
import test from "node:test"

import { verifyPublishedRelease } from "./publish-win.mjs"

function jsonResponse(body, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json" },
  })
}

function headResponse(status = 200, length) {
  const headers = length ? { "content-length": String(length) } : {}
  return new Response(null, { status, headers })
}

test("verifyPublishedRelease checks GitHub and R2 manifest, signature, and HEAD assets", async () => {
  const seen = []
  let mirrorAttempts = 0
  const fetchImpl = async (url, init = {}) => {
    seen.push(`${init.method ?? "GET"} ${url}`)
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
    if (url.endsWith(".tar.gz")) return headResponse(200, 1024)
    if (url.endsWith(".exe")) return headResponse(200, 2048)
    return headResponse(404)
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
  assert.ok(seen.includes("HEAD https://dl.pipiggy.com/piggy-setup-0.6.2-amd64.exe"))
})

test("verifyPublishedRelease fails clearly when signature or asset status mismatches", async () => {
  const badSigFetch = async (url) => {
    if (url.endsWith("/update-windows-amd64.json")) {
      return jsonResponse({ version: "0.6.2", signature: "sig-wrong" })
    }
    return headResponse(200)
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

  const missingExeFetch = async (url, init = {}) => {
    if (url.endsWith("/update-windows-amd64.json")) {
      return jsonResponse({ version: "0.6.2", size: 512, signature: "sig-ok" })
    }
    if (init.method === "HEAD" && url.endsWith(".tar.gz")) return headResponse(200, 512)
    return headResponse(404)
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
