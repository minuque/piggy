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
const UNIX_INSTALL = `curl -fsSL ${DOWNLOAD_BASE || `${REPO_URL}/releases/latest/download`}/install.sh | sh`
export const ISSUES_URL = `${REPO_URL}/issues`

export interface LanguageOption {
  code: Locale
  name: string
  hreflang: string
}

export interface Stat {
  value: string
  caption: string
}

export interface Platform {
  os: "windows" | "macos" | "linux"
  name: string
  status: "available" | "soon"
  detail?: string
  badge?: string
  downloads?: { label: string; href: string }[]
  command?: { note: string; text: string }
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
  downloadMac: string
  downloadLinux: string
  source: string
  shotAlt: string
  archAlt: string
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
    shotAlt: "piggy 主窗口：会话列表、对话与模型选择",
    archAlt: "piggy 架构：Go 原生渲染层、本机网关与 Pi 代理运行时",
    stats: [
      { value: "Go", caption: "原生渲染" },
      { value: "0", caption: "数据收集" },
      { value: "100%", caption: "本机" },
    ],
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    downloadTitle: "下载 piggy",
    downloadLede: "MIT 许可，免费使用。提供 Windows、macOS 与 Linux 版本。",
    platforms: [
      {
        os: "windows",
        name: "Windows",
        status: "available",
        detail: "x64 安装包（.exe）",
        downloads: [{ label: "下载 Windows 版", href: SETUP_URL }],
      },
      {
        os: "macos",
        name: "macOS",
        status: "available",
        detail: "macOS 13 及以上",
        downloads: [
          { label: "Apple 芯片", href: MAC_ARM_URL },
          { label: "Intel", href: MAC_INTEL_URL },
        ],
        command: { note: "推荐在终端安装，打开时不会被系统拦截", text: UNIX_INSTALL },
      },
      {
        os: "linux",
        name: "Linux",
        status: "available",
        detail: "x64（Ubuntu / Debian）",
        downloads: [{ label: "下载 .deb 包", href: LINUX_DEB_URL }],
        command: { note: "推荐在终端安装，支持应用内更新", text: UNIX_INSTALL },
      },
    ],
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
    footLanguage: "语言",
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
    shotAlt: "piggy main window: session list, chat and model picker",
    archAlt: "piggy architecture: Go native shell, local gateway and Pi agent runtime",
    stats: [
      { value: "Go", caption: "native rendering" },
      { value: "0", caption: "data collected" },
      { value: "100%", caption: "on your machine" },
    ],
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    downloadTitle: "Download piggy",
    downloadLede: "Free under the MIT license. Available for Windows, macOS, and Linux.",
    platforms: [
      {
        os: "windows",
        name: "Windows",
        status: "available",
        detail: "x64 installer (.exe)",
        downloads: [{ label: "Download for Windows", href: SETUP_URL }],
      },
      {
        os: "macos",
        name: "macOS",
        status: "available",
        detail: "macOS 13 or later",
        downloads: [
          { label: "Apple silicon", href: MAC_ARM_URL },
          { label: "Intel", href: MAC_INTEL_URL },
        ],
        command: {
          note: "Recommended: install from Terminal to avoid the security prompt",
          text: UNIX_INSTALL,
        },
      },
      {
        os: "linux",
        name: "Linux",
        status: "available",
        detail: "x64 (Ubuntu / Debian)",
        downloads: [{ label: "Download .deb", href: LINUX_DEB_URL }],
        command: {
          note: "Recommended: install from Terminal for in-app updates",
          text: UNIX_INSTALL,
        },
      },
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
    footLanguage: "Language",
    changelogUrl: `${REPO_URL}/blob/main/apps/desktop/resources/CHANGELOG.en.md`,
    footLinks: {
      source: "GitHub",
      changelog: "Changelog",
      issues: "Issues",
    },
  },
}
