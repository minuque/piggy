import { open } from "node:fs/promises"

const PART_BYTES = 1024 * 1024
const CONNECTIONS = 32
const ATTEMPTS = 4
const PART_TIMEOUT_MS = 90_000

async function fetchPart(url, start, end, fetchImpl) {
  for (let attempt = 1; ; attempt++) {
    try {
      const response = await fetchImpl(url, {
        headers: { range: `bytes=${start}-${end}` },
        signal: AbortSignal.timeout(PART_TIMEOUT_MS),
      })

      if (response.status !== 206) throw new Error(`分段下载返回 HTTP ${response.status}`)
      const body = Buffer.from(await response.arrayBuffer())

      if (body.length !== end - start + 1) throw new Error(`分段下载只收到 ${body.length} 字节`)
      return body
    } catch (error) {
      if (attempt === ATTEMPTS) throw error
    }
  }
}

/**
 * @param {string} url
 * @param {number} size
 * @param {string} filePath
 */
export async function downloadInParts(
  url,
  size,
  filePath,
  { fetchImpl = fetch, partBytes = PART_BYTES } = {},
) {
  const file = await open(filePath, "w")
  let next = 0

  const worker = async () => {
    while (next < size) {
      const start = next
      const end = Math.min(size, start + partBytes) - 1
      next = end + 1
      await file.write(await fetchPart(url, start, end, fetchImpl), 0, end - start + 1, start)
    }
  }

  try {
    await Promise.all(Array.from({ length: CONNECTIONS }, worker))
  } finally {
    await file.close()
  }
}
