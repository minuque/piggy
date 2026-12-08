<p align="center">
  <img src="apps/desktop/resources/icon.png" width="160" alt="piggy" />
</p>

# piggy

<p align="left">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.27-00ADD8" />
  <img alt="Node.js" src="https://img.shields.io/badge/Node.js-%E2%89%A522.22-green" />
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue" /></a>
</p>

**[简体中文](README.md)** · English

A local native desktop workbench for Pi agent. The UI renders directly on the GPU with `mygo/ui` (Direct3D 11 / Metal / OpenGL), while `@piggy/gateway` bridges local Pi CLI sessions and extensions.

> Early stage: directories, interfaces and UI are still changing fast and may break at any time. Do not depend on it yet.

## Commands

- `pnpm dev` — launch the native desktop workbench
- `pnpm build:desktop` — build the desktop binary and local gateway runtime
- `pnpm check` — run tests, typechecks, formatting, lint, and repo rules
- `pnpm test:e2e` — run native E2E tests via `mygo/plugins/automation`

## Docs

- [`docs/DESIGN.md`](docs/DESIGN.md) — native UI design preferences and constraints
- [`docs/PRODUCT.md`](docs/PRODUCT.md) — product positioning, users, and boundaries
- [`docs/CODEBASE.md`](docs/CODEBASE.md) — codebase structure and conventions
- [`AGENTS.md`](AGENTS.md) — commit and collaboration rules

## License

[MIT](LICENSE)
