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
  initLangChoice()
  initNav()
  initReveal()
}
