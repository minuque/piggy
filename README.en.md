<p align="center">
  <img src="apps/desktop/resources/icon.svg" width="160" alt="piggy" />
</p>

# piggy

<p align="left">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.27-00ADD8" />
  <img alt="Node.js" src="https://img.shields.io/badge/Node.js-%E2%89%A522.22-green" />
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue" /></a>
</p>

**[简体中文](README.md)** · English

> Early stage: directories, interfaces and UI are still changing fast and may break at any time. Do not depend on it yet.

## Compatibility

| Runtime                                | Supported versions |
| -------------------------------------- | ------------------ |
| Node.js                                | >= 22.22.2         |
| Pi (`@earendil-works/pi-coding-agent`) | >= 1.7.0           |

piggy runs on the Pi installed on your computer and does not ship its own. It checks the versions at startup; if Pi is older than 1.7.0, the setup page offers a one-click update.

## Docs

- [`docs/DESIGN.md`](docs/DESIGN.md) — native UI design preferences and constraints
- [`docs/PRODUCT.md`](docs/PRODUCT.md) — product positioning, users, and boundaries
- [`docs/CODEBASE.md`](docs/CODEBASE.md) — codebase structure and conventions
- [`AGENTS.md`](AGENTS.md) — commit and collaboration rules

## License

[MIT](LICENSE)
