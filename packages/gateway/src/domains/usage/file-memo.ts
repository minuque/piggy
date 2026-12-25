import { createHash } from "node:crypto"
import { readFileSync, statSync } from "node:fs"

const RACY_STAT_WINDOW_NS = 2_000_000_000n

interface Remembered<T> {
  path: string
  identity: string
  settled: boolean
  stamp: string
  value: T
}

function isSettled(mtimeNs: bigint, ctimeNs: bigint, nowMs: number): boolean {
  const latestNs = mtimeNs > ctimeNs ? mtimeNs : ctimeNs
  const nowNs = BigInt(nowMs) * 1_000_000n
  return nowNs - latestNs > RACY_STAT_WINDOW_NS
}

export class FileMemo<T> {
  private last: Remembered<T> | undefined

  constructor(private readonly parse: (text: string | undefined) => T) {}

  read(path: string): { stamp: string; value: T } {
    try {
      const { ino, size, mtimeNs, ctimeNs } = statSync(path, { bigint: true })
      const identity = `${ino}:${size}:${mtimeNs}:${ctimeNs}`
      const sameEntry = this.last?.path === path && this.last.identity === identity

      if (sameEntry && this.last?.settled) return this.last

      const settled = isSettled(mtimeNs, ctimeNs, Date.now())
      const content = readFileSync(path)
      const stamp = createHash("sha1").update(content).digest("hex").slice(0, 16)

      if (sameEntry && this.last?.stamp === stamp) {
        this.last.settled = settled
        return this.last
      }

      const value = this.parse(content.toString("utf8").replace(/^\uFEFF/, ""))
      this.last = { path, identity, settled, stamp, value }
      return this.last
    } catch {
      this.last = undefined
      return { stamp: "missing", value: this.parse(undefined) }
    }
  }
}
