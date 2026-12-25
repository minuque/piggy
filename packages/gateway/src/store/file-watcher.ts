import { watch, type FSWatcher } from "node:fs"
import { mkdir } from "node:fs/promises"
import { basename, dirname } from "node:path"

const DEBOUNCE_MS = 80

export interface FileWatcherHost {
  prime(): Promise<void>
  changed(): void
}

export class FileWatcher {
  private watcher: FSWatcher | undefined
  private timer: NodeJS.Timeout | undefined
  private opening: Promise<void> | undefined
  private active = false

  constructor(
    private readonly path: string,
    private readonly host: FileWatcherHost,
  ) {}

  get closed(): boolean {
    return !this.active
  }

  start(): void {
    this.active = true
    void this.attach()
  }

  attach(): Promise<void> {
    if (this.watcher || !this.active) return Promise.resolve()
    this.opening ??= this.open().finally(() => {
      this.opening = undefined
    })
    return this.opening
  }

  close(): void {
    this.active = false
    clearTimeout(this.timer)
    this.timer = undefined
    this.watcher?.close()
    this.watcher = undefined
  }

  private async open(): Promise<void> {
    const dir = dirname(this.path)
    const name = basename(this.path).toLowerCase()

    await mkdir(dir, { recursive: true }).catch(() => undefined)
    if (!this.active) return
    await this.host.prime()
    if (!this.active) return

    try {
      const watcher = watch(dir, (_event, filename) => {
        if (!filename || filename.toString().toLowerCase() === name) this.schedule()
      })

      watcher.on("error", () => {
        watcher.close()

        if (this.watcher === watcher) this.watcher = undefined
      })
      watcher.unref()
      this.watcher = watcher
    } catch {
      this.watcher = undefined
    }
  }

  private schedule(): void {
    if (this.timer || !this.active) return
    this.timer = setTimeout(() => {
      this.timer = undefined
      this.host.changed()
    }, DEBOUNCE_MS)
    this.timer.unref()
  }
}
