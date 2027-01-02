import { createHash } from "node:crypto"
import { readFileSync } from "node:fs"
import { resolve } from "node:path"

const publicDir = resolve(process.cwd(), "public")
const hashCache = new Map()

export function versionedAsset(baseUrl, relPath) {
  let hash = hashCache.get(relPath)
  if (!hash) {
    hash = createHash("sha256")
      .update(readFileSync(resolve(publicDir, relPath)))
      .digest("hex")
      .slice(0, 8)
    hashCache.set(relPath, hash)
  }
  return `${baseUrl}${relPath}?v=${hash}`
}
