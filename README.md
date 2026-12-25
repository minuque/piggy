<p align="center">
  <img src="apps/desktop/resources/icon.svg" width="160" alt="piggy" />
</p>

# piggy

<p align="left">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.27-00ADD8" />
  <img alt="Node.js" src="https://img.shields.io/badge/Node.js-%E2%89%A522.22-green" />
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue" /></a>
</p>

**[English](README.en.md)** · 简体中文

> 早期版本：目录、接口与界面都在快速迭代，随时可能变动，暂时不要拿它当稳定依赖。

## 架构

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="apps/web/public/img/dark-arch.webp" />
    <img src="apps/web/public/img/light-arch.webp" alt="piggy 架构：Go 原生渲染层、本机网关与 Pi 代理运行时" width="720" />
  </picture>
</p>

## 兼容性

- Node.js `>=22.22.2`，Pi `^1.7.0`

## 文档

- [`docs/PRODUCT.md`](docs/PRODUCT.md) — 产品定位与取舍原则
- [`docs/CODEMAP.md`](docs/CODEMAP.md) — 按功能找文件的搜索词
- [`docs/DESIGN.md`](docs/DESIGN.md) — 原生界面设计偏好与约束
- [`docs/CODEBASE.md`](docs/CODEBASE.md) — 架构约束与测试准入
- [`AGENTS.md`](AGENTS.md) — 提交与协作规则

## 许可证

[MIT](LICENSE)
