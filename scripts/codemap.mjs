import { spawnSync } from "node:child_process"
import { existsSync, readFileSync, writeFileSync } from "node:fs"
import { resolve } from "node:path"
import { pathToFileURL } from "node:url"

const DOC_PATH = "docs/CODEMAP.md"
const TEST_FILE = /(?:_test\.go|\.test\.[cm]?[jt]sx?)$/
const EXT_DOC_ASSET = /^(?:README(?:\.en)?\.md|diagram\.svg)$/

const QUICK_ROUTES = [
  [
    "提问板 / `ask_user_question`",
    "`packages/protocol/src/extension-ui.ts` → `packages/extensions/src/ask/` → `packages/gateway/src/domains/session/ask-answers.ts` → `apps/desktop/nativeui/session/ask_record.go`、`board/`、`transcript/ask_record.go`",
  ],
  [
    "对话流界面（GenUI）/ `render_ui`、`ask_with_ui`",
    "`packages/protocol/src/genui.ts` → `packages/extensions/src/genui/`（组件注册表 `registry.ts`、`components/`）→ `packages/gateway/src/domains/session/genui-reply.ts`、`session-runtime.ts`、`turn-state.ts`、`disk-transcripts.ts` → `apps/desktop/nativeui/gateway/genui.go`、`session/genui.go`、`transcript/genui_card.go`、`transcript/genui/`、`cmd/designlab/genui.go`",
  ],
  [
    "子代理",
    "`packages/protocol/src/subagent.ts` → `packages/extensions/src/subagent/` → `packages/gateway/src/server/subagents.ts`、`app/subagent-session.ts`、`domains/session/subagent-meta.ts` → `apps/desktop/nativeui/session/hub_subagents.go`、`subagent_tool.go`、`board/subagents.go`、`transcript/subagent_card.go`",
  ],
  [
    "跨会话通信（A2A）",
    "`packages/protocol/src/a2a.ts` → `packages/extensions/src/agent-to-agent/` → `packages/gateway/src/server/a2a.ts`、`store/session-inbox.ts`、`domains/session/agent-notes.ts` → `apps/desktop/nativeui/session/a2a_tool.go`、`transcript/peer_card.go`",
  ],
  [
    "调度器 / 任务账本 / 待处理条",
    "`packages/protocol/src/dispatcher.ts` → `packages/extensions/src/dispatcher/` → `packages/gateway/src/server/dispatcher.ts`、`store/dispatch-ledger.ts`、`domains/session/dispatcher-meta.ts`、`domains/workspace/worktree-merge.ts` → `apps/desktop/nativeui/gateway/dispatch.go`、`session/hub_dispatcher.go`、`session/dispatch_tool.go`、`board/attention.go`、`sidebar/dispatcher.go`、`header/access.go`、`transcript/dispatch_card.go`",
  ],
  [
    "每日笔记 / 批注",
    "`packages/protocol/src/daily.ts` → `packages/extensions/src/daily-notes/` → `packages/gateway/src/store/daily-notes.ts`、`store/daily-markdown.ts`、`server/daily.ts` → `apps/desktop/nativeui/gateway/daily.go`、`session/hub_daily.go`、`session/daily_tool.go`、`dailynotes/`、`sidebar/daily.go`、`transcript/daily_card.go`",
  ],
  [
    "会话画板",
    "`apps/board-ui/src/`（改完跑 `pnpm --filter @piggy/board-ui build`）→ `packages/protocol/src/board.ts` → `packages/extensions/src/board/` → `packages/gateway/src/store/session-boards.ts`、`store/board-skeleton.ts`、`store/board-geometry.ts`、`server/boards.ts` → `apps/desktop/nativeui/gateway/board.go`、`boardpanel/`、`board_panel.go`、`session/board_tool.go`、`transcript/board_card.go`、`transcript/mermaid.go`",
  ],
  [
    "用量统计 / 本地账本",
    "`packages/protocol/src/usage.ts` → `packages/gateway/src/domains/usage/`、`server/usage.ts` → `apps/desktop/nativeui/gateway/usage.go`、`usage/`",
  ],
  [
    "模型工具 / 生图 / 分类",
    "`packages/protocol/src/model-tools.ts` → `packages/extensions/src/model-tools/` → `packages/gateway/src/server/model-tools.ts`、`app/session-tools.ts` → `apps/desktop/nativeui/session/model_tool.go`、`transcript/model_card.go`、`transcript/thumbs.go`、`kit/images.go`",
  ],
  [
    "工作区占用 / 只读会话 / 托管 worktree",
    "`packages/protocol/src/workspace.ts` → `packages/gateway/src/domains/workspace/`、`app/workspace-service.ts`、`app/session-tools.ts`、`domains/session/session-access.ts`",
  ],
  [
    "输入卡 / 附件 / 队列 / 草稿",
    "`apps/desktop/nativeui/composer/`、`session/composer_store*.go`、`session/hub_queue*.go`、`transcript/queued.go` → `packages/gateway/src/domains/session/message-queue.ts`、`attachments.ts`",
  ],
  [
    "对话流 / 流式时间线 / Markdown",
    "`apps/desktop/nativeui/session/timeline*.go`、`transcript/`、`theme/markdown.go` → `packages/gateway/src/domains/session/transcript*.ts`、`session-runtime.ts`",
  ],
  [
    "设置页 / 偏好 / 快捷键 / 重置",
    "`apps/desktop/nativeui/settings/`（`app/`、`providers/`、`mcp/`、`extensions/`、`shared/`）→ `packages/gateway/src/server/agent-config.ts`、`store/`",
  ],
  [
    "通用控件 / 通知 / 主题 / 文案",
    "`apps/desktop/nativeui/kit/`、`theme/`、`locales/`（改 JSON 后跑 `mygo generate`）",
  ],
  [
    "工作区文件 / Git / 终端 / 浏览器",
    "`apps/desktop/nativeui/workspace/`、`terminalpanel/`、`browserpanel/` → `packages/gateway/src/domains/workspace/`、`server/fs-routes.ts`、`packages/environment/src/`",
  ],
  [
    "扩展 / 技能 / 提示词 / MCP",
    "`packages/extensions/src/*` → `packages/gateway/src/domains/extensions/` → `apps/desktop/nativeui/settings/extensions/`、`settings/mcp/`",
  ],
  [
    "协议契约 / 前后端通信",
    "`packages/protocol/src/` → `packages/gateway/src/server/router.ts`、`websocket.ts` → `apps/desktop/nativeui/gateway/`",
  ],
  [
    "测试 / 场景预览 / 性能基准",
    "`scripts/check/`、`scripts/e2e-native/`（`pnpm test:e2e`）、`scripts/bench-native/`（`pnpm bench`）、`apps/desktop/cmd/designlab/`（`pnpm designlab`）",
  ],
  [
    "官网落地页 / 发版 / 下载镜像",
    "`apps/web/src/`、`infra/dl-proxy/`、`scripts/release-*.mjs`、`scripts/publish-win.mjs`、`scripts/sync-r2.mjs`、`.github/workflows/`",
  ],
]

export const CODEMAP_SECTIONS = [
  {
    title: "原生桌面端（apps/desktop）",
    entries: [
      { dir: "apps/desktop", role: "桌面端入口（单实例锁、窗口与网关生命周期）与模块配置" },
      {
        dir: "apps/desktop/internal/platform",
        role: "平台适配：e2e/bench/release 构建标签、图标、进程与资源采样",
      },
      {
        dir: "apps/desktop/internal/runtime",
        role: "本机 Node/Pi 预检、网关子进程启停与自动更新器",
      },
      { dir: "apps/desktop/locales", role: "mygo 中英文案源目录与生成的 catalog_gen.go" },
      { dir: "apps/desktop/resources", role: "内嵌应用图标与中英发布日志（CHANGELOG）" },
      {
        dir: "apps/desktop/cmd/designlab",
        role: "独立 UI 场景调试器（pnpm designlab，内存假网关）",
      },
      { dir: "apps/desktop/cmd/genappicon", role: "应用图标生成工具" },
      {
        dir: "apps/desktop/nativeui",
        layer: "L4",
        role: "顶层编排壳：窗口框架、主区与面板切换、快捷键、更新与模块接线",
      },
      {
        dir: "apps/desktop/nativeui/gateway",
        layer: "L1",
        role: "网关 HTTP/WS 客户端、协议 DTO 与宿主 RPC 端口",
      },
      {
        dir: "apps/desktop/nativeui/theme",
        layer: "L1",
        role: "设计令牌、调色板、字体、Markdown 主题、图标与本机状态路径",
      },
      {
        dir: "apps/desktop/nativeui/theme/fonts",
        layer: "L1",
        role: "内置 Geist 字体与许可证",
        summaryOnly: true,
      },
      {
        dir: "apps/desktop/nativeui/theme/icons",
        layer: "L1",
        role: "内置 UI SVG 图标资产",
        summaryOnly: true,
      },
      {
        dir: "apps/desktop/nativeui/theme/fileicons",
        layer: "L1",
        role: "文件类型 SVG 图标资产",
        summaryOnly: true,
      },
      {
        dir: "apps/desktop/nativeui/theme/vendors",
        layer: "L1",
        role: "模型厂商 SVG 图标资产",
        summaryOnly: true,
      },
      {
        dir: "apps/desktop/nativeui/kit",
        layer: "L2",
        role: "零网络零业务通用控件（按钮、弹框、通知栈、命令面板、图片）",
      },
      {
        dir: "apps/desktop/nativeui/session",
        layer: "L2",
        role: "会话中枢 Hub、时间线与流式归并、待发队列、草稿与偏好状态",
      },
      {
        dir: "apps/desktop/nativeui/sessiontree",
        layer: "L3",
        role: "会话树面板：按类型筛选、搜索与切换分支",
      },
      {
        dir: "apps/desktop/nativeui/sidebar",
        layer: "L3",
        role: "侧边栏：项目分组、会话列表、排序、菜单、标题闪烁与搜索面板",
      },
      {
        dir: "apps/desktop/nativeui/transcript",
        layer: "L3",
        role: "主对话流：消息卡片、工具调用、问答、队列行、代码块与灯箱",
      },
      {
        dir: "apps/desktop/nativeui/transcript/genui",
        layer: "L3",
        role: "生成式界面卡片：组件渲染注册表、卡片外本地状态与图表、表格、媒体、布局渲染器",
      },
      {
        dir: "apps/desktop/nativeui/composer",
        layer: "L3",
        role: "底部输入卡：附件、粘贴/剪贴板、暂存、模型强度切换与防误触",
      },
      {
        dir: "apps/desktop/nativeui/board",
        layer: "L3",
        role: "输入卡上方浮板：提问板、子代理条、扩展交互弹窗与横幅通知",
      },
      {
        dir: "apps/desktop/nativeui/contextview",
        layer: "L3",
        role: "上下文用量环、引用条、工具文档与预览窗口",
      },
      {
        dir: "apps/desktop/nativeui/usage",
        layer: "L3",
        role: "全局用量统计弹窗：KPI、趋势堆叠柱图、12 周热力图与模型/项目/会话下钻",
      },
      { dir: "apps/desktop/nativeui/workspace", layer: "L3", role: "主区文件树与 Git 变更视图" },
      {
        dir: "apps/desktop/nativeui/terminalpanel",
        layer: "L3",
        role: "内嵌终端面板状态、主题与 RPC",
      },
      {
        dir: "apps/desktop/nativeui/browserpanel",
        layer: "L3",
        role: "内嵌浏览器标签页、脚本、挂起与 RPC",
      },
      {
        dir: "apps/desktop/nativeui/boardpanel",
        layer: "L3",
        role: "会话画板面板：唯一 WebView 的创建与休眠、页面桥、宿主 RPC、引用与导出",
      },
      {
        dir: "apps/desktop/nativeui/boardpanel/assets",
        layer: "L3",
        role: "画板前端的构建产物，由 `apps/board-ui/build.mjs` 生成，不手改",
        summaryOnly: true,
        withSubdirs: true,
      },
      {
        dir: "apps/desktop/nativeui/dailynotes",
        layer: "L3",
        role: "每日笔记面板：富文本编辑、段落级合并、自动保存、历史与批注",
      },
      { dir: "apps/desktop/nativeui/header", layer: "L3", role: "主区顶栏标题与视图切换按钮" },
      {
        dir: "apps/desktop/nativeui/notices",
        layer: "L3",
        role: "右上角通知、会话事件提醒与系统通知",
      },
      { dir: "apps/desktop/nativeui/changelog", layer: "L3", role: "更新日志弹窗" },
      { dir: "apps/desktop/nativeui/splash", layer: "L3", role: "启动页" },
      { dir: "apps/desktop/nativeui/telemetry", layer: "L3", role: "顶栏资源与界面延迟采样" },
      {
        dir: "apps/desktop/nativeui/onboarding",
        layer: "L3",
        role: "首次启动引导：小猪探头场景、环境、模型与项目三步",
      },
      {
        dir: "apps/desktop/nativeui/settings",
        layer: "L3",
        role: "设置页壳、状态与子页签模块注册",
      },
      {
        dir: "apps/desktop/nativeui/settings/shared",
        layer: "L3",
        role: "设置页公共表单、文档阅读器、作用域栏与 Pi 更新辅助",
      },
      {
        dir: "apps/desktop/nativeui/settings/app",
        layer: "L3",
        role: "常规、外观、通知、快捷键、项目、Pi 高级与重置默认页",
      },
      {
        dir: "apps/desktop/nativeui/settings/providers",
        layer: "L3",
        role: "模型提供商列表、自定义配置、模型与参数设置",
      },
      { dir: "apps/desktop/nativeui/settings/mcp", layer: "L3", role: "MCP 服务配置与表单操作" },
      {
        dir: "apps/desktop/nativeui/settings/extensions",
        layer: "L3",
        role: "扩展、技能（skills）与提示词（prompts）设置",
      },
    ],
  },
  {
    title: "画板前端（apps/board-ui）",
    entries: [
      { dir: "apps/board-ui", role: "Excalidraw 画板页包配置与 esbuild 打包脚本" },
      {
        dir: "apps/board-ui/src",
        role: "画板页：场景加载与三方合并、保存桥、网格截图、Mermaid 转换",
      },
    ],
  },
  {
    title: "网关后端（packages/gateway）",
    entries: [
      { dir: "packages/gateway", role: "网关包配置" },
      { dir: "packages/gateway/src", role: "网关进程入口与桌面端启动封装" },
      { dir: "packages/gateway/src/app", role: "应用层服务编排" },
      { dir: "packages/gateway/src/auth", role: "浏览器会话 HMAC Cookie 鉴权" },
      { dir: "packages/gateway/src/core", role: "网关统一错误类与运行时类型" },
      {
        dir: "packages/gateway/src/domains/session",
        role: "会话运行时、队列、问答、附件、磁盘扫描、分页与监视",
      },
      {
        dir: "packages/gateway/src/domains/extensions",
        role: "扩展/技能/提示词/MCP 配置加载、探测与命令注入",
      },
      {
        dir: "packages/gateway/src/domains/providers",
        role: "提供商/模型元数据、登录鉴权与视图投影",
      },
      {
        dir: "packages/gateway/src/domains/workspace",
        role: "已授权工作区、Git 状态、占用与隔离策略、托管 worktree 与合入",
      },
      {
        dir: "packages/gateway/src/domains/usage",
        role: "用量统计派生 SQLite 账本、增量 JSONL 扫描、双轨计费与聚合",
      },
      { dir: "packages/gateway/src/infra", role: "本机目录/Git diff/gitignore、Pi 定位与按需加载" },
      {
        dir: "packages/gateway/src/server",
        role: "HTTP 路由、WebSocket 推送、文件/搜索接口与宿主代理",
      },
      {
        dir: "packages/gateway/src/store",
        role: "偏好、快捷键、归档会话、扩展白名单、调度账本与会话画板持久化",
      },
      { dir: "packages/gateway/test", role: "网关单测与夹具", summaryOnly: true },
    ],
  },
  {
    title: "协议、环境与内置扩展（packages/*）",
    entries: [
      { dir: "packages/protocol", role: "协议包配置" },
      {
        dir: "packages/protocol/src",
        role: "前后端共享 HTTP/WS 协议与会话/模型/附件/扩展契约类型",
      },
      { dir: "packages/protocol/test", role: "协议单测", summaryOnly: true },
      { dir: "packages/environment", role: "本地环境包配置" },
      { dir: "packages/environment/src", role: "本地文件系统、工作区搜索排序与默认数据目录" },
      { dir: "packages/environment/test", role: "环境包单测", summaryOnly: true },
      { dir: "packages/extensions", role: "内置扩展包配置与规范说明" },
      { dir: "packages/extensions/src", role: "内置扩展共用的网关与宿主契约调用" },
      {
        dir: "packages/extensions/src/agent-to-agent",
        role: "Agent to agent：跨会话发消息、读答复、叫停与收件箱工具扩展",
        extDir: true,
      },
      {
        dir: "packages/extensions/src/ask",
        role: "ask_user_question 结构化问答工具扩展",
        extDir: true,
      },
      { dir: "packages/extensions/src/auto-rename", role: "会话自动命名扩展", extDir: true },
      {
        dir: "packages/extensions/src/context-references",
        role: "Context Tools：会话引用、本会话历史检索与上下文交接扩展",
        extDir: true,
      },
      {
        dir: "packages/extensions/src/daily-notes",
        role: "每日笔记：读取、列出、搜索、修改笔记与解决批注的工具扩展",
        extDir: true,
      },
      {
        dir: "packages/extensions/src/dispatcher",
        role: "Dispatcher：派发、跟踪、迁出与清理独立任务会话的工具扩展",
        extDir: true,
      },
      {
        dir: "packages/extensions/src/board",
        role: "会话画板：读、画、改、删、Mermaid 导入与截图的工具扩展",
        extDir: true,
      },
      { dir: "packages/extensions/src/file-mentions", role: "@ 文件引用展开扩展", extDir: true },
      {
        dir: "packages/extensions/src/genui",
        role: "GenUI：在对话流里展示界面与带界面提问的工具扩展",
        extDir: true,
      },
      {
        dir: "packages/extensions/src/genui/components",
        role: "GenUI 组件定义，每个组件一份 schema、归一化与摘要",
      },
      {
        dir: "packages/extensions/src/model-tools",
        role: "模型工具：列出模型、生成图片与分类判断的工具扩展",
        extDir: true,
      },
      {
        dir: "packages/extensions/src/subagent",
        role: "Subagents：派发、对话、停止与归档子代理的工具扩展",
        extDir: true,
      },
      {
        dir: "packages/extensions/src/terminal",
        role: "Terminal Tools：常驻与交互式终端工具扩展",
        extDir: true,
      },
      { dir: "packages/extensions/test", role: "内置扩展单测", summaryOnly: true },
    ],
  },
  {
    title: "官网与下载代理（apps/web、infra）",
    entries: [
      { dir: "apps/web", role: "Astro 官网包配置" },
      { dir: "apps/web/public", role: "站点根静态资源（favicon）" },
      { dir: "apps/web/public/img", role: "官网展示图片素材", summaryOnly: true },
      { dir: "apps/web/src", role: "Astro 环境类型声明" },
      { dir: "apps/web/src/components", role: "落地页区块组件" },
      { dir: "apps/web/src/data", role: "官网中英文案与下载链接配置" },
      { dir: "apps/web/src/layouts", role: "落地页统一布局模板" },
      { dir: "apps/web/src/pages", role: "中文首页入口" },
      { dir: "apps/web/src/pages/en", role: "英文首页入口" },
      { dir: "apps/web/src/scripts", role: "落地页前端交互脚本" },
      { dir: "apps/web/src/styles", role: "落地页全局样式" },
      { dir: "infra/dl-proxy/edge-functions", role: "国内 R2 安装包镜像边缘代理函数" },
      { dir: "infra/dl-proxy/public", role: "下载代理站静态文件" },
    ],
  },
  {
    title: "工程脚本、文档与仓库配置",
    entries: [
      { dir: "scripts", role: "构建、开发、发版、R2/图标同步、worktree 与兼容测试入口" },
      {
        dir: "scripts/check",
        role: "pnpm check 流水线：注释、仓库规则、TS 分层、CI 门禁与范围分类",
      },
      { dir: "scripts/e2e-native", role: "原生桌面端端到端测试套件（pnpm test:e2e）" },
      { dir: "scripts/bench-native", role: "原生桌面端帧率与体感基准（pnpm bench）" },
      { dir: "scripts/pi-compat", role: "最低版本 Pi SDK 兼容性测试配置" },
      { dir: "docs", role: "项目文档：CODEMAP（目录索引）、CODEBASE（架构取舍）、DESIGN（视觉）" },
      { dir: ".github/workflows", role: "CI、官网 Pages 与下载代理同步工作流" },
      { dir: ".husky", role: "Git pre-commit 与 pre-push 钩子" },
      { dir: ".", role: "根配置、Workspace、Lint/Format 规则与 AGENTS.md" },
    ],
  },
]

function normalizePath(file) {
  return file.replaceAll("\\", "/")
}

function compareAscii(a, b) {
  return a < b ? -1 : a > b ? 1 : 0
}

function groupFilesByDir(files) {
  const dirs = new Map()
  const folded = CODEMAP_SECTIONS.flatMap((section) => section.entries)
    .filter((entry) => entry.withSubdirs)
    .map((entry) => entry.dir)
  const unique = new Set(files.map((raw) => normalizePath(raw).trim()).filter(Boolean))

  unique.add(DOC_PATH)

  for (const file of unique) {
    const slash = file.lastIndexOf("/")
    const own = slash < 0 ? "." : file.slice(0, slash)
    const dir = folded.find((parent) => own.startsWith(`${parent}/`)) ?? own
    const name = slash < 0 ? file : file.slice(slash + 1)
    const list = dirs.get(dir)

    if (list) list.push(name)
    else dirs.set(dir, [name])
  }

  for (const list of dirs.values()) list.sort(compareAscii)
  return dirs
}

function formatFileSummary(entry, names) {
  if (entry.summaryOnly) {
    const label = entry.dir.endsWith("/test") ? "个测试文件" : "个资产文件"
    return `${names.length} ${label}`
  }

  const codeFiles = []
  let testCount = 0
  let docAssets = 0

  for (const name of names) {
    if (TEST_FILE.test(name)) {
      testCount += 1
      continue
    }

    if (entry.extDir && EXT_DOC_ASSET.test(name)) {
      docAssets += 1
      continue
    }

    codeFiles.push(name)
  }

  const parts = []

  if (codeFiles.length > 0) parts.push(codeFiles.map((name) => `\`${name}\``).join("、"))

  const extras = []

  if (docAssets > 0) extras.push("含文档/图示")

  if (testCount > 0) extras.push(`+${testCount} 测试`)

  if (extras.length > 0) parts.push(`（${extras.join("，")}）`)

  return parts.join("") || `${names.length} 个文件`
}

function formatDirCell(entry) {
  const label = entry.dir === "." ? "`.`" : `\`${entry.dir}/\``
  return entry.layer ? `${label} \`${entry.layer}\`` : label
}

export function buildCodemap(files) {
  const grouped = groupFilesByDir(files)
  const registered = new Set()

  for (const section of CODEMAP_SECTIONS) {
    for (const entry of section.entries) registered.add(entry.dir)
  }

  const missingDirs = [...grouped.keys()].filter((dir) => !registered.has(dir)).sort(compareAscii)
  const staleDirs = [...registered].filter((dir) => !grouped.has(dir)).sort(compareAscii)

  const lines = [
    "# 代码地图",
    "",
    "全仓目录与文件轻索引，由 `scripts/codemap.mjs` 生成并由 `pnpm check` 校验同步。目录或文件增删后运行 `pnpm codemap` 更新。",
    "",
    "架构取舍与测试准入见 [`docs/CODEBASE.md`](CODEBASE.md)；桌面视觉规范见 [`docs/DESIGN.md`](DESIGN.md)。",
    "",
    "## 高频改动定位",
    "",
    "| 场景 | 关键路径 |",
    "| --- | --- |",
    ...QUICK_ROUTES.map(([scene, paths]) => `| ${scene} | ${paths} |`),
  ]

  for (const section of CODEMAP_SECTIONS) {
    lines.push("", `## ${section.title}`, "", "| 目录 | 职责 | 文件 |", "| --- | --- | --- |")

    for (const entry of section.entries) {
      const names = grouped.get(entry.dir) ?? []
      lines.push(`| ${formatDirCell(entry)} | ${entry.role} | ${formatFileSummary(entry, names)} |`)
    }
  }

  lines.push("")
  return { markdown: lines.join("\n"), missingDirs, staleDirs }
}

export function auditCodemap({ files, existing }) {
  const { markdown, missingDirs, staleDirs } = buildCodemap(files)
  const problems = []

  for (const dir of missingDirs) {
    problems.push(`未登记目录: ${dir}（在 scripts/codemap.mjs 补充职责后跑 pnpm codemap）`)
  }

  for (const dir of staleDirs) {
    problems.push(`已删除目录: ${dir}（从 scripts/codemap.mjs 移除后跑 pnpm codemap）`)
  }

  if (problems.length === 0) {
    const current = existing === undefined ? undefined : existing.replaceAll("\r\n", "\n")

    if (current !== markdown) problems.push(`${DOC_PATH} 已过期，运行 pnpm codemap 更新`)
  }

  return problems
}

function listRepoFiles(root) {
  const listed = spawnSync("git", ["ls-files", "--cached", "--others", "--exclude-standard"], {
    cwd: root,
    encoding: "utf8",
    windowsHide: true,
  })

  if (listed.status !== 0) {
    console.error(listed.stderr)
    process.exit(1)
  }

  return listed.stdout
    .split(/\r?\n/)
    .filter(Boolean)
    .filter((file) => existsSync(resolve(root, file)))
}

function main() {
  const root = resolve(import.meta.dirname, "..")
  const checkOnly = process.argv.includes("--check")
  const files = listRepoFiles(root)
  const target = resolve(root, DOC_PATH)

  if (checkOnly) {
    const existing = existsSync(target) ? readFileSync(target, "utf8") : undefined
    const problems = auditCodemap({ files, existing })

    for (const problem of problems) console.error(problem)

    if (problems.length > 0) process.exit(1)
    return
  }

  const { markdown, missingDirs, staleDirs } = buildCodemap(files)
  const schemaProblems = [
    ...missingDirs.map((dir) => `未登记目录: ${dir}（先在 scripts/codemap.mjs 补充职责）`),
    ...staleDirs.map((dir) => `已删除目录: ${dir}（先从 scripts/codemap.mjs 移除）`),
  ]

  if (schemaProblems.length > 0) {
    for (const problem of schemaProblems) console.error(problem)
    process.exit(1)
  }

  const existing = existsSync(target) ? readFileSync(target, "utf8").replaceAll("\r\n", "\n") : ""

  if (existing === markdown) {
    console.log(`${DOC_PATH}: 已是最新`)
    return
  }

  writeFileSync(target, markdown, "utf8")
  console.log(`${DOC_PATH}: 已更新`)
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) main()
