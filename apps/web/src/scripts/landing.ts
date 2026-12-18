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

export function initLanding() {
  initTheme()
  initNav()
  initReveal()
}
