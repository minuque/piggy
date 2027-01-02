import Moon from "kubai-icons/duotone/icons/moon"
import Sun from "kubai-icons/duotone/icons/sun"
import Copy from "kubai-icons/line/icons/copy"
import Download from "kubai-icons/line/icons/download"
import Languages from "kubai-icons/line/icons/languages"
import { animate, bindTrigger, type KubaiIconData } from "kubai-icons/runtime"

const ICONS: Record<string, KubaiIconData> = {
  languages: Languages,
  download: Download,
  copy: Copy,
  moon: Moon,
  sun: Sun,
}
const THEME_KEY = "piggy-theme"

function detectPlatform(): "windows" | "macos" | "linux" {
  const isMac = /Mac/.test(navigator.platform) && navigator.maxTouchPoints <= 1
  if (isMac) return "macos"
  const isLinux = !/Android/i.test(navigator.userAgent) && /Linux/.test(navigator.platform)
  return isLinux ? "linux" : "windows"
}

function initLangChoice() {
  document.querySelectorAll<HTMLAnchorElement>("[data-lang]").forEach((link) => {
    link.addEventListener("click", () => {
      const lang = link.dataset.lang
      if (lang !== "zh" && lang !== "en") return
      try {
        localStorage.setItem("piggy-lang", lang)
      } catch {}
    })
  })
}

function initLangMenu() {
  const menu = document.getElementById("lang-menu")
  const button = document.querySelector<HTMLButtonElement>("[data-lang-toggle]")
  if (!(menu instanceof HTMLElement) || !button) return
  const place = () => {
    const rect = button.getBoundingClientRect()
    menu.style.top = `${Math.round(rect.bottom + 6)}px`
    menu.style.right = `${Math.max(8, Math.round(window.innerWidth - rect.right))}px`
  }
  const isOpen = () => menu.matches(":popover-open")
  menu.addEventListener("beforetoggle", (event) => {
    if ((event as ToggleEvent).newState === "open") place()
  })
  menu.addEventListener("toggle", (event) => {
    const open = (event as ToggleEvent).newState === "open"
    button.setAttribute("aria-expanded", String(open))
    if (open) menu.querySelector<HTMLElement>("[data-current]")?.focus()
  })
  menu.addEventListener("keydown", (event) => {
    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return
    const items = Array.from(menu.querySelectorAll<HTMLAnchorElement>(".lang-option"))
    if (!items.length) return
    event.preventDefault()
    const index = items.indexOf(document.activeElement as HTMLAnchorElement)
    const step = event.key === "ArrowDown" ? 1 : -1
    items[(index + step + items.length) % items.length]?.focus()
  })
  menu.addEventListener("click", (event) => {
    if ((event.target as HTMLElement | null)?.closest("a")) menu.hidePopover()
  })
  window.addEventListener("resize", () => {
    if (isOpen()) place()
  })
  window.addEventListener(
    "scroll",
    () => {
      if (isOpen()) place()
    },
    { passive: true },
  )
}

function initTheme() {
  const root = document.documentElement
  const media = matchMedia("(prefers-color-scheme: dark)")
  const sync = () => {
    const dark = root.dataset.theme !== "light"
    document.querySelectorAll<HTMLElement>("[data-theme-toggle]").forEach((button) => {
      const label = (dark ? button.dataset.labelDark : button.dataset.labelLight) ?? ""
      button.setAttribute("aria-label", label)
      button.title = label
    })
  }
  const set = (theme: "light" | "dark") => {
    root.dataset.theme = theme
    try {
      localStorage.setItem(THEME_KEY, theme)
    } catch {}
    sync()
  }
  document.querySelectorAll<HTMLElement>("[data-theme-toggle]").forEach((button) => {
    button.addEventListener("click", () => {
      set(root.dataset.theme === "light" ? "dark" : "light")
    })
  })
  media.addEventListener("change", sync)
  sync()
}

function initIcons() {
  document.querySelectorAll<HTMLElement>("[data-kubai-icon]").forEach((host) => {
    const name = host.dataset.kubaiIcon
    const icon = name ? ICONS[name] : undefined
    const svg = host.querySelector("svg")
    if (!icon || !svg) return
    const controller = animate(svg, icon)
    const trigger = host.closest<HTMLElement>("[data-kubai-trigger]") ?? host
    bindTrigger(trigger, controller, icon)
  })
}

function initShowcaseTour() {
  const root = document.querySelector<HTMLElement>("[data-showcase-tour]")
  if (!root) return
  const tabs = Array.from(root.querySelectorAll<HTMLButtonElement>("[data-scene-tab]"))
  const panels = Array.from(root.querySelectorAll<HTMLElement>("[data-scene-panel]"))
  if (!tabs.length || !panels.length) return

  const warmPanelImages = (scope: ParentNode) => {
    const themeClass =
      document.documentElement.dataset.theme === "light" ? ".theme-light" : ".theme-dark"
    scope.querySelectorAll<HTMLImageElement>(`img${themeClass}`).forEach((img) => {
      img.loading = "eager"
    })
  }

  const selectScene = (id: string, focusTab = false) => {
    const active = tabs.find((tab) => tab.dataset.sceneTab === id) ?? tabs[0]
    if (!active) return
    const targetId = active.dataset.sceneTab
    tabs.forEach((tab) => {
      const selected = tab === active
      tab.setAttribute("aria-selected", String(selected))
      tab.tabIndex = selected ? 0 : -1
    })
    panels.forEach((panel) => {
      const matched = panel.dataset.scenePanel === targetId
      if (matched) warmPanelImages(panel)
      panel.classList.toggle("is-active", matched)
      panel.setAttribute("aria-hidden", String(!matched))
    })
    if (focusTab) active.focus()
  }

  tabs.forEach((tab, index) => {
    tab.addEventListener("click", () => selectScene(tab.dataset.sceneTab ?? ""))
    tab.addEventListener("keydown", (event) => {
      let nextIndex = -1
      if (event.key === "ArrowRight") nextIndex = (index + 1) % tabs.length
      else if (event.key === "ArrowLeft") nextIndex = (index - 1 + tabs.length) % tabs.length
      else if (event.key === "Home") nextIndex = 0
      else if (event.key === "End") nextIndex = tabs.length - 1
      if (nextIndex < 0) return
      event.preventDefault()
      selectScene(tabs[nextIndex]?.dataset.sceneTab ?? "", true)
    })
  })

  const warmRest = () => warmPanelImages(root)
  const idle = window.requestIdleCallback as
    | ((cb: () => void, opts?: { timeout: number }) => number)
    | undefined
  if (idle) {
    idle(warmRest, { timeout: 1500 })
  } else {
    setTimeout(warmRest, 600)
  }
}

function initPlatformDownload() {
  const platform = detectPlatform()
  document.querySelectorAll<HTMLElement>(".platform-row[data-os]").forEach((row) => {
    row.classList.toggle("is-current", row.dataset.os === platform)
  })
  if (platform === "windows") return
  document.querySelectorAll<HTMLAnchorElement>("[data-mac-label]").forEach((link) => {
    const label = link.querySelector("[data-label]")
    const text = platform === "macos" ? link.dataset.macLabel : link.dataset.linuxLabel
    if (label && text) label.textContent = text
    link.href = "#download-title"
  })
}

function initReveal() {
  const observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (!entry.isIntersecting) return
        entry.target.classList.add("is-visible")
        observer.unobserve(entry.target)
      })
    },
    { rootMargin: "0px 0px -10% 0px" },
  )
  document.querySelectorAll("[data-reveal]").forEach((target) => observer.observe(target))
}

function initNav() {
  const nav = document.querySelector<HTMLElement>(".nav-shell")
  if (!nav) return
  const update = () => nav.classList.toggle("is-scrolled", window.scrollY > 8)
  update()
  window.addEventListener("scroll", update, { passive: true })
}

function initDownloadCli() {
  const root = document.querySelector<HTMLElement>("[data-download-cli]")
  if (!root) return
  const tabs = Array.from(root.querySelectorAll<HTMLButtonElement>("[data-cli-tab]"))
  const notesEl = root.querySelector<HTMLElement>("[data-cli-notes-el]")
  const promptEl = root.querySelector<HTMLElement>("[data-cli-prompt-el]")
  const codeEl = root.querySelector<HTMLElement>("[data-cli-code]")
  const copyBtn = root.querySelector<HTMLButtonElement>("[data-cli-copy]")
  const copyText = copyBtn?.querySelector<HTMLElement>("[data-copy-text]")
  if (!tabs.length || !codeEl || !copyBtn) return

  let currentCommand = codeEl.textContent?.trim() ?? ""
  let resetTimer: number | undefined

  const resetCopy = () => {
    clearTimeout(resetTimer)
    copyBtn.dataset.copied = "false"
    if (copyText) copyText.textContent = copyBtn.dataset.copyLabel ?? ""
  }

  const renderNotes = (raw: string | undefined) => {
    if (!notesEl || !raw) return
    try {
      const list = JSON.parse(raw) as string[]
      notesEl.replaceChildren(
        ...list.map((text) => {
          const span = document.createElement("span")
          span.textContent = text
          return span
        }),
      )
    } catch {}
  }

  const selectTab = (id: string, focusTab = false) => {
    const active = tabs.find((tab) => tab.dataset.cliTab === id) ?? tabs[0]
    if (!active) return
    tabs.forEach((tab) => {
      const selected = tab === active
      tab.setAttribute("aria-selected", String(selected))
      tab.tabIndex = selected ? 0 : -1
    })
    currentCommand = active.dataset.cliCommand ?? ""
    codeEl.textContent = currentCommand
    if (promptEl) promptEl.textContent = active.dataset.cliPrompt ?? "$"
    renderNotes(active.dataset.cliNotes)
    resetCopy()
    if (focusTab) active.focus()
  }

  tabs.forEach((tab, index) => {
    tab.addEventListener("click", () => selectTab(tab.dataset.cliTab ?? "unix"))
    tab.addEventListener("keydown", (event) => {
      if (event.key !== "ArrowRight" && event.key !== "ArrowLeft") return
      event.preventDefault()
      const next = tabs[(index + (event.key === "ArrowRight" ? 1 : tabs.length - 1)) % tabs.length]
      selectTab(next?.dataset.cliTab ?? "unix", true)
    })
  })

  copyBtn.addEventListener("click", () => {
    navigator.clipboard?.writeText(currentCommand).catch(() => {})
    clearTimeout(resetTimer)
    copyBtn.dataset.copied = "true"
    if (copyText) copyText.textContent = copyBtn.dataset.copiedLabel ?? ""
    resetTimer = window.setTimeout(resetCopy, 1500)
  })

  if (detectPlatform() === "windows") selectTab("win")
}

export function initLanding() {
  initLangChoice()
  initLangMenu()
  initTheme()
  initIcons()
  initNav()
  initShowcaseTour()
  initPlatformDownload()
  initDownloadCli()
  initReveal()
}
