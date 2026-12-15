import { TEXT, type Locale } from "../data/content"

export function initLanding(initialLocale: Locale) {
  let lang: Locale = initialLocale

  const langToggle = document.getElementById("langToggle")
  const themeToggle = document.getElementById("themeToggle")

  function applyLocale(next: Locale) {
    lang = next
    document.documentElement.lang = next === "zh" ? "zh-CN" : "en"
    document.title = TEXT[next].page_title ?? "piggy — pi agent gui"
    document.querySelectorAll<HTMLElement>("[data-i18n]").forEach((el) => {
      const key = el.dataset.i18n
      if (key && TEXT[next][key] !== undefined) {
        el.textContent = TEXT[next][key]
      }
    })
    if (themeToggle) {
      themeToggle.title = TEXT[next].aria_theme ?? ""
      themeToggle.setAttribute("aria-label", TEXT[next].aria_theme ?? "")
    }
    if (langToggle) {
      langToggle.title = TEXT[next].aria_lang ?? ""
      langToggle.setAttribute("aria-label", TEXT[next].aria_lang ?? "")
    }
  }

  function applyTheme(theme: "light" | "dark") {
    document.documentElement.setAttribute("data-theme", theme)
    try {
      localStorage.setItem("piggy-theme", theme)
    } catch {}
  }

  themeToggle?.addEventListener("click", () => {
    const cur = document.documentElement.getAttribute("data-theme")
    applyTheme(cur === "dark" ? "light" : "dark")
    themeToggle.classList.remove("kubai-kick")
    void themeToggle.offsetWidth
    themeToggle.classList.add("kubai-kick")
  })

  langToggle?.addEventListener("click", () => {
    applyLocale(lang === "zh" ? "en" : "zh")
  })

  document.querySelectorAll<HTMLElement>("[data-shot]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const target = btn.dataset.shot ?? "rich"
      document.querySelectorAll<HTMLElement>("[data-shot]").forEach((b) => {
        const active = b.dataset.shot === target
        b.classList.toggle("active", active)
        b.setAttribute("aria-selected", String(active))
      })
      document.querySelectorAll<HTMLElement>("[data-shot-panel]").forEach((panel) => {
        panel.classList.toggle("active", panel.dataset.shotPanel === target)
      })
    })
  })

  const savedTheme = (() => {
    try {
      return localStorage.getItem("piggy-theme")
    } catch {
      return null
    }
  })()
  if (savedTheme === "dark" || savedTheme === "light") {
    applyTheme(savedTheme)
  }
}
