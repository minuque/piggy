import pkg from "../../../../package.json"

export type Locale = "zh" | "en"

export const VERSION = pkg.version
export const NODE_RANGE = pkg.engines.node
export const PI_RANGE = "^1.7.0"

export const REPO_URL = "https://github.com/minuque/piggy"
export const SETUP_FILE = `piggy-setup-${VERSION}-amd64.exe`
export const SETUP_URL = `${REPO_URL}/releases/download/v${VERSION}/${SETUP_FILE}`
export const ISSUES_URL = `${REPO_URL}/issues`
export const LICENSE_URL = `${REPO_URL}/blob/main/LICENSE`
export const PI_URL = "https://pi.dev"

export interface Copy {
  htmlLang: string
  pageTitle: string
  description: string
  ariaTheme: string
  langLabel: string
  heroTitle: string
  heroLede: string
  download: string
  source: string
  requirements: string
  shotAlt: string
  slogan: [string, string, string]
  faqTitle: string
  faq: { q: string; a: string }[]
  footProject: string
  footLanguage: string
  changelogUrl: string
  footLinks: { source: string; changelog: string; issues: string; license: string; pi: string }
}

export const COPY: Record<Locale, Copy> = {
  zh: {
    htmlLang: "zh-CN",
    pageTitle: "piggy — Pi agent 的原生桌面 GUI",
    description:
      "本地优先、Go 原生渲染的 Pi coding agent 桌面客户端，沿用你已装好的 Pi、模型与扩展。",
    ariaTheme: "切换浅色/深色外观",
    langLabel: "English",
    heroTitle: "Pi agent 的\n原生桌面 GUI",
    heroLede: "本地优先，Go 原生渲染。沿用你已装好的 Pi、模型与扩展。",
    download: "下载 Windows 版",
    source: "GitHub",
    requirements: `Windows 10 / 11 x64 · Node ${NODE_RANGE} · Pi ${PI_RANGE}，首次启动可代装`,
    shotAlt: "piggy 主窗口：会话列表、对话与模型选择",
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    faqTitle: "常见问题",
    faq: [
      {
        q: "piggy 和 Pi CLI 是什么关系？",
        a: "piggy 是 Pi coding agent 的桌面 GUI。它调用你本机安装的 Pi，会话与终端里的 Pi 互通。",
      },
      { q: "需要另外购买 API 吗？", a: "不需要。piggy 使用你在 Pi 里已配置的模型与订阅。" },
      { q: "数据存在哪里？", a: "全部在本机。piggy 没有服务端，也不收集使用数据。" },
      {
        q: "我现有的 Pi 扩展能用吗？",
        a: "能。Pi 扩展在 piggy 里单独分组，启停与 Pi TUI 互不影响。",
      },
      { q: "支持 macOS 或 Linux 吗？", a: "目前只发布 Windows x64 版本。" },
      { q: "怎么更新？", a: "应用内检测到新版时在关于页提示，一键更新。" },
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
    pageTitle: "piggy — a native desktop GUI for Pi agent",
    description:
      "A local-first, natively rendered desktop client for the Pi coding agent. Uses the Pi, models and extensions you already have.",
    ariaTheme: "Toggle light/dark appearance",
    langLabel: "简体中文",
    heroTitle: "A native desktop\nGUI for Pi agent",
    heroLede:
      "Local-first and natively rendered in Go. Uses the Pi, models and extensions you already have.",
    download: "Download for Windows",
    source: "GitHub",
    requirements: `Windows 10 / 11 x64 · Node ${NODE_RANGE} · Pi ${PI_RANGE}, installed for you on first run`,
    shotAlt: "piggy main window: session list, chat and model picker",
    slogan: ["There are many agent harnesses,", "but this one is ", "yours"],
    faqTitle: "FAQ",
    faq: [
      {
        q: "How does piggy relate to the Pi CLI?",
        a: "piggy is a desktop GUI for the Pi coding agent. It runs the Pi installed on your machine, and sessions are shared with Pi in the terminal.",
      },
      {
        q: "Do I need another API plan?",
        a: "No. piggy uses the models and subscriptions you configured in Pi.",
      },
      {
        q: "Where is my data?",
        a: "On your machine. piggy has no server and collects no usage data.",
      },
      {
        q: "Do my Pi extensions work?",
        a: "Yes. Pi extensions get their own group, enabled independently of the Pi TUI.",
      },
      { q: "macOS or Linux?", a: "Only Windows x64 builds are published for now." },
      {
        q: "How do updates work?",
        a: "When a new version is out, the About page offers a one-click update.",
      },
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
