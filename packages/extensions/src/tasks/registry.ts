import type { Task } from "@piggy/protocol"

export interface TaskHost {
  publish(tasks: Task[]): void
  notify(task: Task, wake: boolean): void
}

type Entry = { task: Task; abort(): Promise<void> }

const PUBLISH_DELAY_MS = 100
const KEEP_FINISHED = 20
const live = (entry: Entry | undefined): entry is Entry =>
  entry?.task.status === "queued" || entry?.task.status === "running"

export class TaskRegistry {
  private readonly entries = new Map<string, Entry>()
  private host: TaskHost | undefined
  private timer: ReturnType<typeof setTimeout> | undefined
  private readonly pending: Array<{ task: Task; wake: boolean }> = []

  bind(host: TaskHost) {
    this.host = host

    for (const { task, wake } of this.pending.splice(0)) host.notify(task, wake)

    if (this.entries.size > 0) this.publishNow()
  }

  suspend() {
    this.host = undefined
    clearTimeout(this.timer)
    this.timer = undefined
  }

  hasHost(): boolean {
    return this.host !== undefined
  }

  list(): Task[] {
    return [...this.entries.values()].map((entry) => structuredClone(entry.task))
  }

  get(id: string): Task | undefined {
    return this.entries.get(id)?.task
  }

  runningCount(): number {
    return [...this.entries.values()].filter(live).length
  }

  add(task: Task, abort: () => Promise<void>) {
    this.entries.set(task.id, { task, abort })
    this.publishNow()
  }

  patch(id: string, patch: Partial<Task>) {
    const entry = this.entries.get(id)

    if (!live(entry)) return
    Object.assign(entry.task, patch)
    this.timer ??= setTimeout(() => this.publishNow(), PUBLISH_DELAY_MS)
  }

  finish(id: string, patch: Partial<Task>, wake: boolean) {
    const entry = this.entries.get(id)

    if (!live(entry)) return
    Object.assign(entry.task, patch, { completedAt: Date.now() })
    const task = structuredClone(entry.task)

    if (this.host) this.host.notify(task, wake)
    else this.pending.push({ task, wake })
    this.prune()
    this.publishNow()
  }

  stop(id: string): Promise<void> | undefined {
    const entry = this.entries.get(id)

    if (!live(entry)) return undefined
    this.finish(id, { status: "stopped" }, false)
    return entry.abort()
  }

  async stopAll(): Promise<void> {
    const stopped = [...this.entries.keys()].map((id) => this.stop(id))
    this.pending.length = 0
    await Promise.allSettled(stopped)
  }

  private prune() {
    const finished = [...this.entries].filter(([, entry]) => !live(entry))

    for (const [id] of finished.slice(0, -KEEP_FINISHED)) this.entries.delete(id)
  }

  private publishNow() {
    clearTimeout(this.timer)
    this.timer = undefined
    this.host?.publish(this.list())
  }
}

const REGISTRIES = Symbol.for("piggy.tasks.registries")
const registries = ((globalThis as { [REGISTRIES]?: Map<string, TaskRegistry> })[REGISTRIES] ??=
  new Map())

export function registryFor(sessionId: string): TaskRegistry {
  const existing = registries.get(sessionId)

  if (existing) return existing
  const created = new TaskRegistry()
  registries.set(sessionId, created)
  return created
}

export function dropRegistry(sessionId: string) {
  registries.delete(sessionId)
}
