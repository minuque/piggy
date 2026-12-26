export function splitCommandArgs(prefix, files, maxChars) {
  const base = prefix.join(" ").length + 1
  const chunks = []
  let current = []
  let size = base

  for (const file of files) {
    const added = file.length + 1

    if (current.length && size + added > maxChars) {
      chunks.push([...prefix, ...current])
      current = []
      size = base
    }

    current.push(file)
    size += added
  }

  if (current.length) chunks.push([...prefix, ...current])
  return chunks
}

/** @typedef {{ name: string, code: number, out: string, ms: number }} StepResult */

const seconds = (ms) => `${(ms / 1000).toFixed(1)}s`

/** @param {StepResult} result */
export function statusLine({ name, code, ms }) {
  return `${code === 0 ? "✓" : "✗"} ${name} (${seconds(ms)})`
}

/**
 * @param {string} title
 * @param {readonly StepResult[]} results
 * @param {{ skipped?: readonly string[], verbose?: boolean, ms: number }} summary
 */
export function reportResults(title, results, { skipped = [], verbose = false, ms }) {
  const failed = results.filter((result) => result.code !== 0)

  for (const result of verbose ? results : failed) {
    const status = result.code === 0 ? "ok" : "FAIL"
    const body = result.out.trimEnd()

    console.log(`\n=== ${result.name} (${seconds(result.ms)}, ${status}) ===`)
    if (body) console.log(body)
  }

  if (verbose || failed.length) console.log("")
  if (skipped.length) console.log(`未运行: ${skipped.join(", ")}`)

  if (failed.length) {
    console.error(`${title} failed: ${failed.map(({ name }) => name).join(", ")} (${seconds(ms)})`)
    process.exitCode = 1
    return
  }

  console.log(`${title} passed (${seconds(ms)})`)
}
