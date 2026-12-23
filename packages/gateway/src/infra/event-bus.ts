import { EventEmitter } from "node:events"
import type { EventBus } from "@earendil-works/pi-coding-agent"

export function createSharedEventBus(): EventBus & { listenerCount(channel: string): number } {
  const emitter = new EventEmitter().setMaxListeners(0)

  return {
    emit: (channel, data) => void emitter.emit(channel, data),
    on: (channel, handler) => {
      const listener = async (data: unknown) => {
        try {
          await handler(data)
        } catch (error) {
          console.error(`Event handler error (${channel}):`, error)
        }
      }

      emitter.on(channel, listener)
      return () => emitter.off(channel, listener)
    },
    listenerCount: (channel) => emitter.listenerCount(channel),
  }
}
