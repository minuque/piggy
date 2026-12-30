/** 跨设备通用的用户偏好：落在 gateway 的 preferences.json，localStorage 只是首屏镜像。 */
export type UserThemeMode = "auto" | "light" | "dark"

export type UserLightTheme =
  | "piggy-light"
  | "winc-day"
  | "winc-paper"
  | "sky"
  | "paper"
  | "mist"
  | "veil-snow"
  | "veil-linen"

export type UserDarkTheme =
  | "piggy-dark"
  | "winc-night"
  | "winc-slate"
  | "ink"
  | "midnight"
  | "dusk"
  | "veil-night"
  | "veil-umber"

export type UserPalette =
  | "piggy"
  | "catppuccin"
  | "rose-pine"
  | "solarized"
  | "gruvbox"
  | "nord"
  | "tokyo-night"
  | "dracula"

export type UserCodeTheme =
  | "github"
  | "catppuccin"
  | "rose-pine"
  | "solarized"
  | "gruvbox"
  | "one"
  | "vitesse"
  | "everforest"
  | "kanagawa"
  | "ayu"
  | "night-owl"
  | "material"
  | "vscode"
  | "tokyo-night"

export type UserLocale = "en" | "zh-CN"

export type UserChatMaxWidth = number

export type UserSidebarMode = "folders" | "inbox"

export type NotifyPosition =
  | "top-left"
  | "top-center"
  | "top-right"
  | "bottom-left"
  | "bottom-center"
  | "bottom-right"

export type NotifySound =
  | "none"
  | "zeron-done"
  | "zeron-request"
  | "zeron-attention"
  | "chime"
  | "rise"
  | "error-low"

export type UserRailSection = "environment" | "git" | "context" | "tasks"

export interface UserRailLayout {
  closed: UserRailSection[]
  hidden: UserRailSection[]
}

export interface UserUsageView {
  range: "today" | "7d" | "30d" | "90d" | "all"
  chartKind: "line" | "bar"
  chartMetric: "tokens" | "cost"
  heatmapMode: "week" | "month"
  breakdownTab: "models" | "projects" | "providers" | "sessions"
  quotaMode: "used" | "left"
}

export type ProjectIcon =
  | { kind: "glyph"; glyph: string; color: string }
  | { kind: "emoji"; emoji: string }
  | { kind: "image"; dataUrl: string }

export interface UserPreferences {
  theme: UserThemeMode
  lightTheme: UserLightTheme
  darkTheme: UserDarkTheme
  palette: UserPalette
  codeTheme: UserCodeTheme
  uiFont: string
  uiSize: number
  markdownFont: string
  markdownSize: number
  codeFont: string
  codeSize: number
  contrast: number
  locale: UserLocale
  chatMaxWidth: UserChatMaxWidth
  sessionNotify: boolean
  notify: boolean
  notifyComplete: boolean
  notifyInput: boolean
  notifyError: boolean
  notifySound: boolean
  notifyVolume: number
  notifyCompleteSound: NotifySound
  notifyInputSound: NotifySound
  notifyErrorSound: NotifySound
  notifySessionPosition: NotifyPosition
  notifyToastPosition: NotifyPosition
  composerRichText: boolean
  glass: boolean
  userName: string
  userAvatar: string
  onboarded: boolean
  clickSound: boolean
  favoriteModels: string[]
  railLayout: UserRailLayout
  sidebarMode: UserSidebarMode
  sidebarWorkingShelf: boolean
  showMetrics: boolean
  projectIcons: Record<string, ProjectIcon>
  pinnedProjects: string[]
  sidebarProjectFilter: string[]
  usageView: UserUsageView
}

export type UserPreferencesPatch = Partial<UserPreferences>
