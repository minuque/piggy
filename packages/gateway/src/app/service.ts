import { existsSync } from "node:fs"
import { mkdir, rm, writeFile } from "node:fs/promises"
import { dirname, join } from "node:path"
import {
  createAgentSession,
  getAgentDir,
  ModelRuntime,
  SessionManager,
  type CreateAgentSessionOptions,
  type EventBus,
  type SessionEntry,
} from "@earendil-works/pi-coding-agent"
import { defaultTaskLogRoot } from "@piggy/environment"
import {
  DISPATCHER_ENTRY,
  SUBAGENT_ENTRY,
  type ComposerCommand,
  type ContextUsageEstimate,
  type DefaultModelView,
  type ModelChannels,
  type ModelMetadata,
  type ModelRef,
  type SessionCard,
  type SessionMetadata,
  type SubagentSpec,
  type ManagedWorktree,
  type ThinkingLevel,
  type TranscriptItem,
  type WorkspaceAccess,
  type WorktreeSetup,
} from "@piggy/protocol"
import {
  GatewayError,
  SessionBusyError,
  SessionNotFoundError,
  type CreateSessionOptions,
  type SessionRuntime,
  type SessionService,
  type SessionWatch,
} from "../core/runtime-types.js"
import {
  createResourceLoader,
  defaultToolNames,
  McpCli,
  selectComposerPrompts,
  shellToolsOption,
  WorkspaceResources,
  type ExtensionDirs,
  type LoadedCapabilities,
} from "../domains/extensions/index.js"
import { ProviderService } from "../domains/providers/index.js"
import {
  ACCESS_ENTRY,
  AttachmentStore,
  completeLength,
  exportSessionFile,
  forkPoint,
  isDispatcherSession,
  PiHostSession,
  readRecordedLoadout,
  readSessionAccess,
  readSubagentSpec,
  recentSessionCwd,
  serializeEntries,
  SessionFileWatcher,
  SessionIndex,
  TranscriptReader,
  TurnOwnership,
  unfinishedTurnEntry,
  type ExportedSession,
  type ExportFormat,
  type IndexedSession,
} from "../domains/session/index.js"
import {
  loadAuthorizedWorkspaces,
  saveAuthorizedWorkspaces,
  WorkspaceGitStore,
  workspaceGitFile,
} from "../domains/workspace/index.js"
import { canonicalizePath, isPathWithin } from "../infra/directory.js"
import { createSharedEventBus } from "../infra/event-bus.js"
import { piggyHomeFile } from "../infra/piggy-file.js"
import { ExtensionAllowlist, extensionKey } from "../store/extension-allowlist.js"
import { createDefaultRuntime, listSession, type ListedSession } from "./service-support.js"
import { occupancyMode, reachesMcp, sessionToolOptions } from "./session-tools.js"
import { WorkspaceService, type WorkspaceGrant } from "./workspace-service.js"

export type Runtime = Awaited<ReturnType<typeof ModelRuntime.create>>

export type ReadyGrant = Extract<WorkspaceGrant, { status: "ready" }>

type SessionFactory = typeof createAgentSession

const MODELS_CHANGED_CHANNEL = "piggy:models:changed" satisfies keyof ModelChannels

export interface PiHostServiceOptions {
  sessionDir?: string
  piggyHome?: string
  cwd?: string
  attachmentRootDir?: string
  agentDir?: string
  createRuntime?: () => Promise<Runtime>
  createSession?: SessionFactory
  events?: EventBus
  experimentalExtensions?: boolean
  worktreeBase?: string
}

export interface SessionRemovalPlan {
  ids: string[]
  parentOf: ReadonlyMap<string, string>
  files: number
  subagents: number
}

function usesFolder(sessions: readonly SessionMetadata[], root: string): boolean {
  return sessions.some(({ cwd }) => cwd !== undefined && isPathWithin(root, cwd))
}

export interface SubagentOptions extends Omit<SubagentSpec, "sessionId" | "parentSessionId"> {
  cwd: string
  model: ModelRef
  thinkingLevel: ThinkingLevel
}

export class PiHostService implements SessionService {
  readonly attachments: AttachmentStore
  readonly providers: ProviderService
  readonly workspaceGit: WorkspaceGitStore
  readonly workspace: WorkspaceService
  readonly agentDir: string
  readonly mcpCli: McpCli
  readonly extensionAllowlist: ExtensionAllowlist
  readonly piggyExtensionsDir: string
  private extensionsConfigVersion = 1
  private readonly sessionPaths = new Map<string, string>()
  private readonly activeSessions = new Map<string, PiHostSession>()
  private readonly resources: WorkspaceResources
  private readonly events: EventBus
  onCatalogChange: (() => void) | undefined
  private authorizedLoad: Promise<Set<string>> | undefined
  private readonly listed = new WeakMap<IndexedSession, ListedSession>()
  private readonly knownWorkspaces = new Set<string>()
  private runtimePromise?: Promise<Runtime>
  private sessionsCache: { expiresAt: number; infos: IndexedSession[] } | undefined
  private readonly sessionIndex: SessionIndex
  private readonly transcripts = new TranscriptReader({
    live: (id) => this.activeSessions.get(id),
    findPath: (id) => this.findSessionPath(id),
    ownsTurn: (id, entryId) => this.turns.owns(id, entryId),
  })
  private readonly turns: TurnOwnership
  private readonly fileWatcher = new SessionFileWatcher({
    resolvePath: (id) => this.findSessionPath(id),
  })

  constructor(private readonly options: PiHostServiceOptions = {}) {
    this.sessionIndex = new SessionIndex(options.sessionDir, {
      cacheFile: piggyHomeFile("session-index-cache.json", options.sessionDir, options.piggyHome),
    })
    this.turns = new TurnOwnership(
      piggyHomeFile("open-turns", options.sessionDir, options.piggyHome),
    )
    this.workspace = new WorkspaceService(options)
    this.workspaceGit = new WorkspaceGitStore(
      workspaceGitFile(options.sessionDir, options.piggyHome),
    )
    this.events = options.events ?? createSharedEventBus()
    this.agentDir = options.agentDir ?? getAgentDir()
    this.mcpCli = new McpCli({
      agentDir: this.agentDir,
      providerToken: async (provider) =>
        (await (await this.modelRuntime()).getAuth(provider).catch(() => undefined))?.auth.apiKey,
    })
    this.extensionAllowlist = new ExtensionAllowlist(
      piggyHomeFile("extensions.json", options.sessionDir, options.piggyHome),
      options.experimentalExtensions,
    )
    this.piggyExtensionsDir = piggyHomeFile("extensions", options.sessionDir, options.piggyHome)
    this.resources = new WorkspaceResources(
      {
        ...(options.agentDir ? { agentDir: options.agentDir } : {}),
        piggyDir: this.piggyExtensionsDir,
        allowlist: this.extensionAllowlist,
        disabled: Boolean(options.createSession),
      },
      this.events,
    )
    this.attachments = new AttachmentStore(
      options.attachmentRootDir ? { rootDir: options.attachmentRootDir } : {},
    )
    this.providers = new ProviderService({
      runtime: () => this.modelRuntime(),
      onCatalogChange: () => {
        this.events.emit(MODELS_CHANGED_CHANNEL, undefined)
        this.catalogChanged()
      },
      ...(options.agentDir ? { agentDir: options.agentDir } : {}),
    })
  }

  get eventBus(): EventBus {
    return this.events
  }

  modelRuntime(): Promise<Runtime> {
    return this.runtime()
  }

  catalogChanged(): void {
    this.onCatalogChange?.()
  }

  async listSessions(): Promise<SessionMetadata[]> {
    const [infos, projectOf] = await Promise.all([
      this.refreshSessionPaths(),
      this.workspace.projects(),
    ])
    const listed = infos.map((info) => this.listedSession(info))
    const idByPath = new Map(listed.map((item) => [item.path, item.base.id]))
    const projects = new Map<string, ReturnType<typeof projectOf>>()

    return listed.map(({ info, base, parentPath, subagent }) => {
      const { cwd } = base
      const parentId = parentPath ? idByPath.get(parentPath) : undefined

      if (cwd && !projects.has(cwd)) projects.set(cwd, projectOf(cwd))
      return {
        ...base,
        ...(cwd ? projects.get(cwd) : {}),
        ...(parentId ? { parentSessionId: parentId } : {}),
        ...(this.awaitsAnswer(info) ? { awaitingAnswer: true } : {}),
        ...subagent,
      }
    })
  }

  private listedSession(info: IndexedSession): ListedSession {
    let listed = this.listed.get(info)

    if (!listed) {
      listed = listSession(info)
      this.listed.set(info, listed)
    }

    return listed
  }

  private awaitsAnswer({ id, pendingAsk }: IndexedSession): boolean {
    const live = this.activeSessions.get(id)

    if (live) return live.awaitingAnswer()
    return pendingAsk !== undefined && !this.turns.owns(id, pendingAsk)
  }

  async listSessionCards(): Promise<SessionCard[]> {
    this.sessionsCache = undefined
    return (await this.refreshSessionPaths()).map((info) => info.card)
  }

  listModels(): Promise<{
    models: ModelMetadata[]
    defaultModel: DefaultModelView | null
    scopedModels: boolean
  }> {
    return this.providers.listModels()
  }

  async warm(): Promise<void> {
    const [sessions] = await Promise.all([this.listSessions(), this.listModels()])
    const cwd = recentSessionCwd(sessions)

    if (cwd) this.prepareWorkspace(cwd)
  }

  invalidateResources(workspace?: string): void {
    this.resources.invalidate(workspace)
  }

  get extensionDirs(): ExtensionDirs {
    return { agentDir: this.agentDir, piggyDir: this.piggyExtensionsDir }
  }

  latestExtensionsConfigVersion(): number {
    return this.extensionsConfigVersion
  }

  extensionsChanged(): void {
    this.extensionsConfigVersion += 1
    this.invalidateResources()

    for (const session of this.activeSessions.values()) session.extensionsChanged()
  }

  prepareWorkspace(cwd: string): void {
    this.resources.prepare(cwd)
  }

  private authorizedWorkspaces(): Promise<Set<string>> {
    return (this.authorizedLoad ??= loadAuthorizedWorkspaces(
      this.options.sessionDir,
      this.options.piggyHome,
    ).then((paths) => new Set(paths)))
  }

  async authorizeWorkspace(cwd: string): Promise<void> {
    const key = canonicalizePath(cwd)
    const authorized = await this.authorizedWorkspaces()

    if (authorized.has(key)) return
    authorized.add(key)
    this.knownWorkspaces.add(key)

    await saveAuthorizedWorkspaces(
      this.options.sessionDir,
      authorized,
      this.options.piggyHome,
    ).catch(() => undefined)
  }

  async isKnownWorkspace(cwd: string): Promise<boolean> {
    const key = canonicalizePath(cwd)

    if (this.knownWorkspaces.has(key)) return true

    const hit =
      (await this.authorizedWorkspaces()).has(key) ||
      [...this.activeSessions.values()].some((session) => session.cwd === key) ||
      (await this.refreshSessionPaths()).some((info) => this.listedSession(info).base.cwd === key)

    if (hit) this.knownWorkspaces.add(key)
    return hit
  }

  async extensionCapabilities(cwd?: string): Promise<Map<string, LoadedCapabilities>> {
    const key = cwd === undefined ? undefined : canonicalizePath(cwd)
    const sessions = [...this.activeSessions.values()]
    const live =
      key === undefined
        ? sessions.find((session) => !session.extensionsOutdated())
        : sessions.find((session) => session.cwd === key)
    const loader =
      live?.loader ??
      (key === undefined ? undefined : (await this.resources.peek(key))?.loader) ??
      (this.options.createSession
        ? undefined
        : await createResourceLoader(
            key ?? this.agentDir,
            {
              ...(this.options.agentDir ? { agentDir: this.options.agentDir } : {}),
              piggyDir: this.piggyExtensionsDir,
              allowlist: this.extensionAllowlist,
            },
            this.events,
          ))
    const map = new Map<string, LoadedCapabilities>()

    const loaded = loader?.getExtensions()

    for (const extension of loaded?.extensions ?? []) {
      map.set(extensionKey(extension.resolvedPath || extension.path), {
        loaded: true,
        tools: [...extension.tools.values()].map((tool) => ({
          name: tool.definition.name,
          description: tool.definition.description ?? "",
        })),
        commands: [...extension.commands.values()].map((command) => ({
          name: command.name,
          description: command.description ?? "",
        })),
      })
    }

    for (const issue of loaded?.errors ?? []) {
      const itemKey = extensionKey(issue.path)
      const prev = map.get(itemKey)
      map.set(itemKey, {
        loaded: prev?.loaded ?? false,
        tools: prev?.tools ?? [],
        commands: prev?.commands ?? [],
        error: prev?.error ? `${prev.error}\n${issue.error}` : issue.error,
      })
    }

    for (const { extension, ...diagnostic } of live?.extensionDiagnostics() ?? []) {
      if (!extension) continue
      const itemKey = extensionKey(extension)
      const prev = map.get(itemKey) ?? { loaded: true, tools: [], commands: [] }
      map.set(itemKey, { ...prev, diagnostics: [...(prev.diagnostics ?? []), diagnostic] })
    }

    return map
  }

  async workspaceCommands(
    cwd: string | undefined,
    sessionId?: string,
  ): Promise<{
    ready: boolean
    skills: ComposerCommand[]
    prompts: ComposerCommand[]
    extensions: ComposerCommand[]
  }> {
    if (this.options.createSession) return { ready: true, skills: [], prompts: [], extensions: [] }
    const key = cwd ? canonicalizePath(cwd) : this.workspace.scratchRoot
    const live = sessionId ? this.activeSessions.get(sessionId) : undefined
    const slot = live?.cwd === key ? { loader: live.loader } : await this.resources.load(key)

    if (!slot) return { ready: false, skills: [], prompts: [], extensions: [] }
    const reserved = new Set<string>()
    const extensions: ComposerCommand[] = []

    for (const extension of slot.loader.getExtensions().extensions) {
      for (const command of extension.commands.values()) {
        if (reserved.has(command.name)) continue
        reserved.add(command.name)
        extensions.push({
          name: command.name,
          description: command.description ?? "",
        })
      }
    }

    return {
      ready: true,
      skills: slot.loader.getSkills().skills.map((skill) => ({
        name: skill.name,
        description: skill.description,
      })),
      prompts: selectComposerPrompts(
        slot.loader.getPrompts().prompts.map((prompt) => ({
          name: prompt.name,
          description: prompt.description,
          ...(prompt.argumentHint === undefined ? {} : { argumentHint: prompt.argumentHint }),
        })),
        reserved,
      ),
      extensions,
    }
  }

  async createSession(options: CreateSessionOptions): Promise<SessionRuntime> {
    const { id, cwd, workspace } = options

    if (!workspace) return this.createSessionIn(options)
    const grant = await this.workspace.require({
      ...workspace,
      sessionId: id,
      ...(cwd ? { cwd } : {}),
    })
    return this.createSessionAt(grant, options)
  }

  async createSessionAt(grant: ReadyGrant, options: CreateSessionOptions): Promise<SessionRuntime> {
    try {
      return await this.createSessionIn({ ...options, cwd: grant.cwd })
    } catch (error) {
      await this.workspace.abandon(options.id, grant.worktree)
      throw error
    }
  }

  async createDispatcher(name: string): Promise<string> {
    const cwd = this.workspace.dispatcherDir

    await mkdir(cwd, { recursive: true })
    const manager = SessionManager.create(cwd, this.options.sessionDir)
    const sessionId = manager.getSessionId()

    manager.appendCustomEntry(DISPATCHER_ENTRY, { sessionId })
    manager.appendSessionInfo(name)
    return this.persistFork(manager)
  }

  private async createSessionIn(options: CreateSessionOptions): Promise<SessionRuntime> {
    const runtime = await this.runtime()
    const cwd = canonicalizePath(options.cwd ?? this.options.cwd ?? process.cwd())
    const manager = SessionManager.create(cwd, this.options.sessionDir, {
      id: options.id,
    })

    if (options.name) manager.appendSessionInfo(options.name)
    if (options.workspace?.access === "readonly") recordAccess(manager, "readonly")
    const path = manager.getSessionFile()
    const header = manager.getHeader()

    if (!path || !header) throw new Error("Pi did not create a persistent session")

    await mkdir(dirname(path), { recursive: true })
    await writeFile(path, serializeEntries(header, manager.getEntries()), {
      flag: "wx",
    })

    if (SessionManager.open(path).getHeader()?.id !== options.id) {
      await rm(path, { force: true })
      throw new Error("Pi session persistence format validation failed")
    }

    this.sessionsCache = undefined
    this.sessionPaths.set(options.id, path)

    const model = options.model
      ? runtime.getModel(options.model.provider, options.model.id)
      : undefined

    if (options.model && !model) {
      await this.rollbackSession(options.id, path)
      throw new GatewayError(
        "invalid_request",
        `Model ${options.model.provider}/${options.model.id} is unavailable`,
      )
    }

    try {
      return await this.launch(SessionManager.open(path, this.options.sessionDir), {
        ...(model ? { model } : {}),
        ...(options.thinkingLevel ? { thinkingLevel: options.thinkingLevel } : {}),
      })
    } catch (error) {
      await this.rollbackSession(options.id, path)
      throw error
    }
  }

  private async launch(
    manager: SessionManager,
    options: Pick<CreateAgentSessionOptions, "model" | "thinkingLevel"> = {},
    loadedBytes = 0,
  ): Promise<PiHostSession> {
    const cwd = canonicalizePath(manager.getCwd())
    const entries = manager.getEntries()
    const access = readSessionAccess(entries)
    const subagent = readSubagentSpec(entries, manager.getSessionId())
    const tools = sessionToolOptions(
      access,
      subagent,
      this.launchTools(manager, cwd, access),
      isDispatcherSession(entries, manager.getSessionId()),
    )
    const loader = await this.resources.take(cwd, reachesMcp(tools))
    const { session } = await this.sessionFactory()({
      cwd,
      ...(this.options.agentDir ? { agentDir: this.options.agentDir } : {}),
      modelRuntime: await this.runtime(),
      sessionManager: manager,
      ...(loader ? { resourceLoader: loader } : {}),
      ...options,
      ...tools,
    })
    return this.trackSession(session, loadedBytes)
  }

  private launchTools(
    manager: SessionManager,
    cwd: string,
    access: WorkspaceAccess,
  ): { tools?: string[] } {
    const shell = shellToolsOption(cwd, this.options.agentDir)
    const recorded = access === "write" ? readRecordedLoadout(manager) : undefined

    if (recorded?.access !== "readonly") return shell
    const writable = recorded.writable ?? defaultToolNames(cwd, this.options.agentDir)
    return { tools: [...writable.map((name) => `+${name}`), ...(shell.tools ?? [])] }
  }

  async createSubagent(
    parent: PiHostSession,
    { model, thinkingLevel, cwd, ...spec }: SubagentOptions,
  ): Promise<string> {
    const { id: parentSessionId } = parent.snapshot()
    const parentPath = await this.findSessionPath(parentSessionId)

    if (!parentPath) throw new SessionNotFoundError(`Session ${parentSessionId} not found`)
    const { sessionDir } = this.options
    const { access } = parent
    const leaf = spec.context === "fork" ? forkPoint(parent.branch()) : undefined
    const manager = leaf
      ? SessionManager.open(parentPath, sessionDir, cwd)
      : SessionManager.create(cwd, sessionDir, { parentSession: parentPath })

    if (leaf) manager.createBranchedSession(leaf)
    const sessionId = manager.getSessionId()

    recordAccess(manager, access)
    manager.appendCustomEntry(SUBAGENT_ENTRY, {
      ...spec,
      sessionId,
      parentSessionId,
    } satisfies SubagentSpec)
    manager.appendSessionInfo(spec.name)
    manager.appendModelChange(model.provider, model.id)
    manager.appendThinkingLevelChange(thinkingLevel)
    return this.persistFork(manager)
  }

  async discardSubagent(sessionId: string): Promise<void> {
    const path = await this.findSessionPath(sessionId)

    if (path) await this.rollbackSession(sessionId, path)
    this.turns.record(sessionId, undefined)
  }

  occupy(sessionId: string, active: boolean): void {
    const host = this.activeSessions.get(sessionId)

    if (active && host)
      this.workspace.occupancy.enter(sessionId, host.cwd, occupancyMode(host.access, host.subagent))
    else this.workspace.occupancy.leave(sessionId)
  }

  async setSessionAccess(sessionId: string, access: WorkspaceAccess): Promise<void> {
    if (this.activeSessions.has(sessionId)) throw new SessionBusyError()
    const path = await this.findSessionPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    recordAccess(SessionManager.open(path, this.options.sessionDir), access)
    this.sessionsCache = undefined
  }

  async handoffToWorktree(
    sessionId: string,
    options: { branch?: string; setup?: WorktreeSetup } = {},
  ): Promise<{ sessionId: string; cwd: string; worktree: ManagedWorktree; dirtySource: boolean }> {
    const cwd = (await this.sessionMetadata()).find((item) => item.id === sessionId)?.cwd

    if (!cwd) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    const checkout = await this.workspace.handoff({ ...options, sessionId, cwd })
    const { worktreePath } = checkout.worktree

    try {
      const fork = await this.forkSession(sessionId, undefined, checkout.cwd)
      return {
        sessionId: fork.sessionId,
        cwd: checkout.cwd,
        worktree: await this.workspace.worktrees.assign(worktreePath, fork.sessionId),
        dirtySource: checkout.dirtySource,
      }
    } catch (error) {
      await this.workspace.worktrees.removeWorktree(worktreePath, { force: true })
      throw error
    }
  }

  async sessionMetadata(): Promise<SessionMetadata[]> {
    this.sessionsCache = undefined
    return this.listSessions()
  }

  async sessionBranch(sessionId: string): Promise<SessionEntry[]> {
    const live = this.activeSessions.get(sessionId)

    if (live) return live.branch()
    const path = await this.findSessionPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    return SessionManager.open(path, this.options.sessionDir).getBranch()
  }

  async renameSession(sessionId: string, name: string): Promise<void> {
    const trimmed = name.trim()

    if (!trimmed) throw new GatewayError("invalid_request", "会话名不能为空")

    const live = this.activeSessions.get(sessionId)

    if (live) {
      live.setSessionName(trimmed)
      this.sessionsCache = undefined
      this.catalogChanged()
      return
    }

    const path = await this.findSessionPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    SessionManager.open(path).appendSessionInfo(trimmed)
    this.sessionsCache = undefined
    this.catalogChanged()
  }

  async removalPlan(sessionIds: readonly string[]): Promise<SessionRemovalPlan> {
    const sessions = await this.sessionMetadata()
    const children = new Map<string, string[]>()

    for (const { id, subagent, parentSessionId } of sessions)
      if (subagent && parentSessionId)
        children.set(parentSessionId, [...(children.get(parentSessionId) ?? []), id])
    const order = new Set<string>()
    const visit = (id: string) => {
      if (order.has(id)) return
      for (const child of children.get(id) ?? []) visit(child)
      order.add(id)
    }

    for (const id of sessionIds) visit(id)
    const requested = new Set(sessionIds)
    const doomed = sessions.filter(({ id }) => order.has(id))
    const kept = sessions.filter(({ id }) => !order.has(id))
    const folders = new Set(
      doomed.flatMap(({ cwd }) => (cwd && this.workspace.isScratch(cwd) ? [cwd] : [])),
    )
    let files = 0

    for (const folder of folders)
      if (!usesFolder(kept, folder)) files += await this.workspace.scratchFiles(folder)
    return {
      ids: [...order],
      parentOf: new Map(
        doomed.flatMap(({ id, subagent, parentSessionId }) =>
          subagent && parentSessionId ? [[id, parentSessionId] as const] : [],
        ),
      ),
      files,
      subagents: [...order].filter((id) => !requested.has(id)).length,
    }
  }

  async deleteSessions(
    sessionIds: readonly string[],
    options: { discardFiles?: boolean } = {},
  ): Promise<void> {
    for (const id of sessionIds)
      if (this.activeSessions.has(id)) throw new SessionBusyError("会话仍在打开中，无法删除")
    const sessions = new Map((await this.sessionMetadata()).map((item) => [item.id, item]))

    for (const id of sessionIds) {
      const path = this.sessionPaths.get(id)

      if (path) await rm(path, { force: true })
      await rm(join(defaultTaskLogRoot(), id), { recursive: true, force: true })
      this.turns.record(id, undefined)
      this.sessionPaths.delete(id)
    }

    await this.reclaimWorkspaces(
      new Set(sessionIds.flatMap((id) => sessions.get(id)?.cwd ?? [])),
      options,
    )
    this.catalogChanged()
  }

  private async reclaimWorkspaces(
    folders: ReadonlySet<string>,
    options: { discardFiles?: boolean },
  ): Promise<void> {
    const kept = await this.sessionMetadata()

    for (const cwd of folders) {
      try {
        const root = await this.workspace.reclaimable(cwd)

        if (root && !usesFolder(kept, root)) await this.workspace.reclaim(root, options)
      } catch (error) {
        if (!(error instanceof GatewayError)) console.error("workspace reclaim failed:", error)
      }
    }
  }

  async dispose(): Promise<void> {
    this.providers.dispose()
    this.mcpCli.dispose()
    this.fileWatcher.close()
    await Promise.all([
      this.attachments.dispose(),
      this.resources.dispose(),
      this.workspaceGit.close(),
      this.sessionIndex.flush(),
    ])
  }

  watchSession(sessionId: string, listener: () => void): SessionWatch {
    const stop = this.fileWatcher.subscribe(sessionId, listener)
    return { stop, ready: this.fileWatcher.ready(sessionId) }
  }

  async openSession(sessionId: string): Promise<SessionRuntime> {
    const path = await this.findSessionPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)

    const loadedBytes = completeLength(path)
    const manager = SessionManager.open(path, this.options.sessionDir)
    const unfinished = unfinishedTurnEntry(manager.getBranch())

    if (unfinished && !this.turns.owns(sessionId, unfinished.id))
      throw new GatewayError(
        "session_locked",
        `Session ${sessionId} has an unfinished turn elsewhere`,
      )

    const saved = readSubagentSpec(manager.getEntries(), sessionId)
      ? manager.buildSessionContext()
      : undefined
    const model =
      saved?.model && (await this.runtime()).getModel(saved.model.provider, saved.model.modelId)

    return this.launch(
      manager,
      model ? { model, thinkingLevel: saved.thinkingLevel as ThinkingLevel } : {},
      loadedBytes,
    )
  }

  async forkSession(
    sessionId: string,
    entryId?: string,
    worktreeCwd?: string,
  ): Promise<{ sessionId: string; editorText?: string }> {
    const path = await this.findSessionPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    const manager = SessionManager.open(path, this.options.sessionDir, worktreeCwd)
    const access = worktreeCwd ? "write" : readSessionAccess(manager.getEntries())
    const target = entryId ?? (worktreeCwd ? forkPoint(manager.getBranch()) : manager.getLeafId())
    const selected = target ? manager.getEntry(target) : undefined

    if (!target || !selected) throw new GatewayError("invalid_request", "找不到要分叉的消息")

    const userMessage =
      entryId !== undefined && selected.type === "message" && selected.message.role === "user"
        ? selected.message
        : undefined
    const position = userMessage ? "before" : "at"

    if (await this.activeSessions.get(sessionId)?.cancelsFork(target, position))
      throw new GatewayError("invalid_request", "扩展取消了这次分叉")

    const editorText = userMessage ? extractUserText(userMessage.content) : undefined

    if (userMessage && !selected.parentId) {
      const fresh = SessionManager.create(manager.getCwd(), this.options.sessionDir)
      fresh.newSession({ parentSession: path })
      recordAccess(fresh, access)
      const forkId = await this.persistFork(fresh)
      return { sessionId: forkId, ...(editorText ? { editorText } : {}) }
    }

    const leafId = userMessage ? selected.parentId! : target
    manager.createBranchedSession(leafId)
    recordAccess(manager, access)
    const forkId = await this.persistFork(manager)
    return { sessionId: forkId, ...(editorText ? { editorText } : {}) }
  }

  private async persistFork(manager: SessionManager): Promise<string> {
    const forkPath = manager.getSessionFile()
    const header = manager.getHeader()

    if (!forkPath || !header) throw new Error("Pi did not create a forked session")

    if (!existsSync(forkPath)) {
      await mkdir(dirname(forkPath), { recursive: true })
      await writeFile(forkPath, serializeEntries(header, manager.getEntries()), { flag: "wx" })
    }

    const forkId = manager.getSessionId()
    this.sessionsCache = undefined
    this.sessionPaths.set(forkId, forkPath)
    this.turns.record(forkId, unfinishedTurnEntry(manager.getBranch())?.id)
    return forkId
  }

  liveSession(sessionId: string): PiHostSession | undefined {
    return this.activeSessions.get(sessionId)
  }

  contextUsage(sessionId: string, preview?: boolean): ContextUsageEstimate | undefined {
    return this.activeSessions.get(sessionId)?.contextUsage(preview)
  }

  sessionTranscript(...args: Parameters<TranscriptReader["page"]>) {
    return this.transcripts.page(...args)
  }

  transcriptItem(sessionId: string, itemId: string): Promise<TranscriptItem | undefined> {
    return this.transcripts.item(sessionId, itemId)
  }

  transcriptImage(
    sessionId: string,
    itemId: string,
    index: number,
  ): Promise<{ buffer: Buffer; mimeType: string } | undefined> {
    return this.transcripts.image(sessionId, itemId, index)
  }

  async exportSession(sessionId: string, format: ExportFormat): Promise<ExportedSession> {
    const path = await this.findSessionPath(sessionId)

    if (!path) throw new SessionNotFoundError(`Session ${sessionId} not found`)
    return exportSessionFile(path, sessionId, format, {
      agentDir: this.agentDir,
      runtime: () => this.runtime(),
    })
  }

  private async refreshSessionPaths(): Promise<IndexedSession[]> {
    const now = Date.now()

    if (this.sessionsCache && this.sessionsCache.expiresAt > now) return this.sessionsCache.infos

    const infos = await this.sessionIndex.list()
    this.sessionPaths.clear()

    for (const info of infos) this.sessionPaths.set(info.id, info.path)
    this.sessionsCache = { expiresAt: now + 2_000, infos }
    const folders = new Set(infos.flatMap((info) => this.listedSession(info).base.cwd ?? []))

    void this.workspaceGit.track([...folders].filter((cwd) => this.workspace.showsGit(cwd)))
    return infos
  }

  private async findSessionPath(sessionId: string): Promise<string | undefined> {
    const cached = this.sessionPaths.get(sessionId)

    if (cached) return cached
    await this.refreshSessionPaths()
    return this.sessionPaths.get(sessionId)
  }

  private runtime(): Promise<Runtime> {
    return (this.runtimePromise ??= this.options.createRuntime
      ? this.options.createRuntime()
      : createDefaultRuntime(this.options.agentDir))
  }

  private sessionFactory(): SessionFactory {
    return this.options.createSession ?? createAgentSession
  }

  private async trackSession(
    session: Awaited<ReturnType<SessionFactory>>["session"],
    loadedBytes: number,
  ): Promise<PiHostSession> {
    let host!: PiHostSession
    host = new PiHostSession(
      session,
      () => {
        if (this.activeSessions.get(session.sessionId) === host) {
          this.activeSessions.delete(session.sessionId)
          this.workspace.occupancy.leave(session.sessionId)
        }
      },
      this.attachments,
      this.events,
      () => {
        this.sessionsCache = undefined
        this.catalogChanged()
      },
      () => this.extensionsConfigVersion,
      (entryId) => this.turns.record(session.sessionId, entryId),
      loadedBytes,
    )
    this.activeSessions.set(session.sessionId, host)
    this.occupy(session.sessionId, true)

    try {
      await host.bindExtensions()
    } catch (error) {
      await host.dispose()
      throw error
    }

    return host
  }

  private async rollbackSession(sessionId: string, path: string): Promise<void> {
    this.sessionsCache = undefined
    this.sessionPaths.delete(sessionId)
    await rm(path, { force: true })
  }
}

function recordAccess(manager: SessionManager, access: WorkspaceAccess): void {
  if (readSessionAccess(manager.getEntries()) !== access)
    manager.appendCustomEntry(ACCESS_ENTRY, { access })
}

function extractUserText(content: unknown): string | undefined {
  if (typeof content === "string") return content || undefined
  if (!Array.isArray(content)) return undefined
  const text = content
    .filter(
      (block): block is { type: "text"; text: string } =>
        Boolean(block) &&
        typeof block === "object" &&
        "type" in block &&
        block.type === "text" &&
        "text" in block &&
        typeof block.text === "string",
    )
    .map((block) => block.text)
    .join("")
  return text || undefined
}
