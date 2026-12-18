type Theme = "light" | "dark"

function applyTheme(theme: Theme) {
  document.documentElement.setAttribute("data-theme", theme)
  try {
    localStorage.setItem("piggy-theme", theme)
  } catch {}
}

function initTheme() {
  const toggle = document.getElementById("themeToggle")
  toggle?.addEventListener("click", () => {
    const current = document.documentElement.getAttribute("data-theme")
    applyTheme(current === "dark" ? "light" : "dark")
    toggle.classList.remove("kubai-kick")
    void toggle.offsetWidth
    toggle.classList.add("kubai-kick")
  })
}

function initShots() {
  const tabs = Array.from(document.querySelectorAll<HTMLButtonElement>("[data-shot]"))
  const panels = Array.from(document.querySelectorAll<HTMLElement>("[data-shot-panel]"))

  function select(index: number, focus: boolean) {
    const target = tabs[index]?.dataset.shot
    if (!target) return
    tabs.forEach((tab, i) => {
      const active = i === index
      tab.classList.toggle("active", active)
      tab.setAttribute("aria-selected", String(active))
      tab.tabIndex = active ? 0 : -1
    })
    panels.forEach((panel) => panel.classList.toggle("active", panel.dataset.shotPanel === target))
    if (focus) tabs[index].focus()
  }

  tabs.forEach((tab, index) => {
    tab.addEventListener("click", () => select(index, false))
    tab.addEventListener("keydown", (event) => {
      const last = tabs.length - 1
      const next =
        event.key === "ArrowRight" || event.key === "ArrowDown"
          ? index === last
            ? 0
            : index + 1
          : event.key === "ArrowLeft" || event.key === "ArrowUp"
            ? index === 0
              ? last
              : index - 1
            : event.key === "Home"
              ? 0
              : event.key === "End"
                ? last
                : -1
      if (next < 0) return
      event.preventDefault()
      select(next, true)
    })
  })
}

function initCopy() {
  document.querySelectorAll<HTMLButtonElement>("[data-copy]").forEach((button) => {
    const label = button.textContent
    let timer = 0
    button.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(button.dataset.copy ?? "")
      } catch {
        return
      }
      button.textContent = button.dataset.copiedLabel ?? label
      window.clearTimeout(timer)
      timer = window.setTimeout(() => {
        button.textContent = label
      }, 1600)
    })
  })
}

export function initLanding() {
  initTheme()
  initShots()
  initCopy()
}
