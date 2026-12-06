# Product

## Platform

desktop (native Go + mygo GPU UI)

## Users

- **主要用户**：自己日常用 Pi agent 的开发者。一天里反复开、切、并行跑多个会话，最在意切换成本、长会话的阅读手感、以及不丢会话。
- **熟悉终端的开发者**：已经把 `pi` 当日常工具，要 GUI 补的是多会话管理、diff 与审批、可读性，不是包一层命令行。
- **非终端用户**：不熟命令行，靠这个界面完成全部 agent 交付工作；首次启动、空状态、出错恢复必须自己走通。

## Product Purpose

本机的 Pi agent 原生图形工作台。把已有会话、项目目录、模型连接和扩展能力聚到一个窗口里，让人并行推进多件事，并随时看清每个会话在做什么。成功的样子是：切会话比开终端快，长会话读得下去，跑着的活儿不会因为没有可见状态而丢掉。

## Positioning

轻量、高性能的纯桌面多会话并行工作台，完全继承本机已有的 pi 会话，界面采用 `mygo/ui` 原生 GPU 渲染，后端通过 `@pig/gateway` 直连本机 Pi agent SDK。它不重新实现 agent，也不内置工具集：把 Pi 的能力原样接到界面上，额外只做编排与会话管理。

## Operating Context

- 纯桌面端。Go + `mygo/ui` 原生 GPU 窗口（Windows Direct3D 11、macOS Metal、Linux OpenGL），不启动 WebView，也不提供浏览器自托管模式。
- 所有状态留在本机：会话、`~/.pi/agent/auth.json` 凭据、`models.json`、skills 与 extensions 与 pi CLI 共用，换到 GUI 不用重新配置。
- 原生前端经 `@pig/gateway` 回环接口连 Pi agent，不走云端。
- 按工作目录把会话分成项目，跨项目来回切是常态。

## Constraints

- 界面拿不到的事实先补 `@pig/protocol` 与 gateway，不在前端造数据。

## Brand Commitments

- 名称 `pig`，MIT 许可。

## Product Principles

1. 会话是本机资产。界面读取、编排、呈现它，不搬走也不另存一份。
2. 并行优先。多个会话同时跑是常态，每个会话的状态必须一眼可辨。
3. 不内置工具。能力来自 Extension API，界面不加自己的工具层。
4. 长会话要读得下去。流式输出、长列表和滚动的手感优先于装饰。
5. 陌生人也能走通。不要求用户懂终端，空状态和出错路径要自己解释清楚。
