# 代码地图

由 `scripts/codemap.mjs` 生成。先按场景找入口，找不到再查目录；具体文件用搜索定位。目录增删后跑 `pnpm codemap`。

## 按场景定位

| 场景 | 关键路径 |
| --- | --- |
| 提问板 / `ask_user_question` | `packages/protocol/src/extension-ui.ts` → `packages/extensions/src/ask/` → `packages/gateway/src/domains/session/ask-answers.ts` → `apps/desktop/nativeui/session/ask_record.go`、`board/`、`transcript/ask_record.go` |
| 子代理 | `packages/protocol/src/subagent.ts` → `packages/extensions/src/subagent/` → `packages/gateway/src/server/subagents.ts`、`app/subagent-session.ts`、`domains/session/subagent-meta.ts` → `apps/desktop/nativeui/session/hub_subagents.go`、`subagent_tool.go`、`board/subagents.go`、`transcript/subagent_card.go` |
| 跨会话通信（A2A） | `packages/protocol/src/a2a.ts` → `packages/extensions/src/agent-to-agent/` → `packages/gateway/src/server/a2a.ts`、`store/session-inbox.ts`、`domains/session/agent-notes.ts` → `apps/desktop/nativeui/session/a2a_tool.go`、`transcript/peer_card.go` |
| 调度器 / 任务账本 / 待处理条 | `packages/protocol/src/dispatcher.ts` → `packages/extensions/src/dispatcher/` → `packages/gateway/src/server/dispatcher.ts`、`store/dispatch-ledger.ts`、`domains/session/dispatcher-meta.ts`、`domains/workspace/worktree-merge.ts` → `apps/desktop/nativeui/gateway/dispatch.go`、`session/hub_dispatcher.go`、`session/dispatch_tool.go`、`board/attention.go`、`sidebar/dispatcher.go`、`header/access.go`、`transcript/dispatch_card.go` |
| 每日笔记 / 批注 | `packages/protocol/src/daily.ts` → `packages/extensions/src/daily-notes/` → `packages/gateway/src/store/daily-notes.ts`、`store/daily-markdown.ts`、`server/daily.ts` → `apps/desktop/nativeui/gateway/daily.go`、`session/hub_daily.go`、`session/daily_tool.go`、`dailynotes/`、`sidebar/daily.go`、`transcript/daily_card.go` |
| 对话流界面（GenUI）/ `render_ui`、`ask_with_ui` | `packages/protocol/src/genui.ts` → `packages/extensions/src/genui/` → `packages/gateway/src/domains/session/genui-reply.ts` → `apps/desktop/nativeui/gateway/genui.go`、`session/genui.go`、`transcript/genui_card.go`、`transcript/genui/` |
| 下一句建议 | `packages/protocol/src/suggestion.ts` → `packages/extensions/src/prompt-suggestion/` → `packages/gateway/src/domains/session/prompt-suggestion.ts` → `apps/desktop/nativeui/composer/suggestion.go` |
| 会话画板 | `apps/board-ui/src/`（改完跑 `pnpm --filter @piggy/board-ui build`）→ `packages/protocol/src/board.ts` → `packages/extensions/src/board/` → `packages/gateway/src/store/session-boards.ts`、`store/board-skeleton.ts`、`store/board-geometry.ts`、`server/boards.ts` → `apps/desktop/nativeui/gateway/board.go`、`boardpanel/`、`board_panel.go`、`session/board_tool.go`、`transcript/board_card.go`、`transcript/mermaid.go` |
| 用量统计 / 本地账本 | `packages/protocol/src/usage.ts` → `packages/gateway/src/domains/usage/`、`server/usage.ts` → `apps/desktop/nativeui/gateway/usage.go`、`usage/` |
| 模型工具 / 生图 / 分类 | `packages/protocol/src/model-tools.ts` → `packages/extensions/src/model-tools/` → `packages/gateway/src/server/model-tools.ts`、`app/session-tools.ts` → `apps/desktop/nativeui/session/model_tool.go`、`transcript/model_card.go`、`transcript/thumbs.go`、`kit/images.go` |
| 工作区占用 / 只读会话 / 托管 worktree | `packages/protocol/src/workspace.ts` → `packages/gateway/src/domains/workspace/`、`app/workspace-service.ts`、`app/session-tools.ts`、`domains/session/session-access.ts` |
| 输入卡 / 附件 / 队列 / 草稿 | `apps/desktop/nativeui/composer/`、`session/composer_store*.go`、`composer/queue_tray*.go`、`session/hub_queue*.go` → `packages/gateway/src/domains/session/message-queue.ts`、`attachments.ts` |
| 对话流 / 流式时间线 / Markdown | `apps/desktop/nativeui/session/timeline*.go`、`transcript/`、`theme/markdown.go` → `packages/gateway/src/domains/session/transcript*.ts`、`session-runtime.ts` |
| 设置页 / 偏好 / 快捷键 / 重置 | `apps/desktop/nativeui/settings/`（`app/`、`providers/`、`mcp/`、`extensions/`、`shared/`）→ `packages/gateway/src/server/agent-config.ts`、`store/` |
| 通用控件 / 通知 / 主题 / 文案 | `apps/desktop/nativeui/kit/`、`theme/`、`locales/`（改 JSON 后跑 `mygo generate`） |
| 工作区文件 / Git / 终端 / 浏览器 | `apps/desktop/nativeui/workspace/`、`terminalpanel/`、`browserpanel/` → `packages/gateway/src/domains/workspace/`、`server/fs-routes.ts`、`packages/environment/src/` |
| 扩展 / 技能 / 提示词 / MCP | `packages/extensions/src/*` → `packages/gateway/src/domains/extensions/` → `apps/desktop/nativeui/settings/extensions/`、`settings/mcp/` |
| 协议契约 / 前后端通信 | `packages/protocol/src/` → `packages/gateway/src/server/router.ts`、`websocket.ts` → `apps/desktop/nativeui/gateway/` |
| 测试 / 场景预览 / 性能基准 | `scripts/check/`、`scripts/e2e-native/`（`pnpm test:e2e`）、`scripts/bench-native/`（`pnpm bench`）、`apps/desktop/cmd/designlab/`（`pnpm designlab`） |
| 官网落地页 / 发版 / 下载镜像 | `apps/web/src/`、`infra/dl-proxy/`、`scripts/release-*.mjs`、`scripts/publish-win.mjs`、`scripts/sync-r2.mjs`、`.github/workflows/` |

## 原生桌面端

| 目录 | 职责 |
| --- | --- |
| `apps/desktop/` | 入口：单实例锁、窗口与网关生命周期 |
| `apps/desktop/internal/platform/` | 平台适配：构建标签、图标、进程与资源采样 |
| `apps/desktop/internal/runtime/` | 本机 Node/Pi 预检、网关子进程启停与自动更新 |
| `apps/desktop/locales/` | 中英文案源与生成的 `catalog_gen.go` |
| `apps/desktop/resources/` | 应用图标与中英发布日志 |
| `apps/desktop/cmd/` | `designlab/` UI 场景调试器（内存假网关）、`genappicon/` 图标生成 |
| `apps/desktop/nativeui/` | L4 编排壳：窗口框架、主区与面板切换、快捷键、更新与接线 |
| `apps/desktop/nativeui/gateway/` | L1 网关 HTTP/WS 客户端、协议 DTO 与宿主 RPC 端口 |
| `apps/desktop/nativeui/theme/` | L1 设计令牌、调色板、Markdown 主题、字体与图标资产 |
| `apps/desktop/nativeui/kit/` | L2 零网络零业务通用控件：按钮、弹框、通知栈、命令面板、图片 |
| `apps/desktop/nativeui/session/` | L2 会话中枢 Hub、时间线与流式归并、待发队列、草稿与偏好状态 |
| `apps/desktop/nativeui/sidebar/` | 侧边栏：项目分组、会话列表、排序、菜单与搜索面板 |
| `apps/desktop/nativeui/header/` | 主区顶栏标题与视图切换 |
| `apps/desktop/nativeui/transcript/` | 对话流：消息卡片、工具调用、问答记录、代码块与灯箱 |
| `apps/desktop/nativeui/transcript/genui/` | 生成式界面卡片：组件渲染注册表与各组件渲染器 |
| `apps/desktop/nativeui/composer/` | 输入卡：附件、粘贴、暂存、排队托盘、模型强度与下一句建议 |
| `apps/desktop/nativeui/board/` | 输入卡上方浮板：提问板、子代理条、扩展交互与横幅通知（不是画板） |
| `apps/desktop/nativeui/boardpanel/` | 会话画板面板：WebView 生命周期、页面桥与导出；`assets/` 是构建产物，不手改 |
| `apps/desktop/nativeui/dailynotes/` | 每日笔记：富文本编辑、段落合并、自动保存、历史与批注 |
| `apps/desktop/nativeui/workspace/` | 文件树与 Git 变更视图 |
| `apps/desktop/nativeui/terminalpanel/` | 内嵌终端 |
| `apps/desktop/nativeui/browserpanel/` | 内嵌浏览器 |
| `apps/desktop/nativeui/sessiontree/` | 会话树：筛选、搜索与切换分支 |
| `apps/desktop/nativeui/contextview/` | 上下文用量环、引用条与预览窗口 |
| `apps/desktop/nativeui/usage/` | 用量统计弹窗 |
| `apps/desktop/nativeui/notices/` | 右上角通知、会话提醒与系统通知 |
| `apps/desktop/nativeui/onboarding/` | 首次启动引导 |
| `apps/desktop/nativeui/settings/` | 设置页：`app/` 常规与外观、`providers/` 模型、`mcp/`、`extensions/` 扩展技能提示词、`shared/` 公共表单 |
| `apps/desktop/nativeui/changelog/` | 更新日志弹窗 |
| `apps/desktop/nativeui/splash/` | 启动页 |
| `apps/desktop/nativeui/telemetry/` | 顶栏资源与界面延迟采样（只在本机） |

## 网关后端

| 目录 | 职责 |
| --- | --- |
| `packages/gateway/src/` | 进程入口与桌面端启动封装 |
| `packages/gateway/src/server/` | HTTP 路由、WebSocket 推送、文件与搜索接口、扩展能力调用 |
| `packages/gateway/src/app/` | 应用层服务编排 |
| `packages/gateway/src/domains/session/` | 会话运行时、队列、问答、附件、磁盘扫描、分页与监视 |
| `packages/gateway/src/domains/extensions/` | 扩展、技能、提示词与 MCP 的加载、开关与探测 |
| `packages/gateway/src/domains/providers/` | 提供商与模型元数据、登录鉴权 |
| `packages/gateway/src/domains/workspace/` | 授权工作区、Git 状态、占用与隔离、托管 worktree 与合入 |
| `packages/gateway/src/domains/usage/` | 用量账本、增量扫描、计费与聚合 |
| `packages/gateway/src/store/` | 偏好、快捷键、归档、收件箱、调度账本、笔记与画板持久化 |
| `packages/gateway/src/infra/` | 控制通道、事件总线、Git diff、Pi 定位与按需加载 |
| `packages/gateway/src/auth/` | 浏览器会话 Cookie 鉴权 |
| `packages/gateway/src/core/` | 统一错误类与运行时类型 |

## 协议、环境与扩展

| 目录 | 职责 |
| --- | --- |
| `packages/protocol/src/` | 前后端共享的 HTTP/WS 协议与扩展契约 |
| `packages/environment/src/` | 本地文件系统、工作区搜索与默认数据目录 |
| `packages/extensions/src/` | 内置扩展，每个子目录一个，行为见各自 README；根下是共用的契约调用 |
| `apps/board-ui/src/` | Excalidraw 画板页：场景合并、保存桥、截图与 Mermaid 转换 |

## 官网、脚本与配置

| 目录 | 职责 |
| --- | --- |
| `apps/web/` | Astro 官网；文案与下载链接在 `src/data/content.ts` |
| `infra/dl-proxy/` | 国内安装包镜像代理 |
| `scripts/` | 构建、开发、发版、图标同步、worktree 与 Pi 兼容测试 |
| `scripts/check/` | `pnpm check` 流水线、仓库规则、CI 门禁与 pre-push |
| `scripts/e2e-native/` | 原生端到端测试 |
| `scripts/bench-native/` | 帧率与体感基准 |
| `docs/` | 产品定位、架构约束、视觉规范与本索引 |
| `.github/` | CI、官网与下载代理同步 |
| `.husky/` | pre-commit 与 pre-push 钩子 |
