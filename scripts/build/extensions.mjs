import { copyFile, mkdir, readdir, readFile, rm, writeFile } from "node:fs/promises"
import { extname, join, resolve } from "node:path"

import { run } from "../run.mjs"

const root = resolve(import.meta.dirname, "../..")
const pkgDir = join(root, "packages/extensions")
const srcDir = join(pkgDir, "src")
const distDir = join(pkgDir, "dist")
const ASSET_EXTS = new Set([".md", ".svg", ".json"])

async function rewriteImports(dir) {
  const entries = await readdir(dir, { withFileTypes: true })

  for (const entry of entries) {
    const full = join(dir, entry.name)

    if (entry.isDirectory()) {
      await rewriteImports(full)
      continue
    }

    if (!entry.name.endsWith(".js")) continue
    const source = await readFile(full, "utf8")
    const updated = source
      .replaceAll('"@piggy/protocol/source"', '"@piggy/protocol"')
      .replaceAll('"@piggy/environment/source"', '"@piggy/environment"')

    if (updated !== source) await writeFile(full, updated, "utf8")
  }
}

async function copyAssets(fromDir, toDir) {
  const entries = await readdir(fromDir, { withFileTypes: true })

  for (const entry of entries) {
    const srcPath = join(fromDir, entry.name)
    const dstPath = join(toDir, entry.name)

    if (entry.isDirectory()) {
      await copyAssets(srcPath, dstPath)
      continue
    }

    if (!ASSET_EXTS.has(extname(entry.name).toLowerCase())) continue
    await mkdir(toDir, { recursive: true })
    await copyFile(srcPath, dstPath)
  }
}

await rm(distDir, { recursive: true, force: true })
run("pnpm", ["exec", "tsc", "-p", "tsconfig.build.json"], { cwd: pkgDir })
await rewriteImports(distDir)
await copyAssets(srcDir, distDir)
