import { defineConfig } from "astro/config"

const site = process.env.PUBLIC_SITE || "https://minuque.github.io"
const base = process.env.PUBLIC_BASE || "/"

export default defineConfig({
  site,
  base,
  output: "static",
  build: {
    format: "directory",
    inlineStylesheets: "auto",
  },
})
