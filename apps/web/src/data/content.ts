import pkg from "../../../../package.json"

export type Locale = "zh" | "en"

export const VERSION = pkg.version

export const REPO_URL = "https://github.com/minuque/piggy"
export const SETUP_FILE = `piggy-setup-${VERSION}-amd64.exe`
const DOWNLOAD_BASE = (import.meta.env.PUBLIC_DOWNLOAD_BASE ?? "").trim().replace(/\/+$/, "")
export const SETUP_URL = DOWNLOAD_BASE
  ? `${DOWNLOAD_BASE}/${SETUP_FILE}`
  : `${REPO_URL}/releases/download/v${VERSION}/${SETUP_FILE}`
export const ISSUES_URL = `${REPO_URL}/issues`
export const LICENSE_URL = `${REPO_URL}/blob/main/LICENSE`
export const PI_URL = "https://pi.dev"

export interface LanguageOption {
  code: Locale
  name: string
  hreflang: string
}

export interface Feature {
  label: string
  title: string
  body: string
}

export interface Stat {
  value: string
  caption: string
}

export interface Platform {
  name: string
  status: "available" | "soon"
  detail?: string
  badge?: string
}

export interface Copy {
  htmlLang: string
  pageTitle: string
  description: string
  langLabel: string
  languages: LanguageOption[]
  themeToLight: string
  themeToDark: string
  heroTitle: string
  heroLede: string
  download: string
  source: string
  shotAlt: string
  archAlt: string
  featuresLabel: string
  featuresTitle: string
  featuresIntro: string
  features: Feature[]
  nativeLabel: string
  nativeTitle: string
  nativeLede: string
  stats: Stat[]
  slogan: [string, string, string]
  downloadTitle: string
  downloadLede: string
  platforms: Platform[]
  faqTitle: string
  faq: { q: string; a: string }[]
  footProject: string
  footLanguage: string
  changelogUrl: string
  footLinks: { source: string; changelog: string; issues: string; license: string; pi: string }
}

const LANGUAGES: LanguageOption[] = [
  { code: "en", name: "English", hreflang: "en" },
  { code: "zh", name: "简体中文", hreflang: "zh-CN" },
]

export const COPY: Record<Locale, Copy> = {
  zh: {
    htmlLang: "zh-CN",
    pageTitle: "piggy — Pi 的原生桌面端",
    description:
      "本地优先、Go 原生渲染的 Pi coding agent 桌面客户端，沿用你已装好的 Pi、模型与扩展。",
    langLabel: "选择语言",
    languages: LANGUAGES,
    themeToLight: "切换到浅色主题",
    themeToDark: "切换到深色主题",
    heroTitle: "Pi 的\n原生桌面端",
    heroLede: "本地优先，Go 原生渲染。沿用你已装好的 Pi、模型与扩展。",
    download: "下载 Windows 版",
    source: "GitHub",
    shotAlt: "piggy 主窗口：会话列表、对话与模型选择",
    archAlt: "piggy 架构：Go 原生渲染层、本机网关与 Pi 代理运行时",
    featuresLabel: "功能",
    featuresTitle: "为整个会话而建",
    featuresIntro: "从第一条输入到最后一次改动，工作台做这九件事。",
    features: [
      {
        label: "会话",
        title: "与 Pi CLI 共用会话",
        body: "会话存在 Pi 的地方。终端里开始，piggy 里接着做。",
      },
      {
        label: "模型",
        title: "多模型随时切换",
        body: "生成中也能换模型或思考档位，切换点落在下一条回复之前。",
      },
      {
        label: "队列",
        title: "排队消息与即时引导",
        body: "回复还在生成时也能发送。消息先排队，Ctrl+Enter 立刻引导第一条。",
      },
      {
        label: "子代理",
        title: "子代理与分叉",
        body: "子代理和分叉挂在父任务下面，一个任务读起来像一家人。",
      },
      {
        label: "上下文",
        title: "上下文预览与压缩",
        body: "逐条看到模型读到的内容与 token 数。压缩后直接显示省下多少。",
      },
      {
        label: "Git",
        title: "工作区 Git 差异",
        body: "按文件读工作区的改动，空白变更可以忽略。",
      },
      {
        label: "面板",
        title: "内置终端与浏览器",
        body: "终端和浏览器就在主区里，与对话、文件、Git 平级切换。",
      },
      {
        label: "扩展",
        title: "扩展与 MCP",
        body: "Pi 扩展单独分组，开关不影响 Pi TUI。MCP 服务器在同一处管理。",
      },
      {
        label: "外观",
        title: "明暗主题与自动更新",
        body: "浅色、深色随你选，首屏不闪。更新在后台下载，一键安装。",
      },
    ],
    nativeLabel: "原生",
    nativeTitle: "原生，一直到最底层",
    nativeLede:
      "窗口、对话和面板由 Go 与 mygo 的 GPU 界面直接绘制。本机网关对接 Pi 代理运行时。没有浏览器内核，也没有服务端。",
    stats: [
      { value: "Go", caption: "原生渲染" },
      { value: "0", caption: "数据收集" },
      { value: "100%", caption: "本机" },
    ],
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    downloadTitle: "下载 piggy",
    downloadLede: "MIT 许可，免费使用。目前提供 Windows x64 版本。",
    platforms: [
      {
        name: "Windows",
        status: "available",
        detail: "x64 安装包（.exe）",
      },
      { name: "macOS", status: "soon", badge: "即将推出" },
      { name: "Linux", status: "soon", badge: "即将推出" },
    ],
    faqTitle: "常见问题",
    faq: [
      { q: "和 Pi CLI 什么关系？", a: "调用本机安装的 Pi，会话与终端里的 Pi 互通。" },
      { q: "要另买 API 吗？", a: "不用，沿用 Pi 里已配置的模型与订阅。" },
      { q: "数据存在哪？", a: "全在本机。没有服务端，不收集使用数据。" },
      { q: "Pi 扩展能用吗？", a: "能。单独分组启停，不影响 Pi TUI。" },
      { q: "支持 macOS / Linux 吗？", a: "目前只发布 Windows x64 版本。" },
      { q: "怎么更新？", a: "关于页提示新版，一键更新。" },
    ],
    footProject: "项目",
    footLanguage: "语言",
    changelogUrl: `${REPO_URL}/blob/main/apps/desktop/resources/CHANGELOG.md`,
    footLinks: {
      source: "源码",
      changelog: "更新日志",
      issues: "反馈问题",
      license: "MIT 许可证",
      pi: "Pi",
    },
  },
  en: {
    htmlLang: "en",
    pageTitle: "piggy — a native desktop app for Pi",
    description:
      "A local-first, natively rendered desktop client for the Pi coding agent. Uses the Pi, models and extensions you already have.",
    langLabel: "Choose language",
    languages: LANGUAGES,
    themeToLight: "Switch to light theme",
    themeToDark: "Switch to dark theme",
    heroTitle: "A native desktop app\nfor Pi",
    heroLede:
      "Local-first and natively rendered in Go. Uses the Pi, models and extensions you already have.",
    download: "Download for Windows",
    source: "GitHub",
    shotAlt: "piggy main window: session list, chat and model picker",
    archAlt: "piggy architecture: Go native shell, local gateway and Pi agent runtime",
    featuresLabel: "FEATURES",
    featuresTitle: "Built for the whole session",
    featuresIntro:
      "From the first prompt to the last diff, here are nine things the workbench does.",
    features: [
      {
        label: "SESSIONS",
        title: "Sessions shared with the Pi CLI",
        body: "Sessions live where Pi keeps them. Start in the terminal, continue in piggy.",
      },
      {
        label: "MODELS",
        title: "Multi-model switching",
        body: "Change model or thinking level mid-turn. The switch lands before the next reply.",
      },
      {
        label: "QUEUE",
        title: "Queued messages and steering",
        body: "Send while a turn runs. Messages wait in line, and Ctrl+Enter steers the first one.",
      },
      {
        label: "SUBAGENTS",
        title: "Subagents and forks",
        body: "Subagents and forked branches sit under their parent task, so a family reads at a glance.",
      },
      {
        label: "CONTEXT",
        title: "Context preview and compaction",
        body: "See each item the model reads, with tokens. After compaction, the freed space shows as a diff.",
      },
      {
        label: "GIT",
        title: "Workspace Git diff",
        body: "Read the working tree diff file by file. Whitespace-only changes can be ignored.",
      },
      {
        label: "PANELS",
        title: "Built-in terminal and browser",
        body: "A terminal and a browser open in the main area, peers of chat, files and Git.",
      },
      {
        label: "EXTENSIONS",
        title: "Extensions and MCP",
        body: "Pi extensions run in their own group, apart from the Pi TUI. MCP servers share the same workbench.",
      },
      {
        label: "APPEARANCE",
        title: "Light and dark, auto update",
        body: "Pick a theme; the splash and first frame match it. Updates download in the background and install in one click.",
      },
    ],
    nativeLabel: "NATIVE",
    nativeTitle: "Native, all the way down",
    nativeLede:
      "The window, chat and panels are drawn in Go on mygo's GPU UI. A local gateway talks to the Pi agent runtime. No browser engine, no server.",
    stats: [
      { value: "Go", caption: "native rendering" },
      { value: "0", caption: "data collected" },
      { value: "100%", caption: "on your machine" },
    ],
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    downloadTitle: "Download piggy",
    downloadLede: "Free under the MIT license. Windows x64 for now.",
    platforms: [
      {
        name: "Windows",
        status: "available",
        detail: "x64 installer (.exe)",
      },
      { name: "macOS", status: "soon", badge: "Coming soon" },
      { name: "Linux", status: "soon", badge: "Coming soon" },
    ],
    faqTitle: "FAQ",
    faq: [
      {
        q: "Relation to the Pi CLI?",
        a: "Runs your local Pi. Sessions are shared with the terminal.",
      },
      { q: "Another API plan?", a: "No. It uses the models and subscriptions set up in Pi." },
      { q: "Where is my data?", a: "On your machine. No server, no usage tracking." },
      { q: "Pi extensions?", a: "Supported, in their own group, independent of the Pi TUI." },
      { q: "macOS / Linux?", a: "Only Windows x64 builds for now." },
      { q: "Updates?", a: "The About page offers a one-click update." },
    ],
    footProject: "Project",
    footLanguage: "Language",
    changelogUrl: `${REPO_URL}/blob/main/apps/desktop/resources/CHANGELOG.en.md`,
    footLinks: {
      source: "Source",
      changelog: "Changelog",
      issues: "Issues",
      license: "MIT License",
      pi: "Pi",
    },
  },
}
