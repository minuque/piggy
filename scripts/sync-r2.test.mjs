import assert from "node:assert/strict"
import { createServer } from "node:http"
import { mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import test from "node:test"

import { loadR2Config, parseDotEnv, signS3PutRequest, syncReleaseToR2 } from "./sync-r2.mjs"

test("parseDotEnv parses quoted and unquoted entries", () => {
  const parsed = parseDotEnv(
    [
      "# comment",
      "R2_BUCKET=piggy-downloads",
      'R2_ENDPOINT="https://acc.r2.cloudflarestorage.com/"',
      "R2_PREFIX='win'",
    ].join("\n"),
  )
  assert.deepEqual(parsed, {
    R2_BUCKET: "piggy-downloads",
    R2_ENDPOINT: "https://acc.r2.cloudflarestorage.com/",
    R2_PREFIX: "win",
  })
})

test("loadR2Config merges .env.r2 and rejects partial config", async () => {
  const dir = await mkdtemp(join(tmpdir(), "piggy-r2-env-"))
  try {
    assert.equal(await loadR2Config(dir, {}), null)

    await writeFile(join(dir, ".env.r2"), "R2_BUCKET=only-bucket\n", "utf8")
    await assert.rejects(() => loadR2Config(dir, {}), /R2 配置不完整/)

    await writeFile(
      join(dir, ".env.r2"),
      [
        "R2_ENDPOINT=https://acc.r2.cloudflarestorage.com/",
        "R2_BUCKET=piggy-downloads",
        "R2_ACCESS_KEY_ID=ak",
        "R2_SECRET_ACCESS_KEY=sk",
      ].join("\n"),
      "utf8",
    )
    const cfg = await loadR2Config(dir, { R2_BUCKET: "override-bucket" })
    assert.deepEqual(cfg, {
      endpoint: "https://acc.r2.cloudflarestorage.com",
      bucket: "override-bucket",
      accessKeyId: "ak",
      secretAccessKey: "sk",
      prefix: "",
      region: "auto",
    })
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test("signS3PutRequest creates AWS4-HMAC-SHA256 authorization", () => {
  const signed = signS3PutRequest({
    config: {
      endpoint: "https://acc.r2.cloudflarestorage.com",
      bucket: "piggy-downloads",
      accessKeyId: "AKIAEXAMPLE",
      secretAccessKey: "SECRETEXAMPLE",
      prefix: "releases",
      region: "auto",
    },
    key: "update-windows-amd64.json",
    body: Buffer.from('{"version":"0.4.5"}'),
    contentType: "application/json; charset=utf-8",
    cacheControl: "public, max-age=60, must-revalidate",
    now: new Date("2026-12-19T12:00:00.000Z"),
  })

  assert.equal(
    signed.url,
    "https://acc.r2.cloudflarestorage.com/piggy-downloads/releases/update-windows-amd64.json",
  )
  assert.equal(signed.headers["x-amz-date"], "20261219T120000Z")
  assert.match(
    signed.headers.Authorization,
    /^AWS4-HMAC-SHA256 Credential=AKIAEXAMPLE\/20261219\/auto\/s3\/aws4_request, SignedHeaders=cache-control;content-type;host;x-amz-content-sha256;x-amz-date, Signature=[0-9a-f]{64}$/,
  )
})

test("syncReleaseToR2 uploads binaries before manifests with expected cache headers", async () => {
  const dir = await mkdtemp(join(tmpdir(), "piggy-r2-sync-"))
  const received = []
  const server = createServer((req, res) => {
    const chunks = []
    req.on("data", (chunk) => chunks.push(chunk))
    req.on("end", () => {
      received.push({
        method: req.method,
        url: req.url,
        cacheControl: req.headers["cache-control"],
        contentType: req.headers["content-type"],
        auth: req.headers.authorization,
        body: Buffer.concat(chunks).toString("utf8"),
      })
      res.statusCode = 200
      res.end()
    })
  })

  await new Promise((resolveListen) => server.listen(0, "127.0.0.1", resolveListen))
  const { port } = server.address()

  try {
    await writeFile(join(dir, "piggy-setup-0.4.5-amd64.exe"), "exe-bytes")
    await writeFile(join(dir, "piggy-0.4.5-windows-amd64.tar.gz"), "tar-bytes")
    await writeFile(join(dir, "piggy-0.4.4-to-0.4.5-windows-amd64.delta"), "delta-bytes")
    await writeFile(join(dir, "SHA256SUMS"), "sums")
    await writeFile(join(dir, "install.ps1"), "ps1")
    await writeFile(join(dir, "update-windows-amd64.json"), '{"version":"0.4.5"}')

    const result = await syncReleaseToR2({
      root: dir,
      releaseDir: dir,
      version: "0.4.5",
      env: {
        R2_ENDPOINT: `http://127.0.0.1:${port}`,
        R2_BUCKET: "piggy-downloads",
        R2_ACCESS_KEY_ID: "ak",
        R2_SECRET_ACCESS_KEY: "sk",
      },
    })

    assert.equal(result.synced, true)
    assert.deepEqual(
      received.map((item) => item.url),
      [
        "/piggy-downloads/piggy-setup-0.4.5-amd64.exe",
        "/piggy-downloads/piggy-0.4.5-windows-amd64.tar.gz",
        "/piggy-downloads/piggy-0.4.4-to-0.4.5-windows-amd64.delta",
        "/piggy-downloads/SHA256SUMS",
        "/piggy-downloads/install.ps1",
        "/piggy-downloads/update-windows-amd64.json",
      ],
    )
    assert.equal(received[0].cacheControl, "public, max-age=31536000, immutable")
    assert.equal(received[5].cacheControl, "public, max-age=60, must-revalidate")
    assert.equal(received[5].body, '{"version":"0.4.5"}')
    assert.match(received[0].auth, /^AWS4-HMAC-SHA256 /)
  } finally {
    server.close()
    await rm(dir, { recursive: true, force: true })
  }
})
