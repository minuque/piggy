type Column = Float64Array | Uint32Array | Uint8Array

type ColumnType = Float64ArrayConstructor | Uint32ArrayConstructor | Uint8ArrayConstructor

type Columns<S extends Record<string, ColumnType>> = {
  -readonly [K in keyof S]: InstanceType<S[K]>
}

const MIN_CAPACITY = 64

export class ColumnTable<S extends { ts: Float64ArrayConstructor } & Record<string, ColumnType>> {
  columns: Columns<S>
  length = 0
  private capacity = 0
  private sortedLength = 0

  constructor(private readonly schema: S) {
    this.columns = this.allocate(0)
  }

  push(): number {
    if (this.length === this.capacity) this.resize(Math.max(MIN_CAPACITY, this.capacity * 1.5))
    this.length += 1
    return this.length - 1
  }

  retain(keep: (row: number) => boolean): void {
    let next = 0
    let sorted = 0
    const columns = Object.values(this.columns) as Column[]

    for (let row = 0; row < this.length; row += 1) {
      if (!keep(row)) continue
      if (next !== row) for (const column of columns) column[next] = column[row]!
      next += 1
      if (row < this.sortedLength) sorted = next
    }

    this.length = next
    this.sortedLength = sorted
  }

  sort(): void {
    const { length, sortedLength } = this
    const ts = this.columns.ts as Float64Array
    let row = Math.max(1, sortedLength)

    while (row < length && ts[row]! >= ts[row - 1]!) row += 1
    this.sortedLength = length
    if (row >= length) return

    const tail = Array.from({ length: length - sortedLength }, (_, i) => sortedLength + i)
    tail.sort((a, b) => ts[a]! - ts[b]!)

    const start = upperBound(ts, sortedLength, ts[tail[0]!]!)
    const order = new Uint32Array(length - start)
    let head = start
    let next = 0

    for (let i = 0; i < order.length; i += 1) {
      const fromHead = next >= tail.length || (head < sortedLength && ts[head]! <= ts[tail[next]!]!)
      order[i] = fromHead ? head++ : tail[next++]!
    }

    for (const column of Object.values(this.columns) as Column[]) {
      const moved = column.slice(start, length)
      for (let i = 0; i < order.length; i += 1) column[start + i] = moved[order[i]! - start]!
    }
  }

  private allocate(capacity: number): Columns<S> {
    return Object.fromEntries(
      Object.entries(this.schema).map(([name, Type]) => [name, new Type(capacity)]),
    ) as Columns<S>
  }

  private resize(capacity: number): void {
    const next = this.allocate(Math.ceil(capacity))
    for (const [name, column] of Object.entries(this.columns)) next[name as keyof S].set(column)
    this.columns = next
    this.capacity = Math.ceil(capacity)
  }
}

function upperBound(values: Float64Array, length: number, target: number): number {
  let low = 0
  let high = length

  while (low < high) {
    const mid = (low + high) >>> 1
    if (values[mid]! <= target) low = mid + 1
    else high = mid
  }

  return low
}
