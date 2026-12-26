import { createHash } from "node:crypto"
import { mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join, relative, resolve } from "node:path"

import { run } from "../run.mjs"

const root = resolve(import.meta.dirname, "../..")
const gateway = join(root, "packages/gateway")
const temp = await mkdtemp(join(tmpdir(), "piggy-gateway-build-"))

async function contentHash() {
  const hash = createHash("sha256")

  for (const name of ["protocol", "environment", "extensions", "gateway"]) {
    const pkg = join(root, "packages", name)
    const files = (await readdir(join(pkg, "dist"), { recursive: true, withFileTypes: true }))
      .filter((entry) => entry.isFile() && !entry.name.endsWith(".d.ts"))
      .map((entry) => join(entry.parentPath, entry.name))

    for (const file of [join(pkg, "package.json"), ...files.sort()]) {
      const content = await readFile(file)
      hash.update(`${relative(root, file).replaceAll("\\", "/")}\0${content.byteLength}\0`)
      hash.update(content)
    }
  }

  return hash.digest("hex")
}

try {
  run("pnpm", ["--filter", "@piggy/protocol", "build"], { cwd: root })
  run("pnpm", ["--filter", "@piggy/environment", "build"], { cwd: root })
  run("pnpm", ["--filter", "@piggy/extensions", "build"], { cwd: root })
  await rm(join(gateway, "dist"), { recursive: true, force: true })

  const posix = (path) => path.replaceAll("\\", "/")
  const gatewayConfig = join(temp, "gateway.json")
  await writeFile(
    gatewayConfig,
    JSON.stringify({
      extends: posix(join(gateway, "tsconfig.json")),
      compilerOptions: {
        noEmit: false,
        rootDir: posix(join(gateway, "src")),
        outDir: posix(join(gateway, "dist")),
        typeRoots: [posix(join(root, "node_modules/@types"))],
        incremental: false,
        declaration: true,
        declarationMap: false,
        sourceMap: false,
        paths: {},
      },
      include: [posix(join(gateway, "src/**/*.ts"))],
    }),
  )
  run("pnpm", ["exec", "tsc", "-p", gatewayConfig], { cwd: root })
  await writeFile(join(gateway, "dist/build-id"), `${await contentHash()}\n`)
} finally {
  await rm(temp, { recursive: true, force: true })
}
