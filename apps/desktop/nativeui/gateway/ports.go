package gateway

import "context"

type ConnectionPort interface {
	Connect(ctx context.Context) (*ServerSnapshot, error)
	Close() error
	OnEvent(fn func(ServerEvent))
	OnDisconnect(fn func(error))
}

type HostRPCPort interface {
	SetHostCapabilities(caps []string)
	OnHostRequest(fn func(HostRequest) HostResponse)
	SendHostEvent(ev HostEvent) error
}

type JSONPort interface {
	DoJSON(ctx context.Context, method, path string, body any, out any) error
	StreamSSE(ctx context.Context, path string, onEvent func(eventType, data string)) error
	FetchBytes(ctx context.Context, path string) ([]byte, string, error)
}

type PreferencesPort interface {
	Preferences(ctx context.Context) (*UserPreferences, bool, error)
	PatchPreferences(ctx context.Context, patch map[string]any) (*UserPreferences, error)
}

type TranscriptPort interface {
	TranscriptPage(ctx context.Context, sessionID, known, after string) (*TranscriptPageResponse, error)
	TranscriptBefore(ctx context.Context, sessionID, before string) (*TranscriptPageResponse, error)
	TranscriptItem(ctx context.Context, sessionID, itemID string) (*TranscriptItem, error)
}

type ContextPort interface {
	ContextUsage(ctx context.Context, sessionID string) (*ContextUsageEstimate, error)
	ContextPreview(ctx context.Context, sessionID string) (*ContextUsagePreview, error)
}

type WorkspacePort interface {
	SearchFiles(ctx context.Context, cwd, query string) ([]FileSearchEntry, error)
	WorkspaceCommands(ctx context.Context, cwd, sessionID string) (*WorkspaceCommandsResponse, error)
	StageAttachment(ctx context.Context, batch, name, mimeType string, data []byte) (string, error)
	DiscardAttachments(ctx context.Context, batch string, ids ...string) error
	GitDiff(ctx context.Context, cwd string) (*GitDiff, error)
	GitDiffWithOptions(ctx context.Context, cwd, base, commit string, ignoreWS bool) (*GitDiff, error)
	GitCommits(ctx context.Context, cwd string, limit int) (*GitCommitsResponse, error)
	GitFileDiff(ctx context.Context, cwd, filePath, base, commit string) (*GitFileDiffResponse, error)
	ListDirectory(ctx context.Context, cwd, relPath string) ([]DirectoryEntry, error)
	ReadFileText(ctx context.Context, cwd, relPath string) (*FileTextResponse, error)
	SearchContent(ctx context.Context, cwd, query string) (*ContentSearchResponse, error)
}

type SessionPort interface {
	SessionCards(ctx context.Context) ([]SessionCard, error)
	SessionArchives(ctx context.Context) (map[string]int64, error)
	PatchSessionArchives(ctx context.Context, archive, unarchive []string) (map[string]int64, error)
	RearchiveSessions(ctx context.Context, archivedAt map[string]int64) (map[string]int64, error)
	RenameSession(ctx context.Context, id, name string) error
	SessionRemoval(ctx context.Context, ids []string) (SessionRemoval, error)
	DeleteSessions(ctx context.Context, ids []string, discardFiles bool) (*DeleteSessionsResponse, error)
	ExportSession(ctx context.Context, id, format string) ([]byte, error)
	CreateSession(ctx context.Context, cwd string) (*SessionSnapshot, error)
	ForkSession(ctx context.Context, sessionID, entryID string) (*SessionSnapshot, string, error)
	CreateSideChat(ctx context.Context, sessionID, entryID string, model *ModelRef, thinkingLevel string) (*SessionSnapshot, *SessionMetadata, error)
	Shell(ctx context.Context, sessionID, line string, excludeFromContext bool) (*SessionSnapshot, error)
	SessionTree(ctx context.Context, sessionID string) (*SessionTreeView, error)
	NavigateTree(ctx context.Context, sessionID, entryID string, summarize bool) (*SessionSnapshot, string, error)
	AttachSession(ctx context.Context, sessionID, after string) (*SessionSnapshot, error)
	SyncHistory(ctx context.Context, sessionID, after string) error
	DetachSession(ctx context.Context, sessionID string) error
	WatchSession(ctx context.Context, sessionID string) error
	UnwatchSession(ctx context.Context, sessionID string) error
	Prompt(ctx context.Context, sessionID, message, attachmentBatch, requestID string) (*SessionSnapshot, error)
	Steer(ctx context.Context, sessionID, message, attachmentBatch, requestID string) (*SessionSnapshot, error)
	FollowUp(ctx context.Context, sessionID, message, attachmentBatch, requestID string) (*SessionSnapshot, error)
	MoveQueued(ctx context.Context, sessionID, queueID string, index int) (*SessionSnapshot, error)
	EditQueued(ctx context.Context, sessionID, queueID, message string, keepAttachmentIDs []string, attachmentBatch string) (*SessionSnapshot, error)
	RemoveQueued(ctx context.Context, sessionID, queueID string) (*SessionSnapshot, error)
	SteerQueued(ctx context.Context, sessionID, queueID string) (*SessionSnapshot, error)
	InterruptQueued(ctx context.Context, sessionID, queueID string) (*SessionSnapshot, error)
	Abort(ctx context.Context, sessionID, attachmentBatch string) (*SessionSnapshot, *RestoredDraft, error)
	SetModel(ctx context.Context, sessionID string, model ModelRef) (*SessionSnapshot, error)
	SetThinkingLevel(ctx context.Context, sessionID, level string) (*SessionSnapshot, error)
	Compact(ctx context.Context, sessionID, instructions string) (*SessionSnapshot, error)
	Reload(ctx context.Context, sessionID string) (*SessionSnapshot, error)
	RecordAskAnswers(ctx context.Context, sessionID, toolCallID string, answers []AskAnswer, text, attachmentBatch string) (*SessionSnapshot, error)
	DeclineAsk(ctx context.Context, sessionID, toolCallID string) (*SessionSnapshot, error)
	RespondGenui(ctx context.Context, sessionID, toolCallID string, outcome GenuiOutcome, attachmentBatch string) (*SessionSnapshot, error)
	RespondExtensionUI(ctx context.Context, sessionID string, resp ExtensionUIResponse) error
	StopTask(ctx context.Context, sessionID, taskID string) (*SessionSnapshot, error)
}

type DispatchPort interface {
	OpenDispatcher(ctx context.Context) (*SessionMetadata, error)
	RefreshDispatches(ctx context.Context) ([]DispatchRecord, error)
	AckDispatches(ctx context.Context, taskIDs []string) ([]DispatchRecord, error)
	MergeDispatch(ctx context.Context, taskID string) ([]DispatchRecord, error)
	CleanupDispatch(ctx context.Context, taskID string, force bool) ([]DispatchRecord, error)
	SetSessionAccess(ctx context.Context, sessionID, access string) (*SessionSnapshot, error)
	HandoffWorktree(ctx context.Context, sessionID string) (*WorktreeHandoff, error)
}

type GatewayClient interface {
	ConnectionPort
	HostRPCPort
	JSONPort
	PreferencesPort
	TranscriptPort
	ContextPort
	WorkspacePort
	SessionPort
	DispatchPort
}

var _ GatewayClient = (*WSGatewayClient)(nil)
