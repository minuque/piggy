import { createHash, createHmac } from "node:crypto"
import { existsSync } from "node:fs"
import { readdir, readFile } from "node:fs/promises"
import { join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

const IMMUTABLE_CACHE = "public, max-age=31536000, immutable"
const MUTABLE_CACHE = "public, max-age=60, must-revalidate"
const REQUIRED_ENV_KEYS = ["R2_ENDPOINT", "R2_BUCKET", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY"]
const MUTABLE_OBJECTS = new Set(["install.ps1", "update-windows-amd64.json", "SHA256SUMS"])
const DEFAULT_KEEP_VERSIONS = 10

function sha256Hex(data) {
  return createHash("sha256").update(data).digest("hex")
}

function hmac(key, data) {
  return createHmac("sha256", key).update(data).digest()
}

function encodeS3Path(rawPath) {
  return rawPath
    .split("/")
    .filter((segment) => segment.length > 0)
    .map((segment) =>
      encodeURIComponent(segment).replace(
        /[!'()*]/g,
        (ch) => `%${ch.charCodeAt(0).toString(16).toUpperCase()}`,
      ),
    )
    .join("/")
}

export function parseDotEnv(text) {
  const result = {}
  for (const rawLine of text.replaceAll("\r\n", "\n").split("\n")) {
    const line = rawLine.trim()
    if (!line || line.startsWith("#")) continue
    const eq = line.indexOf("=")
    if (eq <= 0) continue
    const key = line.slice(0, eq).trim()
    let value = line.slice(eq + 1).trim()
    if (
      (value.startsWith('"') && value.endsWith('"')) ||
      (value.startsWith("'") && value.endsWith("'"))
    ) {
      value = value.slice(1, -1)
    }
    if (key) result[key] = value
  }
  return result
}

export async function loadR2Config(root, env = process.env) {
  const merged = { ...env }
  const envFile = join(root, ".env.r2")
  if (existsSync(envFile)) {
    const parsed = parseDotEnv(await readFile(envFile, "utf8"))
    for (const [key, value] of Object.entries(parsed)) {
      if (!merged[key]) merged[key] = value
    }
  }

  const present = REQUIRED_ENV_KEYS.filter((key) => Boolean(merged[key]?.trim()))
  if (present.length === 0) return null
  const missing = REQUIRED_ENV_KEYS.filter((key) => !merged[key]?.trim())
  if (missing.length > 0) {
    throw new Error(`R2 配置不完整，缺少：${missing.join("、")}`)
  }

  return {
    endpoint: merged.R2_ENDPOINT.trim().replace(/\/+$/, ""),
    bucket: merged.R2_BUCKET.trim(),
    accessKeyId: merged.R2_ACCESS_KEY_ID.trim(),
    secretAccessKey: merged.R2_SECRET_ACCESS_KEY.trim(),
    prefix: (merged.R2_PREFIX ?? "").trim().replace(/^\/+|\/+$/g, ""),
    region: (merged.R2_REGION ?? "auto").trim() || "auto",
    keepVersions: parseKeepVersions(merged.R2_KEEP_VERSIONS),
  }
}

export function parseKeepVersions(raw) {
  const text = String(raw ?? "").trim()
  if (!text) return DEFAULT_KEEP_VERSIONS
  if (!/^\d+$/.test(text) || Number(text) < 1) {
    throw new Error(`R2_KEEP_VERSIONS 需要正整数：${text}`)
  }
  return Number(text)
}

export function contentTypeFor(name) {
  if (name.endsWith(".exe")) return "application/vnd.microsoft.portable-executable"
  if (name.endsWith(".tar.gz")) return "application/gzip"
  if (name.endsWith(".json")) return "application/json; charset=utf-8"
  if (name.endsWith(".ps1") || name === "SHA256SUMS") return "text/plain; charset=utf-8"
  return "application/octet-stream"
}

export async function collectReleaseUploads(releaseDir, version) {
  const entries = new Set(await readdir(releaseDir))
  const requiredAssets = [
    `piggy-setup-${version}-amd64.exe`,
    `piggy-${version}-windows-amd64.tar.gz`,
  ]
  const requiredManifests = ["install.ps1", "update-windows-amd64.json"]

  for (const name of [...requiredAssets, ...requiredManifests]) {
    if (!entries.has(name)) {
      throw new Error(`缺少发布产物：${join(releaseDir, name)}`)
    }
  }

  const deltaSuffix = `-to-${version}-windows-amd64.delta`
  const deltas = [...entries]
    .filter((name) => name.startsWith("piggy-") && name.endsWith(deltaSuffix))
    .sort()

  const plan = []
  for (const name of [...requiredAssets, ...deltas]) {
    plan.push({
      name,
      filePath: join(releaseDir, name),
      contentType: contentTypeFor(name),
      cacheControl: IMMUTABLE_CACHE,
    })
  }
  if (entries.has("SHA256SUMS")) {
    plan.push({
      name: "SHA256SUMS",
      filePath: join(releaseDir, "SHA256SUMS"),
      contentType: contentTypeFor("SHA256SUMS"),
      cacheControl: MUTABLE_CACHE,
    })
  }
  for (const name of requiredManifests) {
    plan.push({
      name,
      filePath: join(releaseDir, name),
      contentType: contentTypeFor(name),
      cacheControl: MUTABLE_CACHE,
    })
  }
  return plan
}

export function signS3PutRequest({
  config,
  key,
  body,
  contentType,
  cacheControl,
  now = new Date(),
}) {
  const baseUrl = new URL(config.endpoint)
  const fullKey = config.prefix ? `${config.prefix}/${key}` : key
  const canonicalUri = `/${encodeS3Path(`${config.bucket}/${fullKey}`)}`
  const url = `${baseUrl.origin}${canonicalUri}`
  const amzDate = now.toISOString().replace(/[:-]|\.\d{3}/g, "")
  const dateStamp = amzDate.slice(0, 8)
  const payloadHash = sha256Hex(body)
  const credentialScope = `${dateStamp}/${config.region}/s3/aws4_request`
  const canonicalHeaders = [
    `cache-control:${cacheControl}`,
    `content-type:${contentType}`,
    `host:${baseUrl.host}`,
    `x-amz-content-sha256:${payloadHash}`,
    `x-amz-date:${amzDate}`,
  ].join("\n")
  const signedHeaders = "cache-control;content-type;host;x-amz-content-sha256;x-amz-date"
  const canonicalRequest = [
    "PUT",
    canonicalUri,
    "",
    `${canonicalHeaders}\n`,
    signedHeaders,
    payloadHash,
  ].join("\n")
  const stringToSign = [
    "AWS4-HMAC-SHA256",
    amzDate,
    credentialScope,
    sha256Hex(canonicalRequest),
  ].join("\n")

  const kDate = hmac(`AWS4${config.secretAccessKey}`, dateStamp)
  const kRegion = hmac(kDate, config.region)
  const kService = hmac(kRegion, "s3")
  const kSigning = hmac(kService, "aws4_request")
  const signature = createHmac("sha256", kSigning).update(stringToSign).digest("hex")

  return {
    url,
    headers: {
      "Cache-Control": cacheControl,
      "Content-Type": contentType,
      "x-amz-content-sha256": payloadHash,
      "x-amz-date": amzDate,
      Authorization: `AWS4-HMAC-SHA256 Credential=${config.accessKeyId}/${credentialScope}, SignedHeaders=${signedHeaders}, Signature=${signature}`,
    },
  }
}

export async function putObject(config, item, fetchImpl = fetch) {
  const body = await readFile(item.filePath)
  const signed = signS3PutRequest({
    config,
    key: item.name,
    body,
    contentType: item.contentType,
    cacheControl: item.cacheControl,
  })
  const response = await fetchImpl(signed.url, {
    method: "PUT",
    headers: signed.headers,
    body,
  })
  if (!response.ok) {
    const detail = (await response.text()).slice(0, 400)
    throw new Error(`上传 ${item.name} 到 R2 失败（${response.status}）：${detail}`)
  }
}

export function signS3Request({ config, method, key = "", query = {}, now = new Date() }) {
  const baseUrl = new URL(config.endpoint)
  const fullKey = key ? (config.prefix ? `${config.prefix}/${key}` : key) : ""
  const canonicalUri = `/${encodeS3Path(fullKey ? `${config.bucket}/${fullKey}` : config.bucket)}`
  const canonicalQuery = Object.entries(query)
    .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
    .map(([name, value]) => `${encodeURIComponent(name)}=${encodeURIComponent(value)}`)
    .join("&")
  const payloadHash = sha256Hex("")
  const amzDate = now.toISOString().replace(/[:-]|\.\d{3}/g, "")
  const dateStamp = amzDate.slice(0, 8)
  const credentialScope = `${dateStamp}/${config.region}/s3/aws4_request`
  const canonicalHeaders = [
    `host:${baseUrl.host}`,
    `x-amz-content-sha256:${payloadHash}`,
    `x-amz-date:${amzDate}`,
  ].join("\n")
  const signedHeaders = "host;x-amz-content-sha256;x-amz-date"
  const canonicalRequest = [
    method,
    canonicalUri,
    canonicalQuery,
    `${canonicalHeaders}\n`,
    signedHeaders,
    payloadHash,
  ].join("\n")
  const stringToSign = [
    "AWS4-HMAC-SHA256",
    amzDate,
    credentialScope,
    sha256Hex(canonicalRequest),
  ].join("\n")

  const kDate = hmac(`AWS4${config.secretAccessKey}`, dateStamp)
  const kRegion = hmac(kDate, config.region)
  const kService = hmac(kRegion, "s3")
  const kSigning = hmac(kService, "aws4_request")
  const signature = createHmac("sha256", kSigning).update(stringToSign).digest("hex")

  return {
    url: `${baseUrl.origin}${canonicalUri}${canonicalQuery ? `?${canonicalQuery}` : ""}`,
    headers: {
      "x-amz-content-sha256": payloadHash,
      "x-amz-date": amzDate,
      Authorization: `AWS4-HMAC-SHA256 Credential=${config.accessKeyId}/${credentialScope}, SignedHeaders=${signedHeaders}, Signature=${signature}`,
    },
  }
}

function decodeXml(text) {
  return text
    .replaceAll("&lt;", "<")
    .replaceAll("&gt;", ">")
    .replaceAll("&quot;", '"')
    .replaceAll("&apos;", "'")
    .replaceAll("&amp;", "&")
}

export function parseListObjectsXml(xml) {
  const keys = [...xml.matchAll(/<Key>([\s\S]*?)<\/Key>/g)].map((match) => decodeXml(match[1]))
  const truncated = /<IsTruncated>true<\/IsTruncated>/i.test(xml)
  const tokenMatch = xml.match(/<NextContinuationToken>([\s\S]*?)<\/NextContinuationToken>/)
  return { keys, nextToken: truncated && tokenMatch ? decodeXml(tokenMatch[1]) : "" }
}

export async function listR2Objects(config, fetchImpl = fetch) {
  const names = []
  const prefix = config.prefix ? `${config.prefix}/` : ""
  let token = ""
  for (;;) {
    const query = { "list-type": "2" }
    if (prefix) query.prefix = prefix
    if (token) query["continuation-token"] = token
    const signed = signS3Request({ config, method: "GET", query })
    const response = await fetchImpl(signed.url, { headers: signed.headers })
    if (!response.ok) {
      const detail = (await response.text()).slice(0, 400)
      throw new Error(`列出 R2 对象失败（${response.status}）：${detail}`)
    }
    const parsed = parseListObjectsXml(await response.text())
    for (const name of parsed.keys) {
      const relative = prefix && name.startsWith(prefix) ? name.slice(prefix.length) : name
      if (relative) names.push(relative)
    }
    if (!parsed.nextToken) break
    token = parsed.nextToken
  }
  return names
}

export async function deleteR2Object(config, key, fetchImpl = fetch) {
  const signed = signS3Request({ config, method: "DELETE", key })
  const response = await fetchImpl(signed.url, { method: "DELETE", headers: signed.headers })
  if (!response.ok && response.status !== 404) {
    const detail = (await response.text()).slice(0, 400)
    throw new Error(`删除 R2 对象 ${key} 失败（${response.status}）：${detail}`)
  }
}

function parseVersion(version) {
  const match = /^(\d+(?:\.\d+)*)(?:-(.+))?$/.exec(String(version ?? "").trim())
  if (!match) return null
  return { nums: match[1].split(".").map(Number), pre: match[2] ?? "" }
}

export function compareVersions(a, b) {
  const pa = parseVersion(a)
  const pb = parseVersion(b)
  if (!pa || !pb) return String(a).localeCompare(String(b))
  const length = Math.max(pa.nums.length, pb.nums.length)
  for (let index = 0; index < length; index += 1) {
    const diff = (pa.nums[index] ?? 0) - (pb.nums[index] ?? 0)
    if (diff !== 0) return diff
  }
  if (pa.pre === pb.pre) return 0
  if (!pa.pre) return 1
  if (!pb.pre) return -1
  return pa.pre.localeCompare(pb.pre)
}

export function parseReleaseArtifact(name) {
  let match = /^piggy-setup-(.+)-amd64\.exe$/.exec(name)
  if (match) return { version: match[1] }
  match = /^piggy-(.+)-windows-amd64\.tar\.gz$/.exec(name)
  if (match) return { version: match[1] }
  match = /^piggy-(.+?)-to-(.+)-windows-amd64\.delta$/.exec(name)
  if (match) return { version: match[2], from: match[1] }
  return null
}

function collectManifestNames(manifest) {
  const names = new Set()
  const walk = (value) => {
    if (!value) return
    if (Array.isArray(value)) {
      value.forEach(walk)
      return
    }
    if (typeof value !== "object") return
    for (const [key, child] of Object.entries(value)) {
      if (key === "url" && typeof child === "string") {
        const name = child.split(/[?#]/)[0].split("/").pop()
        if (name) names.add(name)
      } else {
        walk(child)
      }
    }
  }
  walk(manifest)
  return names
}

export function selectStaleReleaseObjects(
  names,
  { version, keepVersions = DEFAULT_KEEP_VERSIONS, manifest },
) {
  const artifacts = new Map()
  const versions = new Set([version])
  for (const name of names) {
    const artifact = parseReleaseArtifact(name)
    if (!artifact || !parseVersion(artifact.version)) continue
    artifacts.set(name, artifact)
    versions.add(artifact.version)
  }
  const keep = new Set(
    [...versions].sort((a, b) => compareVersions(b, a)).slice(0, Math.max(1, keepVersions)),
  )
  const referenced = collectManifestNames(manifest)
  const stale = []
  for (const name of names) {
    if (MUTABLE_OBJECTS.has(name) || referenced.has(name)) continue
    const artifact = artifacts.get(name)
    if (!artifact || keep.has(artifact.version)) continue
    stale.push(name)
  }
  return stale.sort()
}

export async function pruneOldReleases({ config, version, manifest, fetchImpl = fetch }) {
  const names = await listR2Objects(config, fetchImpl)
  const stale = selectStaleReleaseObjects(names, {
    version,
    keepVersions: config.keepVersions,
    manifest,
  })
  for (const name of stale) {
    await deleteR2Object(config, name, fetchImpl)
  }
  return stale
}

export async function syncReleaseToR2({
  root,
  version,
  releaseDir = join(root, "release"),
  env = process.env,
  required = true,
  fetchImpl = fetch,
}) {
  const config = await loadR2Config(root, env)
  if (!config) {
    if (required) {
      throw new Error(
        `未配置 R2 凭据：请设置 ${REQUIRED_ENV_KEYS.join("、")}，或在仓库根目录创建 .env.r2`,
      )
    }
    return { synced: false, files: [], deleted: [] }
  }
  const items = await collectReleaseUploads(releaseDir, version)
  for (const item of items) {
    await putObject(config, item, fetchImpl)
  }
  const manifestPath = join(releaseDir, "update-windows-amd64.json")
  const manifest = existsSync(manifestPath)
    ? JSON.parse(await readFile(manifestPath, "utf8"))
    : undefined
  const deleted = await pruneOldReleases({ config, version, manifest, fetchImpl })
  return { synced: true, files: items.map((item) => item.name), deleted }
}

async function main() {
  const root = resolve(import.meta.dirname, "../..")
  const { version } = JSON.parse(await readFile(join(root, "package.json"), "utf8"))
  const result = await syncReleaseToR2({ root, version, required: true })
  console.info(`已同步 v${version} 到 R2：${result.files.join("、")}`)
  if (result.deleted.length > 0) {
    console.info(`已清理旧版本文件：${result.deleted.join("、")}`)
  }
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  await main()
}
