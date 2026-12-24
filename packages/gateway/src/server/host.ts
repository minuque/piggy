import { createServer, type IncomingMessage, type ServerResponse } from "node:http"
import { USAGE_PROVIDER_SIGNAL_CHANNEL, type UsageProviderSignal } from "@piggy/protocol"
import { BrowserSession, browserSecretFile } from "../auth/browser-session.js"
import { PiHostService, type PiHostServiceOptions } from "../app/service.js"
import { UsageService } from "../domains/usage/index.js"
import { defaultDirectoryPort, type DirectoryPort } from "../infra/directory.js"
import { KeybindingsStore, keybindingsFile } from "../store/keybindings.js"
import { PreferencesStore, preferencesFile } from "../store/preferences.js"
import { DailyNotesStore, dailyNotesDir } from "../store/daily-notes.js"
import { DispatchLedger, dispatchLedgerFile } from "../store/dispatch-ledger.js"
import { SessionBoardsStore, sessionBoardsDir } from "../store/session-boards.js"
import { SessionArchivesStore, sessionArchivesFile } from "../store/session-archives.js"
import { SessionInboxStore, sessionInboxFile } from "../store/session-inbox.js"
import { A2a } from "./a2a.js"
import { handleAgentConfigRequest } from "./agent-config.js"
import { boardCalls } from "./boards.js"
import { contextCalls } from "./context-calls.js"
import { dailyCalls } from "./daily.js"
import { Dispatcher } from "./dispatcher.js"
import { GatewayBroker } from "./gateway-broker.js"
import { generatedImagesDir, modelToolCalls } from "./model-tools.js"
import { handlePlatformRequest } from "./platform.js"
import { installProviderHttp } from "./provider-http.js"
import { handleProviderRequest } from "./providers.js"
import { Subagents } from "./subagents.js"
import { ProtocolServer } from "./websocket.js"

export interface GatewayOptions {
  sessionDir?: string
  piggyHome?: string
  cwd?: string
  platformPort?: DirectoryPort
  port?: number
  fallbackPort?: boolean
  createRuntime?: PiHostServiceOptions["createRuntime"]
  createSession?: PiHostServiceOptions["createSession"]
  attachmentRootDir?: string
  browserSecretFile?: string
  agentDir?: string
  experimentalExtensions?: boolean
  worktreeBase?: string
}

export class Gateway {
  private readonly server = createServer(this.handleRequest.bind(this))
  private readonly hostService: PiHostService
  private readonly protocol: ProtocolServer
  private readonly broker: GatewayBroker
  private readonly platformPort: DirectoryPort
  private readonly listenPort: number
  private readonly fallbackPort: boolean
  private readonly browser: BrowserSession
  private readonly preferences: PreferencesStore
  private readonly sessionArchives: SessionArchivesStore
  private readonly a2a: A2a
  private readonly subagents: Subagents
  private readonly dispatcher: Dispatcher
  private readonly keybindings: KeybindingsStore
  private readonly dailyNotes: DailyNotesStore
  private readonly boards: SessionBoardsStore
  private readonly usage: UsageService
  private readonly unsubscribeUsageSignal: () => void

  constructor(options: GatewayOptions = {}) {
    this.listenPort = options.port ?? 0
    this.fallbackPort = options.fallbackPort ?? false
    this.browser = new BrowserSession(
      options.browserSecretFile ?? browserSecretFile(options.sessionDir, options.piggyHome),
    )
    this.preferences = new PreferencesStore(preferencesFile(options.sessionDir, options.piggyHome))
    this.sessionArchives = new SessionArchivesStore(
      sessionArchivesFile(options.sessionDir, options.piggyHome),
    )
    this.platformPort = options.platformPort ?? defaultDirectoryPort

    this.hostService = new PiHostService({
      ...(options.sessionDir ? { sessionDir: options.sessionDir } : {}),
      ...(options.piggyHome ? { piggyHome: options.piggyHome } : {}),
      ...(options.cwd ? { cwd: options.cwd } : {}),
      ...(options.attachmentRootDir ? { attachmentRootDir: options.attachmentRootDir } : {}),
      ...(options.agentDir ? { agentDir: options.agentDir } : {}),
      ...(options.createRuntime ? { createRuntime: options.createRuntime } : {}),
      ...(options.createSession ? { createSession: options.createSession } : {}),
      ...(options.experimentalExtensions ? { experimentalExtensions: true } : {}),
      ...(options.worktreeBase ? { worktreeBase: options.worktreeBase } : {}),
    })
    this.keybindings = new KeybindingsStore(keybindingsFile(options.sessionDir, options.piggyHome))
    this.dailyNotes = new DailyNotesStore(dailyNotesDir(options.sessionDir, options.piggyHome))
    this.boards = new SessionBoardsStore(sessionBoardsDir(options.sessionDir, options.piggyHome))
    this.usage = new UsageService({
      sessionDir: options.sessionDir,
      piggyHome: options.piggyHome,
      agentDir: this.hostService.agentDir,
    })
    this.unsubscribeUsageSignal = this.hostService.eventBus.on(
      USAGE_PROVIDER_SIGNAL_CHANNEL,
      (data) => {
        if (!data || typeof data !== "object") return
        this.usage.ingestProviderSignal(data as UsageProviderSignal)
      },
    )
    const subagents = new Subagents({
      service: this.hostService,
      sessions: () => this.protocol.sessions,
      archives: this.sessionArchives,
      updated: (session) => this.protocol.broadcastSubagent(session),
      reportError: (error) => console.error("subagent failed:", error),
    })
    this.subagents = subagents
    this.dispatcher = new Dispatcher({
      service: this.hostService,
      sessions: () => this.protocol.sessions,
      ledger: new DispatchLedger(dispatchLedgerFile(options.sessionDir, options.piggyHome), () =>
        this.protocol.broadcastDispatches(this.dispatcher.records()),
      ),
      sessionsChanged: () => this.protocol.broadcastServerSnapshot(),
      progressUpdated: (records) => this.protocol.broadcastDispatches(records),
      reportError: (error) => console.error("dispatcher failed:", error),
    })
    this.a2a = new A2a({
      service: this.hostService,
      sessions: () => this.protocol.sessions,
      archives: this.sessionArchives,
      inboxes: new SessionInboxStore(sessionInboxFile(options.sessionDir, options.piggyHome)),
      trusted: (sessionId) => this.dispatcher.isDispatcher(sessionId),
      acting: (action, sessionId, targetSessionId) =>
        this.dispatcher.acting(action, sessionId, targetSessionId),
    })
    this.protocol = new ProtocolServer({
      hooks: {
        settled: (sessionId, event) => {
          subagents.settled(sessionId, event)
          this.dispatcher.settled(sessionId, event)
        },
        activity: (sessionId) => this.dispatcher.activity(sessionId),
        progress: (sessionId, progress) => {
          subagents.progress(sessionId, progress)
          this.dispatcher.progress(sessionId, progress)
        },
        describe: (session) => this.dispatcher.describe(subagents.describe(session)),
        userMessage: (sessionId) => {
          this.a2a.userMessage(sessionId)
          return subagents.userMessage(sessionId)
        },
      },
      dispatcher: this.dispatcher,
      server: this.server,
      service: this.hostService,
      workspaceGit: this.hostService.workspaceGit,
      events: this.hostService.eventBus,
      allow: (req) => this.browser.rejection(req.headers),
      onError: (error) => console.error("Gateway protocol error:", error),
    })
    this.broker = new GatewayBroker(this.hostService.eventBus, {
      ...contextCalls(
        (sessionId) => this.hostService.liveSession(sessionId),
        (sessionId, summary) => this.dispatcher.completeHandoff(sessionId, summary),
      ),
      ...subagents.handlers(),
      ...this.a2a.handlers(),
      ...this.dispatcher.handlers(),
      ...dailyCalls(this.dailyNotes),
      ...boardCalls(this.boards),
      ...modelToolCalls({
        runtime: () => this.hostService.modelRuntime(),
        isLive: (sessionId) => this.hostService.liveSession(sessionId) !== undefined,
        imagesDir: generatedImagesDir(options.sessionDir, options.piggyHome),
      }),
    })
    this.hostService.onCatalogChange = () => this.protocol.broadcastServerSnapshot()
  }

  get launchToken(): string {
    return this.browser.launchToken
  }

  hasWork(): boolean {
    return this.protocol.hasWork()
  }

  inUse(): boolean {
    return this.protocol.inUse()
  }

  authorizationHeader(): string {
    return this.browser.authorizationHeader()
  }

  authenticatedUrl(base: string): string {
    return this.browser.authenticatedUrl(base)
  }

  private send(res: ServerResponse, status: number, body?: unknown) {
    res.writeHead(status, body === undefined ? {} : { "Content-Type": "application/json" })
    res.end(body === undefined ? undefined : JSON.stringify(body))
  }

  private async body(req: IncomingMessage): Promise<Record<string, unknown>> {
    let raw = ""

    req.setEncoding("utf8")

    for await (const chunk of req) {
      raw += chunk

      if (raw.length > 1_000_000) throw new Error("body too large")
    }

    const parsed: unknown = JSON.parse(raw)

    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed))
      throw new Error("invalid body")
    return parsed as Record<string, unknown>
  }

  private async handleRequest(req: IncomingMessage, res: ServerResponse) {
    const url = new URL(req.url ?? "/", "http://127.0.0.1")

    if (url.pathname === "/health" && req.method === "GET")
      return this.send(res, 200, { status: "ok" })

    if (url.pathname.startsWith("/api/")) {
      const rejection = this.browser.rejection(req.headers)

      if (rejection)
        return this.send(res, rejection, {
          code: rejection === 401 ? "UNAUTHENTICATED" : "FORBIDDEN",
        })
    }

    if (url.pathname.startsWith("/api/v1/platform/")) {
      const providerHandled = await handleProviderRequest(req, res, url, {
        send: this.send.bind(this),
        body: this.body.bind(this),
        providers: this.hostService.providers,
      })

      if (providerHandled) return

      const agentConfigHandled = await handleAgentConfigRequest(req, res, url, {
        send: this.send.bind(this),
        body: this.body.bind(this),
        hostService: this.hostService,
      })

      if (agentConfigHandled) return

      const handled = await handlePlatformRequest(req, res, url, {
        send: this.send.bind(this),
        body: this.body.bind(this),
        hostService: this.hostService,
        platformPort: this.platformPort,
        preferences: this.preferences,
        sessionArchives: this.sessionArchives,
        a2a: this.a2a,
        dispatcher: this.dispatcher,
        keybindings: this.keybindings,
        dailyNotes: this.dailyNotes,
        boards: this.boards,
        usage: this.usage,
        sessions: this.protocol,
      })

      if (handled) return
    }

    return this.send(res, 404)
  }

  async start() {
    await this.browser.open()
    installProviderHttp({ agentDir: this.hostService.agentDir })
    this.preferences.watch((preferences) => this.protocol.broadcastPreferences(preferences))
    this.sessionArchives.watch((archives) => this.protocol.broadcastSessionArchives(archives))
    this.keybindings.watch((keybindings) => this.protocol.broadcastKeybindings(keybindings))
    this.dailyNotes.watch((event) => this.protocol.broadcastDaily(event))
    this.boards.watch((event) => this.protocol.broadcastBoard(event))
    this.hostService.workspaceGit.onChange((changes) =>
      this.protocol.broadcastWorkspaceGit(changes),
    )
    await this.hostService.workspaceGit.load()
    await this.dispatcher.start()
    const warming = this.hostService.warm()
    const listenOn = (requestedPort: number): Promise<number> =>
      new Promise<number>((resolveStart, reject) => {
        const onError = (error: NodeJS.ErrnoException) => {
          if (requestedPort > 0 && this.fallbackPort && error.code === "EADDRINUSE") {
            resolveStart(listenOn(0))
            return
          }

          reject(error)
        }

        this.server.once("error", onError)
        this.server.listen(requestedPort, "127.0.0.1", () => {
          this.server.off("error", onError)
          const address = this.server.address()

          if (!address || typeof address === "string" || address.port === 0) {
            reject(new Error("Gateway HTTP server has no TCP port"))
            return
          }

          resolveStart(address.port)
        })
      })
    const port = await listenOn(this.listenPort)

    void warming.catch((error) => console.error("host warm failed:", error))
    return port
  }

  async stop() {
    this.preferences.close()
    this.sessionArchives.close()
    this.keybindings.close()
    await this.dailyNotes.close()
    await this.boards.close()
    this.unsubscribeUsageSignal()
    this.usage.close()
    this.subagents.close()
    await this.dispatcher.close()
    await this.protocol.close()
    this.broker.close()
    await this.hostService.dispose()

    const closed = new Promise<void>((resolveStop, reject) =>
      this.server.close((error) => (error ? reject(error) : resolveStop())),
    )

    this.server.closeAllConnections()
    await closed
  }
}

export default Gateway
