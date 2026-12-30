/** 平台 HTTP 契约：键是「方法 路径」，路径里的 :name 由 params 填。只有类型，没有运行时代码。 */
import type {
  McpExposure,
  McpProbeReport,
  McpScopeView,
  PromptFileView,
  PromptScopeView,
  ProjectInstructionFile,
  ProjectInstructionId,
  ProjectInstructionsView,
  SkillFileView,
  SkillScopeView,
  ExtensionDetailView,
  ExtensionScopeView,
} from "./agent-config.js"
import type {
  BoardElement,
  BoardSaveResult,
  BoardSlimElement,
  SessionBoard,
  SessionBoardSummary,
} from "./board.js"
import type {
  DailyComment,
  DailyCommentPatch,
  DailyFocus,
  DailyNote,
  DailySaveResult,
  DailySearchHit,
  DailySummary,
} from "./daily.js"
import type { KeybindingsPatch, KeybindingsView } from "./keybindings.js"
import type { PiSettingsPatch, PiSettingsView } from "./pi-settings.js"
import type {
  CustomProviderInput,
  DefaultModelPatch,
  DefaultModelView,
  ModelParamsPatch,
  ProviderListResponse,
  ProviderProbeInput,
  ProviderProbeResult,
  ProviderTestResult,
} from "./provider.js"
import type {
  ContextUsageEstimate,
  ContextUsagePreview,
  SessionCard,
  SessionTranscriptPage,
  SessionArchives,
  SessionArchivesPatch,
} from "./session.js"
import type { TranscriptItem } from "./transcript.js"
import type { UserPreferences, UserPreferencesPatch } from "./preferences.js"
import type {
  UsageBalanceConfig,
  UsageCurrency,
  UsageModelPriceOverride,
  UsageQuotasResponse,
  UsageSettingsView,
  UsageSummaryResponse,
} from "./usage.js"
import type {
  ComposerCommand,
  ContentSearchResponse,
  DirectoryListResponse,
  FileSearchEntry,
  FileTextResponse,
  GitCommitsResponse,
  GitDiff,
  GitFileDiffResponse,
} from "./workspace.js"

/** 一个端点的声明：params 是路径参数，query 一律字符串，body 是 JSON 形状。 */
export interface PlatformHttpRouteSpec {
  params?: Record<string, string>
  query?: Record<string, string | undefined>
  body?: unknown
  response?: unknown
  /** 原始字节或 SSE：handler 自己写 res，没有 JSON 响应。 */
  stream?: true
}

export interface PlatformHttpRoutes {
  "POST /api/v1/platform/authorize-workspace": {
    body: { path: string }
    response: { path: string }
  }
  "GET /api/v1/platform/session-cards": { response: { cards: SessionCard[] } }
  "GET /api/v1/platform/context-usage": {
    query: { sessionId: string; preview?: string }
    response: { usage: ContextUsageEstimate | null; preview: ContextUsagePreview | null }
  }
  "GET /api/v1/platform/transcript/item": {
    query: { sessionId: string; id: string }
    response: { item: TranscriptItem }
  }
  "GET /api/v1/platform/transcript/image": {
    query: { sessionId: string; itemId: string; index: string }
    stream: true
  }
  "GET /api/v1/platform/transcript": {
    query: { sessionId: string; known?: string; after?: string; before?: string }
    response: SessionTranscriptPage
  }
  "GET /api/v1/platform/sessions/:sessionId/export": {
    params: { sessionId: string }
    query: { format: "html" | "jsonl" }
    stream: true
  }
  "POST /api/v1/platform/rename-session": {
    body: { id: string; name: string }
    response: { ok: true }
  }
  "POST /api/v1/platform/session-removal": {
    body: { ids: string[] }
    response: { files: number; folder?: string; subagents: number; sideChats: number }
  }
  /** 会话目录里有文件而没带 discardFiles 时整批拒绝（409 SESSION_FILES），一个都不删。 */
  "POST /api/v1/platform/delete-sessions": {
    body: { ids: string[]; discardFiles?: boolean }
    response: { deleted: string[]; failed: { id: string; message: string }[] }
  }
  "GET /api/v1/platform/files": {
    query: { cwd: string; q: string }
    response: { entries: FileSearchEntry[] }
  }
  "GET /api/v1/platform/skills": {
    query: { cwd: string; sessionId?: string }
    response: {
      ready: boolean
      skills: ComposerCommand[]
      prompts: ComposerCommand[]
      extensions: ComposerCommand[]
    }
  }
  "GET /api/v1/platform/git/diff": {
    query: { cwd: string; base?: string; commit?: string; ignoreWhitespace?: "1" }
    response: { diff: GitDiff | null }
  }
  "GET /api/v1/platform/git/commits": {
    query: { cwd: string; limit?: string }
    response: GitCommitsResponse
  }
  "GET /api/v1/platform/git/file": {
    query: { cwd: string; path: string; base?: string; commit?: string }
    response: GitFileDiffResponse
  }
  "POST /api/v1/platform/attachments/stage": {
    query: { batch: string; name: string; mimeType: string }
    response: { id: string }
  }
  "GET /api/v1/platform/preferences": {
    response: { preferences: UserPreferences; exists: boolean }
  }
  "PATCH /api/v1/platform/preferences": {
    body: UserPreferencesPatch
    response: { preferences: UserPreferences }
  }
  "GET /api/v1/platform/session-archives": {
    response: { archives: SessionArchives; exists: boolean }
  }
  "PATCH /api/v1/platform/session-archives": {
    body: SessionArchivesPatch
    response: { archives: SessionArchives }
  }
  "POST /api/v1/platform/attachments/discard": {
    body: { batch: string; ids?: string[] }
    response: { ok: true }
  }
  "GET /api/v1/platform/fs/text": {
    query: { cwd: string; path: string }
    response: FileTextResponse
  }
  "GET /api/v1/platform/fs/list": {
    query: { cwd: string; path: string }
    response: DirectoryListResponse
  }
  "GET /api/v1/platform/fs/search": {
    query: { cwd: string; q: string }
    response: ContentSearchResponse
  }
  "GET /api/v1/platform/providers": { response: ProviderListResponse }
  "POST /api/v1/platform/providers/refresh": { response: ProviderListResponse }
  "PUT /api/v1/platform/providers/default-model": {
    body: DefaultModelPatch
    response: { defaultModel: DefaultModelView | null }
  }
  "POST /api/v1/platform/providers/login": {
    body: { providerId: string; type: "api_key" | "oauth" }
    response: { loginId: string }
  }
  "POST /api/v1/platform/providers/test": {
    body: { providerId: string; modelId?: string }
    response: ProviderTestResult
  }
  "POST /api/v1/platform/providers/probe-models": {
    body: ProviderProbeInput
    response: ProviderProbeResult
  }
  "GET /api/v1/platform/providers/login/:loginId/events": {
    params: { loginId: string }
    query: { after?: string }
    stream: true
  }
  "POST /api/v1/platform/providers/login/:loginId/responses": {
    params: { loginId: string }
    body: { value: string }
    response: { ok: true }
  }
  "POST /api/v1/platform/providers/login/:loginId/cancel": {
    params: { loginId: string }
    response: { ok: true }
  }
  "POST /api/v1/platform/providers/logout": {
    body: { providerId: string }
    response: { ok: true }
  }
  "GET /api/v1/platform/providers/:providerId/key": {
    params: { providerId: string }
    response: { key: string }
  }
  "PUT /api/v1/platform/providers/custom/:providerId": {
    params: { providerId: string }
    body: CustomProviderInput
    response: { ok: true }
  }
  "DELETE /api/v1/platform/providers/custom/:providerId": {
    params: { providerId: string }
    response: { ok: true }
  }
  "PUT /api/v1/platform/providers/:providerId/models/:modelId/params": {
    params: { providerId: string; modelId: string }
    body: ModelParamsPatch
    response: { ok: true }
  }
  "PUT /api/v1/platform/providers/:providerId/models/:modelId/enabled": {
    params: { providerId: string; modelId: string }
    body: { enabled: boolean }
    response: { ok: true }
  }
  "GET /api/v1/platform/mcp": { query: { scope: string }; response: McpScopeView }
  "PUT /api/v1/platform/mcp/server": {
    body: {
      scope: string
      name: string
      previousName?: string
      overwrite?: boolean
      config: Record<string, unknown>
    }
    response: { ok: true } | { ok: false; error: string }
  }
  "PATCH /api/v1/platform/mcp/server": {
    body: {
      scope: string
      name: string
      enabled?: boolean
      exposure?: McpExposure
      toolExposure?: Record<string, McpExposure | null>
      createOverride?: boolean
    }
    response: { ok: true }
  }
  "DELETE /api/v1/platform/mcp/server": {
    body: { scope: string; name: string }
    response: { ok: true }
  }
  "GET /api/v1/platform/mcp/probes": {
    query: { scope: string }
    response: McpProbeReport
  }
  "POST /api/v1/platform/mcp/probe": {
    body: { scope: string }
    response: McpProbeReport
  }
  "POST /api/v1/platform/mcp/login": {
    body: { scope: string; name: string }
    response: { loginId: string }
  }
  "GET /api/v1/platform/mcp/login/:loginId/events": {
    params: { loginId: string }
    query: { after?: string }
    stream: true
  }
  "POST /api/v1/platform/mcp/login/:loginId/cancel": {
    params: { loginId: string }
    response: { ok: true }
  }
  "POST /api/v1/platform/mcp/logout": {
    body: { scope: string; name: string }
    response: { ok: true }
  }
  "GET /api/v1/platform/extensions": {
    query: { scope?: string; locale?: string }
    response: ExtensionScopeView
  }
  "GET /api/v1/platform/extensions/detail": {
    query: { path: string; locale: string; scope?: string }
    response: ExtensionDetailView
  }
  "PATCH /api/v1/platform/extensions/config": {
    body: { scope: string; path: string; locale?: string; values: Record<string, unknown> }
    response: {
      ok: true
      config: Record<string, unknown>
      inheritedConfig: Record<string, unknown>
      overridden: string[]
      configFile: string
    }
  }
  "POST /api/v1/platform/extensions/reload": { response: { ok: true } }
  "PATCH /api/v1/platform/extensions/enabled": {
    body: { path: string; enabled: boolean }
    response: { ok: true }
  }
  "GET /api/v1/platform/skill-settings": { query: { scope: string }; response: SkillScopeView }
  "GET /api/v1/platform/skill-settings/file": {
    query: { scope: string; path: string }
    response: SkillFileView
  }
  "GET /api/v1/platform/skill-settings/asset": {
    query: { scope: string; path: string; file: string }
    response: FileTextResponse
  }
  "PATCH /api/v1/platform/skill-settings/config": {
    body: { scope: string; enableSkillCommands?: boolean; customDirs?: string[] }
    response: { ok: true }
  }
  "PATCH /api/v1/platform/skill-settings/enabled": {
    body: { scope: string; filePath: string; enabled: boolean }
    response: { ok: true }
  }
  "GET /api/v1/platform/prompt-settings": { query: { scope: string }; response: PromptScopeView }
  "POST /api/v1/platform/prompt-settings": {
    body: { scope: string; name: string }
    response: { filePath: string }
  }
  "GET /api/v1/platform/prompt-settings/file": {
    query: { scope: string; path: string }
    response: PromptFileView
  }
  "PATCH /api/v1/platform/prompt-settings/enabled": {
    body: { scope: string; filePath: string; enabled: boolean }
    response: { ok: true }
  }
  "GET /api/v1/platform/pi-settings": {
    query?: { scope?: string }
    response: PiSettingsView
  }
  "PATCH /api/v1/platform/pi-settings": {
    body: PiSettingsPatch & { scope?: string }
    response: PiSettingsView
  }
  "GET /api/v1/platform/keybindings": {
    response: KeybindingsView
  }
  "PATCH /api/v1/platform/keybindings": {
    body: KeybindingsPatch
    response: KeybindingsView
  }
  "DELETE /api/v1/platform/keybindings": {
    response: KeybindingsView
  }
  "GET /api/v1/platform/daily/note": {
    query: { date: string }
    response: { note: DailyNote; comments: DailyComment[] }
  }
  "PUT /api/v1/platform/daily/note": {
    body: { date: string; content: string; expectedRev: string }
    response: DailySaveResult
  }
  "GET /api/v1/platform/daily/summary": {
    query: { date: string }
    response: { summary: DailySummary }
  }
  "GET /api/v1/platform/daily/notes": {
    query: { limit?: string }
    response: { summaries: DailySummary[] }
  }
  "GET /api/v1/platform/daily/search": {
    query: { q: string }
    response: { hits: DailySearchHit[] }
  }
  "PUT /api/v1/platform/daily/focus": {
    body: DailyFocus
    response: { ok: true }
  }
  "POST /api/v1/platform/daily/comments": {
    body: { date: string; quote: string; body: string }
    response: { comment: DailyComment }
  }
  "PATCH /api/v1/platform/daily/comments/:commentId": {
    params: { commentId: string }
    body: DailyCommentPatch
    response: { comment: DailyComment }
  }
  "PUT /api/v1/platform/daily/comments/:commentId": {
    params: { commentId: string }
    body: { date: string; comment: DailyComment }
    response: { comment: DailyComment }
  }
  "DELETE /api/v1/platform/daily/comments/:commentId": {
    params: { commentId: string }
    query: { date: string }
    response: { ok: true }
  }
  "GET /api/v1/platform/boards/:sessionId": {
    params: { sessionId: string }
    response: { board: SessionBoard }
  }
  "PUT /api/v1/platform/boards/:sessionId": {
    params: { sessionId: string }
    body: {
      elements: BoardElement[]
      appState?: Record<string, unknown>
      files?: Record<string, unknown>
      expectedRev: string
    }
    response: BoardSaveResult
  }
  "GET /api/v1/platform/boards/:sessionId/summary": {
    params: { sessionId: string }
    response: { summary: SessionBoardSummary }
  }
  /** 带 ids 只取这些元素；绑定的文字算在它的容器上。 */
  "GET /api/v1/platform/boards/:sessionId/elements": {
    params: { sessionId: string }
    query: { ids?: string }
    response: { rev: string; elements: BoardSlimElement[] }
  }
  "POST /api/v1/platform/boards/:sessionId/elements": {
    params: { sessionId: string }
    body: { elements: BoardElement[]; files?: Record<string, unknown>; replace?: boolean }
    response: { rev: string; elementCount: number; ids: string[] }
  }
  "GET /api/v1/platform/project-instructions": {
    query: { scope: string }
    response: ProjectInstructionsView
  }
  "PUT /api/v1/platform/project-instructions": {
    body: { scope: string; id: ProjectInstructionId; content: string }
    response: ProjectInstructionFile
  }
  "GET /api/v1/platform/usage": {
    query?: { range?: string; project?: string; provider?: string; costMode?: string }
    response: UsageSummaryResponse
  }
  "GET /api/v1/platform/usage/quotas": {
    query?: { refresh?: string; provider?: string }
    response: UsageQuotasResponse
  }
  "GET /api/v1/platform/usage/settings": {
    response: UsageSettingsView
  }
  "PUT /api/v1/platform/usage/pricing": {
    body: { modelKey: string; price: UsageModelPriceOverride | null }
    response: UsageSettingsView
  }
  "PATCH /api/v1/platform/usage/settings": {
    body: {
      currency?: UsageCurrency
      cnyRate?: number
      balanceConfigs?: Record<string, UsageBalanceConfig | null>
    }
    response: UsageSettingsView
  }
  "POST /api/v1/platform/usage/pricing/refresh": {
    response: { ok: true; updatedAt: number; modelCount: number }
  }
}

export type PlatformHttpRouteKey = keyof PlatformHttpRoutes

type Spec<K extends PlatformHttpRouteKey> = PlatformHttpRoutes[K]

export type PlatformRouteParams<K extends PlatformHttpRouteKey> =
  Spec<K> extends { params: infer P } ? P : Record<string, never>

export type PlatformRouteQuery<K extends PlatformHttpRouteKey> =
  Spec<K> extends { query: infer Q } ? Q : Record<string, never>

export type PlatformRouteBody<K extends PlatformHttpRouteKey> =
  Spec<K> extends { body: infer B } ? B : never

export type PlatformRouteResponse<K extends PlatformHttpRouteKey> =
  Spec<K> extends { stream: true } ? void : Spec<K> extends { response: infer R } ? R : void
