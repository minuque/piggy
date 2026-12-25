# 代码地图

全仓目录与文件轻索引，由 `scripts/codemap.mjs` 生成并由 `pnpm check` 校验同步。目录或文件增删后运行 `pnpm codemap` 更新。

架构取舍与测试准入见 [`docs/CODEBASE.md`](CODEBASE.md)；桌面视觉规范见 [`docs/DESIGN.md`](DESIGN.md)。

## 高频改动定位

| 场景 | 关键路径 |
| --- | --- |
| 提问板 / `ask_user_question` | `packages/protocol/src/extension-ui.ts` → `packages/extensions/src/ask/` → `packages/gateway/src/domains/session/ask-answers.ts` → `apps/desktop/nativeui/session/ask_record.go`、`board/`、`transcript/ask_record.go` |
| 对话流界面（GenUI）/ `render_ui`、`ask_with_ui` | `packages/protocol/src/genui.ts` → `packages/extensions/src/genui/`（组件注册表 `registry.ts`、`components/`）→ `packages/gateway/src/domains/session/genui-reply.ts`、`session-runtime.ts`、`turn-state.ts`、`disk-transcripts.ts` → `apps/desktop/nativeui/gateway/genui.go`、`session/genui.go`、`transcript/genui_card.go`、`transcript/genui/`、`cmd/designlab/genui.go` |
| 子代理 | `packages/protocol/src/subagent.ts` → `packages/extensions/src/subagent/` → `packages/gateway/src/server/subagents.ts`、`app/subagent-session.ts`、`domains/session/subagent-meta.ts` → `apps/desktop/nativeui/session/hub_subagents.go`、`subagent_tool.go`、`board/subagents.go`、`transcript/subagent_card.go` |
| 跨会话通信（A2A） | `packages/protocol/src/a2a.ts` → `packages/extensions/src/agent-to-agent/` → `packages/gateway/src/server/a2a.ts`、`store/session-inbox.ts`、`domains/session/agent-notes.ts` → `apps/desktop/nativeui/session/a2a_tool.go`、`transcript/peer_card.go` |
| 调度器 / 任务账本 / 待处理条 | `packages/protocol/src/dispatcher.ts` → `packages/extensions/src/dispatcher/` → `packages/gateway/src/server/dispatcher.ts`、`store/dispatch-ledger.ts`、`domains/session/dispatcher-meta.ts`、`domains/workspace/worktree-merge.ts` → `apps/desktop/nativeui/gateway/dispatch.go`、`session/hub_dispatcher.go`、`session/dispatch_tool.go`、`board/attention.go`、`sidebar/dispatcher.go`、`header/access.go`、`transcript/dispatch_card.go` |
| 每日笔记 / 批注 | `packages/protocol/src/daily.ts` → `packages/extensions/src/daily-notes/` → `packages/gateway/src/store/daily-notes.ts`、`store/daily-markdown.ts`、`server/daily.ts` → `apps/desktop/nativeui/gateway/daily.go`、`session/hub_daily.go`、`session/daily_tool.go`、`dailynotes/`、`sidebar/daily.go`、`transcript/daily_card.go` |
| 会话画板 | `apps/board-ui/src/`（改完跑 `pnpm --filter @piggy/board-ui build`）→ `packages/protocol/src/board.ts` → `packages/extensions/src/board/` → `packages/gateway/src/store/session-boards.ts`、`store/board-skeleton.ts`、`store/board-geometry.ts`、`server/boards.ts` → `apps/desktop/nativeui/gateway/board.go`、`boardpanel/`、`board_panel.go`、`session/board_tool.go`、`transcript/board_card.go`、`transcript/mermaid.go` |
| 用量统计 / 本地账本 | `packages/protocol/src/usage.ts` → `packages/gateway/src/domains/usage/`、`server/usage.ts` → `apps/desktop/nativeui/gateway/usage.go`、`usage/` |
| 模型工具 / 生图 / 分类 | `packages/protocol/src/model-tools.ts` → `packages/extensions/src/model-tools/` → `packages/gateway/src/server/model-tools.ts`、`app/session-tools.ts` → `apps/desktop/nativeui/session/model_tool.go`、`transcript/model_card.go`、`transcript/thumbs.go`、`kit/images.go` |
| 工作区占用 / 只读会话 / 托管 worktree | `packages/protocol/src/workspace.ts` → `packages/gateway/src/domains/workspace/`、`app/workspace-service.ts`、`app/session-tools.ts`、`domains/session/session-access.ts` |
| 输入卡 / 附件 / 队列 / 草稿 | `apps/desktop/nativeui/composer/`、`session/composer_store*.go`、`session/hub_queue*.go`、`transcript/queued.go` → `packages/gateway/src/domains/session/message-queue.ts`、`attachments.ts` |
| 对话流 / 流式时间线 / Markdown | `apps/desktop/nativeui/session/timeline*.go`、`transcript/`、`theme/markdown.go` → `packages/gateway/src/domains/session/transcript*.ts`、`session-runtime.ts` |
| 设置页 / 偏好 / 快捷键 / 重置 | `apps/desktop/nativeui/settings/`（`app/`、`providers/`、`mcp/`、`extensions/`、`shared/`）→ `packages/gateway/src/server/agent-config.ts`、`store/` |
| 通用控件 / 通知 / 主题 / 文案 | `apps/desktop/nativeui/kit/`、`theme/`、`locales/`（改 JSON 后跑 `mygo generate`） |
| 工作区文件 / Git / 终端 / 浏览器 | `apps/desktop/nativeui/workspace/`、`terminalpanel/`、`browserpanel/` → `packages/gateway/src/domains/workspace/`、`server/fs-routes.ts`、`packages/environment/src/` |
| 扩展 / 技能 / 提示词 / MCP | `packages/extensions/src/*` → `packages/gateway/src/domains/extensions/` → `apps/desktop/nativeui/settings/extensions/`、`settings/mcp/` |
| 协议契约 / 前后端通信 | `packages/protocol/src/` → `packages/gateway/src/server/router.ts`、`websocket.ts` → `apps/desktop/nativeui/gateway/` |
| 测试 / 场景预览 / 性能基准 | `scripts/check/`、`scripts/e2e-native/`（`pnpm test:e2e`）、`scripts/bench-native/`（`pnpm bench`）、`apps/desktop/cmd/designlab/`（`pnpm designlab`） |
| 官网落地页 / 发版 / 下载镜像 | `apps/web/src/`、`infra/dl-proxy/`、`scripts/release-*.mjs`、`scripts/publish-win.mjs`、`scripts/sync-r2.mjs`、`.github/workflows/` |

## 原生桌面端（apps/desktop）

| 目录 | 职责 | 文件 |
| --- | --- | --- |
| `apps/desktop/` | 桌面端入口（单实例锁、窗口与网关生命周期）与模块配置 | `gateway.go`、`go.mod`、`go.sum`、`main.go`、`mygo.json`、`package.json`（+1 测试） |
| `apps/desktop/internal/platform/` | 平台适配：e2e/bench/release 构建标签、图标、进程与资源采样 | `automation_bench.go`、`automation_e2e.go`、`automation_release.go`、`icon.go`、`icon_other.go`、`icon_windows.go`、`local_dial_other.go`、`local_dial_windows.go`、`pprof.go`、`proc_other.go`、`proc_windows.go`、`procstats.go`、`procstats_other.go`、`procstats_windows.go`（+1 测试） |
| `apps/desktop/internal/runtime/` | 本机 Node/Pi 预检、网关子进程启停与自动更新器 | `gateway.go`、`gateway_control.go`、`installer.go`、`pi_updater.go`、`runtime.go`、`updater.go`（+3 测试） |
| `apps/desktop/locales/` | mygo 中英文案源目录与生成的 catalog_gen.go | `catalog_gen.go`、`en.json`、`zh-Hans.json` |
| `apps/desktop/resources/` | 内嵌应用图标与中英发布日志（CHANGELOG） | `CHANGELOG.en.md`、`CHANGELOG.md`、`changelog.go`、`icon.go`、`icon.png`、`icon.svg` |
| `apps/desktop/cmd/designlab/` | 独立 UI 场景调试器（pnpm designlab，内存假网关） | `attachments.go`、`automation_e2e.go`、`board.go`、`client.go`、`component_gallery.go`、`context_fixtures.go`、`daily.go`、`dispatch.go`、`empty_gallery.go`、`fixtures.go`、`gallery.go`、`genui.go`、`main.go`、`model_tools.go`、`onboarding.go`、`settings_fixtures.go`、`settings_routes.go`、`stream.go`、`token_gallery.go`、`tree.go`、`usage.go`（+1 测试） |
| `apps/desktop/cmd/genappicon/` | 应用图标生成工具 | `main.go` |
| `apps/desktop/nativeui/` `L4` | 顶层编排壳：窗口框架、主区与面板切换、快捷键、更新与模块接线 | `actions.go`、`aliases.go`、`app.go`、`board_panel.go`、`composer_bridge.go`、`frame.go`、`home_view.go`、`keymap.go`、`main_view.go`、`panels.go`、`startup.go`、`ui_queue.go`、`updates.go`、`wiring.go`（+18 测试） |
| `apps/desktop/nativeui/gateway/` `L1` | 网关 HTTP/WS 客户端、协议 DTO 与宿主 RPC 端口 | `board.go`、`client.go`、`client_http.go`、`client_ws_commands.go`、`context_usage.go`、`daily.go`、`dispatch.go`、`genui.go`、`git_totals.go`、`host_rpc.go`、`ports.go`、`protocol.go`、`server_event.go`、`settings_dto.go`、`usage.go`（+1 测试） |
| `apps/desktop/nativeui/theme/` `L1` | 设计令牌、调色板、字体、Markdown 主题、图标与本机状态路径 | `data_url.go`、`diagram.go`、`duotone.go`、`editor.go`、`fileicons.go`、`fonts.go`、`glass.go`、`icon_cache.go`、`icons.go`、`kubai.go`、`kubai_motion.go`、`kubai_path.go`、`markdown.go`、`override_cache.go`、`palette.go`、`project_icons.go`、`raised.go`、`shortcut_tip.go`、`statefile.go`、`static_icons.go`、`tokens.go`、`vendors.go`、`wireframe.go`（+7 测试） |
| `apps/desktop/nativeui/theme/fonts/` `L1` | 内置 Geist 字体与许可证 | 4 个资产文件 |
| `apps/desktop/nativeui/theme/icons/` `L1` | 内置 UI SVG 图标资产 | 72 个资产文件 |
| `apps/desktop/nativeui/theme/fileicons/` `L1` | 文件类型 SVG 图标资产 | 55 个资产文件 |
| `apps/desktop/nativeui/theme/vendors/` `L1` | 模型厂商 SVG 图标资产 | 35 个资产文件 |
| `apps/desktop/nativeui/kit/` `L2` | 零网络零业务通用控件（按钮、弹框、通知栈、命令面板、图片） | `badge.go`、`buttons.go`、`command_palette.go`、`confirm.go`、`diff_chip.go`、`drop.go`、`empty_state.go`、`errors.go`、`images.go`、`keys.go`、`menu.go`、`mermaid.go`、`middle_text.go`、`motion.go`、`no_results.go`、`note_editor.go`、`notice_banner.go`、`number_text.go`、`panel_tabs.go`、`popover_list.go`、`roll_text.go`、`skeleton.go`、`square_button.go`、`state_icon.go`、`status_action.go`、`toast.go`、`window.go`（+9 测试） |
| `apps/desktop/nativeui/session/` `L2` | 会话中枢 Hub、时间线与流式归并、待发队列、草稿与偏好状态 | `a2a_tool.go`、`ask_record.go`、`board.go`、`board_tool.go`、`bucket.go`、`bucket_lru.go`、`composer_store.go`、`composer_store_state.go`、`context_link.go`、`daily_tool.go`、`dispatch_tool.go`、`draft_chip.go`、`error_text.go`、`extension_ui.go`、`genui.go`、`hub.go`、`hub_actions.go`、`hub_ask.go`、`hub_attachments.go`、`hub_buckets.go`、`hub_composer.go`、`hub_daily.go`、`hub_delete.go`、`hub_dispatcher.go`、`hub_external.go`、`hub_genui.go`、`hub_queries.go`、`hub_queue.go`、`hub_queue_edit.go`、`hub_reattach.go`、`hub_running.go`、`hub_shell.go`、`hub_sidebar.go`、`hub_state.go`、`hub_subagents.go`、`hub_sync.go`、`hub_tree.go`、`keybindings.go`、`model_tool.go`、`preferences.go`、`reply_quote.go`、`retry.go`、`send_request.go`、`subagent_tool.go`、`terminal_tool.go`、`timeline.go`、`timeline_cache.go`、`timeline_events.go`、`timeline_helpers.go`、`transcript.go`、`user_context.go`、`user_message.go`、`work_items.go`（+32 测试） |
| `apps/desktop/nativeui/sessiontree/` `L3` | 会话树面板：按类型筛选、搜索与切换分支 | `model.go`、`state.go`、`view.go`（+2 测试） |
| `apps/desktop/nativeui/sidebar/` `L3` | 侧边栏：项目分组、会话列表、排序、菜单、标题闪烁与搜索面板 | `children.go`、`clip.go`、`daily.go`、`dispatcher.go`、`drop.go`、`menus.go`、`nav_entry.go`、`palette.go`、`reorder.go`、`rows.go`、`sections.go`、`shelves.go`、`state.go`、`title_flash.go`、`view.go`（+4 测试） |
| `apps/desktop/nativeui/transcript/` `L3` | 主对话流：消息卡片、工具调用、问答、队列行、代码块与灯箱 | `ask_record.go`、`board_card.go`、`code_card.go`、`daily_card.go`、`dispatch_card.go`、`events.go`、`ext_card.go`、`file_link.go`、`gen_images.go`、`genui_card.go`、`image_cache.go`、`lightbox.go`、`lightbox_controls.go`、`mermaid.go`、`minimap.go`、`model_card.go`、`notes.go`、`pane.go`、`peer_card.go`、`quote_source.go`、`reveal.go`、`row_gap.go`、`scroll.go`、`shell.go`、`slot_update.go`、`state.go`、`status.go`、`subagent_card.go`、`task_boxes.go`、`task_preview.go`、`task_refs.go`、`tasks.go`、`terminal_card.go`、`thumbs.go`、`tool_card.go`、`tool_live.go`、`tool_step.go`、`tools.go`、`user_markdown.go`、`user_message.go`、`view.go`（+18 测试） |
| `apps/desktop/nativeui/transcript/genui/` `L3` | 生成式界面卡片：组件渲染注册表、卡片外本地状态与图表、表格、媒体、布局渲染器 | `card.go`、`chart.go`、`choice.go`、`context.go`、`form.go`、`group.go`、`image.go`、`input.go`、`pie.go`、`placeholder.go`、`plan.go`、`plot.go`、`registry.go`、`row.go`、`stat.go`、`store.go`、`table.go`、`tabs.go`、`text.go`（+2 测试） |
| `apps/desktop/nativeui/composer/` `L3` | 底部输入卡：附件、粘贴/剪贴板、暂存、模型强度切换与防误触 | `attachments.go`、`card.go`、`clipboard.go`、`clipboard_e2e.go`、`drop.go`、`footer.go`、`menu.go`、`menu_state.go`、`model_effort.go`、`model_panel.go`、`model_source.go`、`paste.go`、`queue_tray.go`、`queue_tray_state.go`、`quote.go`、`replying.go`、`shell.go`、`stash.go`、`state.go`、`typing_guard.go`、`view.go`（+4 测试） |
| `apps/desktop/nativeui/board/` `L3` | 输入卡上方浮板：提问板、子代理条、扩展交互弹窗与横幅通知 | `attention.go`、`banner.go`、`ext_view.go`、`genui_hint.go`、`notices.go`、`select_view.go`、`state.go`、`subagents.go`、`view.go`、`work_bar.go`（+5 测试） |
| `apps/desktop/nativeui/contextview/` `L3` | 上下文用量环、引用条、工具文档与预览窗口 | `bar.go`、`preview.go`、`preview_detail.go`、`preview_empty.go`、`preview_model.go`、`state.go`、`tool_doc.go`、`usage_motion.go`、`window.go`（+3 测试） |
| `apps/desktop/nativeui/usage/` `L3` | 全局用量统计弹窗：KPI、趋势堆叠柱图、12 周热力图与模型/项目/会话下钻 | `breakdown.go`、`charts.go`、`dialog.go`、`filters.go`、`format.go`、`heatmap.go`、`pricing_dialog.go`、`quotas.go`、`state.go`（+1 测试） |
| `apps/desktop/nativeui/workspace/` `L3` | 主区文件树与 Git 变更视图 | `empty.go`、`files_state.go`、`files_view.go`、`git_files.go`、`git_view.go`、`state.go`、`tree_model.go`、`view.go`（+3 测试） |
| `apps/desktop/nativeui/terminalpanel/` `L3` | 内嵌终端面板状态、主题与 RPC | `interrupt_other.go`、`interrupt_windows.go`、`keys.go`、`output.go`、`ports.go`、`retained.go`、`rpc.go`、`state.go`、`theme.go`、`view.go`、`wait.go`（+8 测试） |
| `apps/desktop/nativeui/browserpanel/` `L3` | 内嵌浏览器标签页、脚本、挂起与 RPC | `rpc.go`、`scripts.go`、`state.go`、`suspend.go`、`tabs.go`、`view.go`（+1 测试） |
| `apps/desktop/nativeui/boardpanel/` `L3` | 会话画板面板：唯一 WebView 的创建与休眠、页面桥、宿主 RPC、引用与导出 | `actions.go`、`bridge.go`、`page.go`、`rpc.go`、`state.go`、`view.go`（+2 测试） |
| `apps/desktop/nativeui/boardpanel/assets/` `L3` | 画板前端的构建产物，由 `apps/board-ui/build.mjs` 生成，不手改 | 337 个资产文件 |
| `apps/desktop/nativeui/dailynotes/` `L3` | 每日笔记面板：富文本编辑、段落级合并、自动保存、历史与批注 | `comments_view.go`、`diff.go`、`dispatch.go`、`focus.go`、`history.go`、`layout.go`、`link_editor.go`、`links.go`、`merge.go`、`remark.go`、`source.go`、`state.go`、`view.go`（+3 测试） |
| `apps/desktop/nativeui/header/` `L3` | 主区顶栏标题与视图切换按钮 | `access.go`、`header.go`、`view_switch.go` |
| `apps/desktop/nativeui/notices/` `L3` | 右上角通知、会话事件提醒与系统通知 | `notices.go`、`sound.go`（+1 测试） |
| `apps/desktop/nativeui/changelog/` `L3` | 更新日志弹窗 | `changelog.go` |
| `apps/desktop/nativeui/splash/` `L3` | 启动页 | `splash.go` |
| `apps/desktop/nativeui/telemetry/` `L3` | 顶栏资源与界面延迟采样 | `telemetry.go`（+1 测试） |
| `apps/desktop/nativeui/onboarding/` `L3` | 首次启动引导：小猪探头场景、环境、模型与项目三步 | `models.go`、`pig.go`、`providers.go`、`state.go`、`steps.go`、`view.go` |
| `apps/desktop/nativeui/settings/` `L3` | 设置页壳、状态与子页签模块注册 | `aliases.go`、`page.go`、`state.go`、`tab_modules.go`（+1 测试） |
| `apps/desktop/nativeui/settings/shared/` `L3` | 设置页公共表单、文档阅读器、作用域栏与 Pi 更新辅助 | `doc_reader.go`、`form.go`、`host.go`、`module.go`、`motion.go`、`pi_update.go`、`scope_bar.go`、`types.go`、`ui.go`（+2 测试） |
| `apps/desktop/nativeui/settings/app/` `L3` | 常规、外观、通知、快捷键、项目、Pi 高级与重置默认页 | `about.go`、`aliases.go`、`appearance.go`、`general.go`、`keybindings.go`、`module.go`、`notifications.go`、`pi_advanced.go`、`pi_update_view.go`、`projects.go`、`reset.go`、`state.go`（+3 测试） |
| `apps/desktop/nativeui/settings/providers/` `L3` | 模型提供商列表、自定义配置、模型与参数设置 | `module.go`、`providers.go`、`providers_actions.go`、`providers_custom.go`、`providers_detail.go`、`providers_models.go`、`providers_params.go`、`providers_state.go`（+2 测试） |
| `apps/desktop/nativeui/settings/mcp/` `L3` | MCP 服务配置与表单操作 | `mcp.go`、`mcp_actions.go`、`mcp_detail.go`、`mcp_forms.go`、`mcp_state.go`、`module.go` |
| `apps/desktop/nativeui/settings/extensions/` `L3` | 扩展、技能（skills）与提示词（prompts）设置 | `extensions.go`、`extensions_detail.go`、`extensions_state.go`、`module.go`、`overview.go`、`overview_arch.go`、`overview_flow.go`、`overview_md.go`、`overview_walkthrough.go`、`prompts.go`、`prompts_state.go`、`skills.go`、`skills_state.go`、`state.go`（+6 测试） |

## 画板前端（apps/board-ui）

| 目录 | 职责 | 文件 |
| --- | --- | --- |
| `apps/board-ui/` | Excalidraw 画板页包配置与 esbuild 打包脚本 | `build.mjs`、`package.json`、`tsconfig.json` |
| `apps/board-ui/src/` | 画板页：场景加载与三方合并、保存桥、网格截图、Mermaid 转换 | `bridge.ts`、`env.ts`、`export.ts`、`index.html`、`main.css`、`main.tsx`、`merge.ts`、`mermaid.ts`、`scene.ts`、`styles.d.ts`、`sync.ts` |

## 网关后端（packages/gateway）

| 目录 | 职责 | 文件 |
| --- | --- | --- |
| `packages/gateway/` | 网关包配置 | `package.json`、`tsconfig.json`、`vitest.config.ts` |
| `packages/gateway/src/` | 网关进程入口与桌面端启动封装 | `desktop-entry.ts`、`index.ts` |
| `packages/gateway/src/app/` | 应用层服务编排 | `service-support.ts`、`service.ts`、`session-tools.ts`、`subagent-session.ts`、`workspace-service.ts` |
| `packages/gateway/src/auth/` | 浏览器会话 HMAC Cookie 鉴权 | `browser-session.ts` |
| `packages/gateway/src/core/` | 网关统一错误类与运行时类型 | `runtime-types.ts` |
| `packages/gateway/src/domains/session/` | 会话运行时、队列、问答、附件、磁盘扫描、分页与监视 | `agent-notes.ts`、`ask-answers.ts`、`attachments.ts`、`branch-view.ts`、`context-history.ts`、`context-meta.ts`、`context-usage.ts`、`disk-transcripts.ts`、`dispatcher-meta.ts`、`entry-line.ts`、`extension-ui.ts`、`external-append.ts`、`genui-reply.ts`、`index.ts`、`item-convert.ts`、`message-queue.ts`、`piggy-ui-card.ts`、`progress-queue.ts`、`session-access.ts`、`session-card.ts`、`session-export.ts`、`session-index.ts`、`session-label.ts`、`session-runtime.ts`、`session-scan.ts`、`session-tree.ts`、`session-watcher.ts`、`subagent-meta.ts`、`transcript-builder.ts`、`transcript-page.ts`、`transcript-reader.ts`、`transcript.ts`、`turn-ownership.ts`、`turn-state.ts` |
| `packages/gateway/src/domains/extensions/` | 扩展/技能/提示词/MCP 配置加载、探测与命令注入 | `composer-commands.ts`、`extension-config.ts`、`extension-detail.ts`、`extension-overview.ts`、`extension-types.ts`、`index.ts`、`mcp-cli.ts`、`mcp-config-value.ts`、`mcp-config-write.ts`、`mcp-config.ts`、`mcp-probe.ts`、`pi-settings-patch.ts`、`pi-settings.ts`、`project-instructions.ts`、`prompts-config.ts`、`resource-loader.ts`、`resource-settings.ts`、`settings-file.ts`、`shell-tools.ts`、`skills-config.ts`、`user-extensions.ts`、`workspace-resources.ts` |
| `packages/gateway/src/domains/providers/` | 提供商/模型元数据、登录鉴权与视图投影 | `index.ts`、`model-metadata.ts`、`models-config.ts`、`provider-config.ts`、`provider-error.ts`、`provider-login.ts`、`provider-service.ts`、`provider-view.ts` |
| `packages/gateway/src/domains/workspace/` | 已授权工作区、Git 状态、占用与隔离策略、托管 worktree 与合入 | `authorized-workspaces.ts`、`index.ts`、`workspace-git-store.ts`、`workspace-git.ts`、`workspace-isolation.ts`、`workspace-occupancy.ts`、`worktree-manager.ts`、`worktree-merge.ts` |
| `packages/gateway/src/domains/usage/` | 用量统计派生 SQLite 账本、增量 JSONL 扫描、双轨计费与聚合 | `aggregate.ts`、`balance-expr.ts`、`column-table.ts`、`date-keys.ts`、`db.ts`、`file-memo.ts`、`index.ts`、`jsonl-reader.ts`、`ledger.ts`、`models-dev.ts`、`pricing-store.ts`、`pricing.ts`、`quota-adapters.ts`、`quota-parsers.ts`、`quotas.ts`、`scanner.ts`、`service.ts`、`session-entries.ts`、`types.ts`、`usage-index.ts`、`usage-tally.ts` |
| `packages/gateway/src/infra/` | 本机目录/Git diff/gitignore、Pi 定位与按需加载 | `control-channel.ts`、`directory.ts`、`event-bus.ts`、`git-diff.ts`、`git-ignore.ts`、`idle-exit.ts`、`jsonl-file.ts`、`pi-loader.ts`、`pi-locator.ts`、`piggy-file.ts` |
| `packages/gateway/src/server/` | HTTP 路由、WebSocket 推送、文件/搜索接口与宿主代理 | `a2a.ts`、`agent-config.ts`、`boards.ts`、`content-search.ts`、`context-calls.ts`、`daily.ts`、`dispatcher.ts`、`file-listings.ts`、`fs-routes.ts`、`gateway-broker.ts`、`host-broker.ts`、`host.ts`、`live-sessions.ts`、`model-tools.ts`、`platform.ts`、`prompt-routes.ts`、`provider-http.ts`、`providers.ts`、`request-ledger.ts`、`resolve-model.ts`、`router.ts`、`run-progress.ts`、`subagents.ts`、`usage.ts`、`websocket.ts` |
| `packages/gateway/src/store/` | 偏好、快捷键、归档会话、扩展白名单、调度账本与会话画板持久化 | `board-geometry.ts`、`board-skeleton.ts`、`daily-markdown.ts`、`daily-notes.ts`、`dispatch-ledger.ts`、`extension-allowlist.ts`、`file-watcher.ts`、`keybindings.ts`、`preferences.ts`、`session-archives.ts`、`session-boards.ts`、`session-inbox.ts` |
| `packages/gateway/test/` | 网关单测与夹具 | 82 个测试文件 |

## 协议、环境与内置扩展（packages/*）

| 目录 | 职责 | 文件 |
| --- | --- | --- |
| `packages/protocol/` | 协议包配置 | `package.json`、`tsconfig.build.json`、`tsconfig.json`、`vitest.config.ts` |
| `packages/protocol/src/` | 前后端共享 HTTP/WS 协议与会话/模型/附件/扩展契约类型 | `a2a.ts`、`agent-config.ts`、`attachments.ts`、`board.ts`、`context-reference.ts`、`daily.ts`、`dispatcher.ts`、`extension-ui.ts`、`gateway.ts`、`genui.ts`、`host.ts`、`http.ts`、`index.ts`、`keybindings.ts`、`model-tools.ts`、`model.ts`、`pi-settings.ts`、`preferences.ts`、`provider.ts`、`session.ts`、`subagent.ts`、`task.ts`、`transcript.ts`、`usage.ts`、`wire.ts`、`workspace-path.ts`、`workspace.ts` |
| `packages/protocol/test/` | 协议单测 | 2 个测试文件 |
| `packages/environment/` | 本地环境包配置 | `package.json`、`tsconfig.build.json`、`tsconfig.json`、`vitest.config.ts` |
| `packages/environment/src/` | 本地文件系统、工作区搜索排序与默认数据目录 | `index.ts`、`local.ts`、`search.ts`、`types.ts`、`workspace.ts` |
| `packages/environment/test/` | 环境包单测 | 1 个测试文件 |
| `packages/extensions/` | 内置扩展包配置与规范说明 | `README.md`、`package.json`、`tsconfig.build.json`、`tsconfig.json`、`vitest.config.ts` |
| `packages/extensions/src/` | 内置扩展共用的网关与宿主契约调用 | `gateway-call.ts`、`host-call.ts` |
| `packages/extensions/src/agent-to-agent/` | Agent to agent：跨会话发消息、读答复、叫停与收件箱工具扩展 | `index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/ask/` | ask_user_question 结构化问答工具扩展 | `index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/auto-rename/` | 会话自动命名扩展 | `config.ts`、`index.ts`、`overview.json`、`piggy.extension.json`（含文档/图示） |
| `packages/extensions/src/context-references/` | Context Tools：会话引用、本会话历史检索与上下文交接扩展 | `context-tools.ts`、`index.ts`、`overview.json`、`read-session.ts`（含文档/图示） |
| `packages/extensions/src/daily-notes/` | 每日笔记：读取、列出、搜索、修改笔记与解决批注的工具扩展 | `index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/dispatcher/` | Dispatcher：派发、跟踪、迁出与清理独立任务会话的工具扩展 | `guide.ts`、`index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/board/` | 会话画板：读、画、改、删、Mermaid 导入与截图的工具扩展 | `index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/file-mentions/` | @ 文件引用展开扩展 | `expand.ts`、`index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/genui/` | GenUI：在对话流里展示界面与带界面提问的工具扩展 | `component.ts`、`index.ts`、`media.ts`、`outcome.ts`、`overview.json`、`registry.ts`、`surface.ts`（含文档/图示） |
| `packages/extensions/src/genui/components/` | GenUI 组件定义，每个组件一份 schema、归一化与摘要 | `chart.ts`、`choice.ts`、`image.ts`、`input.ts`、`layout.ts`、`stat.ts`、`table.ts`、`text.ts` |
| `packages/extensions/src/model-tools/` | 模型工具：列出模型、生成图片与分类判断的工具扩展 | `index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/subagent/` | Subagents：派发、对话、停止与归档子代理的工具扩展 | `index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/src/terminal/` | Terminal Tools：常驻与交互式终端工具扩展 | `exit-wake.ts`、`host-call.ts`、`index.ts`、`overview.json`（含文档/图示） |
| `packages/extensions/test/` | 内置扩展单测 | 13 个测试文件 |

## 官网与下载代理（apps/web、infra）

| 目录 | 职责 | 文件 |
| --- | --- | --- |
| `apps/web/` | Astro 官网包配置 | `astro.config.mjs`、`package.json`、`tsconfig.json` |
| `apps/web/public/` | 站点根静态资源（favicon） | `favicon.svg` |
| `apps/web/public/img/` | 官网展示图片素材 | 5 个资产文件 |
| `apps/web/src/` | Astro 环境类型声明 | `env.d.ts` |
| `apps/web/src/components/` | 落地页区块组件 | `Download.astro`、`GitHubMark.astro`、`Hero.astro`、`KubaiIcon.astro`、`Native.astro`、`Navbar.astro`、`PiggyMark.astro`、`Showcase.astro`、`Slogan.astro` |
| `apps/web/src/data/` | 官网中英文案与下载链接配置 | `content.ts` |
| `apps/web/src/layouts/` | 落地页统一布局模板 | `LandingPage.astro` |
| `apps/web/src/pages/` | 中文首页入口 | `index.astro` |
| `apps/web/src/pages/en/` | 英文首页入口 | `index.astro` |
| `apps/web/src/scripts/` | 落地页前端交互脚本 | `landing.ts` |
| `apps/web/src/styles/` | 落地页全局样式 | `global.css` |
| `infra/dl-proxy/edge-functions/` | 国内 R2 安装包镜像边缘代理函数 | `[[default]].js` |
| `infra/dl-proxy/public/` | 下载代理站静态文件 | `robots.txt` |

## 工程脚本、文档与仓库配置

| 目录 | 职责 | 文件 |
| --- | --- | --- |
| `scripts/` | 构建、开发、发版、R2/图标同步、worktree 与兼容测试入口 | `bench-native.mjs`、`build-desktop.mjs`、`build-extensions.mjs`、`build-package.mjs`、`codemap.mjs`、`dev-desktop.mjs`、`e2e-native.mjs`、`ensure-gateway-dist.mjs`、`pi-compat.mjs`、`publish-win.mjs`、`release-bump.mjs`、`release-win.mjs`、`run.mjs`、`setup-worktree.mjs`、`sync-kubai-icons.mjs`、`sync-r2.mjs`（+6 测试） |
| `scripts/check/` | pnpm check 流水线：注释、仓库规则、TS 分层、CI 门禁与范围分类 | `arch-ts.mjs`、`check.mjs`、`ci-gate.mjs`、`lint-ignores.mjs`、`no-comments.mjs`、`pre-push.mjs`、`repo-rules.mjs`、`runner.mjs`、`scope.mjs`（+7 测试） |
| `scripts/e2e-native/` | 原生桌面端端到端测试套件（pnpm test:e2e） | `01-onboarding.mjs`、`02-sidebar.mjs`、`03-conversation.mjs`、`04-settings.mjs`、`05-workspace.mjs`、`06-terminal.mjs`、`07-browser.mjs`、`08-typing-guard.mjs`、`09-composer-focus.mjs`、`10-drafts.mjs`、`11-background.mjs`、`12-external.mjs`、`13-reply-notes.mjs`、`14-dispatcher.mjs`、`15-daily-notes.mjs`、`16-board.mjs`、`17-usage.mjs`、`18-genui.mjs`、`harness.mjs`、`seed.mjs`、`smoke-live-api.mjs`、`webview.mjs` |
| `scripts/bench-native/` | 原生桌面端帧率与体感基准（pnpm bench） | `fixtures.mjs`、`measure.mjs`、`metrics.mjs`、`report.html`、`scenarios.mjs` |
| `scripts/pi-compat/` | 最低版本 Pi SDK 兼容性测试配置 | `vitest.config.mjs` |
| `docs/` | 项目文档：CODEMAP（目录索引）、CODEBASE（架构取舍）、DESIGN（视觉） | `CODEBASE.md`、`CODEMAP.md`、`DESIGN.md` |
| `.github/workflows/` | CI、官网 Pages 与下载代理同步工作流 | `ci.yml`、`pages.yml`、`sync-dl-proxy.yml` |
| `.husky/` | Git pre-commit 与 pre-push 钩子 | `pre-commit`、`pre-push` |
| `.` | 根配置、Workspace、Lint/Format 规则与 AGENTS.md | `.editorconfig`、`.gitattributes`、`.gitignore`、`.npmrc`、`.oxfmtrc.json`、`.oxlintrc.json`、`AGENTS.md`、`LICENSE`、`README.en.md`、`README.md`、`package.json`、`pnpm-lock.yaml`、`pnpm-workspace.yaml`、`tsconfig.base.json`、`vitest.config.ts`、`vitest.workers.mjs` |
