export interface IdleExitOptions {
  inUse(): boolean
  onIdle(): void
  graceMs: number
  intervalMs: number
}

export function watchIdle(options: IdleExitOptions): () => void {
  let idleSince: number | undefined

  const timer = setInterval(() => {
    if (options.inUse()) {
      idleSince = undefined
      return
    }

    idleSince ??= Date.now()

    if (Date.now() - idleSince < options.graceMs) return
    clearInterval(timer)
    options.onIdle()
  }, options.intervalMs)

  return () => clearInterval(timer)
}
