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

function initPlatformDownload() {
  const isMac = /Mac/.test(navigator.platform) && navigator.maxTouchPoints <= 1
  const isLinux =
    !isMac && !/Android/i.test(navigator.userAgent) && /Linux/.test(navigator.platform)
  if (!isMac && !isLinux) return
  document.querySelectorAll<HTMLAnchorElement>("[data-mac-label]").forEach((link) => {
    const label = link.querySelector("[data-label]")
    const text = isMac ? link.dataset.macLabel : link.dataset.linuxLabel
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
    { rootMargin: "0px 0px -12% 0px" },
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
  const noteEl = root.querySelector<HTMLElement>("[data-cli-note]")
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

  const selectTab = (id: string) => {
    const active = tabs.find((tab) => tab.dataset.cliTab === id) ?? tabs[0]
    if (!active) return
    tabs.forEach((tab) => tab.setAttribute("aria-selected", String(tab === active)))
    currentCommand = active.dataset.cliCommand ?? ""
    codeEl.textContent = currentCommand
    if (promptEl) promptEl.textContent = active.dataset.cliPrompt ?? "$"
    if (noteEl) noteEl.textContent = active.dataset.cliNoteText ?? ""
    resetCopy()
  }

  tabs.forEach((tab) => {
    tab.addEventListener("click", () => selectTab(tab.dataset.cliTab ?? "unix"))
  })

  copyBtn.addEventListener("click", () => {
    navigator.clipboard?.writeText(currentCommand).catch(() => {})
    clearTimeout(resetTimer)
    copyBtn.dataset.copied = "true"
    if (copyText) copyText.textContent = copyBtn.dataset.copiedLabel ?? ""
    resetTimer = window.setTimeout(resetCopy, 1500)
  })

  if (/Win/.test(navigator.platform)) selectTab("win")
}

export function initLanding() {
  initLangChoice()
  initLangMenu()
  initTheme()
  initIcons()
  initNav()
  initPlatformDownload()
  initDownloadCli()
  initReveal()
}
