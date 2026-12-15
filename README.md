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

## 兼容性

| 运行时                                  | 支持版本   |
| --------------------------------------- | ---------- |
| Node.js                                 | >= 22.22.2 |
| Pi（`@earendil-works/pi-coding-agent`） | >= 1.7.0   |

piggy 使用本机安装的 Pi，不自带 Pi。启动前会检查版本；Pi 低于 1.7.0 时，首次设置页提供一键升级。

## 文档

- [`docs/DESIGN.md`](docs/DESIGN.md) — 原生界面设计偏好与约束
- [`docs/PRODUCT.md`](docs/PRODUCT.md) — 产品定位：用户、能力与边界
- [`docs/CODEBASE.md`](docs/CODEBASE.md) — 代码库结构与模块规范
- [`AGENTS.md`](AGENTS.md) — 提交与协作规则

## 许可证

[MIT](LICENSE)
