import assert from "node:assert/strict"
import test from "node:test"

import { onRequest } from "../../infra/dl-proxy/edge-functions/[[default]].js"

test("dl-proxy rejects non-GET/HEAD methods and unsafe paths", async () => {
  const postRes = await onRequest({
    request: new Request("https://dl.pipiggy.com/update-windows-amd64.json", { method: "POST" }),
  })
  assert.equal(postRes.status, 405)

  const rootRes = await onRequest({
    request: new Request("https://dl.pipiggy.com/"),
  })
  assert.equal(rootRes.status, 302)
  assert.equal(rootRes.headers.get("location"), "https://pipiggy.com/")

  const nestedRes = await onRequest({
    request: new Request("https://dl.pipiggy.com/a/b.exe"),
  })
  assert.equal(nestedRes.status, 404)
})

test("dl-proxy streams upstream R2 objects and preserves Range and cache headers", async () => {
  const seen = []
  const fakeFetch = async (url, init) => {
    seen.push({ url, method: init.method, range: init.headers.get("range") })
    return new Response("chunk", {
      status: 206,
      headers: {
        "content-type": "application/gzip",
        "content-range": "bytes 0-4/10",
        "accept-ranges": "bytes",
        "cache-control": "public, max-age=31536000, immutable",
      },
    })
  }

  const res = await onRequest({
    request: new Request("https://dl.pipiggy.com/piggy-0.4.5-windows-amd64.tar.gz", {
      headers: { Range: "bytes=0-4" },
    }),
    env: { R2_PUBLIC_ORIGIN: "https://pub-example.r2.dev/" },
    fetch: fakeFetch,
  })

  assert.equal(res.status, 206)
  assert.equal(await res.text(), "chunk")
  assert.equal(res.headers.get("content-range"), "bytes 0-4/10")
  assert.equal(res.headers.get("cache-control"), "public, max-age=31536000, immutable")
  assert.deepEqual(seen, [
    {
      url: "https://pub-example.r2.dev/piggy-0.4.5-windows-amd64.tar.gz",
      method: "GET",
      range: "bytes=0-4",
    },
  ])
})
