export function parseVersion(version) {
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
