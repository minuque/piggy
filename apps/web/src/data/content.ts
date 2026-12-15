export type Locale = "zh" | "en"

export interface ShotItem {
  id: string
  labelKey: string
}

export const REPO_URL = "https://github.com/minuque/piggy"
export const RELEASES_URL = "https://github.com/minuque/piggy/releases/latest"
export const LICENSE_URL = "https://github.com/minuque/piggy/blob/main/LICENSE"

export const SHOTS: ShotItem[] = [
  { id: "rich", labelKey: "shot_rich" },
  { id: "ask", labelKey: "shot_ask" },
  { id: "queue", labelKey: "shot_queue" },
  { id: "ext", labelKey: "shot_ext" },
  { id: "settings", labelKey: "shot_settings" },
]

export const TEXT: Record<Locale, Record<string, string>> = {
  zh: {
    page_title: "piggy — pi agent gui",
    aria_theme: "切换浅色/深色外观",
    aria_lang: "切换语言",
    nav_download: "下载",
    cta_download: "下载 Windows (.exe)",
    shot_rich: "工作台",
    shot_ask: "问答板",
    shot_queue: "队列与引导",
    shot_ext: "扩展交互",
    shot_settings: "扩展控制",
  },
  en: {
    page_title: "piggy — pi agent gui",
    aria_theme: "Toggle light/dark appearance",
    aria_lang: "Switch language",
    nav_download: "Download",
    cta_download: "Download (.exe)",
    shot_rich: "Workbench",
    shot_ask: "Board",
    shot_queue: "Queue & Steer",
    shot_ext: "Extensions",
    shot_settings: "Controls",
  },
}
