import pkg from "../../../../package.json"

export type Locale = "zh" | "en"

export const VERSION = pkg.version
export const NODE_RANGE = pkg.engines.node
export const PI_RANGE = "^1.7.0"

export const REPO_URL = "https://github.com/minuque/piggy"
export const RELEASES_URL = `${REPO_URL}/releases/latest`
export const CHANGELOG_URL = `${REPO_URL}/blob/main/apps/desktop/resources/CHANGELOG.md`
export const CHANGELOG_EN_URL = `${REPO_URL}/blob/main/apps/desktop/resources/CHANGELOG.en.md`
export const ISSUES_URL = `${REPO_URL}/issues`
export const LICENSE_URL = `${REPO_URL}/blob/main/LICENSE`
export const PI_URL = "https://pi.dev"
export const INSTALL_CMD = `irm ${REPO_URL}/releases/latest/download/install.ps1 | iex`

export const SHOT_IDS = ["rich", "ask", "queue", "ext", "settings"] as const
export type ShotId = (typeof SHOT_IDS)[number]

interface Item {
  title: string
  body: string
}

export interface Copy {
  htmlLang: string
  pageTitle: string
  description: string
  ariaTheme: string
  langLabel: string
  navDownload: string
  heroTitle: string
  heroLede: string
  ctaDownload: string
  ctaSource: string
  heroMeta: string[]
  galleryLabel: string
  shots: Record<ShotId, Item>
  whyTitle: string
  why: Item[]
  installTitle: string
  installLede: string
  installCmdLabel: string
  copy: string
  copied: string
  requirements: { term: string; value: string }[]
  openTitle: string
  openLede: string
  openFacts: { term: string; value: string; href: string }[]
  faqTitle: string
  faq: { q: string; a: string }[]
  closingTitle: string
  footProduct: string
  footProject: string
  footLanguage: string
  changelogUrl: string
  footLinks: {
    download: string
    changelog: string
    source: string
    issues: string
    license: string
    pi: string
  }
}

export const COPY: Record<Locale, Copy> = {
  zh: {
    htmlLang: "zh-CN",
    pageTitle: "piggy — Pi agent 的原生桌面工作台",
    description:
      "本地优先、Go 原生渲染的 Pi coding agent 桌面客户端，沿用你已装好的 Pi、模型与扩展。",
    ariaTheme: "切换浅色/深色外观",
    langLabel: "English",
    navDownload: "下载",
    heroTitle: "Pi agent 的\n原生桌面工作台",
    heroLede: "本地优先，Go 原生渲染。沿用你已装好的 Pi、模型与扩展。",
    ctaDownload: "下载 Windows 版",
    ctaSource: "查看源码",
    heroMeta: [`v${VERSION}`, "Windows x64", "MIT"],
    galleryLabel: "界面预览",
    shots: {
      rich: { title: "工作台", body: "对话、文件、Git、终端与浏览器共用一个主区。" },
      ask: { title: "问答板", body: "agent 提问时直接点选作答，支持多选与附件。" },
      queue: { title: "队列与引导", body: "上一轮未结束也能发消息，排队或立即引导。" },
      ext: { title: "扩展交互", body: "扩展的状态、卡片与对话框按原生控件渲染。" },
      settings: { title: "扩展控制", body: "Piggy 与 Pi 扩展分组启停，互不影响。" },
    },
    whyTitle: "为什么用 piggy",
    why: [
      { title: "本地优先", body: "无账号，无云端中转。会话、配置与密钥都留在本机。" },
      { title: "原生渲染", body: "Go 写成，不套浏览器壳。启动快，内存占用低。" },
      { title: "沿用 Pi", body: "模型、订阅、扩展与技能直接复用你现有的 Pi 配置。" },
    ],
    installTitle: "安装",
    installLede: "下载安装包双击运行，或在 PowerShell 里用一行命令安装。",
    installCmdLabel: "PowerShell",
    copy: "复制",
    copied: "已复制",
    requirements: [
      { term: "系统", value: "Windows 10 / 11 x64" },
      { term: "Node.js", value: NODE_RANGE },
      { term: "Pi", value: PI_RANGE },
      { term: "首次启动", value: "检查运行环境，缺 Node 或 Pi 时可代为安装，支持国内镜像" },
    ],
    openTitle: "开源",
    openLede: "早期版本，界面与接口仍在快速迭代。问题与建议请提 Issue。",
    openFacts: [
      { term: "许可证", value: "MIT", href: LICENSE_URL },
      { term: "当前版本", value: `v${VERSION}`, href: RELEASES_URL },
      { term: "更新日志", value: "CHANGELOG", href: CHANGELOG_URL },
      { term: "反馈", value: "GitHub Issues", href: ISSUES_URL },
    ],
    faqTitle: "常见问题",
    faq: [
      {
        q: "piggy 和 Pi CLI 是什么关系？",
        a: "piggy 是 Pi coding agent 的桌面界面。它调用你本机安装的 Pi，会话与终端里的 Pi 互通。",
      },
      { q: "需要另外购买 API 吗？", a: "不需要。piggy 使用你在 Pi 里已配置的模型与订阅。" },
      { q: "数据存在哪里？", a: "全部在本机。piggy 没有服务端，也不收集使用数据。" },
      {
        q: "我现有的 Pi 扩展能用吗？",
        a: "能。Pi 扩展在 piggy 里单独分组，启停与 Pi TUI 互不影响；扩展可通过公开 API 渲染卡片与状态。",
      },
      { q: "支持 macOS 或 Linux 吗？", a: "目前只发布 Windows x64 版本。" },
      { q: "怎么更新？", a: "应用内检测到新版时在关于页提示，一键更新。" },
    ],
    closingTitle: "There are many agent harnesses,\nbut this one is yours.",
    footProduct: "产品",
    footProject: "项目",
    footLanguage: "语言",
    changelogUrl: CHANGELOG_URL,
    footLinks: {
      download: "下载",
      changelog: "更新日志",
      source: "源码",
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
    navDownload: "Download",
    heroTitle: "A native desktop\nworkbench for Pi agent",
    heroLede:
      "Local-first and natively rendered in Go. Uses the Pi, models and extensions you already have.",
    ctaDownload: "Download for Windows",
    ctaSource: "View source",
    heroMeta: [`v${VERSION}`, "Windows x64", "MIT"],
    galleryLabel: "Interface preview",
    shots: {
      rich: {
        title: "Workbench",
        body: "Chat, files, Git, terminal and browser share one main area.",
      },
      ask: {
        title: "Ask board",
        body: "Answer agent questions with a click, with multi-select and attachments.",
      },
      queue: {
        title: "Queue & steer",
        body: "Send while a turn is running, then queue it or steer right away.",
      },
      ext: {
        title: "Extensions",
        body: "Extension status, cards and dialogs render as native controls.",
      },
      settings: { title: "Controls", body: "Enable Piggy and Pi extensions in separate groups." },
    },
    whyTitle: "Why piggy",
    why: [
      {
        title: "Local-first",
        body: "No account, no cloud relay. Sessions, settings and keys stay on your machine.",
      },
      {
        title: "Native",
        body: "Written in Go, not a browser shell. Starts fast and uses little memory.",
      },
      {
        title: "Your Pi",
        body: "Reuses the models, subscriptions, extensions and skills from your Pi setup.",
      },
    ],
    installTitle: "Install",
    installLede: "Run the installer, or install with one PowerShell command.",
    installCmdLabel: "PowerShell",
    copy: "Copy",
    copied: "Copied",
    requirements: [
      { term: "OS", value: "Windows 10 / 11 x64" },
      { term: "Node.js", value: NODE_RANGE },
      { term: "Pi", value: PI_RANGE },
      { term: "First run", value: "Checks the runtime and can install Node and Pi for you" },
    ],
    openTitle: "Open source",
    openLede:
      "Early release: the interface and APIs still change quickly. File issues and ideas on GitHub.",
    openFacts: [
      { term: "License", value: "MIT", href: LICENSE_URL },
      { term: "Version", value: `v${VERSION}`, href: RELEASES_URL },
      { term: "Changelog", value: "CHANGELOG", href: CHANGELOG_EN_URL },
      { term: "Feedback", value: "GitHub Issues", href: ISSUES_URL },
    ],
    faqTitle: "FAQ",
    faq: [
      {
        q: "How does piggy relate to the Pi CLI?",
        a: "piggy is a desktop interface for the Pi coding agent. It runs the Pi installed on your machine, and sessions are shared with Pi in the terminal.",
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
        a: "Yes. Pi extensions get their own group, enabled independently of the Pi TUI, and can render cards and status through the public API.",
      },
      { q: "macOS or Linux?", a: "Only Windows x64 builds are published for now." },
      {
        q: "How do updates work?",
        a: "When a new version is out, the About page offers a one-click update.",
      },
    ],
    closingTitle: "There are many agent harnesses,\nbut this one is yours.",
    footProduct: "Product",
    footProject: "Project",
    footLanguage: "Language",
    changelogUrl: CHANGELOG_EN_URL,
    footLinks: {
      download: "Download",
      changelog: "Changelog",
      source: "Source",
      issues: "Issues",
      license: "MIT License",
      pi: "Pi",
    },
  },
}
