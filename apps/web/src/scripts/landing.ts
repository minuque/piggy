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

function revealOnce(targets: Element[], className: string, rootMargin: string) {
  const observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (!entry.isIntersecting) return
        entry.target.classList.add(className)
        observer.unobserve(entry.target)
      })
    },
    { rootMargin },
  )
  targets.forEach((target) => observer.observe(target))
}

function initStory() {
  const sections = Array.from(document.querySelectorAll<HTMLElement>("[data-story]"))
  const shots = Array.from(document.querySelectorAll<HTMLElement>("[data-stage-shot]"))
  const title = document.querySelector<HTMLElement>("[data-stage-title]")
  if (sections.length === 0) return

  revealOnce(
    Array.from(document.querySelectorAll("[data-reveal]")),
    "is-visible",
    "0px 0px -15% 0px",
  )
  revealOnce(sections, "is-seen", "0px 0px -10% 0px")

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

function initNav() {
  const nav = document.querySelector<HTMLElement>(".nav-shell")
  if (!nav) return
  const update = () => nav.classList.toggle("is-scrolled", window.scrollY > 8)
  update()
  window.addEventListener("scroll", update, { passive: true })
}

export function initLanding() {
  initTheme()
  initNav()
  initStory()
}
