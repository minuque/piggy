import pkg from "../../../../package.json"

export type Locale = "zh" | "en"

export const VERSION = pkg.version

export const REPO_URL = "https://github.com/minuque/piggy"
const DOWNLOAD_BASE = (import.meta.env.PUBLIC_DOWNLOAD_BASE ?? "").trim().replace(/\/+$/, "")
const downloadUrl = (file: string) =>
  DOWNLOAD_BASE ? `${DOWNLOAD_BASE}/${file}` : `${REPO_URL}/releases/download/v${VERSION}/${file}`
export const SETUP_URL = downloadUrl(`piggy-setup-${VERSION}-amd64.exe`)
const MAC_ARM_URL = downloadUrl(`piggy-${VERSION}-arm64.dmg`)
const MAC_INTEL_URL = downloadUrl(`piggy-${VERSION}-amd64.dmg`)
const LINUX_DEB_URL = downloadUrl(`piggy_${VERSION}_amd64.deb`)
const SCRIPT_BASE = DOWNLOAD_BASE || `${REPO_URL}/releases/latest/download`
const UNIX_INSTALL = `curl -fsSL ${SCRIPT_BASE}/install.sh | sh`
const WIN_INSTALL = `irm ${SCRIPT_BASE}/install.ps1 | iex`
export const ISSUES_URL = `${REPO_URL}/issues`

export interface LanguageOption {
  code: Locale
  name: string
  hreflang: string
}

export interface SceneItem {
  id: string
  label: string
  alt: string
  darkImg: string
  lightImg: string
}

export interface Stat {
  value: string
  caption: string
}

export interface Platform {
  os: "windows" | "macos" | "linux"
  name: string
  details: string[]
  downloads: { label: string; href: string }[]
}

export interface CliTab {
  id: "unix" | "win"
  label: string
  prompt: string
  command: string
  notes: string[]
}

export interface CliInstall {
  badge: string
  copy: string
  copied: string
  tabs: CliTab[]
}

export interface Copy {
  htmlLang: string
  pageTitle: string
  description: string
  navLabel: string
  navDownload: string
  langLabel: string
  languages: LanguageOption[]
  themeToLight: string
  themeToDark: string
  heroTitle: string
  heroLede: string
  download: string
  downloadMac: string
  downloadLinux: string
  source: string
  scenesLabel: string
  scenes: SceneItem[]
  showcaseCaption: string
  archAlt: string
  stats: Stat[]
  slogan: [string, string, string]
  downloadTitle: string
  downloadLicense: string
  platforms: Platform[]
  cli: CliInstall
  faqTitle: string
  faq: { q: string; a: string }[]
  footProject: string
  changelogUrl: string
  footLinks: { source: string; changelog: string; issues: string }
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
    navLabel: "主导航",
    navDownload: "下载",
    langLabel: "选择语言",
    languages: LANGUAGES,
    themeToLight: "切换到浅色主题",
    themeToDark: "切换到深色主题",
    heroTitle: "Pi 的\n原生桌面端",
    heroLede: "本地优先，Go 原生渲染。沿用你已装好的 Pi、模型与扩展。",
    download: "下载 Windows 版",
    downloadMac: "下载 macOS 版",
    downloadLinux: "下载 Linux 版",
    source: "GitHub",
    scenesLabel: "界面场景预览",
    scenes: [
      {
        id: "chat",
        label: "对话与工具",
        alt: "piggy 主窗口：会话列表、工具调用、Shell 命令与模型切换",
        darkImg: "img/scene-chat-dark.webp",
        lightImg: "img/scene-chat-light.webp",
      },
      {
        id: "tasks",
        label: "子代理与任务",
        alt: "piggy 子代理与后台任务：并行子代理会话、后台命令状态与实时进度条",
        darkImg: "img/scene-tasks-dark.webp",
        lightImg: "img/scene-tasks-light.webp",
      },
      {
        id: "inbox",
        label: "收件箱侧栏",
        alt: "piggy 收件箱侧栏：跨项目的会话排成一列，运行中的单独归组",
        darkImg: "img/scene-inbox-dark.webp",
        lightImg: "img/scene-inbox-light.webp",
      },
      {
        id: "ask",
        label: "结构化提问",
        alt: "piggy 提问交互：已回答记录卡、附件引用与多步选择浮板",
        darkImg: "img/scene-ask-dark.webp",
        lightImg: "img/scene-ask-light.webp",
      },
      {
        id: "diff",
        label: "Git Diff",
        alt: "piggy 工作区与 Git Diff：对话旁展开实时代码变更对比",
        darkImg: "img/scene-diff-dark.webp",
        lightImg: "img/scene-diff-light.webp",
      },
      {
        id: "context",
        label: "上下文透视",
        alt: "piggy 上下文透视：系统提示、工具、消息占比拆解与会话统计",
        darkImg: "img/scene-context-dark.webp",
        lightImg: "img/scene-context-light.webp",
      },
      {
        id: "usage",
        label: "用量统计",
        alt: "piggy 用量统计：多供应商额度、费用汇总、趋势折线与活跃日历",
        darkImg: "img/scene-usage-dark.webp",
        lightImg: "img/scene-usage-light.webp",
      },
    ],
    showcaseCaption: "以 Pi 为最小可塑内核，能力靠扩展按需长出来。",
    archAlt: "piggy 架构：Go 原生渲染层、本机网关与 Pi 代理运行时",
    stats: [
      { value: "Go", caption: "原生渲染" },
      { value: "0", caption: "数据收集" },
      { value: "100%", caption: "本机" },
    ],
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    downloadTitle: "下载 piggy",
    downloadLicense: "MIT 许可，免费使用",
    platforms: [
      {
        os: "windows",
        name: "Windows",
        details: ["Windows 10 / 11", "x64"],
        downloads: [{ label: "下载安装包 (.exe)", href: SETUP_URL }],
      },
      {
        os: "macos",
        name: "macOS",
        details: ["macOS 13+", "Apple 芯片 / Intel"],
        downloads: [
          { label: "Apple 芯片", href: MAC_ARM_URL },
          { label: "Intel", href: MAC_INTEL_URL },
        ],
      },
      {
        os: "linux",
        name: "Linux",
        details: ["x64", "Ubuntu / Debian 及其他发行版"],
        downloads: [{ label: "下载 .deb", href: LINUX_DEB_URL }],
      },
    ],
    cli: {
      badge: "终端一键安装",
      copy: "复制",
      copied: "已复制",
      tabs: [
        {
          id: "unix",
          label: "macOS / Linux",
          prompt: "$",
          command: UNIX_INSTALL,
          notes: ["自动匹配架构", "免安全拦截", "支持应用内更新"],
        },
        {
          id: "win",
          label: "Windows",
          prompt: ">",
          command: WIN_INSTALL,
          notes: ["PowerShell 静默安装", "自动校验 SHA-256"],
        },
      ],
    },
    faqTitle: "常见问题",
    faq: [
      { q: "和 Pi CLI 什么关系？", a: "调用本机安装的 Pi，会话与终端里的 Pi 互通。" },
      { q: "要另买 API 吗？", a: "不用，沿用 Pi 里已配置的模型与订阅。" },
      { q: "数据存在哪？", a: "全在本机。没有服务端，不收集使用数据。" },
      { q: "Pi 扩展能用吗？", a: "能。单独分组启停，不影响 Pi TUI。" },
      {
        q: "支持 macOS / Linux 吗？",
        a: "macOS 支持 Apple 芯片与 Intel；Linux 提供 x64 安装包（.deb）与终端安装。",
      },
      {
        q: "macOS 提示无法验证开发者？",
        a: "应用还没做苹果公证。到系统设置的“隐私与安全性”里点“仍要打开”，或改用终端命令安装。",
      },
    ],
    footProject: "项目",
    changelogUrl: `${REPO_URL}/blob/main/apps/desktop/resources/CHANGELOG.md`,
    footLinks: {
      source: "GitHub",
      changelog: "更新日志",
      issues: "反馈问题",
    },
  },
  en: {
    htmlLang: "en",
    pageTitle: "piggy — a native desktop app for Pi",
    description:
      "A local-first, natively rendered desktop client for the Pi coding agent. Uses the Pi, models and extensions you already have.",
    navLabel: "Main navigation",
    navDownload: "Download",
    langLabel: "Choose language",
    languages: LANGUAGES,
    themeToLight: "Switch to light theme",
    themeToDark: "Switch to dark theme",
    heroTitle: "A native desktop app\nfor Pi",
    heroLede:
      "Local-first and natively rendered in Go. Uses the Pi, models and extensions you already have.",
    download: "Download for Windows",
    downloadMac: "Download for macOS",
    downloadLinux: "Download for Linux",
    source: "GitHub",
    scenesLabel: "Product preview scenes",
    scenes: [
      {
        id: "chat",
        label: "Chat & tools",
        alt: "piggy main window: sessions, tool calls, shell runs and model switcher",
        darkImg: "img/scene-chat-en-dark.webp",
        lightImg: "img/scene-chat-en-light.webp",
      },
      {
        id: "tasks",
        label: "Subagents",
        alt: "piggy subagents and background tasks: parallel agent sessions, live command runs and progress bar",
        darkImg: "img/scene-tasks-en-dark.webp",
        lightImg: "img/scene-tasks-en-light.webp",
      },
      {
        id: "inbox",
        label: "Inbox",
        alt: "piggy inbox sidebar: sessions from every project in one list, with running ones grouped",
        darkImg: "img/scene-inbox-en-dark.webp",
        lightImg: "img/scene-inbox-en-light.webp",
      },
      {
        id: "ask",
        label: "Guided Q&A",
        alt: "piggy structured questions: answered decision cards, file attachments and multi-step choice tray",
        darkImg: "img/scene-ask-en-dark.webp",
        lightImg: "img/scene-ask-en-light.webp",
      },
      {
        id: "diff",
        label: "Git Diff",
        alt: "piggy workspace and Git diff drawer beside the conversation",
        darkImg: "img/scene-diff-en-dark.webp",
        lightImg: "img/scene-diff-en-light.webp",
      },
      {
        id: "context",
        label: "Context",
        alt: "piggy context inspector: breakdown of system prompt, tools, messages and live session stats",
        darkImg: "img/scene-context-en-dark.webp",
        lightImg: "img/scene-context-en-light.webp",
      },
      {
        id: "usage",
        label: "Usage",
        alt: "piggy usage overview: provider quotas, cost summary, trend chart and activity calendar",
        darkImg: "img/scene-usage-en-dark.webp",
        lightImg: "img/scene-usage-en-light.webp",
      },
    ],
    showcaseCaption:
      "Pi as a minimal, malleable core — capabilities grow on demand through extensions.",
    archAlt: "piggy architecture: Go native shell, local gateway and Pi agent runtime",
    stats: [
      { value: "Go", caption: "native rendering" },
      { value: "0", caption: "data collected" },
      { value: "100%", caption: "on your machine" },
    ],
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    downloadTitle: "Download piggy",
    downloadLicense: "Free under the MIT license",
    platforms: [
      {
        os: "windows",
        name: "Windows",
        details: ["Windows 10 / 11", "x64"],
        downloads: [{ label: "Download (.exe)", href: SETUP_URL }],
      },
      {
        os: "macos",
        name: "macOS",
        details: ["macOS 13+", "Apple silicon / Intel"],
        downloads: [
          { label: "Apple silicon", href: MAC_ARM_URL },
          { label: "Intel", href: MAC_INTEL_URL },
        ],
      },
      {
        os: "linux",
        name: "Linux",
        details: ["x64", "Ubuntu / Debian & others"],
        downloads: [{ label: "Download .deb", href: LINUX_DEB_URL }],
      },
    ],
    cli: {
      badge: "Install from Terminal",
      copy: "Copy",
      copied: "Copied",
      tabs: [
        {
          id: "unix",
          label: "macOS / Linux",
          prompt: "$",
          command: UNIX_INSTALL,
          notes: ["Auto-detects architecture", "No Gatekeeper prompt", "In-app updates"],
        },
        {
          id: "win",
          label: "Windows",
          prompt: ">",
          command: WIN_INSTALL,
          notes: ["Silent PowerShell install", "SHA-256 verified"],
        },
      ],
    },
    faqTitle: "FAQ",
    faq: [
      {
        q: "Relation to the Pi CLI?",
        a: "Runs your local Pi. Sessions are shared with the terminal.",
      },
      { q: "Another API plan?", a: "No. It uses the models and subscriptions set up in Pi." },
      { q: "Where is my data?", a: "On your machine. No server, no usage tracking." },
      { q: "Pi extensions?", a: "Supported, in their own group, independent of the Pi TUI." },
      {
        q: "macOS / Linux?",
        a: "macOS runs on Apple silicon and Intel. Linux ships as an x64 .deb package and a Terminal installer.",
      },
      {
        q: "macOS can't verify the developer?",
        a: "The app isn't notarized by Apple yet. Choose Open Anyway under Privacy & Security in System Settings, or install from Terminal.",
      },
    ],
    footProject: "Project",
    changelogUrl: `${REPO_URL}/blob/main/apps/desktop/resources/CHANGELOG.en.md`,
    footLinks: {
      source: "GitHub",
      changelog: "Changelog",
      issues: "Issues",
    },
  },
}
