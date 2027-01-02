const DEFAULT_ORIGIN = "https://pub-b4f137450a924ce1b82c844e49c051d3.r2.dev"
const SAFE_OBJECT_PATH = /^\/[A-Za-z0-9._-]+$/
const FORWARD_REQUEST_HEADERS = ["range", "if-none-match", "if-modified-since"]
const FORWARD_RESPONSE_HEADERS = [
  "content-type",
  "content-length",
  "content-range",
  "accept-ranges",
  "etag",
  "last-modified",
  "cache-control",
  "content-disposition",
]

function isImmutableAsset(pathname) {
  return (
    pathname.endsWith(".exe") ||
    pathname.endsWith(".dmg") ||
    pathname.endsWith(".deb") ||
    pathname.endsWith(".tar.gz") ||
    pathname.endsWith(".delta")
  )
}

export async function onRequest(context) {
  const { request, env } = context
  if (request.method !== "GET" && request.method !== "HEAD") {
    return new Response("Method Not Allowed", {
      status: 405,
      headers: { Allow: "GET, HEAD" },
    })
  }

  const url = new URL(request.url)
  if (url.pathname === "/" || url.pathname === "") {
    return Response.redirect("https://pipiggy.com/", 302)
  }
  if (!SAFE_OBJECT_PATH.test(url.pathname)) {
    return new Response("Not Found", { status: 404 })
  }

  const origin = (env?.R2_PUBLIC_ORIGIN || DEFAULT_ORIGIN).replace(/\/+$/, "")
  const upstreamHeaders = new Headers()
  for (const name of FORWARD_REQUEST_HEADERS) {
    const value = request.headers.get(name)
    if (value) upstreamHeaders.set(name, value)
  }

  const fetchImpl = context.fetch ?? fetch
  const upstream = await fetchImpl(`${origin}${url.pathname}`, {
    method: request.method,
    headers: upstreamHeaders,
  })

  const headers = new Headers()
  for (const name of FORWARD_RESPONSE_HEADERS) {
    const value = upstream.headers.get(name)
    if (value) headers.set(name, value)
  }
  if (upstream.ok && !headers.has("cache-control")) {
    headers.set(
      "cache-control",
      isImmutableAsset(url.pathname)
        ? "public, max-age=31536000, immutable"
        : "public, max-age=60, must-revalidate",
    )
  }

  return new Response(request.method === "HEAD" ? null : upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers,
  })
}

export default onRequest
