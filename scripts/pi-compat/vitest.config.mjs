import { join } from "node:path"
import { pathToFileURL } from "node:url"

import { mergeConfig } from "vitest/config"

const piModules = join(process.env.PI_COMPAT_NODE_MODULES ?? "", "@earendil-works")
const packageDir = process.cwd()
const { default: packageConfig } = await import(
  pathToFileURL(join(packageDir, "vitest.config.ts")).href
)

export default mergeConfig(packageConfig, {
  root: packageDir,
  resolve: {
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
  test: { server: { deps: { inline: [/@piggy\//] } } },
})
