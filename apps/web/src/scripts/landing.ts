function initLangMenu() {
  const wrap = document.getElementById("langMenuWrap")
  const toggle = document.getElementById("langToggle")
  const menu = document.getElementById("langMenu")
  if (!wrap || !toggle || !menu) return
  const setOpen = (open: boolean) => {
    menu.toggleAttribute("hidden", !open)
    toggle.setAttribute("aria-expanded", open ? "true" : "false")
  }
  toggle.addEventListener("click", () => setOpen(!menu.hasAttribute("hidden")))
  document.addEventListener("click", (event) => {
    if (!wrap.contains(event.target as Node)) setOpen(false)
  })
  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || menu.hasAttribute("hidden")) return
    setOpen(false)
    toggle.focus()
  })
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
  initLangMenu()
  initNav()
  initReveal()
}
