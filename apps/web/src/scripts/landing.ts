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

function nextTabIndex(key: string, index: number, last: number) {
  switch (key) {
    case "ArrowRight":
    case "ArrowDown":
      return index === last ? 0 : index + 1
    case "ArrowLeft":
    case "ArrowUp":
      return index === 0 ? last : index - 1
    case "Home":
      return 0
    case "End":
      return last
    default:
      return -1
  }
}

function initTabs() {
  document.querySelectorAll<HTMLElement>("[data-tabs]").forEach((root) => {
    const tabs = Array.from(root.querySelectorAll<HTMLButtonElement>("[role=tab]"))

    function select(index: number, focus: boolean) {
      tabs.forEach((tab, i) => {
        const active = i === index
        tab.setAttribute("aria-selected", String(active))
        tab.tabIndex = active ? 0 : -1
        const panel = document.getElementById(tab.getAttribute("aria-controls") ?? "")
        if (panel) panel.hidden = !active
      })
      if (focus) tabs[index].focus()
    }

    tabs.forEach((tab, index) => {
      tab.addEventListener("click", () => select(index, false))
      tab.addEventListener("keydown", (event) => {
        const next = nextTabIndex(event.key, index, tabs.length - 1)
        if (next < 0) return
        event.preventDefault()
        select(next, true)
      })
    })
  })
}

function initStory() {
  const sections = Array.from(document.querySelectorAll<HTMLElement>("[data-story]"))
  const shots = Array.from(document.querySelectorAll<HTMLElement>("[data-stage-shot]"))
  const title = document.querySelector<HTMLElement>("[data-stage-title]")
  if (sections.length === 0) return

  function activate(section: HTMLElement) {
    const id = section.dataset.story
    sections.forEach((s) => s.classList.toggle("active", s === section))
    shots.forEach((shot) => shot.classList.toggle("active", shot.dataset.stageShot === id))
    if (title) title.textContent = section.dataset.storyTitle ?? ""
  }

  const observer = new IntersectionObserver(
    (entries) => {
      const hit = entries.find((entry) => entry.isIntersecting)
      if (hit) activate(hit.target as HTMLElement)
    },
    { rootMargin: "-45% 0px -45% 0px" },
  )
  sections.forEach((section) => observer.observe(section))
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
  initTabs()
  initStory()
  initCopy()
}
