import { createHash } from "node:crypto"
import { readFileSync, statSync } from "node:fs"

interface Remembered<T> {
  path: string
  identity: string
  stamp: string
  value: T
}

export class FileMemo<T> {
  private last: Remembered<T> | undefined

  constructor(private readonly parse: (text: string | undefined) => T) {}

  read(path: string): { stamp: string; value: T } {
    try {
      const { ino, size, mtimeNs, ctimeNs } = statSync(path, { bigint: true })
      const identity = `${ino}:${size}:${mtimeNs}:${ctimeNs}`

      if (this.last?.path !== path || this.last.identity !== identity) {
        const content = readFileSync(path)
        const stamp = createHash("sha1").update(content).digest("hex").slice(0, 16)
        const value = this.parse(content.toString("utf8").replace(/^\uFEFF/, ""))
        this.last = { path, identity, stamp, value }
      }

      return this.last
    } catch {
      this.last = undefined
      return { stamp: "missing", value: this.parse(undefined) }
    }
  }
}
