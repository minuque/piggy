import type { DefaultResourceLoader, EventBus } from "@earendil-works/pi-coding-agent"

import { canonicalizePath } from "../../infra/directory.js"
import type { ExtensionAllowlist } from "../../store/extension-allowlist.js"
import { createResourceLoader } from "./resource-loader.js"

export type ResourceSlot = { loader: DefaultResourceLoader; taken: boolean }

const MAX_RESOURCE_SLOTS = 2

export interface WorkspaceResourcesOptions {
  agentDir?: string
  piggyDir?: string
  allowlist?: ExtensionAllowlist
  disabled: boolean
}

export class WorkspaceResources {
  private readonly slots = new Map<string, Promise<ResourceSlot>>()
  private readonly refills = new Map<string, ReturnType<typeof setTimeout>>()
  private disposed = false

  constructor(
    private readonly options: WorkspaceResourcesOptions,
    private readonly events: EventBus,
  ) {}

  prepare(workspace: string): void {
    if (this.options.disabled || this.disposed) return
    void this.slot(canonicalizePath(workspace)).catch(() => undefined)
  }

  async peek(workspace: string): Promise<ResourceSlot | undefined> {
    if (this.disposed) return undefined
    return this.slots.get(canonicalizePath(workspace))?.catch(() => undefined)
  }

  async load(workspace: string): Promise<ResourceSlot | undefined> {
    if (this.options.disabled || this.disposed) return undefined
    return this.slot(canonicalizePath(workspace)).catch(() => undefined)
  }

  async take(cwd: string, mcp = true): Promise<DefaultResourceLoader | undefined> {
    if (this.options.disabled || this.disposed) return undefined

    const key = canonicalizePath(cwd)

    if (!mcp) return createResourceLoader(key, { ...this.options, mcp }, this.events)
    const pending = this.slot(key)
    const slot = await pending

    if (this.disposed) return undefined

    if (slot.taken) return createResourceLoader(key, this.options, this.events)
    slot.taken = true

    if (this.slots.get(key) === pending) {
      this.slots.delete(key)
      this.scheduleRefill(key)
    }
    return slot.loader
  }

  invalidate(workspace?: string): void {
    if (workspace === undefined) {
      this.clearRefills()
      this.slots.clear()
    } else {
      const key = canonicalizePath(workspace)
      this.cancelRefill(key)
      this.slots.delete(key)
    }
  }

  async dispose(): Promise<void> {
    this.disposed = true
    this.clearRefills()
    const pending = [...this.slots.values()]
    this.slots.clear()
    await Promise.allSettled(pending)
  }

  private scheduleRefill(key: string): void {
    if (this.options.disabled || this.disposed || this.refills.has(key)) return
    const timer = setTimeout(() => {
      this.refills.delete(key)
      if (!this.disposed && !this.slots.has(key)) {
        void this.slot(key).catch(() => undefined)
      }
    }, 0)
    timer.unref()
    this.refills.set(key, timer)
  }

  private cancelRefill(key: string): void {
    const timer = this.refills.get(key)
    if (!timer) return
    clearTimeout(timer)
    this.refills.delete(key)
  }

  private clearRefills(): void {
    for (const timer of this.refills.values()) clearTimeout(timer)
    this.refills.clear()
  }

  private slot(cwd: string): Promise<ResourceSlot> {
    const cached = this.slots.get(cwd)

    if (cached) return cached

    if (this.slots.size >= MAX_RESOURCE_SLOTS) {
      const oldest = this.slots.keys().next()

      if (!oldest.done) this.slots.delete(oldest.value)
    }

    const pending = createResourceLoader(cwd, this.options, this.events).then(
      (loader) => ({ loader, taken: false }),
      (error: unknown) => {
        this.slots.delete(cwd)
        throw error
      },
    )

    if (!this.disposed) this.slots.set(cwd, pending)
    return pending
  }
}
