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
export const INSTALL_CMD = `irm ${REPO_URL}/releases/latest/download/install.ps1 | iex`

export const SHOT_IDS = ["rich", "ask", "queue", "ext", "settings"] as const
export type ShotId = (typeof SHOT_IDS)[number]

export interface Copy {
  htmlLang: string
  pageTitle: string
  description: string
  ariaTheme: string
  langLabel: string
  heroTitle: string
  heroLede: string
  installLabel: string
  installTabs: { setup: string; powershell: string }
  download: string
  copy: string
  copied: string
  requirements: string
  stories: Record<ShotId, { title: string; body: string }>
  footProject: string
  footLanguage: string
  changelogUrl: string
  footLinks: { source: string; changelog: string; issues: string; license: string; pi: string }
}

export const COPY: Record<Locale, Copy> = {
  zh: {
    htmlLang: "zh-CN",
    pageTitle: "piggy — Pi agent 的原生桌面工作台",
    description:
      "本地优先、Go 原生渲染的 Pi coding agent 桌面客户端，沿用你已装好的 Pi、模型与扩展。",
    ariaTheme: "切换浅色/深色外观",
    langLabel: "English",
    heroTitle: "Pi agent 的\n原生桌面工作台",
    heroLede: "本地优先，Go 原生渲染。沿用你已装好的 Pi、模型与扩展。",
    installLabel: "安装方式",
    installTabs: { setup: "安装包", powershell: "PowerShell" },
    download: "下载",
    copy: "复制",
    copied: "已复制",
    requirements: `Windows 10 / 11 x64 · Node ${NODE_RANGE} · Pi ${PI_RANGE}，首次启动可代装`,
    stories: {
      rich: { title: "一个主区", body: "对话、文件、Git、终端与浏览器在同一个窗口里切换。" },
      ask: { title: "点选作答", body: "agent 提问时弹出问答板，支持多选与附件。" },
      queue: { title: "随时引导", body: "上一轮还在跑也能发消息：排队等候，或立即引导。" },
      ext: { title: "扩展即界面", body: "扩展的状态、卡片与对话框都按原生控件渲染。" },
      settings: {
        title: "两套扩展，各自启停",
        body: "Piggy 扩展与 Pi 扩展分组管理，和 Pi TUI 互不影响。",
      },
    },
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
    pageTitle: "piggy — a native desktop workbench for Pi agent",
    description:
      "A local-first, natively rendered desktop client for the Pi coding agent. Uses the Pi, models and extensions you already have.",
    ariaTheme: "Toggle light/dark appearance",
    langLabel: "简体中文",
    heroTitle: "A native desktop\nworkbench for Pi agent",
    heroLede:
      "Local-first and natively rendered in Go. Uses the Pi, models and extensions you already have.",
    installLabel: "Install method",
    installTabs: { setup: "Installer", powershell: "PowerShell" },
    download: "Download",
    copy: "Copy",
    copied: "Copied",
    requirements: `Windows 10 / 11 x64 · Node ${NODE_RANGE} · Pi ${PI_RANGE}, installed for you on first run`,
    stories: {
      rich: {
        title: "One main area",
        body: "Chat, files, Git, terminal and browser in a single window.",
      },
      ask: {
        title: "Answer with a click",
        body: "Agent questions open an ask board with multi-select and attachments.",
      },
      queue: {
        title: "Steer anytime",
        body: "Send while a turn is running: queue it, or steer right away.",
      },
      ext: {
        title: "Extensions as UI",
        body: "Extension status, cards and dialogs render as native controls.",
      },
      settings: {
        title: "Two extension sets",
        body: "Piggy and Pi extensions are managed apart, independent of the Pi TUI.",
      },
    },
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
