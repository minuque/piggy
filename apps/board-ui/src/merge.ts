export interface Versioned {
  id: string
  version: number
  versionNonce: number
}

const same = (a: Versioned, b: Versioned) =>
  a.version === b.version && a.versionNonce === b.versionNonce

export function mergeElements<T extends Versioned>(
  base: ReadonlyMap<string, Versioned>,
  local: readonly T[],
  remote: readonly T[],
): T[] {
  const mine = new Map(local.map((item) => [item.id, item]))
  const theirs = new Set(remote.map((item) => item.id))
  const merged: T[] = []

  for (const their of remote) {
    const from = base.get(their.id)
    const my = mine.get(their.id)
    const untouched = from !== undefined && same(from, their)

    if (!my) {
      if (!untouched) merged.push(their)
    } else if (untouched) merged.push(my)
    else if (from && same(from, my)) merged.push(their)
    else merged.push(my.version >= their.version ? my : their)
  }

  for (const my of local) {
    const from = base.get(my.id)

    if (!theirs.has(my.id) && !(from && same(from, my))) merged.push(my)
  }

  return merged
}

export function signature(elements: readonly Versioned[]): string {
  return elements.map((item) => `${item.id}:${item.version}:${item.versionNonce}`).join("|")
}
