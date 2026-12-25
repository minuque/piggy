# 代码地图

代码按功能命名，先用搜索词找文件：`git ls-files | rg -i <搜索词>`。这里只记搜索词，以及名字看不出关系的文件；能搜到的不写。

跨层功能的顺序一般是 `packages/protocol/src/`（契约）→ `packages/extensions/src/`（扩展）→ `packages/gateway/src/`（网关）→ `apps/desktop/nativeui/`（界面）。

## 按功能搜

| 功能 | 搜索词 | 搜不到的 |
| --- | --- | --- |
| 提问板 | `/ask`、`hub_ask`、`extension-ui`、`extension_ui` | `apps/desktop/nativeui/board/` |
| 界面卡片与表单（GenUI） | `genui` | |
| 子代理 | `subagent` | |
| 跨会话通信（A2A） | `a2a`、`agent-to-agent`、`inbox`、`agent-notes`、`peer_card` | |
| 调度器（界面叫 Piggy） | `dispatch` | `packages/gateway/src/domains/workspace/worktree-merge.ts`、`apps/desktop/nativeui/board/attention.go`、`apps/desktop/nativeui/header/access.go` |
| 每日笔记 | `daily` | |
| 对话流界面（GenUI） | `genui` | `packages/gateway/src/domains/session/disk-transcripts.ts` |
| 下一句建议 | `suggestion` | |
| 会话画板 | `board-`、`board_`、`boards`、`boardpanel` | `packages/protocol/src/board.ts`、`packages/extensions/src/board/`、`apps/desktop/nativeui/transcript/mermaid.go` |
| 模型工具、生图 | `model-tool`、`model_tool`、`model_card`、`gen_images` | `apps/desktop/nativeui/transcript/thumbs.go`、`apps/desktop/nativeui/kit/images.go` |
| 会话引用、上下文交接 | `context` | |
| 用量统计 | `usage` | |
| 工作区、worktree、Git | `workspace`、`worktree`、`git-`、`git_` | |
| 只读会话 | `session-access`、`session-tools` | `apps/desktop/nativeui/header/access.go` |
| 输入卡、附件、草稿、排队 | `composer`、`attachments`、`draft`、`queue` | |
| 对话流、流式时间线 | `transcript`、`timeline`、`session-runtime` | `apps/desktop/nativeui/theme/markdown.go` |
| 终端、浏览器面板 | `terminal`、`browserpanel` | |
| 模型提供商、MCP、技能、提示词 | `provider`、`mcp`、`skills`、`prompts` | |
| 偏好、快捷键 | `preferences`、`keybind`、`keymap` | `apps/desktop/nativeui/settings/app/` |
| 前后端通信 | `websocket`、`client_`、`router` | |
| 更新、发版、下载镜像 | `updat`、`release-`、`publish-`、`r2`、`dl-proxy` | |

## 容易认错

- `apps/desktop/nativeui/board/` 是输入卡上方的提问浮板，`apps/desktop/nativeui/boardpanel/` 才是画板。
- `apps/desktop/nativeui/gateway/` 是桌面侧的网关客户端，网关本体在 `packages/gateway/`。
- `apps/desktop/nativeui/boardpanel/assets/` 是 `apps/board-ui/` 的构建产物，不手改。
- `apps/desktop/cmd/designlab/` 是 UI 场景预览，不进发布包。
