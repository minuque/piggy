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

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  try {
    for (const commit of pushedCommits(readFileSync(0, "utf8"))) await verify(commit, "pre-push")
  } catch (error) {
    console.error(`pre-push: ${error.message}`)
    process.exitCode = 1
  }
}
