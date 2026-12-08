<p align="center">
  <img src="apps/desktop/resources/icon.png" width="160" alt="piggy" />
</p>

# piggy

<p align="left">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.27-00ADD8" />
  <img alt="Node.js" src="https://img.shields.io/badge/Node.js-%E2%89%A522.22-green" />
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue" /></a>
</p>

**[English](README.en.md)** · 简体中文

本机 Pi agent 原生桌面工作台。前端基于 `mygo/ui` 原生 GPU 渲染（Direct3D 11 / Metal / OpenGL），后端经 `@piggy/gateway` 直连本机 Pi CLI 与会话资产。

> 早期版本：目录、接口与界面都在快速迭代，随时可能变动，暂时不要拿它当稳定依赖。

## 常用命令

- `pnpm dev` — 启动原生桌面工作台
- `pnpm build:desktop` — 构建发布版桌面程序与本机网关运行时
- `pnpm check` — 运行全仓测试、类型检查、格式化与规则审计
- `pnpm test:e2e` — 运行基于 `mygo/plugins/automation` 的原生端到端测试

## 文档

- [`docs/DESIGN.md`](docs/DESIGN.md) — 原生界面设计偏好与约束
- [`docs/PRODUCT.md`](docs/PRODUCT.md) — 产品定位：用户、能力与边界
- [`docs/CODEBASE.md`](docs/CODEBASE.md) — 代码库结构与模块规范
- [`AGENTS.md`](AGENTS.md) — 提交与协作规则

## 许可证

[MIT](LICENSE)
