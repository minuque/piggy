import { existsSync } from "node:fs"
import { join } from "node:path"

import { defineConfig } from "vitest/config"

const piModules = join(process.env.PI_COMPAT_ROOT ?? "", "node_modules/@earendil-works")
const packageDir = process.cwd()
const setupFile = join(packageDir, "test/setup.ts")

export default defineConfig({
  root: packageDir,
  resolve: {
    tsconfigPaths: true,
    alias: [
      {
        find: /^@earendil-works\/pi-ai\/providers\/(.+)$/,
        replacement: join(piModules, "pi-ai/dist/providers/$1.js"),
      },
      {
        find: /^@earendil-works\/pi-mcp\/(oauth|testing)$/,
        replacement: join(piModules, "pi-mcp/dist/$1/index.js"),
      },
      {
        find: /^@earendil-works\/(pi-[a-z-]+)$/,
        replacement: join(piModules, "$1/dist/index.js"),
      },
    ],
  },
  test: {
    isolate: false,
    setupFiles: existsSync(setupFile) ? [setupFile] : [],
    server: { deps: { inline: [/@piggy\//] } },
  },
})
