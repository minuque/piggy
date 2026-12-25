# `@piggy/extensions`

piggy 内置的 Pi 扩展包，仅通过 Pi 公开 Extension API 实现，不在 gateway 中为扩展开设私有接口。

## 内置扩展目录与 README 要求

`src/<name>/` 下每个内置扩展目录**必须**包含以下说明资产，直接作为桌面端「设置 → 扩展 → 说明（Overview）」页面内容展示（并由 `pnpm check` 自动校验）：

- `README.md`（中文）与 `README.en.md`（英文）
  - 首行一级标题作为展示名回退，首段一句话简介用于列表与抽屉摘要；
  - 正文**必须**通过相对路径 `![...](./diagram.svg)` 引用当前扩展的功能介绍示例 SVG；
  - 紧随示例图列出 2–4 条简明核心行为要点；
  - 可选补充 `mermaid` 架构图代码块，并使用 `<details><summary>...</summary>...</details>` 默认折叠底层实现细节（桌面端 Overview 会保持折叠并按需展开）。
- `diagram.svg`（功能介绍示例 SVG）
  - 网关在返回扩展详情时会自动将其内联为 `data:image/svg+xml;base64,...`，由桌面端 Overview 直接渲染；
  - 推荐画布 `viewBox="0 0 760 320"` 左右（只需为合法 `viewBox="0 0 <w> <h>"`），允许使用 `<style>` 与 CSS 变量适配明暗双主题（如 `@media (prefers-color-scheme: dark)`），采用 `mygo/ui` 原生支持的 SVG 要素（`rect`、`circle`、`line`、`path`、`text`、`marker`、`rgba`、`opacity`）；
  - 严禁 `<script>`、外部字体或非 `www.w3.org` 的外链 URL；
  - 单文件不超过 `512 KB`。
- `overview.json`（可选）：声明式结构化 Overview 资产，用于在桌面端呈现双模式交互演示与架构图解：
  - 所有面向用户的文本字段均支持纯字符串或 `{ "zh": "...", "en": "..." }`（按界面语言回退）；
  - `summary`：顶部一句话摘要；
  - `interactive`：交互演示，支持 `kind: "flow"`（节点 `nodes`、连线 `edges`、步骤 `steps`）与 `kind: "walkthrough"`（分步演练 `steps`），每个步骤可附带 `preview`（`chat` / `board` / `doc` / `terminal`）预览面板，还可挂载 `sandbox`（`choice` / `actions`）交互沙盒；
  - `architecture`：可选 `title`、`caption` 与 `mermaid` 源码，由桌面端渲染为架构图解；
  - `highlights`：2–4 张要点卡片（`kicker`、`title`、`description`）；
  - 网关解析时严格校验枚举与字段类型，缺省文件、损坏 JSON 或非法字段会自动忽略且不阻塞扩展详情加载。
- `piggy.extension.json`（可选）：仅当扩展提供设置页可调配置项时声明；无配置项的扩展详情页直接展示 Overview。

## 目录结构示例

```text
src/<name>/
├── index.ts              # 扩展入口（只用 Pi 公开 Extension API）
├── README.md             # 中文功能说明（必须引用 ./diagram.svg，支持 mermaid 与 <details>）
├── README.en.md          # 英文功能说明（必须引用 ./diagram.svg，支持 mermaid 与 <details>）
├── diagram.svg           # 功能介绍示例 SVG（支持明暗 <style> 变量，禁 <script> 与外链）
├── overview.json         # 可选：声明式交互演示与架构图解
└── piggy.extension.json  # 可选：设置项 schema
```
