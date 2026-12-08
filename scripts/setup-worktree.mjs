#!/usr/bin/env node
import { existsSync } from "node:fs"
import { join, resolve } from "node:path"

import { run } from "./run.mjs"

const repoRoot = resolve(import.meta.dirname, "..")
const target = resolve(process.argv[2] ?? repoRoot)

function step(name, args) {
  console.log(`\n== ${name} ==`)

  try {
    run("pnpm", args, { cwd: target })
  } catch (error) {
    console.error(`失败: pnpm ${args.join(" ")}`)
    console.error(error.message)
    process.exit(1)
  }
}

console.log(`初始化 worktree：${target}`)

step("安装依赖", ["install", "--frozen-lockfile", "--ignore-scripts"])
step("构建 gateway", ["--filter", "@piggy/gateway", "build"])

const ok = existsSync(join(target, "packages/gateway/dist/desktop-entry.js"))

console.log(`\n${ok ? "✓" : "✗"} gateway 构建产物`)
if (ok) console.log("\n下一步：pnpm dev 或 pnpm test:e2e")
