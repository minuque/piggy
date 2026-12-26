import { readFileSync } from "node:fs"
import { pathToFileURL } from "node:url"

import { verify } from "./verify.mjs"

const DELETED = /^0+$/

/** @param {string} input */
export function pushedCommits(input) {
  const commits = input
    .split(/\r?\n/)
    .map((line) => line.trim().split(/\s+/)[1])
    .filter((sha) => sha && !DELETED.test(sha))

  return [...new Set(commits)]
}

export async function verifyCommits(commits, check = verify) {
  for (const commit of commits) {
    await check(commit, "pre-push")
    if (process.exitCode) break
  }
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  try {
    await verifyCommits(pushedCommits(readFileSync(0, "utf8")))
  } catch (error) {
    console.error(`pre-push: ${error.message}`)
    process.exitCode = 1
  }
}
