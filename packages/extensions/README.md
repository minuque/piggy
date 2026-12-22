# `@piggy/extensions`

piggy 内置的 Pi 扩展包，仅通过 Pi 公开 Extension API 实现，不在 gateway 中为扩展开设私有接口。

## 内置扩展目录与 README 要求

`src/<name>/` 下每个内置扩展目录**必须**包含以下说明资产，直接作为桌面端「设置 → 扩展 → 说明（Overview）」页面内容展示（并由 `pnpm check` 自动校验）：

- `README.md`（中文）与 `README.en.md`（英文）
  - 首行一级标题作为展示名回退，首段一句话简介用于列表与抽屉摘要；
  - 正文**必须**通过相对路径 `![...](./diagram.svg)` 引用当前扩展的功能介绍示例 SVG；
  - 紧随示例图列出 2–4 条简明核心行为要点。
- `diagram.svg`（功能介绍示例 SVG）
  - 网关在返回扩展详情时会自动将其内联为 `data:image/svg+xml;base64,...`，由桌面端 Overview 直接渲染；
  - 推荐画布 `viewBox="0 0 560 180"`，使用在明暗主题下均清晰的克制配色与 `mygo/ui` 原生支持的 SVG 要素（`rect`、`circle`、`line`、`path`、`text`、`marker`、`rgba`、`opacity`），不依赖外部字体或脚本；
  - 单文件不超过 `512 KB`。
- `piggy.extension.json`（可选）：仅当扩展提供设置页可调配置项时声明；无配置项的扩展详情页直接展示 Overview。

## 目录结构示例

```text
src/<name>/
├── index.ts              # 扩展入口（只用 Pi 公开 Extension API）
├── README.md             # 中文功能说明（必须引用 ./diagram.svg）
├── README.en.md          # 英文功能说明（必须引用 ./diagram.svg）
├── diagram.svg           # 功能介绍示例 SVG
└── piggy.extension.json  # 可选：设置项 schema
```
