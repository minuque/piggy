import { randomUUID } from "node:crypto"
import type { IncomingMessage, Server } from "node:http"
import type { Duplex } from "node:stream"
import type { EventBus } from "@earendil-works/pi-coding-agent"
import {
  WEBSOCKET_PATH,
  type BoardEvent,
  type ClientMessage,
  type Command,
  type CommandResult,
  type DailyEvent,
  type DispatchCommand,
  type DispatchCommandResult,
  type DispatchRecord,
  type KeybindingsView,
  type ServerEvent,
  type ServerMessage,
  type ServerSnapshot,
  type SessionArchives,
  type SessionMetadata,
  type UserPreferences,
} from "@piggy/protocol"
import { WebSocket, WebSocketServer, type RawData } from "ws"
import { GatewayError, type SessionService } from "../core/runtime-types.js"
import type { WorkspaceGitChanges, WorkspaceGitStore } from "../domains/workspace/index.js"
import { HostBroker } from "./host-broker.js"
import { LiveSessions, type ClientConnection, type LiveSessionHooks } from "./live-sessions.js"

const MAX_MESSAGE_BYTES = 16 * 1024 * 1024
const MAX_PENDING_BYTES = 16 * 1024 * 1024
const HANDSHAKE_TIMEOUT_MS = 30_000

export interface ProtocolServerOptions {
  server: Server
  service: SessionService
  workspaceGit: Pick<WorkspaceGitStore, "snapshot">
  events?: EventBus
  allow(req: IncomingMessage): 401 | 403 | undefined
  onError(error: unknown): void
  hooks?: LiveSessionHooks
  dispatcher?: DispatchPort
}

export interface DispatchPort {
  records(): DispatchRecord[]
  execute(command: DispatchCommand): Promise<DispatchCommandResult>
}

const DISPATCH_COMMANDS = new Set<string>([
  "open_dispatcher",
  "dispatch_refresh",
  "dispatch_ack",
  "dispatch_merge",
  "dispatch_cleanup",
  "handoff_session_worktree",
] satisfies DispatchCommand["command"][])

const isDispatchCommand = (command: Command): command is DispatchCommand =>
  DISPATCH_COMMANDS.has(command.command)

type StoredSnapshot = Omit<ServerSnapshot, "workspaceGit" | "runningSessions" | "dispatches">

class SocketConnection implements ClientConnection {
  readonly sessionIds = new Set<string>()
  ready = false
  private pending = 0

  constructor(private readonly socket: WebSocket) {}

  get closed() {
    return this.socket.readyState !== WebSocket.OPEN
  }

  send(message: ServerMessage) {
    if (this.closed) return
    const text = JSON.stringify(message)
    const bytes = Buffer.byteLength(text)

    if (this.pending + bytes > MAX_PENDING_BYTES) {
      this.socket.terminate()
      return
    }

    this.pending += bytes
    this.socket.send(text, () => {
      this.pending -= bytes
    })
  }
}

function parse(data: RawData): ClientMessage | undefined {
  try {
    const value = JSON.parse(Array.isArray(data) ? Buffer.concat(data).toString() : String(data))
    return typeof value === "object" && value !== null && "type" in value
      ? (value as ClientMessage)
      : undefined
  } catch {
    return undefined
  }
}

function toProtocolError(error: unknown) {
  if (error instanceof GatewayError) return { code: error.code, message: error.message }
  return { code: "internal_error" as const, message: "Internal server error" }
}

export class ProtocolServer {
  private readonly wss = new WebSocketServer({
    noServer: true,
    maxPayload: MAX_MESSAGE_BYTES,
    perMessageDeflate: false,
  })
  private readonly connections = new Set<SocketConnection>()
  private readonly serverId = randomUUID()
  readonly sessions: LiveSessions
  readonly hostBroker: HostBroker
  private revision = 0
  private closing = false
  private broadcastQueue = Promise.resolve()
  private broadcastWaiting = false
  private readonly onUpgrade = (req: IncomingMessage, socket: Duplex, head: Buffer) =>
    this.upgrade(req, socket, head)

  constructor(private readonly options: ProtocolServerOptions) {
    this.hostBroker = new HostBroker(options.events)
    this.sessions = new LiveSessions({
      service: options.service,
      broadcastServerSnapshot: () => this.broadcastServerSnapshot(),
      broadcastEvent: (event) => this.broadcast(event),
      reportError: options.onError,
      isClosing: () => this.closing,
      ...(options.hooks ? { hooks: options.hooks } : {}),
    })
    options.server.on("upgrade", this.onUpgrade)
  }

  async close() {
    this.closing = true
    this.options.server.off("upgrade", this.onUpgrade)
    this.hostBroker.close()

    for (const client of this.wss.clients) client.close(1001)
    this.wss.close()
    await this.sessions.close()
  }

  hasWork(): boolean {
    return this.sessions.hasWork()
  }

  inUse(): boolean {
    return this.connections.size > 0 || this.hasWork()
  }

  evictSession(sessionId: string) {
    return this.sessions.evict(sessionId)
  }

  broadcastPreferences(preferences: UserPreferences) {
    this.broadcast({ type: "preferences_changed", preferences })
  }

  broadcastKeybindings(keybindings: KeybindingsView) {
    this.broadcast({ type: "keybindings_changed", keybindings })
  }

  broadcastSessionArchives(archives: SessionArchives) {
    this.broadcast({ type: "session_archives_changed", archives })
  }

  broadcastSubagent(session: SessionMetadata) {
    this.broadcast({ type: "subagent_updated", session })
  }

  broadcastDispatches(records: DispatchRecord[]) {
    this.broadcast({ type: "dispatch_ledger_updated", records })
  }

  broadcastDaily(event: DailyEvent) {
    this.broadcast(event)
  }

  broadcastBoard(event: BoardEvent) {
    this.broadcast(event)
  }

  broadcastWorkspaceGit(changes: WorkspaceGitChanges) {
    this.broadcast({ type: "workspace_git_changed", changes })
  }

  private broadcast(event: ServerEvent) {
    if (this.closing) return

    for (const connection of this.connections)
      if (connection.ready) connection.send({ type: "event", event })
  }

  broadcastServerSnapshot() {
    if (this.broadcastWaiting) return
    this.broadcastWaiting = true
    const run = this.broadcastQueue.then(async () => {
      this.broadcastWaiting = false
      const hasReady = [...this.connections].some((connection) => connection.ready)

      if (!hasReady || this.closing) return
      this.revision += 1
      const base = await this.serverSnapshot()
      this.broadcast({ type: "server_snapshot", snapshot: this.withLiveState(base) })
    })

    this.broadcastQueue = run.catch((error) => this.options.onError(error))
  }

  private withLiveState(base: StoredSnapshot): ServerSnapshot {
    return {
      ...base,
      workspaceGit: this.options.workspaceGit.snapshot(),
      runningSessions: this.sessions.runningSessions(),
      dispatches: this.options.dispatcher?.records() ?? [],
    }
  }

  private async serverSnapshot(): Promise<StoredSnapshot> {
    const { hooks } = this.options
    const [sessions, catalog] = await Promise.all([
      this.sessions.listMetadata(),
      this.options.service.listModels(),
    ])
    return {
      serverId: this.serverId,
      protocolVersion: 1,
      revision: this.revision,
      sessions: hooks ? sessions.map((session) => hooks.describe(session)) : sessions,
      models: catalog.models,
      defaultModel: catalog.defaultModel,
      scopedModels: catalog.scopedModels,
    }
  }

  private upgrade(req: IncomingMessage, socket: Duplex, head: Buffer) {
    const url = new URL(req.url ?? "/", "http://127.0.0.1")

    if (url.pathname !== WEBSOCKET_PATH) {
      socket.write("HTTP/1.1 404 Not Found\r\nConnection: close\r\n\r\n")
      socket.destroy()
      return
    }

    const rejection = this.options.allow(req)

    if (rejection) {
      const reason = rejection === 401 ? "Unauthorized" : "Forbidden"
      socket.write(`HTTP/1.1 ${rejection} ${reason}\r\nConnection: close\r\n\r\n`)
      socket.destroy()
      return
    }

    this.wss.handleUpgrade(req, socket, head, (ws) => this.accept(ws))
  }

  private accept(ws: WebSocket) {
    if (this.closing) {
      ws.close(1013, "host is not ready")
      return
    }

    const connection = new SocketConnection(ws)
    this.connections.add(connection)

    const handshake = setTimeout(() => {
      if (!connection.ready) ws.close(1002, "handshake timeout")
    }, HANDSHAKE_TIMEOUT_MS)

    handshake.unref()

    ws.on("message", (data, isBinary) => {
      const message = isBinary ? undefined : parse(data)

      if (!message) {
        ws.close(1003, "expected JSON text frames")
        return
      }

      void this.handle(connection, message).catch((error) => this.options.onError(error))
    })
    ws.on("close", () => {
      clearTimeout(handshake)
      this.connections.delete(connection)
      this.hostBroker.unregister(connection)
      void this.sessions.disconnect(connection)
    })
    ws.on("error", (error) => this.options.onError(error))
  }

  private async execute(connection: SocketConnection, command: Command): Promise<CommandResult> {
    if (!isDispatchCommand(command)) return this.sessions.execute(connection, command)
    if (!this.options.dispatcher)
      throw new GatewayError("not_implemented", "This gateway has no dispatcher")
    return this.options.dispatcher.execute(command)
  }

  private async handle(connection: SocketConnection, message: ClientMessage) {
    if (message.type === "hello") {
      if (message.version !== 1) {
        connection.send({
          type: "hello_error",
          error: { code: "version", message: "Unsupported protocol version" },
        })
        return
      }

      const base = await this.serverSnapshot()
      connection.send({ type: "hello", snapshot: this.withLiveState(base) })
      connection.ready = true
      this.hostBroker.register(connection, message.capabilities)
      return
    }

    if (message.type === "host_response") {
      if (connection.ready) this.hostBroker.resolveResponse(connection, message)
      return
    }

    if (message.type === "host_event") {
      if (connection.ready) this.hostBroker.handleEvent(message.event)
      return
    }

    try {
      if (!connection.ready) throw new GatewayError("invalid_request", "Handshake required")
      const result = await this.execute(connection, message.command)
      connection.send({ type: "response", id: message.id, ok: true, result })
    } catch (error) {
      if (!(error instanceof GatewayError)) this.options.onError(error)
      connection.send({
        type: "response",
        id: message.id,
        ok: false,
        error: toProtocolError(error),
      })
    }
  }
}
